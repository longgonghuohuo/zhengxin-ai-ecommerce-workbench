import service from '@/lib/axios'
import type { PageResult } from '@/types'

import type {
  OperationRecord,
  OperationRecordSearchParams,
  OperationRecordListResponse,
  OperationRecordDetailResponse,
  DeleteOperationRecordRequest,
  DeleteOperationRecordByIdsRequest,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/sysOperationRecord'

// ==================== 操作记录管理 API ====================

/**
 * 获取操作记录列表
 */
export const getOperationRecordList = async (
  params: OperationRecordSearchParams
): Promise<OperationRecordListResponse> => {
  return service.get(`${API_PREFIX}/getSysOperationRecordList`, { params })
}

/**
 * 根据ID获取操作记录详情
 */
export const getOperationRecord = async (params: { ID: number }): Promise<OperationRecord> => {
  const response: OperationRecordDetailResponse = await service.get(
    `${API_PREFIX}/findSysOperationRecord`,
    { params }
  )
  // 提取嵌套的记录数据
  return response.reOperationRecord
}

/**
 * 删除操作记录
 */
export const deleteOperationRecord = async (data: DeleteOperationRecordRequest): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysOperationRecord`, { data })
}

/**
 * 批量删除操作记录
 */
export const deleteOperationRecordByIds = async (
  data: DeleteOperationRecordByIdsRequest
): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysOperationRecordByIds`, { data })
}
