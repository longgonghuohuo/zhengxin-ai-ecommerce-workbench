/**
 * 插件生命周期相关类型
 */

import type { PluginManifest, PluginStatus } from './plugin'
import type { PluginConfig } from './plugin-config'
import type { PluginAPI } from './plugin-api'

/**
 * 插件上下文
 */
export interface PluginContext {
  /** 插件API */
  api: PluginAPI
  /** 插件清单 */
  manifest: PluginManifest
  /** 插件配置 */
  config: PluginConfig
  /** 插件状态 */
  status: PluginStatus
  /** 插件错误 */
  error?: Error
}

/**
 * 插件生命周期
 */
export interface PluginLifecycle {
  /** 插件安装 */
  onInstall?: (context: PluginContext) => Promise<void> | void
  /** 插件卸载 */
  onUninstall?: (context: PluginContext) => Promise<void> | void
  /** 插件激活 */
  onActivate?: (context: PluginContext) => Promise<void> | void
  /** 插件停用 */
  onDeactivate?: (context: PluginContext) => Promise<void> | void
  /** 插件更新 */
  onUpdate?: (
    context: PluginContext,
    oldVersion: string,
    newVersion: string
  ) => Promise<void> | void
  /** 应用启动 */
  onAppReady?: (context: PluginContext) => Promise<void> | void
  /** 路由变化 */
  onRouteChange?: (context: PluginContext, route: any) => Promise<void> | void
}

/**
 * 插件模块
 */
export interface PluginModule extends PluginLifecycle {
  /** 插件清单 */
  manifest: PluginManifest
  /** 插件安装函数 */
  install: (api: PluginAPI) => void | Promise<void>
  /** 插件卸载函数 */
  uninstall?: (api: PluginAPI) => void | Promise<void>
}

/**
 * 插件实例
 */
export interface Plugin {
  /** 插件清单 */
  manifest: PluginManifest
  /** 插件模块 */
  module?: PluginModule
  /** 插件状态 */
  status: PluginStatus
  /** 插件配置 */
  config: PluginConfig
  /** 插件上下文 */
  context?: PluginContext
  /** 插件错误 */
  error?: Error
  /** 安装时间 */
  installedAt?: string
  /** 激活时间 */
  activatedAt?: string
  /** 最后更新时间 */
  lastUpdated?: string
}
