import service from '@/lib/axios'
import type {
  Role,
  CreateRoleRequest,
  UpdateRoleRequest,
  CopyRoleRequest,
  RoleListRequest,
  RoleTreeResponse,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/authority'

// ==================== 角色管理 API ====================

/**
 * 获取角色列表
 */
export const getRoleList = async (params?: RoleListRequest): Promise<Role[]> => {
  return service.post(`${API_PREFIX}/getAuthorityList`, params || {})
}

/**
 * 创建角色
 */
export const createRole = async (data: CreateRoleRequest): Promise<Role> => {
  return service.post(`${API_PREFIX}/createAuthority`, data)
}

/**
 * 更新角色
 */
export const updateRole = async (data: UpdateRoleRequest): Promise<Role> => {
  return service.put(`${API_PREFIX}/updateAuthority`, data)
}

/**
 * 删除角色
 */
export const deleteRole = async (authorityId: number): Promise<void> => {
  return service.post(`${API_PREFIX}/deleteAuthority`, { authorityId })
}

/**
 * 复制角色
 */
export const copyRole = async (data: CopyRoleRequest): Promise<Role> => {
  return service.post(`${API_PREFIX}/copyAuthority`, data)
}

/**
 * 根据ID获取角色详情
 */
export const getRoleById = async (authorityId: number): Promise<Role> => {
  return service.post(`${API_PREFIX}/getAuthorityList`, { authorityId })
}
