// ================= 操作记录基础类型 =================

export interface User {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  uuid: string
  userName: string
  nickName: string
  headerImg: string
  authorityId: number
  authority: Authority
  authorities: null
  phone: string
  email: string
  enable: number
  originSetting: null
  org_id: number
}

export interface Authority {
  CreatedAt: string
  UpdatedAt: string
  DeletedAt: null
  authorityId: number
  authorityName: string
  parentId: null
  dataAuthorityId: null
  children: null
  menus: null
  defaultRouter: string
}

export interface OperationRecord {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  ip: string
  method: string
  path: string
  status: number
  latency: string
  agent: string
  error_message: string
  body: string
  resp: string
  user_id: number
  user: User
}

// ================= 操作记录请求/响应类型 =================

export interface OperationRecordSearchParams {
  page: number
  pageSize: number
  method?: string
  path?: string
  pathKeywords?: string
  status?: number
  user_id?: number
  keyword?: string
  startCreatedAt?: string
  endCreatedAt?: string
}

export interface OperationRecordListResponse {
  list: OperationRecord[]
  total: number
  page: number
  pageSize: number
}

export interface OperationRecordDetailResponse {
  reOperationRecord: OperationRecord
}

export interface DeleteOperationRecordRequest {
  ID: number
}

export interface DeleteOperationRecordByIdsRequest {
  ids: number[]
}
