/**
 * 认证模块类型定义
 */

import type { UserInfo, Authority } from './user'

// ================= 认证基础类型 =================

export interface LoginRequest {
  username: string
  password: string
  captcha?: string
  captchaId?: string
}

export interface LoginResponse {
  user: UserInfo
  token: string
  expiresAt: number
}

export interface CaptchaResponse {
  captchaId: string
  picPath: string
  captchaLength: number
  openCaptcha: boolean
}

// ================= 认证状态类型 =================

export interface AuthState {
  user: UserInfo | null
  token: string | null
  isAuthenticated: boolean
  loading: boolean

  // Actions
  setAuth: (user: UserInfo, token: string) => void
  clearAuth: () => void
  updateUser: (user: Partial<UserInfo>) => void
  login: (credentials: LoginRequest) => Promise<boolean>
  logout: () => Promise<void>
  getUserInfo: () => Promise<boolean>
  setLoading: (loading: boolean) => void
  isTokenValid: () => boolean
}

// ================= 权限相关类型 =================

export interface PermissionGuardProps {
  children: React.ReactNode
  permission?: string | string[]
  authority?: number | number[]
  fallback?: React.ReactNode
}

export interface AuthorityListRequest {
  page?: number
  pageSize?: number
  authorityName?: string
}

export interface CreateAuthorityRequest {
  authorityName: string
  parentId?: number
  dataAuthorityId?: number[]
  defaultRouter?: string
}

export interface UpdateAuthorityRequest {
  authorityId: number
  authorityName?: string
  parentId?: number
  dataAuthorityId?: number[]
  defaultRouter?: string
}

// ================= 组件相关类型 =================

export interface UserDropdownProps {
  user: UserInfo
  onLogout: () => void
  onProfile?: () => void
  onSettings?: () => void
}

export interface UserMenuItem {
  label: string
  key: string
  icon?: React.ReactNode
  onClick?: () => void
  danger?: boolean
}
