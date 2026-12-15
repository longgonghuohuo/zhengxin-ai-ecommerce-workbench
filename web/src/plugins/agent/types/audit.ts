export interface AuditMessagePart {
  type: string
  text?: string
  name?: string
  url?: string
  URL?: string
  image_url?: {
    url?: string
    URL?: string
  }
}

export interface AuditMessageStep {
  type: string
  name?: string
  output?: string | Record<string, unknown> | null
}

export interface AuditMessage {
  messageID: string
  sessionID: string
  role: 'user' | 'assistant' | 'tool'
  content?: AuditMessagePart[] | null
  reasoningContent?: string | null
  steps?: AuditMessageStep[] | null
  CreatedAt?: string
  createdAt?: string
}

export interface SessionAuditSearch {
  page: number
  pageSize: number
  keyword?: string
  agentUUID?: string
  userID?: number
  startCreatedAt?: string
  endCreatedAt?: string
  /** 对话范围：'' 全部 / internal 内部对话 / external 对外匿名 */
  scope?: '' | 'internal' | 'external'
}

export interface SessionAuditItem {
  sessionID: string
  title: string
  agentUUID: string
  agentName: string
  agentAvatar?: string
  createdBy?: number | null
  creatorName?: string
  orgID?: number | null
  messageCount: number
  shareCount: number
  isPinned: boolean
  isDebug: boolean
  isAnonymous: boolean
  /** 对外匿名访客标识（isAnonymous 为真时有效） */
  endUserID?: string
  createdAt: string
  updatedAt: string
}

export interface SessionShareItem {
  id: number
  sessionID: string
  title: string
  agentUUID: string
  agentName: string
  agentAvatar?: string
  token: string
  shareURL: string
  shareType: string
  createdBy: number
  creatorName?: string
  viewCount: number
  createdAt: string
  expiresAt?: string
  revokedAt?: string
  lastViewedAt?: string
}

export interface SessionAuditDetail {
  sessionID: string
  title: string
  agentUUID: string
  agentName: string
  agentAvatar?: string
  createdBy?: number | null
  creatorName?: string
  orgID?: number | null
  isPinned: boolean
  isDebug: boolean
  isAnonymous: boolean
  /** 对外匿名访客标识（isAnonymous 为真时有效） */
  endUserID?: string
  createdAt: string
  updatedAt: string
  messages: AuditMessage[]
  shares: SessionShareItem[]
}

export interface CreateSessionShareRequest {
  sessionID: string
  expiresInDays?: number
  shareType?: string
}

export interface RevokeSessionShareRequest {
  id: number
}
