// ==================== 类型定义 ====================

export interface McpServer {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt?: string
  name: string
  endpointUrl: string
  description?: string
  type: string
  status: number // 1: 正常, 2: 异常
  toolsList: any  // 修改为any类型，可以是字符串、数组或对象
  toolsListUpdatedAt?: string
  lastCheckTime?: string
  connectionType: 'sse' | 'streamableHttp'
  headers?: Record<string, string> // 请求头信息
  orgID: number
  usageCount: number
  avatar?: string
  tools?: any[]
  visibilityScope?: 'private' | 'organization'
  riskLevel?: 'low' | 'medium' | 'high'
  /** 当前用户是否可管理(编辑/删除/查看详情)：false 时后端已裁掉 endpointUrl/headers/toolsList，仅剩「名片」 */
  canManage?: boolean
}

export interface McpServerSearchParams {
  page?: number
  pageSize?: number
  name?: string
  type?: string
  status?: number
  connectionType?: 'sse' | 'streamableHttp'
  startCreatedAt?: string
  endCreatedAt?: string
}

export interface CreateMcpServerRequest {
  name: string
  endpoint_url: string
  description?: string
  type: string
  connectionType: 'sse' | 'streamableHttp'
  headers?: Record<string, string> // 请求头信息
  avatar?: string
  visibilityScope?: 'private' | 'organization'
  riskLevel?: 'low' | 'medium' | 'high'
}

export interface UpdateMcpServerRequest {
  id: number
  name?: string
  endpoint_url?: string
  description?: string
  type?: string
  connectionType?: 'sse' | 'streamableHttp'
  headers?: Record<string, string> // 请求头信息
  avatar?: string
  visibilityScope?: 'private' | 'organization'
  riskLevel?: 'low' | 'medium' | 'high'
}

// 常量定义
export const MCP_SERVER_STATUS = [
  { value: 1, label: '正常' },
  { value: 2, label: '异常' }
] as const

export const MCP_CONNECTION_TYPES = [
  { value: 'sse', label: 'SSE (Server-Sent Events)' },
  { value: 'streamableHttp', label: 'Streamable HTTP' }
] as const

export type McpServerStatus = typeof MCP_SERVER_STATUS[number]['value']
export type McpConnectionType = typeof MCP_CONNECTION_TYPES[number]['value']
