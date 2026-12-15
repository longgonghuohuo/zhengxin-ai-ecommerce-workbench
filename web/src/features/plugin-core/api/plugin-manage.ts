/**
 * 插件管理相关API
 */

import service from '@/lib/axios'
import type { PageResult } from '@/types'

import type { Plugin } from '../types'

/**
 * 插件列表查询参数
 */
export interface PluginListRequest {
  /** 页码 */
  page?: number
  /** 页大小 */
  pageSize?: number
  /** 状态筛选 */
  status?: string
  /** 关键词搜索 */
  keyword?: string
}

/**
 * 插件状态响应
 */
export interface PluginStatusResponse {
  status: string
  uptime: number
  memory: number
  cpu: number
}

/**
 * 插件统计响应
 */
export interface PluginStatsResponse {
  total: number
  active: number
  inactive: number
  error: number
  memoryUsage: number
  cpuUsage: number
}

/**
 * 获取已安装的插件列表
 */
export const getInstalledPlugins = async (
  params?: PluginListRequest
): Promise<PageResult<Plugin>> => {
  return service.get('/plugins/installed', { params })
}

/**
 * 获取插件详情
 */
export const getPluginDetail = async (pluginId: string): Promise<Plugin> => {
  return service.get(`/plugins/${pluginId}`)
}

/**
 * 激活插件
 */
export const activatePlugin = async (pluginId: string): Promise<void> => {
  return service.post(`/plugins/${pluginId}/activate`)
}

/**
 * 停用插件
 */
export const deactivatePlugin = async (pluginId: string): Promise<void> => {
  return service.post(`/plugins/${pluginId}/deactivate`)
}

/**
 * 重启插件
 */
export const restartPlugin = async (pluginId: string): Promise<void> => {
  return service.post(`/plugins/${pluginId}/restart`)
}

/**
 * 获取插件状态
 */
export const getPluginStatus = async (pluginId: string): Promise<PluginStatusResponse> => {
  return service.get(`/plugins/${pluginId}/status`)
}

/**
 * 获取系统插件统计
 */
export const getPluginStats = async (): Promise<PluginStatsResponse> => {
  return service.get('/plugins/stats')
}
