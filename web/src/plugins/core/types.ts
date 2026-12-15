import type { RouteObject } from 'react-router-dom'

// 重新导出RouteObject类型
export type { RouteObject }
import type { ReactNode } from 'react'

// 插件清单
export interface PluginManifest {
  id: string
  name: string
  version: string
  description: string
  author: string
  homepage?: string
  repository?: string
  dependencies?: string[]
  permissions?: string[]
  main: string // 插件入口文件
}

// 插件菜单项
export interface PluginMenuItem {
  id: string
  name: string
  path?: string
  icon?: ReactNode
  component?: React.ComponentType
  children?: PluginMenuItem[]
  permission?: string
  hidden?: boolean
  order?: number
}

// 插件配置
export interface PluginConfig {
  enabled: boolean
  settings?: Record<string, any>
}

// 插件生命周期
export interface PluginLifecycle {
  // 插件初始化
  onInit?: () => Promise<void> | void
  // 插件激活
  onActivate?: () => Promise<void> | void
  // 插件停用
  onDeactivate?: () => Promise<void> | void
  // 插件卸载
  onUninstall?: () => Promise<void> | void
  // 插件更新
  onUpdate?: (oldVersion: string, newVersion: string) => Promise<void> | void
}

// 插件 API
export interface PluginAPI {
  // 路由相关
  registerRoute: (route: RouteObject) => void
  unregisterRoute: (path: string) => void

  // 菜单相关
  registerMenuItem: (item: PluginMenuItem) => void
  unregisterMenuItem: (id: string) => void

  // 组件相关
  registerComponent: (name: string, component: React.ComponentType) => void
  unregisterComponent: (name: string) => void
  getComponent: (name: string) => React.ComponentType | undefined

  // Hook 相关
  registerHook: (name: string, hook: Function) => void
  unregisterHook: (name: string) => void
  callHook: (name: string, ...args: any[]) => any[]

  // 服务相关
  registerService: (name: string, service: any) => void
  unregisterService: (name: string) => void
  getService: <T = any>(name: string) => T | undefined

  // 事件相关
  on: (event: string, handler: (...args: any[]) => void) => void
  off: (event: string, handler: (...args: any[]) => void) => void
  emit: (event: string, ...args: any[]) => void

  // 配置相关
  getConfig: <T = any>(key: string) => T | undefined
  setConfig: (key: string, value: any) => void

  // 权限相关
  hasPermission: (permission: string) => boolean
  requestPermission: (permission: string) => Promise<boolean>

  // 通知相关
  notify: (message: string, type?: 'info' | 'success' | 'warning' | 'error') => void

  // 存储相关
  storage: {
    get: <T = any>(key: string) => T | undefined
    set: (key: string, value: any) => void
    remove: (key: string) => void
    clear: () => void
  }
}

// 插件实例
export interface Plugin extends PluginLifecycle {
  manifest: PluginManifest
  install: (api: PluginAPI) => void
}

// 插件上下文
export interface PluginContext {
  api: PluginAPI
  manifest: PluginManifest
  config: PluginConfig
}

// 插件加载器选项
export interface PluginLoaderOptions {
  // 插件目录
  pluginDir?: string
  // 是否自动加载
  autoLoad?: boolean
  // 插件白名单
  whitelist?: string[]
  // 插件黑名单
  blacklist?: string[]
  // 开发模式
  devMode?: boolean
}

// 插件状态
export const PluginStatus = {
  // 未安装
  NotInstalled: 'not-installed',
  // 已安装
  Installed: 'installed',
  // 已激活
  Activated: 'activated',
  // 已停用
  Deactivated: 'deactivated',
  // 错误
  Error: 'error',
} as const

export type PluginStatus = (typeof PluginStatus)[keyof typeof PluginStatus]

// 插件信息
export interface PluginInfo {
  manifest: PluginManifest
  status: PluginStatus
  config: PluginConfig
  error?: Error
}
