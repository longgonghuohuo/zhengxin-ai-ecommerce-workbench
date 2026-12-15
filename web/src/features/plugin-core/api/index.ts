/**
 * 插件核心模块API统一导出
 */

// 插件安装相关
export * from './plugin-install'

// 插件管理相关
export * from './plugin-manage'

// 插件配置相关
export * from './plugin-config'

// 插件日志相关
export * from './plugin-logs'

// 导出所有类型
export * from '../types'

// 为向后兼容性提供统一的API对象
import * as pluginInstall from './plugin-install'
import * as pluginManage from './plugin-manage'
import * as pluginConfig from './plugin-config'
import * as pluginLogs from './plugin-logs'

export const pluginCoreAPI = {
  // 插件安装相关
  installPlugin: pluginInstall.installPlugin,
  uninstallPlugin: pluginInstall.uninstallPlugin,
  updatePlugin: pluginInstall.updatePlugin,
  validatePlugin: pluginInstall.validatePlugin,

  // 插件管理相关
  getInstalledPlugins: pluginManage.getInstalledPlugins,
  getPluginDetail: pluginManage.getPluginDetail,
  activatePlugin: pluginManage.activatePlugin,
  deactivatePlugin: pluginManage.deactivatePlugin,
  restartPlugin: pluginManage.restartPlugin,
  getPluginStatus: pluginManage.getPluginStatus,
  getPluginStats: pluginManage.getPluginStats,

  // 插件配置相关
  updatePluginConfig: pluginConfig.updatePluginConfig,
  getPluginConfig: pluginConfig.getPluginConfig,

  // 插件日志相关
  getPluginLogs: pluginLogs.getPluginLogs,
  clearPluginLogs: pluginLogs.clearPluginLogs,
}
