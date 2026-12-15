/**
 * 插件API实现
 * 为插件提供系统功能访问接口
 */

import type { AxiosInstance } from 'axios'
import type {
  PluginAPI,
  PluginRoute,
  PluginMenuItem,
  PluginComponent,
  PluginService,
  PluginHook,
} from './types'
import { EventBus } from './EventBus'
import { useAuthStore } from '@/store/auth.store'
import { useLayoutStore } from '@/store/layout.store'
import apiClient from '@/lib/axios'
import { confirmMessage } from '@/services/confirmDialog'

export class PluginAPIImpl implements PluginAPI {
  private eventBus: EventBus
  private routes: Map<string, PluginRoute> = new Map()
  private menuItems: Map<string, PluginMenuItem> = new Map()
  private components: Map<string, PluginComponent> = new Map()
  private services: Map<string, PluginService> = new Map()
  private hooks: Map<string, PluginHook[]> = new Map()
  private config: Map<string, any> = new Map()
  private pluginId: string

  constructor(pluginId: string, eventBus: EventBus) {
    this.pluginId = pluginId
    this.eventBus = eventBus
  }

  // 路由相关
  registerRoute(route: PluginRoute): void {
    if (!route.path) {
      throw new Error('Route path is required')
    }

    const routeKey = `${this.pluginId}:${route.path}`
    this.routes.set(routeKey, route)

    // 触发路由注册事件
    this.eventBus.emit(
      'plugin:route:registered',
      {
        pluginId: this.pluginId,
        route,
      },
      this.pluginId
    )
  }

  unregisterRoute(path: string): void {
    const routeKey = `${this.pluginId}:${path}`
    const route = this.routes.get(routeKey)

    if (route) {
      this.routes.delete(routeKey)

      // 触发路由注销事件
      this.eventBus.emit(
        'plugin:route:unregistered',
        {
          pluginId: this.pluginId,
          path,
        },
        this.pluginId
      )
    }
  }

  getRoute(path: string): PluginRoute | undefined {
    const routeKey = `${this.pluginId}:${path}`
    return this.routes.get(routeKey)
  }

  getAllRoutes(): PluginRoute[] {
    return Array.from(this.routes.values())
  }

  // 菜单相关
  registerMenuItem(item: PluginMenuItem): void {
    if (!item.id) {
      throw new Error('Menu item ID is required')
    }

    const menuKey = `${this.pluginId}:${item.id}`
    this.menuItems.set(menuKey, item)

    // 触发菜单注册事件
    this.eventBus.emit(
      'plugin:menu:registered',
      {
        pluginId: this.pluginId,
        item,
      },
      this.pluginId
    )
  }

  unregisterMenuItem(id: string): void {
    const menuKey = `${this.pluginId}:${id}`
    const item = this.menuItems.get(menuKey)

    if (item) {
      this.menuItems.delete(menuKey)

      // 触发菜单注销事件
      this.eventBus.emit(
        'plugin:menu:unregistered',
        {
          pluginId: this.pluginId,
          id,
        },
        this.pluginId
      )
    }
  }

  getMenuItem(id: string): PluginMenuItem | undefined {
    const menuKey = `${this.pluginId}:${id}`
    return this.menuItems.get(menuKey)
  }

  getAllMenuItems(): PluginMenuItem[] {
    return Array.from(this.menuItems.values())
  }

  // 组件相关
  registerComponent(component: PluginComponent): void {
    if (!component.name) {
      throw new Error('Component name is required')
    }

    const componentKey = `${this.pluginId}:${component.name}`
    this.components.set(componentKey, component)

    // 触发组件注册事件
    this.eventBus.emit(
      'plugin:component:registered',
      {
        pluginId: this.pluginId,
        component,
      },
      this.pluginId
    )
  }

  unregisterComponent(name: string): void {
    const componentKey = `${this.pluginId}:${name}`
    const component = this.components.get(componentKey)

    if (component) {
      this.components.delete(componentKey)

      // 触发组件注销事件
      this.eventBus.emit(
        'plugin:component:unregistered',
        {
          pluginId: this.pluginId,
          name,
        },
        this.pluginId
      )
    }
  }

  getComponent(name: string): React.ComponentType | undefined {
    const componentKey = `${this.pluginId}:${name}`
    const component = this.components.get(componentKey)
    return component?.component
  }

  getAllComponents(): PluginComponent[] {
    return Array.from(this.components.values())
  }

  // 服务相关
  registerService(service: PluginService): void {
    if (!service.name) {
      throw new Error('Service name is required')
    }

    const serviceKey = `${this.pluginId}:${service.name}`
    this.services.set(serviceKey, service)

    // 触发服务注册事件
    this.eventBus.emit(
      'plugin:service:registered',
      {
        pluginId: this.pluginId,
        service,
      },
      this.pluginId
    )
  }

  unregisterService(name: string): void {
    const serviceKey = `${this.pluginId}:${name}`
    const service = this.services.get(serviceKey)

    if (service) {
      this.services.delete(serviceKey)

      // 触发服务注销事件
      this.eventBus.emit(
        'plugin:service:unregistered',
        {
          pluginId: this.pluginId,
          name,
        },
        this.pluginId
      )
    }
  }

  getService<T = any>(name: string): T | undefined {
    const serviceKey = `${this.pluginId}:${name}`
    const service = this.services.get(serviceKey)
    return service?.service as T
  }

  getAllServices(): PluginService[] {
    return Array.from(this.services.values())
  }

  // 钩子相关
  registerHook(hook: PluginHook): void {
    if (!hook.name) {
      throw new Error('Hook name is required')
    }

    if (!this.hooks.has(hook.name)) {
      this.hooks.set(hook.name, [])
    }

    const hooks = this.hooks.get(hook.name)!
    hooks.push(hook)

    // 按优先级排序
    hooks.sort((a, b) => (b.priority || 0) - (a.priority || 0))

    // 触发钩子注册事件
    this.eventBus.emit(
      'plugin:hook:registered',
      {
        pluginId: this.pluginId,
        hook,
      },
      this.pluginId
    )
  }

  unregisterHook(name: string, hookFn?: Function): void {
    const hooks = this.hooks.get(name)
    if (!hooks) return

    if (hookFn) {
      // 移除特定钩子函数
      const index = hooks.findIndex((h) => h.hook === hookFn)
      if (index !== -1) {
        hooks.splice(index, 1)
      }
    } else {
      // 移除所有该插件的钩子
      const filteredHooks = hooks.filter((h) => !h.name.startsWith(this.pluginId))
      this.hooks.set(name, filteredHooks)
    }

    // 触发钩子注销事件
    this.eventBus.emit(
      'plugin:hook:unregistered',
      {
        pluginId: this.pluginId,
        name,
      },
      this.pluginId
    )
  }

  callHook(name: string, ...args: any[]): any[] {
    const hooks = this.hooks.get(name) || []
    const results: any[] = []

    for (const hook of hooks) {
      try {
        const result = hook.hook(...args)
        results.push(result)
      } catch (error) {
        console.error(`Error in hook ${name}:`, error)
      }
    }

    return results
  }

  getHooks(name: string): PluginHook[] {
    return this.hooks.get(name) || []
  }

  // 事件相关
  on(event: string, handler: Function): void {
    this.eventBus.on(event, handler)
  }

  off(event: string, handler: Function): void {
    this.eventBus.off(event, handler)
  }

  emit(event: string, data?: any): void {
    this.eventBus.emit(event, data, this.pluginId)
  }

  once(event: string, handler: Function): void {
    this.eventBus.once(event, handler)
  }

  // 配置相关
  getConfig<T = any>(key: string): T | undefined {
    const configKey = `${this.pluginId}:${key}`
    return this.config.get(configKey) as T
  }

  setConfig(key: string, value: any): void {
    const configKey = `${this.pluginId}:${key}`
    this.config.set(configKey, value)

    // 触发配置更新事件
    this.eventBus.emit(
      'plugin:config:updated',
      {
        pluginId: this.pluginId,
        key,
        value,
      },
      this.pluginId
    )
  }

  removeConfig(key: string): void {
    const configKey = `${this.pluginId}:${key}`
    this.config.delete(configKey)

    // 触发配置删除事件
    this.eventBus.emit(
      'plugin:config:removed',
      {
        pluginId: this.pluginId,
        key,
      },
      this.pluginId
    )
  }

  getAllConfig(): Record<string, any> {
    const result: Record<string, any> = {}
    const prefix = `${this.pluginId}:`

    for (const [key, value] of this.config.entries()) {
      if (key.startsWith(prefix)) {
        const configKey = key.substring(prefix.length)
        result[configKey] = value
      }
    }

    return result
  }

  // 权限相关
  hasPermission(permission: string): boolean {
    const authStore = useAuthStore.getState()
    // 使用现有的权限验证逻辑
    return (
      authStore.user?.authorities?.some(
        (auth) => auth.authorityName === permission || auth.authorityName === 'admin'
      ) || false
    )
  }

  async requestPermission(permission: string): Promise<boolean> {
    // 这里可以实现权限请求逻辑
    // 例如显示权限请求对话框
    return this.hasPermission(permission)
  }

  getUserPermissions(): string[] {
    const authStore = useAuthStore.getState()
    return authStore.user?.authorities?.map((auth) => auth.authorityName) || []
  }

  // 通知相关
  notify(message: string, type: 'info' | 'success' | 'warning' | 'error' = 'info'): void {
    const layoutStore = useLayoutStore.getState()
    layoutStore.addNotification({
      title: message,
      type,
      read: false,
      createdAt: new Date().toISOString(),
    })
  }

  async confirm(message: string, title?: string): Promise<boolean> {
    // 使用 shadcn 的确认对话框
    return confirmMessage(message, title)
  }

  async alert(message: string, title?: string): Promise<void> {
    // 这里应该显示提示对话框
    // 为了简化，我们使用浏览器原生提示框
    window.alert(title ? `${title}\n\n${message}` : message)
  }

  // 存储相关
  storage = {
    get: <T = any>(key: string): T | undefined => {
      const storageKey = `plugin:${this.pluginId}:${key}`
      const value = localStorage.getItem(storageKey)
      return value ? JSON.parse(value) : undefined
    },

    set: (key: string, value: any): void => {
      const storageKey = `plugin:${this.pluginId}:${key}`
      localStorage.setItem(storageKey, JSON.stringify(value))
    },

    remove: (key: string): void => {
      const storageKey = `plugin:${this.pluginId}:${key}`
      localStorage.removeItem(storageKey)
    },

    clear: (): void => {
      const prefix = `plugin:${this.pluginId}:`
      const keysToRemove: string[] = []

      for (let i = 0; i < localStorage.length; i++) {
        const key = localStorage.key(i)
        if (key && key.startsWith(prefix)) {
          keysToRemove.push(key)
        }
      }

      keysToRemove.forEach((key) => localStorage.removeItem(key))
    },

    keys: (): string[] => {
      const prefix = `plugin:${this.pluginId}:`
      const keys: string[] = []

      for (let i = 0; i < localStorage.length; i++) {
        const key = localStorage.key(i)
        if (key && key.startsWith(prefix)) {
          keys.push(key.substring(prefix.length))
        }
      }

      return keys
    },
  }

  // HTTP 请求
  get http(): AxiosInstance {
    return apiClient
  }

  // 系统信息
  get system() {
    const authStore = useAuthStore.getState()

    return {
      version: '1.0.0', // 应该从配置中获取
      user: authStore.user,
      settings: {}, // 应该从系统设置中获取
      status: 'ready' as const,
    }
  }

  /**
   * 清理插件API资源
   */
  cleanup(): void {
    this.routes.clear()
    this.menuItems.clear()
    this.components.clear()
    this.services.clear()
    this.hooks.clear()
    this.config.clear()
  }

  /**
   * 获取插件ID
   */
  getPluginId(): string {
    return this.pluginId
  }
}
