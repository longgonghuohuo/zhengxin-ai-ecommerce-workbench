/**
 * 插件配置相关API
 */

import service from '@/lib/axios'

/**
 * 插件配置更新请求
 */
export interface PluginConfigUpdateRequest {
  /** 配置数据 */
  config: Record<string, any>
}

/**
 * 更新插件配置
 */
export const updatePluginConfig = async (
  pluginId: string,
  data: PluginConfigUpdateRequest
): Promise<void> => {
  return service.put(`/plugins/${pluginId}/config`, data)
}

/**
 * 获取插件配置
 */
export const getPluginConfig = async (pluginId: string): Promise<Record<string, any>> => {
  return service.get(`/plugins/${pluginId}/config`)
}
