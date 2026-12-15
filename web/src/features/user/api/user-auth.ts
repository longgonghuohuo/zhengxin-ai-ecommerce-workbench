import service from '@/lib/axios'
import type { ResetPasswordRequest, ChangePasswordRequest } from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/user'

// ==================== 用户认证管理 API ====================

/**
 * 重置用户密码
 */
export const resetPassword = async (data: ResetPasswordRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/resetPassword`, data)
}

/**
 * 修改密码
 */
export const changePassword = async (data: ChangePasswordRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/changePassword`, data)
}
