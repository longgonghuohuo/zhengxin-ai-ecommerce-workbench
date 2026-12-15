import type { PluginInfo } from '../types'

// ==================== 插件工具函数 ====================

/**
 * 格式化文件大小
 */
export const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 B'

  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))

  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

/**
 * 格式化版本号
 */
export const formatVersion = (version: string): string => {
  if (!version) return '未知版本'
  return version.startsWith('v') ? version : `v${version}`
}

/**
 * 获取插件状态颜色
 */
export const getStatusColor = (status: string): string => {
  switch (status) {
    case 'active':
      return 'success'
    case 'inactive':
      return 'secondary'
    case 'installing':
    case 'updating':
      return 'warning'
    case 'error':
      return 'destructive'
    default:
      return 'outline'
  }
}

/**
 * 获取插件状态文本
 */
export const getStatusText = (status: string): string => {
  switch (status) {
    case 'not-installed':
      return '未安装'
    case 'installing':
      return '安装中'
    case 'installed':
      return '已安装'
    case 'active':
      return '已激活'
    case 'inactive':
      return '未使用'
    case 'updating':
      return '更新中'
    case 'error':
      return '错误'
    default:
      return '未知'
  }
}

/**
 * 验证插件名称
 */
export const validatePluginName = (name: string): { valid: boolean; message?: string } => {
  if (!name) {
    return { valid: false, message: '插件名称不能为空' }
  }

  if (name.length < 2) {
    return { valid: false, message: '插件名称至少2个字符' }
  }

  if (name.length > 50) {
    return { valid: false, message: '插件名称不能超过50个字符' }
  }

  if (!/^[a-zA-Z0-9_-]+$/.test(name)) {
    return {
      valid: false,
      message: '插件名称只能包含字母、数字、下划线和连字符',
    }
  }

  return { valid: true }
}

/**
 * 解析插件文件
 */
export const parsePluginFile = (
  file: File
): Promise<{ valid: boolean; info?: any; error?: string }> => {
  return new Promise((resolve) => {
    if (!file.name.endsWith('.zip')) {
      resolve({ valid: false, error: '只支持ZIP格式的插件文件' })
      return
    }

    if (file.size > 100 * 1024 * 1024) {
      // 100MB
      resolve({ valid: false, error: '插件文件大小不能超过100MB' })
      return
    }

    // 这里可以添加更多的文件验证逻辑
    resolve({ valid: true, info: { name: file.name, size: file.size } })
  })
}

/**
 * 生成插件图标URL
 */
export const getPluginIconUrl = (plugin: { id: string; icon?: string }): string => {
  if (plugin.icon) {
    return plugin.icon
  }
  // 返回默认图标或生成的图标
  return `/api/plugin/icon/${plugin.id}`
}

/**
 * 计算插件评分星级
 */
export const getRatingStars = (rating: number): { full: number; half: boolean; empty: number } => {
  const full = Math.floor(rating)
  const half = rating % 1 >= 0.5
  const empty = 5 - full - (half ? 1 : 0)

  return { full, half, empty }
}

/**
 * 格式化下载次数
 */
export const formatDownloadCount = (count: number): string => {
  if (count < 1000) return count.toString()
  if (count < 1000000) return (count / 1000).toFixed(1) + 'K'
  return (count / 1000000).toFixed(1) + 'M'
}

/**
 * 检查插件兼容性
 */
export const checkCompatibility = (
  plugin: { minSystemVersion?: string },
  systemVersion: string
): boolean => {
  if (!plugin.minSystemVersion) return true

  // 简单的版本比较逻辑
  const pluginVersion = plugin.minSystemVersion.replace(/[^\d.]/g, '')
  const currentVersion = systemVersion.replace(/[^\d.]/g, '')

  return currentVersion >= pluginVersion
}
