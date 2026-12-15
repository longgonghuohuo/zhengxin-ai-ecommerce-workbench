/**
 * 插件核心模块统一导出
 */

// 导出所有API
export * from './api'

// 导出所有类型
export * from './types'

// 导出核心组件
export { PluginManager } from './PluginManager'
export { PluginLoader } from './PluginLoader'
export { PluginAPIImpl } from './PluginAPI'
export { EventBus } from './EventBus'

// 导出钩子
export * from './hooks/usePluginCore'

// 导出页面组件
export { PluginCorePage } from './pages/PluginCorePage'
