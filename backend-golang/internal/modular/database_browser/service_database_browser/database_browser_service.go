package service_database_browser

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"backend-golang/internal/modular/database_browser/dto_database_browser"
	"backend-golang/internal/modular/database_browser/model_database_browser"
	"backend-golang/internal/modular/database_browser/repository_database_browser"

	"github.com/xuri/excelize/v2"
)

type DatabaseBrowserService interface {
	GetTables(ctx context.Context) (*dto_database_browser.TablesResponse, error)
	GetTableRows(ctx context.Context, table string, page, limit int, mask bool) (*dto_database_browser.TableRowsResponse, error)
	BuildExcel(ctx context.Context, onlyTable string, mask bool) (*excelize.File, error)
}

type databaseBrowserService struct {
	repo repository_database_browser.DatabaseBrowserRepository
}

func NewDatabaseBrowserService(repo repository_database_browser.DatabaseBrowserRepository) DatabaseBrowserService {
	return &databaseBrowserService{repo: repo}
}

// sensitiveColumns mendefinisikan kolom yang default-nya di-mask untuk keamanan.
var sensitiveColumns = map[string]map[string]string{
	"profiles":           {"password": "hash", "phone_number": "phone"},
	"branches":           {"phone_number": "phone"},
	"orders":             {"customer_phone": "phone"},
	"transaction_groups": {"customer_phone": "phone"},
	"tenant_banks":       {"account_number": "account"},
}

func columnMaskType(table, column string) string {
	if cols, ok := sensitiveColumns[table]; ok {
		return cols[column]
	}
	return ""
}

func maskValue(kind string, v any) any {
	if v == nil {
		return nil
	}
	s := fmt.Sprintf("%v", v)
	switch kind {
	case "hash":
		return "[HASH TERS EMBUNYI]"
	case "hide":
		return "[TERSEMBUNYI]"
	case "phone", "account":
		runes := []rune(s)
		if len(runes) <= 4 {
			return "****"
		}
		keepStart := 2
		keepEnd := 2
		if kind == "phone" {
			keepStart = 3
		}
		if len(runes) <= keepStart+keepEnd {
			return "****"
		}
		return string(runes[:keepStart]) + "****" + string(runes[len(runes)-keepEnd:])
	default:
		return v
	}
}

func formatType(c model_database_browser.ColumnRecord) string {
	switch c.UDTName {
	case "varchar":
		if c.CharacterMaxLength != nil {
			return fmt.Sprintf("varchar(%d)", *c.CharacterMaxLength)
		}
	case "numeric":
		if c.NumericPrecision != nil && c.NumericScale != nil && *c.NumericScale > 0 {
			return fmt.Sprintf("numeric(%d,%d)", *c.NumericPrecision, *c.NumericScale)
		}
		if c.NumericPrecision != nil {
			return fmt.Sprintf("numeric(%d)", *c.NumericPrecision)
		}
	}
	return c.UDTName
}

func (s *databaseBrowserService) columnInfo(rec model_database_browser.ColumnRecord, fks []model_database_browser.ForeignKeyRecord) dto_database_browser.ColumnInfo {
	info := dto_database_browser.ColumnInfo{
		Name:            rec.ColumnName,
		DataType:        formatType(rec),
		PostgresType:    rec.UDTName,
		IsNullable:      rec.IsNullable,
		IsPrimaryKey:    rec.IsPrimaryKey,
		OrdinalPosition: rec.OrdinalPosition,
		Sensitive:       columnMaskType(rec.TableName, rec.ColumnName) != "",
	}
	if rec.ColumnDefault != nil {
		info.Default = *rec.ColumnDefault
	}
	for _, fk := range fks {
		if fk.TableName == rec.TableName && fk.ColumnName == rec.ColumnName {
			info.ForeignTable = fk.ForeignTableName
			info.ForeignColumn = fk.ForeignColumnName
			break
		}
	}
	return info
}

func (s *databaseBrowserService) GetTables(ctx context.Context) (*dto_database_browser.TablesResponse, error) {
	columns, err := s.repo.GetColumns(ctx)
	if err != nil {
		return nil, err
	}
	fks, err := s.repo.GetForeignKeys(ctx)
	if err != nil {
		return nil, err
	}
	names, err := s.repo.GetTableNames(ctx)
	if err != nil {
		return nil, err
	}

	colsByTable := make(map[string][]dto_database_browser.ColumnInfo, len(names))
	for _, rec := range columns {
		colsByTable[rec.TableName] = append(colsByTable[rec.TableName], s.columnInfo(rec, fks))
	}

	resp := &dto_database_browser.TablesResponse{
		Database: "sippeto",
		Tables:   make([]dto_database_browser.TableInfo, 0, len(names)),
		Relations: make([]dto_database_browser.ForeignKeyInfo, 0, len(fks)),
	}
	if dbName := os.Getenv("PGDATABASE"); dbName != "" {
		resp.Database = dbName
	}

	for _, name := range names {
		count, err := s.repo.CountRows(ctx, name)
		if err != nil {
			return nil, fmt.Errorf("hitung baris %s: %w", name, err)
		}
		cols := colsByTable[name]
		resp.Tables = append(resp.Tables, dto_database_browser.TableInfo{
			Name:        name,
			RowCount:    count,
			ColumnCount: len(cols),
			Columns:     cols,
		})
		resp.TotalColumns += len(cols)
		resp.TotalRows += count
	}
	resp.TotalTables = len(resp.Tables)

	for _, fk := range fks {
		resp.Relations = append(resp.Relations, dto_database_browser.ForeignKeyInfo{
			TableName:         fk.TableName,
			ColumnName:        fk.ColumnName,
			ForeignTableName:  fk.ForeignTableName,
			ForeignColumnName: fk.ForeignColumnName,
			ConstraintName:    fk.ConstraintName,
		})
	}
	return resp, nil
}

func (s *databaseBrowserService) GetTableRows(ctx context.Context, table string, page, limit int, mask bool) (*dto_database_browser.TableRowsResponse, error) {
	if _, err := repository_database_browser.ValidateTableName(table); err != nil {
		return nil, err
	}

	columns, err := s.repo.GetColumns(ctx)
	if err != nil {
		return nil, err
	}
	fks, err := s.repo.GetForeignKeys(ctx)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.CountRows(ctx, table)
	if err != nil {
		return nil, fmt.Errorf("tabel tidak ditemukan: %w", err)
	}

	var cols []dto_database_browser.ColumnInfo
	for _, rec := range columns {
		if rec.TableName == table {
			cols = append(cols, s.columnInfo(rec, fks))
		}
	}
	if len(cols) == 0 {
		return nil, fmt.Errorf("tabel tidak ditemukan")
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	offset := (page - 1) * limit

	rawRows, err := s.repo.GetRows(ctx, table, limit, offset)
	if err != nil {
		return nil, err
	}

	rows := make([][]any, 0, len(rawRows))
	for _, raw := range rawRows {
		row := make([]any, len(raw))
		for i, val := range raw {
			if mask {
				row[i] = maskValue(columnMaskType(table, cols[i].Name), val)
			} else {
				row[i] = val
			}
		}
		rows = append(rows, row)
	}

	return &dto_database_browser.TableRowsResponse{
		Name:    table,
		Columns: cols,
		Rows:    rows,
		Total:   total,
		Page:    page,
		Limit:   limit,
		Masked:  mask,
	}, nil
}

// BuildExcel menghasilkan satu workbook: Ringkasan, Relasi, dan satu sheet per tabel.
func (s *databaseBrowserService) BuildExcel(ctx context.Context, onlyTable string, mask bool) (*excelize.File, error) {
	meta, err := s.GetTables(ctx)
	if err != nil {
		return nil, err
	}

	tables := meta.Tables
	if onlyTable != "" {
		var found *dto_database_browser.TableInfo
		for i := range meta.Tables {
			if meta.Tables[i].Name == onlyTable {
				found = &meta.Tables[i]
				break
			}
		}
		if found == nil {
			return nil, fmt.Errorf("tabel tidak ditemukan")
		}
		tables = []dto_database_browser.TableInfo{*found}
	}

	f := excelize.NewFile()
	titleStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#030037"}},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#3C39D6"}},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}
	typeStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 9, Color: "#3730A3"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#EEF0FF"}},
	})
	if err != nil {
		return nil, err
	}
	linkStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Color: "#0563C1", Underline: "single"},
	})
	if err != nil {
		return nil, err
	}

	summarySheet := "Ringkasan"
	f.SetSheetName("Sheet1", summarySheet)
	f.SetCellValue(summarySheet, "A1", fmt.Sprintf("SiPetto — Ekspor Database (%d tabel, %d kolom, %d baris)", len(tables), countColumns(tables), countRows(tables)))
	f.MergeCell(summarySheet, "A1", "F1")
	f.SetCellStyle(summarySheet, "A1", "F1", titleStyle)
	f.SetRowHeight(summarySheet, 1, 30)

	summaryHeaders := []string{"Nama Tabel", "Jumlah Kolom", "Jumlah Baris", "Daftar Tipe Kolom", "Buka Sheet", "Keterangan"}
	for i, h := range summaryHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		f.SetCellValue(summarySheet, cell, h)
		f.SetCellStyle(summarySheet, cell, cell, headerStyle)
	}

	for idx, tbl := range tables {
		rowNum := idx + 4
		cellName, _ := excelize.CoordinatesToCellName(1, rowNum)
		cellCols, _ := excelize.CoordinatesToCellName(2, rowNum)
		cellRows, _ := excelize.CoordinatesToCellName(3, rowNum)
		cellTypes, _ := excelize.CoordinatesToCellName(4, rowNum)
		cellLink, _ := excelize.CoordinatesToCellName(5, rowNum)
		cellNote, _ := excelize.CoordinatesToCellName(6, rowNum)

		relCount := 0
		for _, rel := range meta.Relations {
			if rel.TableName == tbl.Name {
				relCount++
			}
		}
		note := fmt.Sprintf("%d foreign key", relCount)
		if mask && hasSensitive(tbl.Columns) {
			note += " · data sensitif di-mask"
		}

		f.SetCellValue(summarySheet, cellName, tbl.Name)
		f.SetCellValue(summarySheet, cellCols, tbl.ColumnCount)
		f.SetCellValue(summarySheet, cellRows, tbl.RowCount)
		f.SetCellValue(summarySheet, cellTypes, compactTypes(tbl.Columns))
		f.SetCellValue(summarySheet, cellLink, "Buka →")
		f.SetCellValue(summarySheet, cellNote, note)
		_ = f.SetCellHyperLink(summarySheet, cellLink, "'"+tbl.Name+"'!A1", "Location")
		f.SetCellStyle(summarySheet, cellLink, cellLink, linkStyle)
	}
	f.SetColWidth(summarySheet, "A", "A", 26)
	f.SetColWidth(summarySheet, "B", "C", 15)
	f.SetColWidth(summarySheet, "D", "D", 48)
	f.SetColWidth(summarySheet, "E", "E", 12)
	f.SetColWidth(summarySheet, "F", "F", 34)
	f.SetPanes(summarySheet, &excelize.Panes{Freeze: true, YSplit: 3, TopLeftCell: "A4", ActivePane: "bottomLeft"})

	// Sheet Relasi: daftar foreign key dengan tautan internal ke kedua sheet.
	relSheet := "Relasi"
	if _, err := f.NewSheet(relSheet); err != nil {
		return nil, err
	}
	relHeaders := []string{"Tabel Sumber", "Kolom FK", "→", "Tabel Tujuan", "Kolom Referensi", "Constraint"}
	for i, h := range relHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(relSheet, cell, h)
		f.SetCellStyle(relSheet, cell, cell, headerStyle)
	}
	for idx, rel := range meta.Relations {
		rowNum := idx + 2
		c1, _ := excelize.CoordinatesToCellName(1, rowNum)
		c4, _ := excelize.CoordinatesToCellName(4, rowNum)
		f.SetCellValue(relSheet, c1, rel.TableName+"."+rel.ColumnName)
		f.SetCellValue(relSheet, c4, rel.ForeignTableName+"."+rel.ForeignColumnName)
		cLinkSrc, _ := excelize.CoordinatesToCellName(3, rowNum)
		f.SetCellValue(relSheet, cLinkSrc, "→")
		c5, _ := excelize.CoordinatesToCellName(5, rowNum)
		c6, _ := excelize.CoordinatesToCellName(6, rowNum)
		f.SetCellValue(relSheet, c5, rel.ForeignColumnName)
		f.SetCellValue(relSheet, c6, rel.ConstraintName)
		_ = f.SetCellHyperLink(relSheet, c1, "'"+rel.TableName+"'!A1", "Location")
		_ = f.SetCellHyperLink(relSheet, c4, "'"+rel.ForeignTableName+"'!A1", "Location")
		f.SetCellStyle(relSheet, c1, c1, linkStyle)
		f.SetCellStyle(relSheet, c4, c4, linkStyle)
	}
	f.SetColWidth(relSheet, "A", "A", 36)
	f.SetColWidth(relSheet, "B", "B", 24)
	f.SetColWidth(relSheet, "C", "C", 4)
	f.SetColWidth(relSheet, "D", "D", 36)
	f.SetColWidth(relSheet, "E", "F", 24)
	f.SetPanes(relSheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})

	// Satu sheet per tabel.
	for _, tbl := range tables {
		if _, err := f.NewSheet(tbl.Name); err != nil {
			return nil, err
		}

		for i, col := range tbl.Columns {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			typeCell, _ := excelize.CoordinatesToCellName(i+1, 2)
			f.SetCellValue(tbl.Name, cell, col.Name)
			f.SetCellStyle(tbl.Name, cell, cell, headerStyle)

			metaParts := []string{col.DataType}
			if !col.IsNullable {
				metaParts = append(metaParts, "NOT NULL")
			}
			if col.IsPrimaryKey {
				metaParts = append(metaParts, "PK")
			}
			if col.ForeignTable != "" {
				metaParts = append(metaParts, "→ "+col.ForeignTable+"."+col.ForeignColumn)
				_ = f.SetCellHyperLink(tbl.Name, cell, "'"+col.ForeignTable+"'!A1", "Location")
				f.SetCellStyle(tbl.Name, cell, cell, linkStyle)
			}
			if col.Sensitive && mask {
				metaParts = append(metaParts, "MASKED")
			}
			f.SetCellValue(tbl.Name, typeCell, strings.Join(metaParts, " · "))
			f.SetCellStyle(tbl.Name, typeCell, typeCell, typeStyle)
		}

		rows, err := s.repo.GetAllRows(ctx, tbl.Name)
		if err != nil {
			return nil, fmt.Errorf("ambil data %s: %w", tbl.Name, err)
		}
		for rIdx, row := range rows {
			excelRow := rIdx + 3
			for cIdx, val := range row {
				if cIdx >= len(tbl.Columns) {
					break
				}
				if mask {
					val = maskValue(columnMaskType(tbl.Name, tbl.Columns[cIdx].Name), val)
				}
				cell, _ := excelize.CoordinatesToCellName(cIdx+1, excelRow)
				if err := f.SetCellValue(tbl.Name, cell, excelSafeValue(val)); err != nil {
					return nil, err
				}
			}
		}

		if len(tbl.Columns) > 0 && len(rows) > 0 {
			lastCol, _ := excelize.CoordinatesToCellName(len(tbl.Columns), 1)
			_ = f.AutoFilter(tbl.Name, fmt.Sprintf("A1:%s%d", lastCol, len(rows)+2), nil)
		}
		for i, col := range tbl.Columns {
			colName, _ := excelize.CoordinatesToCellName(i+1, 1)
			width := len(col.Name) + len(col.DataType) + 6
			if width < 14 {
				width = 14
			}
			if width > 42 {
				width = 42
			}
			f.SetColWidth(tbl.Name, colName, colName, float64(width))
		}
		f.SetRowHeight(tbl.Name, 1, 22)
		f.SetRowHeight(tbl.Name, 2, 18)
		f.SetPanes(tbl.Name, &excelize.Panes{Freeze: true, YSplit: 2, TopLeftCell: "A3", ActivePane: "bottomLeft"})
	}

	f.SetActiveSheet(0)
	return f, nil
}

func excelSafeValue(v any) any {
	if v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return v
	}
	if len(s) > 32000 {
		s = s[:32000] + "…"
	}
	trimmed := strings.TrimLeft(s, " \t")
	if strings.HasPrefix(trimmed, "=") || strings.HasPrefix(trimmed, "+") || strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, "@") {
		return "'" + s
	}
	return s
}

func countColumns(tables []dto_database_browser.TableInfo) int {
	total := 0
	for _, t := range tables {
		total += t.ColumnCount
	}
	return total
}

func countRows(tables []dto_database_browser.TableInfo) int {
	total := 0
	for _, t := range tables {
		total += t.RowCount
	}
	return total
}

func hasSensitive(cols []dto_database_browser.ColumnInfo) bool {
	for _, c := range cols {
		if c.Sensitive {
			return true
		}
	}
	return false
}

func compactTypes(cols []dto_database_browser.ColumnInfo) string {
	seen := make(map[string]bool)
	parts := make([]string, 0)
	for _, c := range cols {
		if !seen[c.DataType] {
			seen[c.DataType] = true
			parts = append(parts, c.DataType)
		}
	}
	return strings.Join(parts, ", ")
}

// ExportFilename menghasilkan nama file unduhan berdasarkan waktu saat ini.
func ExportFilename(prefix string) string {
	return fmt.Sprintf("%s_%s.xlsx", prefix, time.Now().Format("2006-01-02_1504"))
}
