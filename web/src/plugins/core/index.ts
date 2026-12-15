/**
 * 插件系统核心模块导出
 */

// 类型定义
export type {
  Plugin,
  PluginAPI,
  PluginInfo,
  PluginManifest,
  PluginConfig,
  PluginLoaderOptions,
  PluginMenuItem,
  PluginLifecycle,
  PluginContext,
  RouteObject,
} from './types'

// 插件状态常量和类型
export { PluginStatus } from './types'
export type { PluginStatus as PluginStatusType } from './types'

// 插件管理器
export { PluginManager, pluginManager } from './PluginManager'

// 插件加载器
export { PluginLoader, loadPlugin, loadPluginFromFile, autoLoadPlugins } from './PluginLoader'
