// ================= 用户管理基础类型 =================

import { Authority } from '@/features/auth/types/user'

/**
 * 用户信息
 */
export interface NuwaUser {
  ID: number
  UUID: string
  userName: string
  nickName: string
  headerImg: string
  authorityId: number
  authority: Authority
  authorities: Authority[]
  phone: string
  email: string
  enable: number // 1正常 2冻结
  originSetting?: Record<string, any>
  CreatedAt?: string
  UpdatedAt?: string
}

/**
 * 用户创建/更新请求
 */
export interface NuwaUserRequest {
  ID?: number
  userName: string
  nickName: string
  password?: string
  headerImg?: string
  authorityId?: number
  authorityIds?: number[]
  phone?: string
  email?: string
  enable?: number
}

/**
 * 用户信息更新请求（匹配后端ChangeUserInfo结构）
 */
export interface ChangeUserInfoRequest {
  ID: number
  nickName: string
  phone: string
  authorityIds: number[]
  email: string
  headerImg: string
  enable: number
}

/**
 * 用户表单数据
 */
export interface UserFormData {
  userName: string
  nickName: string
  password?: string
  headerImg?: string
  authorityId?: number
  authorityIds?: number[]
  phone?: string
  email?: string
  enable?: number
}

/**
 * 用户搜索表单
 */
export interface UserSearchForm {
  username?: string
  nickname?: string
  phone?: string
  email?: string
}

// ================= 用户管理请求/响应类型 =================

/**
 * 用户列表分页参数
 */
export interface NuwaUserListParams {
  page: number
  pageSize: number
  username?: string
  nickname?: string
  phone?: string
  email?: string
}

/**
 * 用户列表分页响应
 */
export interface NuwaUserListResponse {
  list: NuwaUser[]
  total: number
  page: number
  pageSize: number
}

/**
 * 用户权限设置请求
 */
export interface SetUserAuthorityRequest {
  ID: number
  authorityId: number
}

/**
 * 用户权限批量设置请求
 */
export interface SetUserAuthoritiesRequest {
  ID: number
  authorityIds: number[]
}

/**
 * 重置密码请求
 */
export interface ResetPasswordRequest {
  ID: number
  password: string
}

/**
 * 修改密码请求
 */
export interface ChangePasswordRequest {
  username: string
  password: string
  newPassword: string
}
