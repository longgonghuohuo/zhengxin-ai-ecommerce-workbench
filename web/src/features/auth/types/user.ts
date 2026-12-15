// ================= 用户基础类型 =================

export interface UserInfo {
  ID: number
  UUID: string
  userName: string
  nickName: string
  headerImg: string
  authorityId: number
  authority: Authority
  authorities: Authority[]
  org_id?: number // 当前登录的组织ID
  tenant_id?: number // 当前登录的企业租户ID
  phone?: string
  email?: string
  sideMode?: string
  activeColor?: string
  baseColor?: string
  createdAt?: string
  updatedAt?: string
}

export interface UserProfile {
  ID: number
  userName: string
  nickName: string
  headerImg: string
  phone?: string
  email?: string
  sideMode?: string
  activeColor?: string
  baseColor?: string
}

export interface Authority {
  authorityId: number
  authorityName: string
  parentId?: number
  dataAuthorityId?: number[]
  children?: Authority[]
  menus?: unknown[]
  defaultRouter?: string
}

// ================= 用户请求/响应类型 =================

export interface UpdateUserRequest {
  ID: number
  userName?: string
  nickName?: string
  headerImg?: string
  phone?: string
  email?: string
  sideMode?: string
  activeColor?: string
  baseColor?: string
}

export interface ChangePasswordRequest {
  username: string
  password: string
  newPassword: string
}

export interface ResetPasswordRequest {
  userId: number
}

export interface UserListRequest {
  page: number
  pageSize: number
  username?: string
  nickName?: string
  authorityId?: number
}

export interface UserListResponse {
  list: UserInfo[]
  total: number
  page: number
  pageSize: number
}
