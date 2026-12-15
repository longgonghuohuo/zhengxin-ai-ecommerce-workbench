/**
 * 团队邀请注册相关类型定义
 */

/**
 * 邀请记录
 */
export interface OrgInvite {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  code: string
  orgNodeId?: number
  inviterUserId?: number
  authorityId?: number
  maxUses: number // 最大使用次数(0=不限)
  usedCount: number
  expiresAt?: string | null // 过期时间(空=永久)
  status: number // 1启用 2停用
  remark: string
}

/**
 * 邀请记录(管理列表,带邀请人/角色名)
 */
export interface InviteItem extends OrgInvite {
  inviterName: string
  authorityName: string
}

/**
 * 创建邀请请求
 */
export interface CreateInviteRequest {
  orgNodeId: number
  authorityId: number
  maxUses?: number // 0=不限
  expireDays?: number // 0=永久
  remark?: string
}

/**
 * 邀请信息(公开注册页展示)
 */
export interface InviteInfo {
  orgName: string
  inviterName: string
  valid: boolean
  reason: string
}

/**
 * 凭邀请码注册请求(公开)
 */
export interface RegisterByInviteRequest {
  code: string
  username: string
  password: string
  nickName: string
}
