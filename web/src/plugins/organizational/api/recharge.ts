/**
 * 支付宝团队余额充值API(走 alipay 插件)
 * 注意:请求/响应中的 points 字段语义为「金额(分)」,前端传入值 = 元 × 100
 */

import service from '@/lib/axios'
import type {
  AlipayPointsOrder,
  CreatePointsOrderRequest,
  CreatePointsOrderResult,
  PointsRechargeConfig,
} from '../types'

/**
 * 获取充值配置(1元可购买的金额,单位:分)
 */
export const getPointsRechargeConfig = async (): Promise<PointsRechargeConfig> => {
  return service({
    url: '/alipay/getPointsRechargeConfig',
    method: 'get',
  })
}

/**
 * 创建团队余额充值订单,返回支付宝支付链接(超管或该团队负责人)
 */
export const createPointsOrder = async (
  data: CreatePointsOrderRequest
): Promise<CreatePointsOrderResult> => {
  return service({
    url: '/alipay/createPointsOrder',
    method: 'post',
    data,
  })
}

/**
 * 查询余额充值订单状态(轮询;支付成功后端自动入账)
 */
export const queryPointsOrder = async (outTradeNo: string): Promise<AlipayPointsOrder> => {
  return service({
    url: '/alipay/queryPointsOrder',
    method: 'get',
    params: { outTradeNo },
  })
}
