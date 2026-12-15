// ================= 角色基础类型 =================

export interface Role {
  authorityId: number
  authorityName: string
  parentId?: number
  dataAuthorityId?: Role[]
  children?: Role[]
  menus?: any[]
  defaultRouter?: string
  CreatedAt?: string
  UpdatedAt?: string
  DeletedAt?: string | null
  createdAt?: string
  updatedAt?: string
  deletedAt?: string | null
}

export interface RoleOption {
  authorityId: number
  authorityName: string
  disabled?: boolean
  children?: RoleOption[]
}

// ================= 角色请求/响应类型 =================

export interface CreateRoleRequest {
  authorityName: string
  parentId?: number
  dataAuthorityId?: number[]
  defaultRouter?: string
}

export interface UpdateRoleRequest {
  authorityId: number
  authorityName: string
  parentId?: number
  dataAuthorityId?: number[]
  defaultRouter?: string
}

export interface CopyRoleRequest {
  authority: CreateRoleRequest
  oldAuthorityId: number
}

export interface RoleListRequest {
  page?: number
  pageSize?: number
  authorityName?: string
}

export interface RoleTreeResponse {
  roles: Role[]
}

// 通用角色请求类型（用于表单）
export interface RoleRequest {
  authorityId?: number
  authorityName: string
  parentId?: number
  dataAuthorityId?: number[]
  defaultRouter?: string
}

export interface UpdateAuthorityRequest {
  authorityId: number
  authorityName: string
  parentId?: number
  defaultRouter?: string
}
