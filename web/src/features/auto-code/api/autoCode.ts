import service from '@/lib/axios'
import type {
  AutoCodeForm,
  DBForm,
  DBInfo,
  TableInfo,
  ColumnInfo,
  LLMAutoRequest,
  PreviewRequest,
  MCPForm,
  MCPTool,
  SysHistoryItem,
  AutoFuncForm,
} from '../types/autoCode'

export interface MCPListResponse {
  list: {
    tools: MCPTool[]
  }
  mcpServerConfig: Record<string, unknown>
}

export type MCPTestResponse =
  | string
  | Record<string, unknown>
  | Array<Record<string, unknown>>

// 获取数据库列表
export const getDB = async (params?: {
  businessDB?: string
}): Promise<{
  dbList: DBInfo[]
  dbs?: { database: string }[]
}> => {
  return service.get('/autoCode/getDB', { params })
}

// 获取表列表
export const getTable = async (params: {
  businessDB?: string
  dbName?: string
  tableName?: string
}): Promise<{
  tables: TableInfo[]
}> => {
  return service.get('/autoCode/getTables', { params })
}

// 获取列信息
export const getColumn = async (
  params: DBForm
): Promise<{
  columns: ColumnInfo[]
}> => {
  return service.get('/autoCode/getColumn', { params })
}

// 创建临时文件（生成代码）
export const createTemp = async (data: AutoCodeForm): Promise<void> => {
  return service.post('/autoCode/createTemp', data)
}

// 预览代码
export const preview = async (
  data: PreviewRequest
): Promise<{
  autoCode: Record<string, string>
}> => {
  return service.post('/autoCode/preview', data)
}

// 获取元数据
export const getMeta = async (data: {
  id: number
}): Promise<{
  meta: string
}> => {
  return service.post('/autoCode/getMeta', data)
}

// LLM 自动生成
export const llmAuto = async (data: LLMAutoRequest): Promise<string> => {
  return service.post('/autoCode/llmAuto', { ...data, mode: 'ai' })
}

// 图片识别
export const eye = async (data: { picture: string; command: string }): Promise<string> => {
  return service.post('/autoCode/llmAuto', { ...data, mode: 'eye' })
}

// MCP 生成
export const mcp = async (data: MCPForm): Promise<Record<string, never>> => {
  return service.post('/autoCode/mcp', data)
}

// MCP 列表
export const mcpList = async (): Promise<MCPListResponse> => {
  return service.post('/autoCode/mcpList')
}

// MCP 测试
export const mcpTest = async (data: {
  name: string
  arguments: Record<string, unknown>
}): Promise<MCPTestResponse> => {
  return service.post('/autoCode/mcpTest', data)
}

// 创建 Web 页面
export const createWeb = (data: { web: string; command: string }) => {
  return service.post<string>('/autoCode/llmAuto', { ...data, mode: 'painter' })
}

// AutoCodeAdmin 相关接口

// 获取系统历史记录
export const getSysHistory = async (data: {
  page: number
  pageSize: number
}): Promise<{
  list: SysHistoryItem[]
  total: number
  page: number
  pageSize: number
}> => {
  return service.post('/autoCode/getSysHistory', data)
}

// 回滚操作
export const rollback = async (data: {
  id: number
  deleteApi: boolean
  deleteMenu: boolean
  deleteTable: boolean
}): Promise<void> => {
  return service.post('/autoCode/rollback', data)
}

// 删除系统历史记录
export const delSysHistory = async (data: { id: number }): Promise<void> => {
  return service.post('/autoCode/delSysHistory', data)
}

// 添加功能方法
export const addFunc = async (data: AutoFuncForm): Promise<unknown> => {
  return service.post('/autoCode/addFunc', data)
}

// AI助手
export const butler = async (data: {
  structInfo?: string
  template?: string
  prompt: string
  command: string
}): Promise<string> => {
  return service.post('/autoCode/llmAuto', {
    ...data,
    mode: 'butler',
  })
}

// 初始化菜单
export const initMenu = async (data: Record<string, unknown>): Promise<void> => {
  return service.post('/autoCode/initMenu', data)
}

// 初始化API
export const initAPI = async (data: Record<string, unknown>): Promise<void> => {
  return service.post('/autoCode/initAPI', data)
}
