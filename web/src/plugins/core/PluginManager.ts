import type {
  Plugin,
  PluginAPI,
  PluginInfo,
  PluginManifest,
  PluginConfig,
  PluginLoaderOptions,
  PluginMenuItem,
  RouteObject,
} from './types'
import { PluginStatus } from './types'
import { toast } from 'sonner'

/**
 * 简单的事件发射器实现（浏览器兼容）
 */
class SimpleEventEmitter {
  private events = new Map<string, Function[]>()

  on(event: string, listener: Function) {
    if (!this.events.has(event)) {
      this.events.set(event, [])
    }
    this.events.get(event)!.push(listener)
  }

  off(event: string, listener: Function) {
    const listeners = this.events.get(event)
    if (listeners) {
      const index = listeners.indexOf(listener)
      if (index > -1) {
        listeners.splice(index, 1)
      }
    }
  }

  emit(event: string, ...args: any[]) {
    const listeners = this.events.get(event)
    if (listeners) {
      listeners.forEach((listener) => {
        try {
          listener(...args)
        } catch (error) {
          console.error(`Event listener error for ${event}:`, error)
        }
      })
    }
  }

  removeAllListeners(event?: string) {
    if (event) {
      this.events.delete(event)
    } else {
      this.events.clear()
    }
  }
}

/**
 * 插件管理器
 * 负责插件的加载、卸载、生命周期管理等
 */
export class PluginManager extends SimpleEventEmitter {
  private plugins = new Map<string, Plugin>()
  private pluginInfos = new Map<string, PluginInfo>()
  private routes = new Map<string, RouteObject>()
  private menuItems = new Map<string, PluginMenuItem>()
  private components = new Map<string, React.ComponentType>()
  private hooks = new Map<string, Function[]>()
  private services = new Map<string, any>()
  private configs = new Map<string, any>()
  private storage = new Map<string, any>()

  private options: PluginLoaderOptions

  constructor(options: PluginLoaderOptions = {}) {
    super()
    this.options = {
      pluginDir: '/plugins',
      autoLoad: true,
      whitelist: [],
      blacklist: [],
      devMode: false,
      ...options,
    }
  }

  /**
   * 创建插件API
   */
  private createPluginAPI(pluginId: string): PluginAPI {
    return {
      // 路由相关
      registerRoute: (route: RouteObject) => {
        const routeId = `${pluginId}:${route.path}`
        this.routes.set(routeId, route)
        this.emit('route:registered', routeId, route)
      },

      unregisterRoute: (path: string) => {
        const routeId = `${pluginId}:${path}`
        this.routes.delete(routeId)
        this.emit('route:unregistered', routeId)
      },

      // 菜单相关
      registerMenuItem: (item: PluginMenuItem) => {
        const itemId = `${pluginId}:${item.id}`
        this.menuItems.set(itemId, item)
        this.emit('menu:registered', itemId, item)
      },

      unregisterMenuItem: (id: string) => {
        const itemId = `${pluginId}:${id}`
        this.menuItems.delete(itemId)
        this.emit('menu:unregistered', itemId)
      },

      // 组件相关
      registerComponent: (name: string, component: React.ComponentType) => {
        const componentId = `${pluginId}:${name}`
        this.components.set(componentId, component)
        this.emit('component:registered', componentId, component)
      },

      unregisterComponent: (name: string) => {
        const componentId = `${pluginId}:${name}`
        this.components.delete(componentId)
        this.emit('component:unregistered', componentId)
      },

      getComponent: (name: string) => {
        return this.components.get(`${pluginId}:${name}`) || this.components.get(name)
      },

      // Hook 相关
      registerHook: (name: string, hook: Function) => {
        const hooks = this.hooks.get(name) || []
        hooks.push(hook)
        this.hooks.set(name, hooks)
        this.emit('hook:registered', name, hook)
      },

      unregisterHook: (name: string) => {
        this.hooks.delete(name)
        this.emit('hook:unregistered', name)
      },

      callHook: (name: string, ...args: any[]) => {
        const hooks = this.hooks.get(name) || []
        return hooks.map((hook) => {
          try {
            return hook(...args)
          } catch (error) {
            console.error(`Hook ${name} error:`, error)
            return null
          }
        })
      },

      // 服务相关
      registerService: (name: string, service: any) => {
        const serviceId = `${pluginId}:${name}`
        this.services.set(serviceId, service)
        this.emit('service:registered', serviceId, service)
      },

      unregisterService: (name: string) => {
        const serviceId = `${pluginId}:${name}`
        this.services.delete(serviceId)
        this.emit('service:unregistered', serviceId)
      },

      getService: <T = any>(name: string): T | undefined => {
        return this.services.get(`${pluginId}:${name}`) || this.services.get(name)
      },

      // 事件相关
      on: (event: string, handler: (...args: any[]) => void) => {
        this.on(`${pluginId}:${event}`, handler)
      },

      off: (event: string, handler: (...args: any[]) => void) => {
        this.off(`${pluginId}:${event}`, handler)
      },

      emit: (event: string, ...args: any[]) => {
        this.emit(`${pluginId}:${event}`, ...args)
      },

      // 配置相关
      getConfig: <T = any>(key: string): T | undefined => {
        return this.configs.get(`${pluginId}:${key}`)
      },

      setConfig: (key: string, value: any) => {
        this.configs.set(`${pluginId}:${key}`, value)
        this.emit('config:changed', pluginId, key, value)
      },

      // 权限相关
      hasPermission: (permission: string) => {
        // TODO: 实现权限检查逻辑
        return true
      },

      requestPermission: async (permission: string) => {
        // TODO: 实现权限请求逻辑
        return true
      },

      // 通知相关
      notify: (message: string, type: 'info' | 'success' | 'warning' | 'error' = 'info') => {
        toast[type](message)
      },

      // 存储相关
      storage: {
        get: <T = any>(key: string): T | undefined => {
          return this.storage.get(`${pluginId}:${key}`)
        },

        set: (key: string, value: any) => {
          this.storage.set(`${pluginId}:${key}`, value)
        },

        remove: (key: string) => {
          this.storage.delete(`${pluginId}:${key}`)
        },

        clear: () => {
          const keys = Array.from(this.storage.keys()).filter((key) =>
            key.startsWith(`${pluginId}:`)
          )
          keys.forEach((key) => this.storage.delete(key))
        },
      },
    }
  }

  /**
   * 加载插件
   */
  async loadPlugin(manifest: PluginManifest, pluginModule: any): Promise<void> {
    try {
      // 检查插件是否已加载
      if (this.plugins.has(manifest.id)) {
        throw new Error(`Plugin ${manifest.id} is already loaded`)
      }

      // 检查黑名单
      if (this.options.blacklist?.includes(manifest.id)) {
        throw new Error(`Plugin ${manifest.id} is blacklisted`)
      }

      // 检查白名单
      if (this.options.whitelist?.length && !this.options.whitelist.includes(manifest.id)) {
        throw new Error(`Plugin ${manifest.id} is not in whitelist`)
      }

      // 创建插件实例
      const plugin: Plugin = {
        manifest,
        install: pluginModule.default || pluginModule.install,
        onInit: pluginModule.onInit,
        onActivate: pluginModule.onActivate,
        onDeactivate: pluginModule.onDeactivate,
        onUninstall: pluginModule.onUninstall,
        onUpdate: pluginModule.onUpdate,
      }

      // 创建插件信息
      const pluginInfo: PluginInfo = {
        manifest,
        status: PluginStatus.Installed,
        config: { enabled: true },
      }

      // 保存插件
      this.plugins.set(manifest.id, plugin)
      this.pluginInfos.set(manifest.id, pluginInfo)

      // 初始化插件
      if (plugin.onInit) {
        await plugin.onInit()
      }

      // 安装插件
      const api = this.createPluginAPI(manifest.id)
      plugin.install(api)

      // 激活插件
      await this.activatePlugin(manifest.id)

      this.emit('plugin:loaded', manifest.id, plugin)
      console.log(`Plugin ${manifest.id} loaded successfully`)
    } catch (error) {
      console.error(`Failed to load plugin ${manifest.id}:`, error)

      // 更新插件状态为错误
      const pluginInfo = this.pluginInfos.get(manifest.id)
      if (pluginInfo) {
        pluginInfo.status = PluginStatus.Error
        pluginInfo.error = error as Error
      }

      throw error
    }
  }

  /**
   * 卸载插件
   */
  async unloadPlugin(pluginId: string): Promise<void> {
    try {
      const plugin = this.plugins.get(pluginId)
      if (!plugin) {
        throw new Error(`Plugin ${pluginId} not found`)
      }

      // 停用插件
      await this.deactivatePlugin(pluginId)

      // 卸载插件
      if (plugin.onUninstall) {
        await plugin.onUninstall()
      }

      // 清理插件资源
      this.cleanupPluginResources(pluginId)

      // 移除插件
      this.plugins.delete(pluginId)
      this.pluginInfos.delete(pluginId)

      this.emit('plugin:unloaded', pluginId)
      console.log(`Plugin ${pluginId} unloaded successfully`)
    } catch (error) {
      console.error(`Failed to unload plugin ${pluginId}:`, error)
      throw error
    }
  }

  /**
   * 激活插件
   */
  async activatePlugin(pluginId: string): Promise<void> {
    try {
      const plugin = this.plugins.get(pluginId)
      const pluginInfo = this.pluginInfos.get(pluginId)

      if (!plugin || !pluginInfo) {
        throw new Error(`Plugin ${pluginId} not found`)
      }

      if (pluginInfo.status === PluginStatus.Activated) {
        return
      }

      if (plugin.onActivate) {
        await plugin.onActivate()
      }

      pluginInfo.status = PluginStatus.Activated
      this.emit('plugin:activated', pluginId)
      console.log(`Plugin ${pluginId} activated`)
    } catch (error) {
      console.error(`Failed to activate plugin ${pluginId}:`, error)
      throw error
    }
  }

  /**
   * 停用插件
   */
  async deactivatePlugin(pluginId: string): Promise<void> {
    try {
      const plugin = this.plugins.get(pluginId)
      const pluginInfo = this.pluginInfos.get(pluginId)

      if (!plugin || !pluginInfo) {
        throw new Error(`Plugin ${pluginId} not found`)
      }

      if (pluginInfo.status === PluginStatus.Deactivated) {
        return
      }

      if (plugin.onDeactivate) {
        await plugin.onDeactivate()
      }

      pluginInfo.status = PluginStatus.Deactivated
      this.emit('plugin:deactivated', pluginId)
      console.log(`Plugin ${pluginId} deactivated`)
    } catch (error) {
      console.error(`Failed to deactivate plugin ${pluginId}:`, error)
      throw error
    }
  }

  /**
   * 清理插件资源
   */
  private cleanupPluginResources(pluginId: string): void {
    // 清理路由
    const routeKeys = Array.from(this.routes.keys()).filter((key) => key.startsWith(`${pluginId}:`))
    routeKeys.forEach((key) => this.routes.delete(key))

    // 清理菜单
    const menuKeys = Array.from(this.menuItems.keys()).filter((key) =>
      key.startsWith(`${pluginId}:`)
    )
    menuKeys.forEach((key) => this.menuItems.delete(key))

    // 清理组件
    const componentKeys = Array.from(this.components.keys()).filter((key) =>
      key.startsWith(`${pluginId}:`)
    )
    componentKeys.forEach((key) => this.components.delete(key))

    // 清理服务
    const serviceKeys = Array.from(this.services.keys()).filter((key) =>
      key.startsWith(`${pluginId}:`)
    )
    serviceKeys.forEach((key) => this.services.delete(key))

    // 清理配置
    const configKeys = Array.from(this.configs.keys()).filter((key) =>
      key.startsWith(`${pluginId}:`)
    )
    configKeys.forEach((key) => this.configs.delete(key))

    // 清理存储
    const storageKeys = Array.from(this.storage.keys()).filter((key) =>
      key.startsWith(`${pluginId}:`)
    )
    storageKeys.forEach((key) => this.storage.delete(key))
  }

  /**
   * 获取所有插件信息
   */
  getPlugins(): PluginInfo[] {
    return Array.from(this.pluginInfos.values())
  }

  /**
   * 获取插件信息
   */
  getPlugin(pluginId: string): PluginInfo | undefined {
    return this.pluginInfos.get(pluginId)
  }

  /**
   * 获取所有路由
   */
  getRoutes(): RouteObject[] {
    return Array.from(this.routes.values())
  }

  /**
   * 获取所有菜单项
   */
  getMenuItems(): PluginMenuItem[] {
    return Array.from(this.menuItems.values())
  }

  /**
   * 获取所有组件
   */
  getComponents(): Map<string, React.ComponentType> {
    return new Map(this.components)
  }

  /**
   * 调用Hook
   */
  callHook(name: string, ...args: any[]): any[] {
    const hooks = this.hooks.get(name) || []
    return hooks.map((hook) => {
      try {
        return hook(...args)
      } catch (error) {
        console.error(`Hook ${name} error:`, error)
        return null
      }
    })
  }
}

// 全局插件管理器实例
export const pluginManager = new PluginManager()
