import service from '@/lib/axios'
import type {
  NuwaUser,
  NuwaUserRequest,
  ChangeUserInfoRequest,
  NuwaUserListParams,
  NuwaUserListResponse,
  SetUserAuthorityRequest,
  SetUserAuthoritiesRequest,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/user'

// ==================== 用户管理 API ====================

/**
 * 获取用户列表
 */
export const getUserList = async (params: NuwaUserListParams): Promise<NuwaUserListResponse> => {
  return service.post(`${API_PREFIX}/getUserList`, params)
}

/**
 * 获取用户信息
 */
export const getUserInfo = async (): Promise<NuwaUser> => {
  return service.get(`${API_PREFIX}/getUserInfo`)
}

/**
 * 创建用户
 */
export const registerUser = async (data: NuwaUserRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/admin_register`, data)
}

/**
 * 更新用户信息
 */
export const updateUserInfo = async (
  data: NuwaUserRequest | ChangeUserInfoRequest
): Promise<void> => {
  return service.put(`${API_PREFIX}/setUserInfo`, data)
}

/**
 * 更新用户自身信息
 */
export const updateSelfInfo = async (data: Partial<NuwaUser>): Promise<void> => {
  return service.put(`${API_PREFIX}/setSelfInfo`, data)
}

/**
 * 更新用户界面设置
 */
export const updateSelfSetting = async (data: Partial<NuwaUser>): Promise<void> => {
  return service.put(`${API_PREFIX}/setSelfSetting`, data)
}

/**
 * 删除用户
 */
export const deleteUser = async (id: number): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteUser`, {
    data: { ID: id },
  })
}

/**
 * 设置用户权限
 */
export const setUserAuthority = async (data: SetUserAuthorityRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/setUserAuthority`, data)
}

/**
 * 设置用户多权限
 */
export const setUserAuthorities = async (data: SetUserAuthoritiesRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/setUserAuthorities`, data)
}
