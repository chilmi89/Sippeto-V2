package model_database_browser

// ColumnRecord merepresentasikan satu baris metadata kolom dari information_schema.
type ColumnRecord struct {
	TableName           string
	OrdinalPosition     int
	ColumnName          string
	DataType            string
	UDTName             string
	CharacterMaxLength  *int
	NumericPrecision    *int
	NumericScale        *int
	IsNullable          bool
	ColumnDefault       *string
	IsPrimaryKey        bool
}

// ForeignKeyRecord merepresentasikan relasi foreign key antar tabel.
type ForeignKeyRecord struct {
	ConstraintName     string
	TableName          string
	ColumnName         string
	ForeignTableName   string
	ForeignColumnName  string
}

// TableCountRecord menyimpan jumlah baris eksak sebuah tabel.
type TableCountRecord struct {
	TableName string
	RowCount  int
}
