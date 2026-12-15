import service from '@/lib/axios'
import type { CustomAxiosRequestConfig } from '@/lib/axios'
import type { LoginRequest, LoginResponse, CaptchaResponse } from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/base'
const JWT_PREFIX = '/jwt'

// ==================== 认证 API ====================

/**
 * 用户登录
 */
export const login = async (data: LoginRequest): Promise<LoginResponse> => {
  return service.post(`${API_PREFIX}/login`, data, {
    donNotShowError: true, // 不显示全局错误提示，由登录逻辑自己处理
  } as CustomAxiosRequestConfig)
}

/**
 * 获取验证码
 */
export const getCaptcha = async (): Promise<CaptchaResponse> => {
  return service.post(`${API_PREFIX}/captcha`, {}, {
    donNotShowError: true, // 不显示全局错误提示
  } as CustomAxiosRequestConfig)
}

/**
 * 用户登出（JWT加入黑名单）
 */
export const logout = async (): Promise<void> => {
  return service.post(`${JWT_PREFIX}/jsonInBlacklist`)
}
