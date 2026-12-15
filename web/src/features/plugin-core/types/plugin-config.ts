/**
 * 插件配置相关类型
 */

/**
 * 插件配置
 */
export interface PluginConfig {
  /** 是否启用 */
  enabled: boolean
  /** 配置设置 */
  settings?: Record<string, any>
  /** 配置版本 */
  version?: string
  /** 最后更新时间 */
  lastUpdated?: string
}

/**
 * 插件安装选项
 */
export interface PluginInstallOptions {
  /** 是否强制安装 */
  force?: boolean
  /** 是否跳过依赖检查 */
  skipDependencyCheck?: boolean
  /** 是否自动激活 */
  autoActivate?: boolean
  /** 安装后回调 */
  onInstalled?: (plugin: Plugin) => void
  /** 安装失败回调 */
  onError?: (error: Error) => void
}

/**
 * 插件加载器选项
 */
export interface PluginLoaderOptions {
  /** 插件目录 */
  pluginDir?: string
  /** 是否自动加载 */
  autoLoad?: boolean
  /** 插件白名单 */
  whitelist?: string[]
  /** 插件黑名单 */
  blacklist?: string[]
  /** 开发模式 */
  devMode?: boolean
  /** 沙箱模式 */
  sandbox?: boolean
  /** 超时时间 */
  timeout?: number
}

/**
 * 插件管理器选项
 */
export interface PluginManagerOptions extends PluginLoaderOptions {
  /** 是否启用热重载 */
  hotReload?: boolean
  /** 是否启用插件通信 */
  enableCommunication?: boolean
  /** 最大插件数量 */
  maxPlugins?: number
}

// 导入 Plugin 类型以避免循环依赖
import type { Plugin } from './plugin-lifecycle'
