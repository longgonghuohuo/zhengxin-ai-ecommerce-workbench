// ================= 初始化基础类型 =================

export type DatabaseType = 'mysql' | 'pgsql' | 'oracle' | 'mssql' | 'sqlite'

export interface DatabaseConfig {
  adminPassword: string
  dbType: DatabaseType
  host: string
  port: string
  userName: string
  password: string
  dbName: string
  dbPath: string
  template?: string
}

// ================= 初始化请求/响应类型 =================

export interface InitDBRequest {
  adminPassword: string
  dbType: DatabaseType
  host?: string
  port?: string
  userName?: string
  password?: string
  dbName: string
  dbPath?: string
  template?: string // for postgresql
}

export interface InitDBResponse {
  message: string
}

export interface CheckDBResponse {
  needInit: boolean
  message: string
}

// ================= 页面状态类型 =================

export interface InitPageState {
  showReadme: boolean
  showForm: boolean
}
