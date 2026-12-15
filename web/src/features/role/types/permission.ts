import type { MenuResponse } from '@/features/menu/types'

// ================= 权限基础类型 =================

export interface CasbinInfo {
  path: string
  method: string
}

export interface RoleApi {
  id?: number
  path: string
  method: string
  description?: string
  apiGroup?: string
  onlyId?: string // 用于标识API的唯一ID，格式：'p:' + path + 'm:' + method
}

// ================= 菜单权限类型 =================

export interface SetRoleMenusRequest {
  authorityId: number
  menus: MenuResponse[]
}

export interface GetRoleMenusRequest {
  authorityId: number
}

export interface RoleMenusResponse {
  menus: MenuResponse[]
}

// ================= API权限类型 =================

export interface SetRoleApisRequest {
  authorityId: number
  casbinInfos: CasbinInfo[]
}

export interface GetRoleApisRequest {
  authorityId: number
}

export interface RoleApisResponse {
  paths: CasbinInfo[]
}

export interface AllApisResponse {
  apis: RoleApi[]
}

// ================= 数据权限类型 =================

export interface SetRoleDataAuthorityRequest {
  authorityId: number
  dataAuthorityId: number[]
}

export interface GetRoleDataAuthorityRequest {
  authorityId: number
}

export interface RoleDataAuthorityResponse {
  dataAuthorityId: number[]
}
