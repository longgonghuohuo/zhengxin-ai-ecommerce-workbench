/**
 * 插件日志相关API
 */

import service from '@/lib/axios'

/**
 * 获取插件日志
 */
export const getPluginLogs = async (pluginId: string, limit = 100): Promise<string[]> => {
  return service.get(`/plugins/${pluginId}/logs`, {
    params: { limit },
  })
}

/**
 * 清除插件日志
 */
export const clearPluginLogs = async (pluginId: string): Promise<void> => {
  return service.delete(`/plugins/${pluginId}/logs`)
}
