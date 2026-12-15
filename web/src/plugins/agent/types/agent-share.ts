/**
 * 智能体「对外共享」类型定义
 * 对接后端 /agent/share/* 私有管理接口
 */

/** 访问类型：公开 / 口令 */
export type AgentShareAccessType = 'public' | 'password'

/** 分享状态：生效 / 已停用 / 已过期 / 次数耗尽 */
export type AgentShareStatus = 'active' | 'disabled' | 'expired' | 'exhausted'

/** 单个对外分享记录 */
export interface AgentShareItem {
  id: number
  agentUUID: string
  /** 原始分享码（token），公开访问 URL 携带 */
  token: string
  /** 对外访问完整链接：{origin}/agent/share?code={token} */
  shareURL: string
  /** 后端已生成好的 iframe 嵌入代码 */
  embedCode: string
  name: string
  accessType: AgentShareAccessType
  /** 是否设置了口令（不回传明文口令） */
  hasPassword: boolean
  /** 到期时间（ISO 字符串），为空表示永久有效 */
  expiresAt?: string
  /** 调用次数上限，null 表示不限 */
  callLimit: number | null
  /** 已使用次数 */
  usageCount: number
  enabled: boolean
  status: AgentShareStatus
  revokedAt?: string
  createdBy: number
  createdAt: string
}

/** 创建对外分享请求 */
export interface CreateAgentShareRequest {
  agentUUID: string
  name?: string
  accessType: AgentShareAccessType
  /** accessType=password 时必填 */
  password?: string
  /** 到期时间（ISO 字符串），不传表示永久 */
  expiresAt?: string
  /** 调用次数上限，不传表示不限 */
  callLimit?: number
}

/** 更新对外分享请求 */
export interface UpdateAgentShareRequest {
  id: number
  name?: string
  accessType?: AgentShareAccessType
  /** 传 '' 清除口令；传非空设置/更新口令 */
  password?: string
  /** 到期时间（ISO 字符串） */
  expiresAt?: string
  /** true=改为永久有效 */
  clearExpiresAt?: boolean
  /** 调用次数上限 */
  callLimit?: number
  /** true=改为不限次数 */
  clearCallLimit?: boolean
  /** 启用 / 停用 */
  enabled?: boolean
}

/** 列表响应（后端返回 { list, total, page, pageSize }） */
export interface AgentShareListResponse {
  list: AgentShareItem[]
  total: number
  page: number
  pageSize: number
}
