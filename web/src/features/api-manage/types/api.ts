// ================= API管理基础类型 =================

/**
 * API信息
 */
export interface NuwaApi {
  ID: number
  path: string
  description: string
  apiGroup: string
  method: string
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string
}

/**
 * API创建/更新请求
 */
export interface NuwaApiRequest {
  ID?: number
  path: string
  description: string
  apiGroup: string
  method: string
}

/**
 * API表单数据
 */
export interface ApiFormData {
  path: string
  description: string
  apiGroup: string
  method: string
}

/**
 * API搜索表单
 */
export interface ApiSearchForm {
  path?: string
  description?: string
  apiGroup?: string
  method?: string
}

// ================= API管理请求/响应类型 =================

/**
 * API列表查询参数
 */
export interface ApiListParams {
  page: number
  pageSize: number
  path?: string
  description?: string
  apiGroup?: string
  method?: string
  orderKey?: string
  desc?: boolean
}

/**
 * API列表响应
 */
export interface ApiListResponse {
  list: NuwaApi[]
  total: number
  page: number
  pageSize: number
}

/**
 * API详情响应
 */
export interface ApiDetailResponse {
  api: NuwaApi
}

/**
 * API分组响应
 */
export interface ApiGroupsResponse {
  groups: string[]
  apiGroupMap: Record<string, string>
}

/**
 * API同步数据
 */
export interface ApiSyncData {
  newApis: NuwaApi[]
  deleteApis: NuwaApi[]
  ignoreApis: NuwaApi[]
}

/**
 * API同步响应
 */
export interface ApiSyncResponse extends ApiSyncData {}

/**
 * 忽略API请求
 */
export interface IgnoreApiRequest {
  path: string
  method: string
  flag: boolean
}

/**
 * 批量删除API请求
 */
export interface DeleteApisByIdsRequest {
  ids: number[]
}

// ================= UI相关类型 =================

/**
 * HTTP方法选项
 */
export interface MethodOption {
  value: string
  label: string
  type?: string
}

/**
 * API分组选项
 */
export interface ApiGroupOption {
  label: string
  value: string
}
