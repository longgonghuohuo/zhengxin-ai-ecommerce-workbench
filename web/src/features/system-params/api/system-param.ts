import service from '@/lib/axios'
import type {
  SystemParam,
  SystemParamSearchParams,
  SystemParamListResponse,
  CreateSystemParamRequest,
  UpdateSystemParamRequest,
  DeleteSystemParamRequest,
  DeleteSystemParamByIdsRequest,
  SystemParamDetailResponse,
  GetSystemParamRequest,
  GetSystemParamResponse,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/sysParams'

// ==================== 系统参数管理 API ====================

/**
 * 获取系统参数列表
 */
export const getSystemParamList = async (
  params: SystemParamSearchParams
): Promise<SystemParamListResponse> => {
  return service.get(`${API_PREFIX}/getSysParamsList`, { params })
}

/**
 * 根据ID获取系统参数详情
 */
export const getSystemParam = async (params: { ID: number }): Promise<SystemParam> => {
  const response: SystemParamDetailResponse = await service.get(`${API_PREFIX}/findSysParams`, {
    params,
  })
  return response.data
}

/**
 * 根据key获取系统参数值
 */
export const getSystemParamByKey = async (params: GetSystemParamRequest): Promise<string> => {
  const response: GetSystemParamResponse = await service.get(`${API_PREFIX}/getSysParam`, {
    params,
  })
  return response.value
}

/**
 * 创建系统参数
 */
export const createSystemParam = async (data: CreateSystemParamRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/createSysParams`, data)
}

/**
 * 更新系统参数
 */
export const updateSystemParam = async (data: UpdateSystemParamRequest): Promise<void> => {
  return service.put(`${API_PREFIX}/updateSysParams`, data)
}

/**
 * 删除系统参数
 */
export const deleteSystemParam = async (data: DeleteSystemParamRequest): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysParams`, { params: data })
}

/**
 * 批量删除系统参数
 */
export const deleteSystemParamByIds = async (
  data: DeleteSystemParamByIdsRequest
): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysParamsByIds`, { data })
}
