/**
 * 账户余额（金额，单位：分）管理相关类型定义
 */

/**
 * 消费/充值交易记录
 */
export interface PointTransaction {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt?: string
  orgNodeId: number
  transactionType: string
  pointsChanged: number // 金额变动(分)
  balanceBeforeTransaction: number // 交易前余额(分)
  balanceAfterTransaction: number // 交易后余额(分)
  source?: string
  remarks?: string
  relatedOrderId?: string
  operatorType?: string
  operatorId?: string
  // 明细字段(后端返回)：模型消费明细
  modelName?: string // 模型名
  inputTokens?: number // 输入 token 数
  outputTokens?: number // 输出 token 数
  cachedTokens?: number // 输入中缓存命中的 token 数(已含在 inputTokens 内，按折扣价计费)
  quantity?: number // 数量(张/秒等)
  unit?: string // 单位(张/秒/…)
}

/**
 * 交易查询参数
 */
export interface PointTransactionSearchParams {
  page?: number
  pageSize?: number
  orgNodeId?: number
  transactionType?: string
  operatorId?: string // 按操作者过滤(查看某成员的账单)
  // 与后端 form tag 对齐(startCreatedAt/endCreatedAt),RFC3339 字符串;旧名 startDate/endDate 会被后端静默忽略
  startCreatedAt?: string
  endCreatedAt?: string
}

/**
 * 余额操作请求
 */
export interface PointsRequest {
  orgNodeId: number
  points: number // 金额(分)
  transactionType: string
  source: string // 后端 binding:required,漏传会被 400
  operatorId: number // 后端 binding:required
  operatorType?: string
  relatedOrderId?: string
  remarks?: string
}

/**
 * 系统余额操作请求
 */
export interface SystemPointsRequest {
  orgNodeId: number
  points: number // 金额(分)
  remarks?: string
  operatorId: number
}

/**
 * 成员消费额度视图（团队共享池 + 每人上限，金额单位：分）
 */
export interface MemberPointsItem {
  userId: number
  userName: string
  nickName: string
  authorityName: string
  pointsLimit: number // 个人消耗上限(分,0=不限)
  pointsUsed: number // 已消耗(分)
  pointsRemaining: number // 剩余可用(上限-已用,分)；不限时为 -1
  limited: boolean // 是否设置了上限
}

/**
 * 设置成员消费额度请求
 */
export interface SetMemberPointsLimitRequest {
  orgNodeId: number
  userId: number
  pointsLimit: number // 金额(分),0=不限
}

// ==================== 常量定义 ====================

/**
 * 交易类型
 */
export const TRANSACTION_TYPES = {
  RECHARGE: 'recharge',
  DEDUCTION: 'deduction',
  INITIAL: 'initial',
  CORRECTION_ADD: 'correction_add',
  CORRECTION_DEDUCT: 'correction_deduct',
} as const

/**
 * 操作者类型
 */
export const OPERATOR_TYPES = {
  SYSTEM: 'system',
  ADMIN: 'admin',
  USER: 'user',
  PLUGIN: 'plugin',
} as const
