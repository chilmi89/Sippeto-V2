package dto_database_browser

type ColumnInfo struct {
	Name            string `json:"name"`
	DataType        string `json:"data_type"`
	PostgresType    string `json:"postgres_type"`
	IsNullable      bool   `json:"is_nullable"`
	IsPrimaryKey    bool   `json:"is_primary_key"`
	Default         string `json:"default"`
	OrdinalPosition int    `json:"ordinal_position"`
	ForeignTable    string `json:"foreign_table,omitempty"`
	ForeignColumn   string `json:"foreign_column,omitempty"`
	Sensitive       bool   `json:"sensitive"`
}

type ForeignKeyInfo struct {
	TableName         string `json:"table_name"`
	ColumnName        string `json:"column_name"`
	ForeignTableName  string `json:"foreign_table_name"`
	ForeignColumnName string `json:"foreign_column_name"`
	ConstraintName    string `json:"constraint_name"`
}

type TableInfo struct {
	Name        string       `json:"name"`
	RowCount    int          `json:"row_count"`
	ColumnCount int          `json:"column_count"`
	Columns     []ColumnInfo `json:"columns"`
}

type TablesResponse struct {
	Database     string           `json:"database"`
	Tables       []TableInfo      `json:"tables"`
	Relations    []ForeignKeyInfo `json:"relations"`
	TotalTables  int              `json:"total_tables"`
	TotalColumns int              `json:"total_columns"`
	TotalRows    int              `json:"total_rows"`
}

type TableRowsResponse struct {
	Name    string       `json:"name"`
	Columns []ColumnInfo `json:"columns"`
	Rows    [][]any      `json:"rows"`
	Total   int          `json:"total"`
	Page    int          `json:"page"`
	Limit   int          `json:"limit"`
	Masked  bool         `json:"masked"`
}
