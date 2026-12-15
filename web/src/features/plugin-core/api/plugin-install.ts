/**
 * 插件安装相关API
 */

import service from '@/lib/axios'
import type { Plugin, PluginManifest } from '../types'

/**
 * 插件安装请求
 */
export interface PluginInstallRequest {
  /** 插件ID（市场安装） */
  pluginId?: string
  /** 文件（文件上传安装） */
  file?: File
  /** URL（URL安装） */
  url?: string
  /** 安装选项 */
  options?: {
    /** 是否强制安装 */
    force?: boolean
    /** 是否跳过依赖检查 */
    skipDependencyCheck?: boolean
    /** 是否自动激活 */
    autoActivate?: boolean
  }
}

/**
 * 插件验证响应
 */
export interface PluginValidationResponse {
  valid: boolean
  manifest?: PluginManifest
  errors?: string[]
}

/**
 * 安装插件
 */
export const installPlugin = async (request: PluginInstallRequest): Promise<Plugin> => {
  const formData = new FormData()

  if (request.file) {
    formData.append('file', request.file)
  }

  if (request.url) {
    formData.append('url', request.url)
  }

  if (request.pluginId) {
    formData.append('pluginId', request.pluginId)
  }

  if (request.options) {
    formData.append('options', JSON.stringify(request.options))
  }

  return service.post('/plugins/install', formData)
}

/**
 * 卸载插件
 */
export const uninstallPlugin = async (pluginId: string): Promise<void> => {
  return service.delete(`/plugins/${pluginId}`)
}

/**
 * 更新插件
 */
export const updatePlugin = async (pluginId: string, file: File): Promise<Plugin> => {
  const formData = new FormData()
  formData.append('file', file)

  return service.put(`/plugins/${pluginId}`, formData)
}

/**
 * 验证插件
 */
export const validatePlugin = async (file: File): Promise<PluginValidationResponse> => {
  const formData = new FormData()
  formData.append('file', file)

  return service.post('/plugins/validate', formData)
}
