/**
 * 插件管理器相关类型
 */

import type {
  PluginRoute,
  PluginMenuItem,
  PluginComponent,
  PluginService,
  PluginHook,
} from './plugin'
import type { Plugin } from './plugin-lifecycle'

/**
 * 插件管理器状态
 */
export interface PluginManagerState {
  /** 已安装的插件 */
  plugins: Map<string, Plugin>
  /** 激活的插件 */
  activePlugins: Set<string>
  /** 插件注册表 */
  registry: {
    routes: Map<string, PluginRoute>
    menuItems: Map<string, PluginMenuItem>
    components: Map<string, PluginComponent>
    services: Map<string, PluginService>
    hooks: Map<string, PluginHook[]>
  }
  /** 管理器状态 */
  status: 'initializing' | 'ready' | 'error'
  /** 错误信息 */
  error?: Error
}
