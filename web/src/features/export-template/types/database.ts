// 数据库列表项
export interface DatabaseItem {
  aliasName: string
  dbName: string
  disable?: boolean
}

// 表列表项
export interface TableItem {
  tableName: string
}

// 列信息
export interface ColumnInfo {
  columnName: string
  columnComment?: string
  dataType: string
}
