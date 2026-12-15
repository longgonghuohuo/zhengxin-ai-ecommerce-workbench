import service from '@/lib/axios'
import type { CustomAxiosRequestConfig } from '@/lib/axios'
import type {
  DictionaryResponse,
  CreateDictionaryRequest,
  UpdateDictionaryRequest,
  DictionarySearch,
  FindDictionaryResponse,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/sysDictionary'

// ==================== 字典管理 API ====================

/**
 * 获取字典列表
 * 返回类型：Promise<DictionaryResponse[]> - 查询列表
 */
export const getDictionaryList = async (
  params?: DictionarySearch
): Promise<DictionaryResponse[]> => {
  return service.get(`${API_PREFIX}/getSysDictionaryList`, { params })
}

/**
 * 创建字典
 * 返回类型：Promise<DictionaryResponse> - 执行操作（返回创建后的实体）
 */
export const createDictionary = async (
  data: CreateDictionaryRequest
): Promise<DictionaryResponse> => {
  return service.post(`${API_PREFIX}/createSysDictionary`, data)
}

/**
 * 根据ID获取字典
 * 返回类型：Promise<DictionaryResponse> - 查询单个实体
 */
export const getDictionary = async (id: number): Promise<DictionaryResponse> => {
  const config: CustomAxiosRequestConfig = {
    params: { ID: id },
    donNotShowLoading: false,
  }
  const response = (await service.get(
    `${API_PREFIX}/findSysDictionary`,
    config
  )) as FindDictionaryResponse
  return response.resysDictionary
}

/**
 * 更新字典
 * 返回类型：Promise<DictionaryResponse> - 执行操作（返回更新后的实体）
 */
export const updateDictionary = async (
  data: UpdateDictionaryRequest
): Promise<DictionaryResponse> => {
  return service.put(`${API_PREFIX}/updateSysDictionary`, data)
}

/**
 * 删除字典
 * 返回类型：Promise<void> - 执行操作
 */
export const deleteDictionary = async (id: number): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysDictionary`, { data: { ID: id } })
}

// ==================== 兼容性API (逐步废弃) ====================

/**
 * @deprecated 使用 getDictionaryList 替代
 */
export const getSysDictionaryList = getDictionaryList

/**
 * @deprecated 使用 createDictionary 替代
 */
export const createSysDictionary = createDictionary

/**
 * @deprecated 使用 getDictionary 替代
 */
export const findSysDictionary = async (params: {
  ID: number
  status?: boolean
}): Promise<FindDictionaryResponse> => {
  return service.get(`${API_PREFIX}/findSysDictionary`, { params })
}

/**
 * @deprecated 使用 updateDictionary 替代
 */
export const updateSysDictionary = updateDictionary

/**
 * @deprecated 使用 deleteDictionary 替代
 */
export const deleteSysDictionary = async (data: { ID: number }): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteSysDictionary`, { data })
}
