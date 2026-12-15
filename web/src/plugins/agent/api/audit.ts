import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateSessionShareRequest,
  RevokeSessionShareRequest,
  SessionAuditDetail,
  SessionAuditItem,
  SessionAuditSearch,
  SessionShareItem,
} from '../types'

export const getSessionAuditList = async (
  params: SessionAuditSearch
): Promise<PageResult<SessionAuditItem>> => {
  return service.get('/agent/audit/getSessionAuditList', { params })
}

export const getSessionAuditDetail = async (sessionID: string): Promise<SessionAuditDetail> => {
  return service.get('/agent/audit/getSessionAuditDetail', { params: { sessionID } })
}

export const createSessionShare = async (
  data: CreateSessionShareRequest
): Promise<SessionShareItem> => {
  return service.post('/agent/audit/createSessionShare', data)
}

export const getSessionShareList = async (params: {
  page?: number
  pageSize?: number
  sessionID?: string
  keyword?: string
}): Promise<PageResult<SessionShareItem>> => {
  return service.get('/agent/audit/getSessionShareList', { params })
}

export const getMySessionShareList = async (params: {
  page?: number
  pageSize?: number
  sessionID?: string
  keyword?: string
}): Promise<PageResult<SessionShareItem>> => {
  return service.get('/agent/audit/getMySessionShareList', { params })
}

export const revokeSessionShare = async (data: RevokeSessionShareRequest): Promise<void> => {
  return service.post('/agent/audit/revokeSessionShare', data)
}

export const revokeMySessionShare = async (data: RevokeSessionShareRequest): Promise<void> => {
  return service.post('/agent/audit/revokeMySessionShare', data)
}

// 按单个智能体拉取分享记录（嵌入智能体编辑页用）。
// 角色感知由后端处理：组织管理员看本组织成员全部分享，普通成员只看自己的。
export const getAgentSessionShareList = async (params: {
  agentUUID: string
  page?: number
  pageSize?: number
  keyword?: string
}): Promise<PageResult<SessionShareItem>> => {
  return service.get('/agent/audit/getAgentSessionShareList', { params })
}

export const revokeAgentSessionShare = async (
  data: RevokeSessionShareRequest
): Promise<void> => {
  return service.post('/agent/audit/revokeAgentSessionShare', data)
}
