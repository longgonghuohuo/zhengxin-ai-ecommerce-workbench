import service from '@/lib/axios'
import type { CustomAxiosRequestConfig } from '@/lib/axios'
import type { PageResult } from '@/types'

import type {
  DictionaryDetailResponse,
  CreateDictionaryDetailRequest,
  UpdateDictionaryDetailRequest,
  DictionaryDetailSearch,
  FindDictionaryDetailResponse,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/sysDictionaryDetail'

// ==================== 字典详情管理 API ====================

/**
 * 获取字典详情列表
 * 返回类型：Promise<PageResult<DictionaryDetailResponse>> - 查询列表/分页
 */
export const getDictionaryDetailList = async (
  params: DictionaryDetailSearch
): Promise<PageResult<DictionaryDetailResponse>> => {
  return service.get(`${API_PREFIX}/getSysDictionaryDetailList`, { params })
}

/**
 * 创建字典详情
 * 返回类型：Promise<DictionaryDetailResponse> - 执行操作（返回创建后的实体）
 */
export const createDictionaryDetail = async (
  data: CreateDictionaryDetailRequest
): Promise<DictionaryDetailResponse> => {
  return service.post(`${API_PREFIX}/createSysDictionaryDetail`, data)
}

/**
 * 根据ID获取字典详情
 * 返回类型：Promise<DictionaryDetailResponse> - 查询单个实体
 */
export const getDictionaryDetail = async (id: number): Promise<DictionaryDetailResponse> => {
  const config: CustomAxiosRequestConfig = {
    params: { ID: id },
    donNotShowLoading: false,
  }
  const response = (await service.get(
    `${API_PREFIX}/findSysDictionaryDetail`,
    config
  )) as FindDictionaryDetailResponse
  return response.reSysDictionaryDetail
}

/**
 * 更新字典详情
 * 返回类型：Promise<DictionaryDetailResponse> - 执行操作（返回更新后的实体）
 */
export const updateDictionaryDetail = async (
  data: UpdateDictionaryDetailRequest
): Promise<DictionaryDetailResponse> => {
  return service.put(`${API_PREFIX}/updateSysDictionaryDetail`, data)
}

/**
 * 删除字典详情
 * 返回类型：Promise<void> - 执行操作
 */
export const deleteDictionaryDetail = async (id: number): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysDictionaryDetail`, { data: { ID: id } })
}

// ==================== 兼容性API (逐步废弃) ====================

/**
 * @deprecated 使用 getDictionaryDetailList 替代
 */
export const getSysDictionaryDetailList = getDictionaryDetailList

/**
 * @deprecated 使用 createDictionaryDetail 替代
 */
export const createSysDictionaryDetail = createDictionaryDetail

/**
 * @deprecated 使用 getDictionaryDetail 替代
 */
export const findSysDictionaryDetail = async (params: {
  ID: number
}): Promise<FindDictionaryDetailResponse> => {
  return service.get(`${API_PREFIX}/findSysDictionaryDetail`, { params })
}

/**
 * @deprecated 使用 updateDictionaryDetail 替代
 */
export const updateSysDictionaryDetail = updateDictionaryDetail

/**
 * @deprecated 使用 deleteDictionaryDetail 替代
 */
export const deleteSysDictionaryDetail = async (data: { ID: number }): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysDictionaryDetail`, { data })
}
