import type { NuwaModel, PageInfo } from '@/types'

// AgentTag 标签
export interface AgentTag extends NuwaModel {
  name: string
  description?: string
  createdBy?: number
}

// 创建标签请求
export interface CreateAgentTagRequest {
  name: string
  description?: string
}

// 更新标签请求
export interface UpdateAgentTagRequest {
  id: number
  name: string
  description?: string
}

// 标签搜索请求
export interface AgentTagSearch extends PageInfo {
  name?: string
}

// 删除标签请求
export interface DeleteAgentTagRequest {
  id: number
}

// 批量删除标签请求
export interface DeleteAgentTagsByIdsRequest {
  ids: number[]
}
