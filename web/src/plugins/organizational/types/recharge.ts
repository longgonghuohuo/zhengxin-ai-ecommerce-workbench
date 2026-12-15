/**
 * 支付宝团队余额充值相关类型定义
 */

/**
 * 充值配置(1元可购买的金额,单位:分)
 */
export interface PointsRechargeConfig {
  pointsPerYuan: number
}

/**
 * 创建充值订单请求
 */
export interface CreatePointsOrderRequest {
  orgNodeId: number
  points: number // 充值金额(分),前端由「元 × 100」得到
  payType?: 'page' | 'wap'
  quitUrl?: string
}

/**
 * 创建充值订单结果
 */
export interface CreatePointsOrderResult {
  payUrl: string
  outTradeNo: string
  totalAmount: string // 订单金额(元,字符串)
  points: number // 充值金额(分)
}

/**
 * 余额充值订单
 */
export interface AlipayPointsOrder {
  ID: number
  CreatedAt: string
  userID: number
  orgNodeID: number
  points: number // 充值金额(分)
  totalAmount: string // 订单金额(元,字符串)
  outTradeNo: string
  tradeNo: string
  tradeStatus: string
  tradeType: string
  credited: boolean // 金额是否已入账
  successTime?: string | null
}
