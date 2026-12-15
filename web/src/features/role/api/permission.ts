import service from '@/lib/axios'
import type {
  SetRoleMenusRequest,
  GetRoleMenusRequest,
  RoleMenusResponse,
  SetRoleApisRequest,
  GetRoleApisRequest,
  RoleApisResponse,
  AllApisResponse,
  SetRoleDataAuthorityRequest,
  GetRoleDataAuthorityRequest,
  RoleDataAuthorityResponse,
  RoleApi,
} from '../types'

// ================= API 路径常量 =================

const MENU_PREFIX = '/menu'
const CASBIN_PREFIX = '/casbin'
const API_PREFIX = '/api'
const AUTHORITY_PREFIX = '/authority'

// ==================== 菜单权限 API ====================

/**
 * 设置角色菜单权限
 */
export const setRoleMenus = async (data: SetRoleMenusRequest): Promise<void> => {
  return service.post(`${MENU_PREFIX}/addMenuAuthority`, data)
}

/**
 * 获取角色菜单权限
 */
export const getRoleMenus = async (params: GetRoleMenusRequest): Promise<RoleMenusResponse> => {
  return service.post(`${MENU_PREFIX}/getMenuAuthority`, params)
}

/**
 * 获取基础菜单树
 */
export const getBaseMenuTree = async (): Promise<any> => {
  return service.post(`${MENU_PREFIX}/getBaseMenuTree`)
}

// ==================== API权限 API ====================

/**
 * 设置角色API权限
 */
export const setRoleApis = async (data: SetRoleApisRequest): Promise<void> => {
  return service.post(`${CASBIN_PREFIX}/updateCasbin`, data)
}

/**
 * 获取角色API权限
 */
export const getRoleApis = async (params: GetRoleApisRequest): Promise<RoleApisResponse> => {
  return service.post(`${CASBIN_PREFIX}/getPolicyPathByAuthorityId`, params)
}

/**
 * 获取所有API列表
 */
export const getAllApis = async (): Promise<AllApisResponse> => {
  return service.post(`${API_PREFIX}/getAllApis`)
}

// ==================== 数据权限 API ====================

/**
 * 设置角色数据权限
 */
export const setRoleDataAuthority = async (data: SetRoleDataAuthorityRequest): Promise<void> => {
  return service.post(`${AUTHORITY_PREFIX}/setDataAuthority`, data)
}

/**
 * 获取角色数据权限
 */
export const getRoleDataAuthority = async (
  params: GetRoleDataAuthorityRequest
): Promise<RoleDataAuthorityResponse> => {
  return service.post(`${AUTHORITY_PREFIX}/getDataAuthority`, params)
}
