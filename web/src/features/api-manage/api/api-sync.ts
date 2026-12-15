import service from '@/lib/axios'
import type { ApiSyncResponse, ApiGroupsResponse, IgnoreApiRequest } from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/api'

// ==================== API同步管理 API ====================

/**
 * 同步API
 */
export const syncApi = async (): Promise<ApiSyncResponse> => {
  return service.get(`${API_PREFIX}/syncApi`)
}

/**
 * 获取API分组
 */
export const getApiGroups = async (): Promise<string[]> => {
  const response: ApiGroupsResponse = await service.get(`${API_PREFIX}/getApiGroups`)
  return response.groups
}

/**
 * 忽略API
 */
export const ignoreApi = async (data: IgnoreApiRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/ignoreApi`, data)
}

/**
 * 确认同步API
 */
export const enterSyncApi = async (data: any): Promise<void> => {
  return service.post(`${API_PREFIX}/enterSyncApi`, data)
}
