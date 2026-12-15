import service from '@/lib/axios'
import type {
  PluginDetail,
  PluginSearchParams,
  InstalledPlugin,
  PluginStats,
  PluginInstallRequest,
  PluginInstallResponse,
  PluginActionRequest,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/plugin'

// ==================== 插件市场 API ====================

/**
 * 搜索插件
 */
export const searchPlugins = async (params: PluginSearchParams): Promise<PluginDetail[]> => {
  return service.post(`${API_PREFIX}/search`, params)
}

/**
 * 获取插件详情
 */
export const getPluginDetail = async (pluginId: string): Promise<PluginDetail> => {
  return service.get(`${API_PREFIX}/detail/${pluginId}`)
}

/**
 * 获取已安装插件列表
 */
export const getInstalledPlugins = async (): Promise<InstalledPlugin[]> => {
  return service.get(`${API_PREFIX}/installed`)
}

/**
 * 获取插件统计信息
 */
export const getPluginStats = async (): Promise<PluginStats> => {
  return service.get(`${API_PREFIX}/stats`)
}

/**
 * 安装插件
 */
export const installPlugin = async (
  params: PluginInstallRequest
): Promise<PluginInstallResponse> => {
  const url = params.url?.trim()
  const sourceCount =
    Number(Boolean(params.file)) + Number(Boolean(url)) + Number(Boolean(params.pluginId))

  if (sourceCount > 1) {
    throw new Error('只能选择一种插件来源')
  }
  if (sourceCount === 0) {
    throw new Error('请选择插件文件或填写插件地址')
  }
  if (params.pluginId) {
    throw new Error('插件市场安装暂未实现')
  }

  if (params.file) {
    const formData = new FormData()
    formData.append('plug', params.file)

    if (params.installMode !== undefined) {
      formData.append('installMode', params.installMode)
    }
    if (params.conflictStrategy !== undefined) {
      formData.append('conflictStrategy', params.conflictStrategy)
    }
    if (params.autoActivate !== undefined) {
      formData.append('autoActivate', String(params.autoActivate))
    }
    if (params.createBackup !== undefined) {
      formData.append('createBackup', String(params.createBackup))
    }
    if (params.skipDependencyCheck !== undefined) {
      formData.append('skipDependencyCheck', String(params.skipDependencyCheck))
    }
    if (params.force !== undefined) {
      formData.append('force', String(params.force))
    }

    return service.post('/autoCode/installPlugin', formData)
  }

  return service.post('/autoCode/installPluginFromURL', {
    url,
    installMode: params.installMode,
    conflictStrategy: params.conflictStrategy,
    autoActivate: params.autoActivate,
    createBackup: params.createBackup,
    skipDependencyCheck: params.skipDependencyCheck,
    force: params.force,
  })
}

/**
 * 卸载插件
 */
export const uninstallPlugin = async (pluginId: string): Promise<void> => {
  return service.post(`${API_PREFIX}/uninstall`, { pluginId })
}

/**
 * 启用插件
 */
export const enablePlugin = async (pluginId: string): Promise<void> => {
  return service.post(`${API_PREFIX}/enable`, { pluginId })
}

/**
 * 禁用插件
 */
export const disablePlugin = async (pluginId: string): Promise<void> => {
  return service.post(`${API_PREFIX}/disable`, { pluginId })
}

/**
 * 更新插件
 */
export const updatePlugin = async (pluginId: string): Promise<void> => {
  return service.post(`${API_PREFIX}/update`, { pluginId })
}

/**
 * 执行插件操作
 */
export const executeAction = async (params: PluginActionRequest): Promise<void> => {
  return service.post(`${API_PREFIX}/action`, params)
}
