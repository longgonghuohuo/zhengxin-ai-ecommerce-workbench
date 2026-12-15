/**
 * 智能体「对外共享」管理 API（需登录，走 service，自动解包）
 */
import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AgentShareItem,
  CreateAgentShareRequest,
  UpdateAgentShareRequest,
} from '../types/agent-share'

/** 创建对外分享链接 */
export const createAgentShare = async (
  data: CreateAgentShareRequest
): Promise<AgentShareItem> => {
  return service.post('/agent/share/createAgentShare', data)
}

/** 更新对外分享（启停 / 访问控制 / 有效期 / 次数等） */
export const updateAgentShare = async (data: UpdateAgentShareRequest): Promise<void> => {
  return service.put('/agent/share/updateAgentShare', data)
}

/** 停用分享（链接立即失效） */
export const revokeAgentShare = async (id: number): Promise<void> => {
  return service.post('/agent/share/revokeAgentShare', { id })
}

/** 删除分享（axios delete 通过 data 传 body） */
export const deleteAgentShare = async (id: number): Promise<void> => {
  return service.delete('/agent/share/deleteAgentShare', { data: { id } })
}

/** 按智能体拉取对外分享列表（分页） */
export const getAgentShareList = async (params: {
  agentUUID: string
  page?: number
  pageSize?: number
}): Promise<PageResult<AgentShareItem>> => {
  return service.get('/agent/share/getAgentShareList', { params })
}
