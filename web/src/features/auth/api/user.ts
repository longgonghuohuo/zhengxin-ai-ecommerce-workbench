import service from '@/lib/axios'
import type { PageResult } from '@/types'

import type {
  UserInfo,
  UpdateUserRequest,
  ChangePasswordRequest,
  ResetPasswordRequest,
  UserListRequest,
  UserListResponse,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/user'

// ==================== 用户管理 API ====================

/**
 * 获取用户信息
 */
export const getUserInfo = async (): Promise<UserInfo> => {
  const result = await service.get<{ userInfo: UserInfo }>(`${API_PREFIX}/getUserInfo`)
  // 后端返回 { userInfo: {...} }，需要解构
  return (result as any).userInfo || result
}

/**
 * 设置用户信息
 */
export const setUserInfo = async (data: UpdateUserRequest): Promise<UserInfo> => {
  return service.put(`${API_PREFIX}/setUserInfo`, data)
}

/**
 * 更改密码
 */
export const changePassword = async (data: ChangePasswordRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/changePassword`, data)
}

/**
 * 重置密码
 */
export const resetPassword = async (data: ResetPasswordRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/resetPassword`, { ID: data.userId })
}

/**
 * 获取用户列表
 */
export const getUserList = async (params: UserListRequest): Promise<PageResult<UserInfo>> => {
  return service.post(`${API_PREFIX}/getUserList`, params)
}

/**
 * 创建用户
 */
export const createUser = async (
  data: Omit<UserInfo, 'ID' | 'UUID' | 'createdAt' | 'updatedAt'>
): Promise<UserInfo> => {
  return service.post(`${API_PREFIX}/register`, data)
}

/**
 * 更新用户
 */
export const updateUser = async (data: UpdateUserRequest): Promise<UserInfo> => {
  return service.put(`${API_PREFIX}/setUserInfo`, data)
}

/**
 * 删除用户
 */
export const deleteUser = async (userId: number): Promise<void> => {
  return service.delete(`${API_PREFIX}/deleteUser`, { data: { ID: userId } })
}

/**
 * 启用/禁用用户
 */
export const setUserActive = async (userId: number, enable: number): Promise<void> => {
  return service.post(`${API_PREFIX}/setUserActive`, {
    ID: userId,
    enable,
  })
}
