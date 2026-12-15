import service from '@/lib/axios'
import type { PageResult } from '@/types'

import type {
  NuwaApi,
  NuwaApiRequest,
  ApiListParams,
  ApiListResponse,
  ApiDetailResponse,
  IgnoreApiRequest,
  DeleteApisByIdsRequest,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/api'

// ==================== API管理 API ====================

/**
 * 获取API列表
 */
export const getApiList = async (params: ApiListParams): Promise<ApiListResponse> => {
  return service.post(`${API_PREFIX}/getApiList`, params)
}

/**
 * 创建API
 */
export const createApi = async (data: NuwaApiRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/createApi`, data)
}

/**
 * 根据ID获取API
 */
export const getApiById = async (id: number): Promise<NuwaApi> => {
  const response: ApiDetailResponse = await service.post(`${API_PREFIX}/getApiById`, { ID: id })
  return response.api
}

/**
 * 更新API
 */
export const updateApi = async (data: NuwaApiRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/updateApi`, data)
}

/**
 * 删除API
 */
export const deleteApi = async (data: Pick<NuwaApi, 'ID'>): Promise<void> => {
  return service.post(`${API_PREFIX}/deleteApi`, data)
}

/**
 * 批量删除API
 */
export const deleteApisByIds = async (data: DeleteApisByIdsRequest): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteApisByIds`, { data })
}

/**
 * 获取所有API（不分页）
 */
export const getAllApis = async (): Promise<{ apis: NuwaApi[] }> => {
  return service.post(`${API_PREFIX}/getAllApis`, {})
}

/**
 * 获取当前用户角色在 Casbin 策略里有权限调用的 API 列表。
 * 工作流"内部接口"节点的选择器用这个，避免把全部接口暴露给业务用户。
 */
export const getAuthorizedApis = async (): Promise<{ apis: NuwaApi[] }> => {
  return service.post(`${API_PREFIX}/getAuthorizedApis`, {})
}

/**
 * 刷新Casbin缓存
 */
export const freshCasbin = async (): Promise<void> => {
  return service.get(`${API_PREFIX}/freshCasbin`)
}
