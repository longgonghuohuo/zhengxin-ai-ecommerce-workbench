import type { ColumnInfo } from './database'

// AI 请求参数
export interface ButlerRequest {
  prompt?: string
  businessDB?: string
  tableMap?: Record<string, ColumnInfo[]>
  command: string
  data?: any
}

// AI 响应
export interface ButlerResponse {
  data: string // JSON 字符串
}
