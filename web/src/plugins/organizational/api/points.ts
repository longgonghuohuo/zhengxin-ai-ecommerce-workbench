/**
 * 余额管理API(金额单位:分)
 */

import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  PointTransaction,
  PointTransactionSearchParams,
  PointsRequest,
  SystemPointsRequest,
  MemberPointsItem,
  SetMemberPointsLimitRequest,
} from '../types'

/**
 * 获取消费/充值交易记录（分页）
 */
export const getPointTransactionList = async (
  params: PointTransactionSearchParams
): Promise<PageResult<PointTransaction>> => {
  return service({
    url: '/org/getPointTransactionList',
    method: 'get',
    params,
  })
}

/**
 * 充值余额
 */
export const rechargePoints = async (data: PointsRequest): Promise<void> => {
  return service({
    url: '/org/rechargePoints',
    method: 'post',
    data,
  })
}

/**
 * 扣除余额
 */
export const deductPoints = async (data: PointsRequest): Promise<void> => {
  return service({
    url: '/org/deductPoints',
    method: 'post',
    data,
  })
}

/**
 * 系统充值余额
 */
export const systemRechargePoints = async (data: SystemPointsRequest): Promise<void> => {
  return service({
    url: '/org/systemRechargePoints',
    method: 'post',
    data,
  })
}

/**
 * 系统扣除余额
 */
export const systemDeductPoints = async (data: SystemPointsRequest): Promise<void> => {
  return service({
    url: '/org/systemDeductPoints',
    method: 'post',
    data,
  })
}

/**
 * 获取用户账户余额(分)
 */
export const getUserPointBalance = async (userId?: number): Promise<number> => {
  return service({
    url: '/org/getUserPointBalance',
    method: 'get',
    params: userId ? { userId } : undefined,
  })
}

/**
 * 获取组织账户余额(分)
 */
export const getOrganizationPointBalance = async (organizationId?: number): Promise<number> => {
  return service({
    url: '/org/getOrganizationPointBalance',
    method: 'get',
    params: organizationId ? { organizationId } : undefined,
  })
}

// ==================== 成员个人额度（团队共享账户 + 每人上限，金额单位:分） ====================

/**
 * 获取团队成员消费额度列表（上限/已用/剩余，单位:分）
 */
export const getMemberPointsList = async (orgNodeId: number): Promise<MemberPointsItem[]> => {
  return service({
    url: '/org/getMemberPointsList',
    method: 'get',
    params: { orgNodeId },
  })
}

/**
 * 设置成员个人消费额度上限（分，0=不限）
 */
export const setMemberPointsLimit = async (data: SetMemberPointsLimitRequest): Promise<void> => {
  await service({
    url: '/org/setMemberPointsLimit',
    method: 'post',
    data,
  })
}

/**
 * 重置成员已用额度为 0
 */
export const resetMemberPointsUsed = async (orgNodeId: number, userId: number): Promise<void> => {
  await service({
    url: '/org/resetMemberPointsUsed',
    method: 'post',
    data: { orgNodeId, userId },
  })
}
