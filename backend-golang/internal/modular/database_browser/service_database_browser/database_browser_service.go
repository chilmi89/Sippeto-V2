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

// BuildExcel menghasilkan workbook standar tanpa styling: satu sheet per tabel.
// Baris 1 = nama kolom, baris 2 = tipe & batasan kolom, baris 3+ = data.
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
	for idx, tbl := range tables {
		sheet := tbl.Name
		if idx == 0 {
			f.SetSheetName("Sheet1", sheet)
		} else if _, err := f.NewSheet(sheet); err != nil {
			return nil, err
		}

		for i, col := range tbl.Columns {
			nameCell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(sheet, nameCell, col.Name)

			metaParts := []string{col.DataType}
			if !col.IsNullable {
				metaParts = append(metaParts, "NOT NULL")
			}
			if col.IsPrimaryKey {
				metaParts = append(metaParts, "PK")
			}
			if col.ForeignTable != "" {
				metaParts = append(metaParts, "→ "+col.ForeignTable+"."+col.ForeignColumn)
			}
			if col.Sensitive && mask {
				metaParts = append(metaParts, "MASKED")
			}
			typeCell, _ := excelize.CoordinatesToCellName(i+1, 2)
			f.SetCellValue(sheet, typeCell, strings.Join(metaParts, " · "))
		}

		rows, err := s.repo.GetAllRows(ctx, tbl.Name)
		if err != nil {
			return nil, fmt.Errorf("ambil data %s: %w", tbl.Name, err)
		}
		for rIdx, row := range rows {
			for cIdx, val := range row {
				if cIdx >= len(tbl.Columns) {
					break
				}
				if mask {
					val = maskValue(columnMaskType(tbl.Name, tbl.Columns[cIdx].Name), val)
				}
				cell, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+3)
				if err := f.SetCellValue(sheet, cell, excelSafeValue(val)); err != nil {
					return nil, err
				}
			}
		}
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

// ExportFilename menghasilkan nama file unduhan berdasarkan waktu saat ini.
func ExportFilename(prefix string) string {
	return fmt.Sprintf("%s_%s.xlsx", prefix, time.Now().Format("2006-01-02_1504"))
}
