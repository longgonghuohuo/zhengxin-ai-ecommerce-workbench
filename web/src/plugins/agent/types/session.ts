import type { NuwaModel } from '@/types'

export interface AgentSession extends NuwaModel {
  sessionID?: string | null
  title?: string | null
  isPinned?: boolean | null
  /** 后台长任务（仿写生成、拆解）在用户不在该会话时跑完 → 侧栏亮未读点；打开会话清除 */
  hasUnread?: boolean | null
  agentUUID?: string | null
  agent?: {
    name?: string | null
    avatar?: string | null
    description?: string | null
    uuid?: string | null
    ID?: number | null
  } | null
  avatar?: string | null
  projectID?: number | null
  /** 本会话保存的模型(override，空=用 agent/组长默认) */
  llmID?: number | null
  /** 本会话临时启用的技能名(「+」菜单) */
  sessionSkillNames?: string[] | null
  /** 本会话临时启用的连接器(MCP)ID */
  sessionMcpIDs?: number[] | null
  /** 本会话联网搜索开关：null/undefined=默认开启 */
  webSearchEnabled?: boolean | null
}

export interface CreateSessionRequest {
  /** 不传 / 空 = 用「通用助手」兜底（新对话免选 agent） */
  agentUUID?: string
  title?: string
  /** 会话归属项目（可选，不影响普通会话） */
  projectID?: number
}

export interface UpdateSessionRequest {
  sessionID: string
  title?: string
  isPinned?: boolean
}

export interface SessionSearch {
  page: number
  pageSize: number
  agentUUID?: string
  userID?: number
  startCreatedAt?: string
  endCreatedAt?: string
  sort?: string
}

export interface SessionResponse extends AgentSession {}