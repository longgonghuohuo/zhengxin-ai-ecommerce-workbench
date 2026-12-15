// ================= 系统参数基础类型 =================

export interface SystemParam {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  key: string
  value: string
  desc: string
}

// ================= 系统参数请求/响应类型 =================

export interface SystemParamSearchParams {
  page: number
  pageSize: number
  name?: string
  key?: string
  startCreatedAt?: string
  endCreatedAt?: string
}

export interface SystemParamListResponse {
  list: SystemParam[]
  total: number
  page: number
  pageSize: number
}

export interface CreateSystemParamRequest {
  name: string
  key: string
  value: string
  desc: string
}

export interface UpdateSystemParamRequest {
  ID: number
  name: string
  key: string
  value: string
  desc: string
}

export interface DeleteSystemParamRequest {
  ID: number
}

export interface DeleteSystemParamByIdsRequest {
  IDs: number[]
}

export interface SystemParamDetailResponse {
  data: SystemParam
}

export interface GetSystemParamRequest {
  key: string
}

export interface GetSystemParamResponse {
  value: string
}
