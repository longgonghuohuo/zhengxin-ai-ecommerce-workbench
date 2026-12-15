// AutoCode 相关类型定义

// 数据源配置
export interface DataSource {
  dbName: string
  association: 1 | 2 // 1: 一对一, 2: 一对多
  table: string
  label: string
  value: string
  hasDeletedAt: boolean
}

// 字段类型
export interface Field {
  fieldName: string
  fieldDesc: string
  fieldType: string
  dataType?: string
  fieldJson: string
  columnName: string
  dataTypeLong: string
  comment: string
  defaultValue: string
  require: boolean
  sort: boolean
  form: boolean
  desc: boolean
  table: boolean
  excel: boolean
  errorText: string
  primaryKey: boolean
  clearable: boolean
  fieldSearchType: string
  fieldSearchHide?: boolean
  fieldIndexType: string
  dictType: string
  dataSource: DataSource
  disabled?: boolean
  onlyNumber?: string
}

// AutoCode 表单
export interface AutoCodeForm {
  structName: string
  tableName: string
  packageName: string
  package: string
  abbreviation: string
  description: string
  businessDB: string
  autoCreateApiToSql: boolean
  autoCreateMenuToSql: boolean
  autoCreateBtnAuth: boolean
  autoMigrate: boolean
  gvaModel: boolean
  autoCreateResource: boolean
  onlyTemplate: boolean
  isTree: boolean
  treeJson: string
  generateWeb: boolean
  generateServer: boolean
  humpPackageName?: string
  fields: Field[]
}

// 数据库表单
export interface DBForm {
  businessDB: string
  dbName: string
  tableName: string
}

// 数据库信息
export interface DBInfo {
  aliasName: string
  dbName: string
  disable?: boolean
  dbtype?: string
}

// 数据库表信息
export interface TableInfo {
  tableName: string
  value?: string
}

// 数据库列信息
export interface ColumnInfo {
  columnName: string
  columnComment: string
  dataType: string
  dataTypeLong?: string
  primaryKey: boolean
  type?: string
  isPrimary?: boolean
  comment?: string
  value?: string
}

// LLM 自动生成请求
export interface LLMAutoRequest {
  prompt: string
}

// 预览请求
export interface PreviewRequest extends AutoCodeForm {
  isAdd?: boolean
}

// 字段类型选项
export interface TypeOption {
  label: string
  value: string
  disabled?: boolean
}

export interface MCPToolInputProperty {
  type: string
  description?: string
  enum?: string[]
  default?: unknown
}

// MCP 相关类型
export interface MCPTool {
  name: string
  description: string
  inputSchema?: {
    type: string
    properties?: Record<string, MCPToolInputProperty>
    required?: string[]
  }
}

export interface MCPForm {
  name: string
  description: string
  type?: string
  params: MCPParam[]
  response: MCPResponse[]
}

export interface MCPParam {
  name: string
  description: string
  type: string
  required: boolean
  default?: unknown
}

export interface MCPResponse {
  type: 'text' | 'image'
}

// Web 生成相关类型
export interface WebGenerateForm {
  pageType: string
  pageTypeCustom: string
  contentBlocks: string[]
  contentBlocksCustom: string
  stylePreference: string
  stylePreferenceCustom: string
  layoutDesign: string
  layoutDesignCustom: string
  colorScheme: string
  colorSchemeCustom: string
  prompt: string
}

// AutoCodeAdmin 相关类型

// 系统历史记录项
export interface SysHistoryItem {
  ID: number
  CreatedAt: string
  UpdatedAt?: string
  DeletedAt?: string | null
  structName: string
  description: string
  tableName: string
  flag: number // 0: 未回滚, 1: 已回滚
  request: string // JSON字符串
}

// 自动功能表单
export interface AutoFuncForm {
  package: string
  funcName: string
  structName: string
  packageName: string
  description: string
  abbreviation: string
  humpPackageName: string
  businessDB: string
  method: string
  funcDesc: string
  isAuth: boolean
  router: string
  isAi: boolean
  prompt?: string
  apiFunc?: string
  serverFunc?: string
  jsFunc?: string
  isPreview?: boolean
}

// 回滚表单
export interface RollbackForm {
  id: number
  deleteApi: boolean
  deleteMenu: boolean
  deleteTable: boolean
}
