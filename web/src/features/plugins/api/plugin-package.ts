import service from '@/lib/axios'
import type { PluginPackageRequest, PluginPackageResponse } from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/autoCode'

// ==================== 插件打包 API ====================

/**
 * 打包插件
 */
export const packagePlugin = async (
  pluginInfo: PluginPackageRequest
): Promise<PluginPackageResponse> => {
  return service.post(`${API_PREFIX}/pubPlug`, pluginInfo, {
    params: { plugName: pluginInfo.plugName },
  })
}

/**
 * 初始化插件菜单
 */
export const initPluginMenu = async (data: {
  plugName: string
  parentMenu: string
  menus: number[]
}): Promise<{ success?: boolean; message?: string }> => {
  return service.post(`${API_PREFIX}/initMenu`, data)
}

/**
 * 初始化插件API
 */
export const initPluginApi = async (data: {
  plugName: string
  apis: number[]
}): Promise<{ success?: boolean; message?: string }> => {
  return service.post(`${API_PREFIX}/initAPI`, data)
}
