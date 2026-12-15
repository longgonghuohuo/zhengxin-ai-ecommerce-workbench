import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AgentSession,
  SessionResponse,
  CreateSessionRequest,
  UpdateSessionRequest,
  SessionSearch
} from '../types'

export const createAgentSession = async (data: CreateSessionRequest): Promise<{ sessionID: string }> => {
  return service.post('/agent/session/createAgentSession', data)
}

export const getAgentSessionBySessionID = async (params: { sessionID: string }): Promise<SessionResponse> => {
  return service.get('/agent/session/getAgentSessionBySessionID', { params: { sessionID: params.sessionID } })
}

export const getAgentSessionList = async (params: SessionSearch): Promise<PageResult<SessionResponse>> => {
  return service.get('/agent/session/getAgentSessionList', { params })
}

/** 打开会话时清除未读小圆点（后台生成/拆解跑完点亮的那个） */
export const markSessionRead = async (sessionID: string): Promise<void> => {
  return service.put('/agent/session/markSessionRead', null, { params: { sessionID } })
}

export const updateAgentSession = async (data: UpdateSessionRequest): Promise<void> => {
  return service.put('/agent/session/updateAgentSession', data)
}

export const deleteAgentSession = async (params: { sessionID: string }): Promise<void> => {
  return service.delete('/agent/session/deleteAgentSession', { data: { sessionID: params.sessionID } })
}

export const deleteAgentSessionByIds = async (sessionIDs: string[]): Promise<void> => {
  const params = new URLSearchParams()
  sessionIDs.forEach(id => params.append('sessionIDs[]', id))
  return service.delete(`/agent/session/deleteAgentSessionByIDs?${params.toString()}`)
}