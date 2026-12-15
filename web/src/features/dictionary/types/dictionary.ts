// ================= 字典管理基础类型 =================

/**
 * 字典信息 - 响应类型
 */
export interface DictionaryResponse {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  type: string
  status: boolean
  desc: string
  sysDictionaryDetails?: DictionaryDetailResponse[] | null
}

/**
 * 字典详情信息 - 响应类型
 */
export interface DictionaryDetailResponse {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  label: string
  value: string
  extend: string
  status: boolean
  sort: number
  sysDictionaryID: number
}

/**
 * 字典创建/更新请求
 */
export interface CreateDictionaryRequest {
  name: string
  type: string
  status: boolean
  desc: string
}

export interface UpdateDictionaryRequest {
  ID: number
  name: string
  type: string
  status: boolean
  desc: string
}

/**
 * 字典详情创建/更新请求
 */
export interface CreateDictionaryDetailRequest {
  label: string
  value: string
  extend: string
  status: boolean
  sort: number
  sysDictionaryID: number
}

export interface UpdateDictionaryDetailRequest {
  ID: number
  label: string
  value: string
  extend: string
  status: boolean
  sort: number
  sysDictionaryID: number
}

/**
 * 字典搜索参数
 */
export interface DictionarySearch {
  page?: number
  pageSize?: number
  name?: string
  type?: string
  status?: boolean
}

/**
 * 字典详情搜索参数
 */
export interface DictionaryDetailSearch {
  page: number
  pageSize: number
  sysDictionaryID: number
  label?: string
  value?: string
  status?: boolean
}

/**
 * 单个字典查询响应
 */
export interface FindDictionaryResponse {
  resysDictionary: DictionaryResponse
}

/**
 * 单个字典详情查询响应
 */
export interface FindDictionaryDetailResponse {
  reSysDictionaryDetail: DictionaryDetailResponse
}

// ================= 兼容性类型 (逐步废弃) =================

/**
 * @deprecated 使用 DictionaryResponse 替代
 */
export interface NuwaDictionary {
  ID: number
  name: string
  type: string
  status: boolean
  desc: string
  createdAt?: string
  updatedAt?: string
  deletedAt?: string
  sysDictionaryDetails?: NuwaDictionaryDetail[]
}

/**
 * @deprecated 使用 DictionaryDetailResponse 替代
 */
export interface NuwaDictionaryDetail {
  ID: number
  label: string
  value: string
  extend: string
  status: boolean
  sort: number
  sysDictionaryID: number
  createdAt?: string
  updatedAt?: string
  deletedAt?: string
}

/**
 * @deprecated 使用 CreateDictionaryRequest 或 UpdateDictionaryRequest 替代
 */
export interface NuwaDictionaryRequest {
  ID?: number
  name: string
  type: string
  status: boolean
  desc: string
}

/**
 * @deprecated 使用 CreateDictionaryDetailRequest 或 UpdateDictionaryDetailRequest 替代
 */
export interface NuwaDictionaryDetailRequest {
  ID?: number
  label: string
  value: string
  extend: string
  status: boolean
  sort: number
  sysDictionaryID: number
}

/**
 * @deprecated 不再使用
 */
export interface DictionaryFormData {
  name: string
  type: string
  status: boolean
  desc: string
}

/**
 * @deprecated 不再使用
 */
export interface DictionaryDetailFormData {
  label: string
  value: string
  extend: string
  status: boolean
  sort: number
}

/**
 * @deprecated 使用 DictionarySearch 替代
 */
export interface DictionarySearchForm {
  name?: string
  type?: string
  status?: boolean
}

/**
 * @deprecated 使用 DictionaryDetailSearch 替代
 */
export interface DictionaryDetailSearchForm {
  label?: string
  value?: string
  status?: boolean
}

/**
 * @deprecated 不再使用分页包装类型
 */
export interface DictionaryListParams {
  page?: number
  pageSize?: number
  name?: string
  type?: string
  status?: boolean
}

/**
 * @deprecated 不再使用分页包装类型
 */
export interface DictionaryDetailListParams {
  page: number
  pageSize: number
  sysDictionaryID: number
  label?: string
  value?: string
  status?: boolean
}

/**
 * @deprecated 不再使用分页包装类型
 */
export interface DictionaryListResponse {
  list: NuwaDictionary[]
  total: number
  page: number
  pageSize: number
}

/**
 * @deprecated 不再使用分页包装类型
 */
export interface DictionaryDetailListResponse {
  list: NuwaDictionaryDetail[]
  total: number
  page: number
  pageSize: number
}
