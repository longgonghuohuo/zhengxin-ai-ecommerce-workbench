/**
 * 插件管理器
 * 负责插件的生命周期管理、注册、激活、停用等
 */

import type {
  Plugin,
  PluginModule,
  PluginContext,
  PluginManagerOptions,
  PluginInstallOptions,
  PluginManagerState,
  PluginEventType,
} from './types'
import { PluginStatus } from './types'
import { EventBus } from './EventBus'
import { PluginLoader } from './PluginLoader'
import { PluginAPIImpl } from './PluginAPI'

export class PluginManager {
  private state: PluginManagerState
  private eventBus: EventBus
  private loader: PluginLoader
  private options: PluginManagerOptions
  private pluginAPIs: Map<string, PluginAPIImpl> = new Map()

  constructor(options: PluginManagerOptions = {}) {
    this.options = {
      autoLoad: true,
      devMode: false,
      sandbox: true,
      timeout: 30000,
      hotReload: false,
      enableCommunication: true,
      maxPlugins: 100,
      ...options,
    }

    this.eventBus = new EventBus()
    this.loader = new PluginLoader(this.options)

    this.state = {
      plugins: new Map(),
      activePlugins: new Set(),
      registry: {
        routes: new Map(),
        menuItems: new Map(),
        components: new Map(),
        services: new Map(),
        hooks: new Map(),
      },
      status: 'initializing',
    }

    this.initialize()
  }

  /**
   * 初始化插件管理器
   */
  private async initialize(): Promise<void> {
    try {
      // 设置事件监听
      this.setupEventListeners()

      // 自动加载插件
      if (this.options.autoLoad) {
        await this.loadInstalledPlugins()
      }

      this.state.status = 'ready'
      this.eventBus.emit('manager:ready')
    } catch (error) {
      this.state.status = 'error'
      this.state.error = error as Error
      this.eventBus.emit('manager:error', error)
    }
  }

  /**
   * 安装插件
   */
  async installPlugin(
    source: File | string | Blob,
    options: PluginInstallOptions = {}
  ): Promise<Plugin> {
    try {
      // 检查插件数量限制
      if (this.state.plugins.size >= this.options.maxPlugins!) {
        throw new Error(`Maximum number of plugins (${this.options.maxPlugins}) reached`)
      }

      let plugin: Plugin

      // 根据源类型加载插件
      if (source instanceof File) {
        plugin = await this.loader.loadFromFile(source)
      } else if (source instanceof Blob) {
        plugin = await this.loader.loadFromBlob(source, 'plugin.zip')
      } else if (typeof source === 'string') {
        if (source.startsWith('http')) {
          plugin = await this.loader.loadFromURL(source)
        } else {
          plugin = await this.loader.loadFromPath(source)
        }
      } else {
        throw new Error('Invalid plugin source')
      }

      // 检查插件是否已存在
      if (this.state.plugins.has(plugin.manifest.id)) {
        if (!options.force) {
          throw new Error(`Plugin ${plugin.manifest.id} already installed`)
        }
        // 强制安装时先卸载现有插件
        await this.uninstallPlugin(plugin.manifest.id)
      }

      // 检查依赖
      if (!options.skipDependencyCheck) {
        await this.checkDependencies(plugin)
      }

      // 加载插件模块
      const module = await this.loader.loadModule(plugin)
      plugin.module = module

      // 创建插件API
      const pluginAPI = new PluginAPIImpl(plugin.manifest.id, this.eventBus)
      this.pluginAPIs.set(plugin.manifest.id, pluginAPI)

      // 创建插件上下文
      const context: PluginContext = {
        api: pluginAPI,
        manifest: plugin.manifest,
        config: plugin.config,
        status: plugin.status,
      }
      plugin.context = context

      // 执行安装钩子
      if (module.onInstall) {
        await module.onInstall(context)
      }

      // 执行插件安装函数
      if (module.install) {
        await module.install(pluginAPI)
      }

      // 更新插件状态
      plugin.status = PluginStatus.Installed
      plugin.installedAt = new Date().toISOString()

      // 注册插件
      this.state.plugins.set(plugin.manifest.id, plugin)

      // 触发事件
      this.emitPluginEvent('plugin:installed', plugin)

      // 自动激活
      if (options.autoActivate) {
        await this.activatePlugin(plugin.manifest.id)
      }

      // 执行回调
      if (options.onInstalled) {
        options.onInstalled(plugin)
      }

      return plugin
    } catch (error) {
      if (options.onError) {
        options.onError(error as Error)
      }
      throw error
    }
  }

  /**
   * 卸载插件
   */
  async uninstallPlugin(pluginId: string): Promise<void> {
    const plugin = this.state.plugins.get(pluginId)
    if (!plugin) {
      throw new Error(`Plugin ${pluginId} not found`)
    }

    try {
      // 如果插件已激活，先停用
      if (plugin.status === PluginStatus.Activated) {
        await this.deactivatePlugin(pluginId)
      }

      // 执行卸载钩子
      if (plugin.module?.onUninstall && plugin.context) {
        await plugin.module.onUninstall(plugin.context)
      }

      // 执行插件卸载函数
      if (plugin.module?.uninstall && plugin.context) {
        await plugin.module.uninstall(plugin.context.api)
      }

      // 清理插件API
      const pluginAPI = this.pluginAPIs.get(pluginId)
      if (pluginAPI) {
        pluginAPI.cleanup()
        this.pluginAPIs.delete(pluginId)
      }

      // 卸载模块
      this.loader.unloadModule(pluginId)

      // 移除插件
      this.state.plugins.delete(pluginId)

      // 触发事件
      this.emitPluginEvent('plugin:uninstalled', plugin)
    } catch (error) {
      plugin.status = PluginStatus.Error
      plugin.error = error as Error
      throw error
    }
  }

  /**
   * 激活插件
   */
  async activatePlugin(pluginId: string): Promise<void> {
    const plugin = this.state.plugins.get(pluginId)
    if (!plugin) {
      throw new Error(`Plugin ${pluginId} not found`)
    }

    if (plugin.status !== PluginStatus.Installed && plugin.status !== PluginStatus.Deactivated) {
      throw new Error(`Plugin ${pluginId} cannot be activated (status: ${plugin.status})`)
    }

    try {
      plugin.status = PluginStatus.Loading

      // 确保模块已加载
      if (!plugin.module) {
        plugin.module = await this.loader.loadModule(plugin)
      }

      // 执行激活钩子
      if (plugin.module.onActivate && plugin.context) {
        await plugin.module.onActivate(plugin.context)
      }

      // 更新状态
      plugin.status = PluginStatus.Activated
      plugin.activatedAt = new Date().toISOString()
      plugin.config.enabled = true

      // 添加到激活列表
      this.state.activePlugins.add(pluginId)

      // 触发事件
      this.emitPluginEvent('plugin:activated', plugin)
    } catch (error) {
      plugin.status = PluginStatus.Error
      plugin.error = error as Error
      throw error
    }
  }

  /**
   * 停用插件
   */
  async deactivatePlugin(pluginId: string): Promise<void> {
    const plugin = this.state.plugins.get(pluginId)
    if (!plugin) {
      throw new Error(`Plugin ${pluginId} not found`)
    }

    if (plugin.status !== PluginStatus.Activated) {
      throw new Error(`Plugin ${pluginId} is not activated`)
    }

    try {
      // 执行停用钩子
      if (plugin.module?.onDeactivate && plugin.context) {
        await plugin.module.onDeactivate(plugin.context)
      }

      // 更新状态
      plugin.status = PluginStatus.Deactivated
      plugin.config.enabled = false

      // 从激活列表移除
      this.state.activePlugins.delete(pluginId)

      // 触发事件
      this.emitPluginEvent('plugin:deactivated', plugin)
    } catch (error) {
      plugin.status = PluginStatus.Error
      plugin.error = error as Error
      throw error
    }
  }

  /**
   * 更新插件
   */
  async updatePlugin(pluginId: string, source: File | string | Blob): Promise<Plugin> {
    const oldPlugin = this.state.plugins.get(pluginId)
    if (!oldPlugin) {
      throw new Error(`Plugin ${pluginId} not found`)
    }

    const oldVersion = oldPlugin.manifest.version

    try {
      // 安装新版本
      const newPlugin = await this.installPlugin(source, { force: true })

      // 执行更新钩子
      if (newPlugin.module?.onUpdate && newPlugin.context) {
        await newPlugin.module.onUpdate(newPlugin.context, oldVersion, newPlugin.manifest.version)
      }

      // 触发事件
      this.emitPluginEvent('plugin:updated', newPlugin)

      return newPlugin
    } catch (error) {
      // 更新失败时恢复旧版本
      if (oldPlugin.status === PluginStatus.Activated) {
        await this.activatePlugin(pluginId)
      }
      throw error
    }
  }

  /**
   * 获取插件
   */
  getPlugin(pluginId: string): Plugin | undefined {
    return this.state.plugins.get(pluginId)
  }

  /**
   * 获取所有插件
   */
  getAllPlugins(): Plugin[] {
    return Array.from(this.state.plugins.values())
  }

  /**
   * 获取激活的插件
   */
  getActivePlugins(): Plugin[] {
    return Array.from(this.state.activePlugins)
      .map((id) => this.state.plugins.get(id))
      .filter(Boolean) as Plugin[]
  }

  /**
   * 检查插件依赖
   */
  private async checkDependencies(plugin: Plugin): Promise<void> {
    if (!plugin.manifest.dependencies) return

    for (const dep of plugin.manifest.dependencies) {
      const depPlugin = this.state.plugins.get(dep.id)

      if (!depPlugin && !dep.optional) {
        throw new Error(`Required dependency ${dep.id} not found`)
      }

      if (depPlugin && !this.isVersionCompatible(depPlugin.manifest.version, dep.version)) {
        throw new Error(`Dependency ${dep.id} version mismatch`)
      }
    }
  }

  /**
   * 检查版本兼容性
   */
  private isVersionCompatible(installedVersion: string, requiredVersion: string): boolean {
    // 简单的版本比较，实际应该使用 semver 库
    return installedVersion === requiredVersion || requiredVersion === '*'
  }

  /**
   * 加载已安装的插件
   */
  private async loadInstalledPlugins(): Promise<void> {
    // 这里应该从持久化存储中加载已安装的插件
    // 为了简化，我们暂时跳过
  }

  /**
   * 设置事件监听
   */
  private setupEventListeners(): void {
    // 监听插件注册的路由、菜单等
    this.eventBus.on('plugin:route:registered', (data: any) => {
      this.state.registry.routes.set(`${data.pluginId}:${data.route.path}`, data.route)
    })

    this.eventBus.on('plugin:route:unregistered', (data: any) => {
      this.state.registry.routes.delete(`${data.pluginId}:${data.path}`)
    })

    this.eventBus.on('plugin:menu:registered', (data: any) => {
      this.state.registry.menuItems.set(`${data.pluginId}:${data.item.id}`, data.item)
    })

    this.eventBus.on('plugin:menu:unregistered', (data: any) => {
      this.state.registry.menuItems.delete(`${data.pluginId}:${data.id}`)
    })

    this.eventBus.on('plugin:component:registered', (data: any) => {
      this.state.registry.components.set(`${data.pluginId}:${data.component.name}`, data.component)
    })

    this.eventBus.on('plugin:component:unregistered', (data: any) => {
      this.state.registry.components.delete(`${data.pluginId}:${data.name}`)
    })

    this.eventBus.on('plugin:service:registered', (data: any) => {
      this.state.registry.services.set(`${data.pluginId}:${data.service.name}`, data.service)
    })

    this.eventBus.on('plugin:service:unregistered', (data: any) => {
      this.state.registry.services.delete(`${data.pluginId}:${data.name}`)
    })
  }

  /**
   * 触发插件事件
   */
  private emitPluginEvent(type: PluginEventType, plugin: Plugin): void {
    this.eventBus.emit(type, plugin, 'plugin-manager')
  }

  /**
   * 获取管理器状态
   */
  getState(): PluginManagerState {
    return { ...this.state }
  }

  /**
   * 获取事件总线
   */
  getEventBus(): EventBus {
    return this.eventBus
  }

  /**
   * 销毁插件管理器
   */
  async destroy(): Promise<void> {
    // 停用所有插件
    for (const pluginId of this.state.activePlugins) {
      try {
        await this.deactivatePlugin(pluginId)
      } catch (error) {
        console.error(`Error deactivating plugin ${pluginId}:`, error)
      }
    }

    // 清理资源
    this.pluginAPIs.clear()
    this.loader.clearCache()
    this.eventBus.destroy()
    this.state.plugins.clear()
    this.state.activePlugins.clear()
  }
}
