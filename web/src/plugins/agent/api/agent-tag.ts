import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AgentTag,
  CreateAgentTagRequest,
  UpdateAgentTagRequest,
  AgentTagSearch,
} from '../types'

// 创建标签
export const createAgentTag = async (data: CreateAgentTagRequest): Promise<AgentTag> => {
  return service.post('/agent/tag/createAgentTag', data)
}

// 更新标签
export const updateAgentTag = async (data: UpdateAgentTagRequest): Promise<void> => {
  return service.put('/agent/tag/updateAgentTag', data)
}

// 删除标签
export const deleteAgentTag = async (id: number): Promise<void> => {
  return service.delete('/agent/tag/deleteAgentTag', { data: { id } })
}

// 批量删除标签
export const deleteAgentTagByIds = async (ids: number[]): Promise<void> => {
  return service.delete('/agent/tag/deleteAgentTagByIds', { data: { ids } })
}

// 获取单个标签
export const getAgentTag = async (id: number): Promise<AgentTag> => {
  return service.get('/agent/tag/getAgentTag', { params: { id } })
}

// 获取标签列表（分页）
export const getAgentTagList = async (params: AgentTagSearch): Promise<PageResult<AgentTag>> => {
  return service.get('/agent/tag/getAgentTagList', { params })
}

// 获取所有标签（不分页）
export const getAllAgentTags = async (): Promise<AgentTag[]> => {
  return service.get('/agent/tag/getAllAgentTags')
}
