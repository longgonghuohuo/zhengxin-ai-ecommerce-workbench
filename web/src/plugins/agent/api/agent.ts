import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AgentResponse,
  CreateAgentRequest,
  UpdateAgentRequest,
  AgentSearch,
  AgentTagGroup,
  AgentCategoryGroup,
  AgentSkillOption,
  SessionExpert,
} from '../types'

export const createAgent = async (data: CreateAgentRequest): Promise<AgentResponse> => {
  return service.post('/agent/createAgent', data)
}

/** 由系统提示词生成能力声明(快速模型)：编辑页提示词变更后自动调用 */
export const generateCapability = async (systemPrompt: string): Promise<string> => {
  return service.post('/agent/generateCapability', { systemPrompt })
}

/** 由系统提示词生成输入引导(快速模型)：选中智能体后输入框的 placeholder */
export const generateInputGuide = async (data: {
  systemPrompt: string
  name?: string
  description?: string
}): Promise<string> => {
  return service.post('/agent/generateInputGuide', data)
}

export interface BackfillInputGuideItem {
  uuid: string
  name: string
  guide?: string
  error?: string
}

export interface BackfillInputGuideResult {
  total: number
  filled: number
  skipped: number
  failed: number
  items: BackfillInputGuideItem[]
}

/** 批量补全输入引导(仅超管)：给所有缺引导的启用智能体生成，不覆盖已有，幂等可重跑 */
export const backfillInputGuides = async (): Promise<BackfillInputGuideResult> => {
  return service.post('/agent/backfillInputGuides')
}

export const getAgentById = async (uuid: string): Promise<AgentResponse> => {
  return service.get('/agent/getAgentById', { params: { uuid } })
}

/** 获取（不存在则创建）通用助手：新对话不选 agent 时的默认兜底 */
export const getDefaultAgent = async (): Promise<AgentResponse> => {
  return service.get('/agent/getDefaultAgent')
}

/** 获取浏览器实时观看(VNC)链接：后端现签短时票据，返回可直接嵌 iframe 的 URL。
 * sessionId 用于多沙箱实例分流：直播画面对准该会话真正所在的实例。 */
export const getBrowserLiveView = async (sessionId?: string | null): Promise<{ url: string }> => {
  return service.get('/agent/browserLiveView', { params: sessionId ? { sessionID: sessionId } : undefined })
}

/** 获取（不存在则创建）创作助手：AI 创作台绑定的多模态生成 agent */
export const getCreationAgent = async (): Promise<AgentResponse> => {
  return service.get('/agent/getCreationAgent')
}

export const getAgentList = async (params: AgentSearch): Promise<PageResult<AgentResponse>> => {
  return service.get('/agent/getAgentList', { params })
}

/** 按标签分组（分类展示）：每组返回前 limit 个 + 该组总数，前端按需展开加载剩余 */
export const getAgentTagGroups = async (params: {
  name?: string
  limit?: number
}): Promise<AgentTagGroup[]> => {
  const data = await service.get<unknown, AgentTagGroup[]>('/agent/getAgentTagGroups', { params })
  return Array.isArray(data) ? data : []
}

/** 一级分类货架。tagIDs 使用 AND 语义，适合按多个能力标签收窄结果。 */
export const getAgentCategoryGroups = async (params: {
  name?: string
  tagIDs?: string
  limit?: number
}): Promise<AgentCategoryGroup[]> => {
  const data = await service.get<unknown, AgentCategoryGroup[]>('/agent/getAgentCategoryGroups', {
    params,
  })
  return Array.isArray(data) ? data : []
}

export const getSkillList = async (): Promise<AgentSkillOption[]> => {
  return service.get('/agent/getSkillList')
}

export const updateAgent = async (data: UpdateAgentRequest): Promise<void> => {
  return service.put('/agent/updateAgent', data)
}

export const deleteAgent = async (uuid: string): Promise<void> => {
  return service.delete('/agent/deleteAgent', { data: { UUID: uuid } })
}

export const copyAgent = async (uuid: string): Promise<AgentResponse> => {
  return service.post('/agent/copyAgent', { UUID: uuid })
}

/**
 * @专家：获取本会话当前可 @ 的专家(子agent)列表。
 * sessionID 优先；新会话(无 sessionID)时用 agentUUID(+projectID) 解析。
 */
export const getSessionExperts = async (params: {
  sessionID?: string
  agentUUID?: string
  projectID?: number
}): Promise<SessionExpert[]> => {
  const data = await service.get<unknown, SessionExpert[]>('/agent/getSessionExperts', { params })
  return Array.isArray(data) ? data : []
}

// 提示词生成器 API
export interface GeneratePromptRequest {
  instruction: string
  idealOutput?: string
  currentPrompt?: string
  modelId: number
}

export interface GeneratePromptResponse {
  prompt?: string
  variables?: string[]
  openingStatement?: string
  error?: string
}

export const generatePrompt = async (data: GeneratePromptRequest): Promise<GeneratePromptResponse> => {
  return service.post('/agent/generatePrompt', data)
}
