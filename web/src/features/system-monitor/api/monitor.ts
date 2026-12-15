import service from '@/lib/axios'
import type {
  SystemStateResponse,
  SystemConfig,
  SetSystemConfigRequest,
  ReloadSystemRequest,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/system'

// ==================== 系统监控 API ====================

/**
 * 获取服务器状态
 */
export const getServerState = async (): Promise<SystemStateResponse> => {
  return service.post(`${API_PREFIX}/getServerInfo`, {}, {
    donNotShowLoading: true,
  } as any)
}

/**
 * 获取系统配置
 */
export const getSystemConfig = async (): Promise<SystemConfig> => {
  return service.post(`${API_PREFIX}/getSystemConfig`)
}

/**
 * 设置系统配置
 */
export const setSystemConfig = async (params: SetSystemConfigRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/setSystemConfig`, params)
}

/**
 * 重载系统
 */
export const reloadSystem = async (params: ReloadSystemRequest = {}): Promise<void> => {
  return service.post(`${API_PREFIX}/reloadSystem`, params)
}
