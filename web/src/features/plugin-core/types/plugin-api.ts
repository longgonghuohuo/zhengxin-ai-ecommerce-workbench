/**
 * 插件API相关类型
 */

import type { AxiosInstance } from 'axios'
import type {
  PluginRoute,
  PluginMenuItem,
  PluginComponent,
  PluginService,
  PluginHook,
} from './plugin'

/**
 * 插件API接口
 */
export interface PluginAPI {
  // 路由相关
  /** 注册路由 */
  registerRoute: (route: PluginRoute) => void
  /** 注销路由 */
  unregisterRoute: (path: string) => void
  /** 获取路由 */
  getRoute: (path: string) => PluginRoute | undefined
  /** 获取所有路由 */
  getAllRoutes: () => PluginRoute[]

  // 菜单相关
  /** 注册菜单项 */
  registerMenuItem: (item: PluginMenuItem) => void
  /** 注销菜单项 */
  unregisterMenuItem: (id: string) => void
  /** 获取菜单项 */
  getMenuItem: (id: string) => PluginMenuItem | undefined
  /** 获取所有菜单项 */
  getAllMenuItems: () => PluginMenuItem[]

  // 组件相关
  /** 注册组件 */
  registerComponent: (component: PluginComponent) => void
  /** 注销组件 */
  unregisterComponent: (name: string) => void
  /** 获取组件 */
  getComponent: (name: string) => React.ComponentType | undefined
  /** 获取所有组件 */
  getAllComponents: () => PluginComponent[]

  // 服务相关
  /** 注册服务 */
  registerService: (service: PluginService) => void
  /** 注销服务 */
  unregisterService: (name: string) => void
  /** 获取服务 */
  getService: <T = any>(name: string) => T | undefined
  /** 获取所有服务 */
  getAllServices: () => PluginService[]

  // 钩子相关
  /** 注册钩子 */
  registerHook: (hook: PluginHook) => void
  /** 注销钩子 */
  unregisterHook: (name: string, hookFn?: Function) => void
  /** 调用钩子 */
  callHook: (name: string, ...args: any[]) => any[]
  /** 获取钩子 */
  getHooks: (name: string) => PluginHook[]

  // 事件相关
  /** 监听事件 */
  on: (event: string, handler: Function) => void
  /** 取消监听 */
  off: (event: string, handler: Function) => void
  /** 触发事件 */
  emit: (event: string, data?: any) => void
  /** 一次性监听 */
  once: (event: string, handler: Function) => void

  // 配置相关
  /** 获取配置 */
  getConfig: <T = any>(key: string) => T | undefined
  /** 设置配置 */
  setConfig: (key: string, value: any) => void
  /** 删除配置 */
  removeConfig: (key: string) => void
  /** 获取所有配置 */
  getAllConfig: () => Record<string, any>

  // 权限相关
  /** 检查权限 */
  hasPermission: (permission: string) => boolean
  /** 请求权限 */
  requestPermission: (permission: string) => Promise<boolean>
  /** 获取用户权限 */
  getUserPermissions: () => string[]

  // 通知相关
  /** 发送通知 */
  notify: (message: string, type?: 'info' | 'success' | 'warning' | 'error') => void
  /** 发送确认对话框 */
  confirm: (message: string, title?: string) => Promise<boolean>
  /** 发送提示对话框 */
  alert: (message: string, title?: string) => Promise<void>

  // 存储相关
  storage: {
    /** 获取存储值 */
    get: <T = any>(key: string) => T | undefined
    /** 设置存储值 */
    set: (key: string, value: any) => void
    /** 删除存储值 */
    remove: (key: string) => void
    /** 清空存储 */
    clear: () => void
    /** 获取所有存储键 */
    keys: () => string[]
  }

  // HTTP 请求
  http: AxiosInstance

  // 系统信息
  system: {
    /** 系统版本 */
    version: string
    /** 当前用户 */
    user: any
    /** 系统设置 */
    settings: Record<string, any>
    /** 系统状态 */
    status: 'ready' | 'loading' | 'error'
  }
}
