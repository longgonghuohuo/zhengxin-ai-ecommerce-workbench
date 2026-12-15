import service from '@/lib/axios'
import type { SystemConfig, SetSystemConfigRequest } from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/system'
const EMAIL_PREFIX = '/email'

// ==================== 系统配置 API ====================

/**
 * 获取系统配置
 */
export const getSystemConfig = async (): Promise<SystemConfig> => {
  const response = await service.post(`${API_PREFIX}/getSystemConfig`)
  // 返回嵌套在 config 属性中的实际配置数据
  return (response as any).config
}

/**
 * 设置系统配置
 */
export const setSystemConfig = async (config: SystemConfig): Promise<void> => {
  return service.post(`${API_PREFIX}/setSystemConfig`, { config })
}

/**
 * 重载系统
 */
export const reloadSystem = async (): Promise<void> => {
  return service.post(`${API_PREFIX}/reloadSystem`)
}

/**
 * 测试邮件发送
 */
export const testEmail = async (): Promise<void> => {
  return service.post(`${EMAIL_PREFIX}/emailTest`)
}

/**
 * 测试数据库连接
 */
export const testDatabaseConnection = async (config: any): Promise<void> => {
  return service.post(`${API_PREFIX}/testDatabaseConnection`, config)
}

/**
 * 生成UUID
 */
export const generateUUID = (): string => {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function (c) {
    const r = (Math.random() * 16) | 0
    const v = c === 'x' ? r : (r & 0x3) | 0x8
    return v.toString(16)
  })
}
