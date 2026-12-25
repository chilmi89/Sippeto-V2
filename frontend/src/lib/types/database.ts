export interface DatabaseColumn {
  name: string;
  data_type: string;
  postgres_type: string;
  is_nullable: boolean;
  is_primary_key: boolean;
  default: string;
  ordinal_position: number;
  foreign_table?: string;
  foreign_column?: string;
  sensitive: boolean;
}

export interface DatabaseTable {
  name: string;
  row_count: number;
  column_count: number;
  columns: DatabaseColumn[];
}

export interface DatabaseRelation {
  table_name: string;
  column_name: string;
  foreign_table_name: string;
  foreign_column_name: string;
  constraint_name: string;
}

export interface DatabaseOverview {
  database: string;
  tables: DatabaseTable[];
  relations: DatabaseRelation[];
  total_tables: number;
  total_columns: number;
  total_rows: number;
}

export interface DatabaseTableRows {
  name: string;
  columns: DatabaseColumn[];
  rows: unknown[][];
  total: number;
  page: number;
  limit: number;
  masked: boolean;
}
