package repository_database_browser

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"time"

	"backend-golang/internal/modular/database_browser/model_database_browser"

	"github.com/uptrace/bun"
)

var validIdentifier = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

type DatabaseBrowserRepository interface {
	GetColumns(ctx context.Context) ([]model_database_browser.ColumnRecord, error)
	GetForeignKeys(ctx context.Context) ([]model_database_browser.ForeignKeyRecord, error)
	GetTableNames(ctx context.Context) ([]string, error)
	CountRows(ctx context.Context, table string) (int, error)
	GetRows(ctx context.Context, table string, limit, offset int) ([][]any, error)
	GetAllRows(ctx context.Context, table string) ([][]any, error)
}

type databaseBrowserRepository struct {
	db *bun.DB
}

func NewDatabaseBrowserRepository(db *bun.DB) DatabaseBrowserRepository {
	return &databaseBrowserRepository{db: db}
}

// ValidateTableName memastikan nama tabel berasal dari skema internal yang aman.
func ValidateTableName(name string) (string, error) {
	if !validIdentifier.MatchString(name) {
		return "", fmt.Errorf("nama tabel tidak valid")
	}
	return `"` + name + `"`, nil
}

func (r *databaseBrowserRepository) GetColumns(ctx context.Context) ([]model_database_browser.ColumnRecord, error) {
	query := `
		SELECT
			c.table_name,
			c.ordinal_position,
			c.column_name,
			c.data_type,
			c.udt_name,
			c.character_maximum_length,
			c.numeric_precision,
			c.numeric_scale,
			c.is_nullable,
			c.column_default,
			COALESCE((
				SELECT TRUE
				FROM pg_constraint con
				JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = ANY(con.conkey)
				WHERE con.conrelid = (quote_ident(c.table_schema) || '.' || quote_ident(c.table_name))::regclass
				  AND con.contype = 'p'
				  AND a.attname = c.column_name
			), FALSE) AS is_primary_key
		FROM information_schema.columns c
		WHERE c.table_schema = 'public'
		ORDER BY c.table_name, c.ordinal_position`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]model_database_browser.ColumnRecord, 0)
	for rows.Next() {
		var rec model_database_browser.ColumnRecord
		var nullable string
		if err := rows.Scan(
			&rec.TableName,
			&rec.OrdinalPosition,
			&rec.ColumnName,
			&rec.DataType,
			&rec.UDTName,
			&rec.CharacterMaxLength,
			&rec.NumericPrecision,
			&rec.NumericScale,
			&nullable,
			&rec.ColumnDefault,
			&rec.IsPrimaryKey,
		); err != nil {
			return nil, err
		}
		rec.IsNullable = nullable == "YES"
		result = append(result, rec)
	}
	return result, rows.Err()
}

func (r *databaseBrowserRepository) GetForeignKeys(ctx context.Context) ([]model_database_browser.ForeignKeyRecord, error) {
	query := `
		SELECT
			tc.constraint_name,
			tc.table_name,
			kcu.column_name,
			ccu.table_name AS foreign_table_name,
			ccu.column_name AS foreign_column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name AND tc.constraint_schema = kcu.constraint_schema
		JOIN information_schema.constraint_column_usage ccu
			ON ccu.constraint_name = tc.constraint_name AND ccu.constraint_schema = tc.constraint_schema
		WHERE tc.constraint_type = 'FOREIGN KEY'
		  AND tc.table_schema = 'public'
		ORDER BY tc.table_name, kcu.column_name`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]model_database_browser.ForeignKeyRecord, 0)
	for rows.Next() {
		var rec model_database_browser.ForeignKeyRecord
		if err := rows.Scan(
			&rec.ConstraintName,
			&rec.TableName,
			&rec.ColumnName,
			&rec.ForeignTableName,
			&rec.ForeignColumnName,
		); err != nil {
			return nil, err
		}
		result = append(result, rec)
	}
	return result, rows.Err()
}

func (r *databaseBrowserRepository) GetTableNames(ctx context.Context) ([]string, error) {
	query := `SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		result = append(result, name)
	}
	return result, rows.Err()
}

func (r *databaseBrowserRepository) CountRows(ctx context.Context, table string) (int, error) {
	quoted, err := ValidateTableName(table)
	if err != nil {
		return 0, err
	}
	var count int
	err = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM public.`+quoted).Scan(&count)
	return count, err
}

func (r *databaseBrowserRepository) GetRows(ctx context.Context, table string, limit, offset int) ([][]any, error) {
	quoted, err := ValidateTableName(table)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM public.` + quoted + ` ORDER BY 1 LIMIT ? OFFSET ?`
	return r.scanRows(ctx, query, limit, offset)
}

func (r *databaseBrowserRepository) GetAllRows(ctx context.Context, table string) ([][]any, error) {
	quoted, err := ValidateTableName(table)
	if err != nil {
		return nil, err
	}
	query := `SELECT * FROM public.` + quoted + ` ORDER BY 1`
	return r.scanRows(ctx, query)
}

func (r *databaseBrowserRepository) scanRows(ctx context.Context, query string, args ...interface{}) ([][]any, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([][]any, 0)
	for rows.Next() {
		colNames, err := rows.Columns()
		if err != nil {
			return nil, err
		}
		values := make([]any, len(colNames))
		ptrs := make([]any, len(colNames))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make([]any, len(values))
		for i, v := range values {
			row[i] = normalizeValue(v)
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// normalizeValue mengubah nilai database menjadi tipe yang aman untuk JSON & Excel.
func normalizeValue(v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case []byte:
		return string(val)
	case time.Time:
		return val.Format(time.RFC3339)
	case string:
		return val
	case bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return val
	default:
		if b, ok := v.(sql.RawBytes); ok {
			return string(b)
		}
		return fmt.Sprintf("%v", val)
	}
}
