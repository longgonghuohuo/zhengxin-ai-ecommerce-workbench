/**
 * 插件加载器
 * 负责插件的动态加载和模块解析
 */

import type { PluginManifest, PluginModule, Plugin, PluginLoaderOptions } from './types'
import { PluginStatus } from './types'

export class PluginLoader {
  private options: PluginLoaderOptions
  private loadedModules: Map<string, PluginModule> = new Map()
  private manifestCache: Map<string, PluginManifest> = new Map()

  constructor(options: PluginLoaderOptions = {}) {
    this.options = {
      pluginDir: '/plugins',
      autoLoad: false,
      devMode: false,
      sandbox: true,
      timeout: 30000,
      ...options,
    }
  }

  /**
   * 从URL加载插件
   */
  async loadFromURL(url: string): Promise<Plugin> {
    try {
      // 下载插件包
      const response = await fetch(url)
      if (!response.ok) {
        throw new Error(`Failed to download plugin from ${url}: ${response.statusText}`)
      }

      const blob = await response.blob()
      return this.loadFromBlob(blob, `plugin-${Date.now()}`)
    } catch (error) {
      throw new Error(`Failed to load plugin from URL: ${error}`)
    }
  }

  /**
   * 从文件加载插件
   */
  async loadFromFile(file: File): Promise<Plugin> {
    return this.loadFromBlob(file, file.name)
  }

  /**
   * 从Blob加载插件
   */
  async loadFromBlob(blob: Blob, filename: string): Promise<Plugin> {
    try {
      // 验证文件类型
      if (!this.isValidPluginFile(filename)) {
        throw new Error('Invalid plugin file format. Expected .zip or .tar.gz')
      }

      // 解压插件包
      const files = await this.extractPluginFiles(blob)

      // 查找并解析manifest
      const manifest = await this.parseManifest(files)

      // 验证插件
      this.validatePlugin(manifest)

      // 创建插件实例
      const plugin: Plugin = {
        manifest,
        status: PluginStatus.Installed,
        config: {
          enabled: false,
          settings: {},
          version: manifest.version,
          lastUpdated: new Date().toISOString(),
        },
        installedAt: new Date().toISOString(),
      }

      return plugin
    } catch (error) {
      throw new Error(`Failed to load plugin from file: ${error}`)
    }
  }

  /**
   * 从本地路径加载插件
   */
  async loadFromPath(path: string): Promise<Plugin> {
    try {
      // 加载manifest文件
      const manifestPath = `${path}/manifest.json`
      const manifest = await this.loadManifest(manifestPath)

      // 验证插件
      this.validatePlugin(manifest)

      // 创建插件实例
      const plugin: Plugin = {
        manifest,
        status: PluginStatus.Installed,
        config: {
          enabled: false,
          settings: {},
          version: manifest.version,
          lastUpdated: new Date().toISOString(),
        },
        installedAt: new Date().toISOString(),
      }

      return plugin
    } catch (error) {
      throw new Error(`Failed to load plugin from path: ${error}`)
    }
  }

  /**
   * 加载插件模块
   */
  async loadModule(plugin: Plugin): Promise<PluginModule> {
    const { manifest } = plugin

    // 检查缓存
    if (this.loadedModules.has(manifest.id)) {
      return this.loadedModules.get(manifest.id)!
    }

    try {
      // 构建模块路径
      const modulePath = this.resolveModulePath(manifest)

      // 动态导入模块
      const module = await this.importModule(modulePath)

      // 验证模块
      this.validateModule(module, manifest)

      // 缓存模块
      this.loadedModules.set(manifest.id, module)

      return module
    } catch (error) {
      throw new Error(`Failed to load module for plugin ${manifest.id}: ${error}`)
    }
  }

  /**
   * 卸载插件模块
   */
  unloadModule(pluginId: string): void {
    this.loadedModules.delete(pluginId)
  }

  /**
   * 清除所有缓存
   */
  clearCache(): void {
    this.loadedModules.clear()
    this.manifestCache.clear()
  }

  /**
   * 验证插件文件格式
   */
  private isValidPluginFile(filename: string): boolean {
    const validExtensions = ['.zip', '.tar.gz', '.tgz']
    return validExtensions.some((ext) => filename.toLowerCase().endsWith(ext))
  }

  /**
   * 解压插件文件
   */
  private async extractPluginFiles(blob: Blob): Promise<Map<string, Blob>> {
    // 这里应该实现实际的解压逻辑
    // 为了简化，我们假设这是一个简单的实现
    const files = new Map<string, Blob>()

    // 模拟解压过程
    // 实际实现需要使用 JSZip 或类似的库
    files.set('manifest.json', blob)

    return files
  }

  /**
   * 解析插件清单
   */
  private async parseManifest(files: Map<string, Blob>): Promise<PluginManifest> {
    const manifestBlob = files.get('manifest.json')
    if (!manifestBlob) {
      throw new Error('Plugin manifest not found')
    }

    const manifestText = await manifestBlob.text()
    const manifest = JSON.parse(manifestText) as PluginManifest

    // 缓存manifest
    this.manifestCache.set(manifest.id, manifest)

    return manifest
  }

  /**
   * 从路径加载manifest
   */
  private async loadManifest(path: string): Promise<PluginManifest> {
    try {
      const response = await fetch(path)
      if (!response.ok) {
        throw new Error(`Failed to load manifest: ${response.statusText}`)
      }

      const manifest = (await response.json()) as PluginManifest

      // 缓存manifest
      this.manifestCache.set(manifest.id, manifest)

      return manifest
    } catch (error) {
      throw new Error(`Failed to parse manifest: ${error}`)
    }
  }

  /**
   * 验证插件
   */
  private validatePlugin(manifest: PluginManifest): void {
    // 检查必需字段
    const requiredFields = ['id', 'name', 'version', 'description', 'author', 'main']
    for (const field of requiredFields) {
      if (!manifest[field as keyof PluginManifest]) {
        throw new Error(`Missing required field: ${field}`)
      }
    }

    // 验证版本格式
    if (!this.isValidVersion(manifest.version)) {
      throw new Error(`Invalid version format: ${manifest.version}`)
    }

    // 检查插件ID格式
    if (!this.isValidPluginId(manifest.id)) {
      throw new Error(`Invalid plugin ID format: ${manifest.id}`)
    }

    // 验证依赖
    if (manifest.dependencies) {
      for (const dep of manifest.dependencies) {
        if (!this.isValidVersion(dep.version)) {
          throw new Error(`Invalid dependency version: ${dep.id}@${dep.version}`)
        }
      }
    }
  }

  /**
   * 解析模块路径
   */
  private resolveModulePath(manifest: PluginManifest): string {
    const basePath = this.options.pluginDir || '/plugins'
    return `${basePath}/${manifest.id}/${manifest.main}`
  }

  /**
   * 动态导入模块
   */
  private async importModule(path: string): Promise<PluginModule> {
    try {
      // 使用动态导入
      const module = await import(/* @vite-ignore */ path)
      return module.default || module
    } catch (error) {
      throw new Error(`Failed to import module from ${path}: ${error}`)
    }
  }

  /**
   * 验证模块
   */
  private validateModule(module: any, manifest: PluginManifest): void {
    if (!module) {
      throw new Error('Plugin module is empty')
    }

    if (typeof module.install !== 'function') {
      throw new Error('Plugin module must export an install function')
    }

    // 验证manifest匹配
    if (module.manifest && module.manifest.id !== manifest.id) {
      throw new Error('Plugin module manifest ID does not match')
    }
  }

  /**
   * 验证版本格式
   */
  private isValidVersion(version: string): boolean {
    // 简单的语义版本验证
    const semverRegex = /^\d+\.\d+\.\d+(-[a-zA-Z0-9-]+)?(\+[a-zA-Z0-9-]+)?$/
    return semverRegex.test(version)
  }

  /**
   * 验证插件ID格式
   */
  private isValidPluginId(id: string): boolean {
    // 插件ID应该是有效的标识符
    const idRegex = /^[a-z][a-z0-9-]*[a-z0-9]$/
    return idRegex.test(id)
  }

  /**
   * 获取加载器选项
   */
  getOptions(): PluginLoaderOptions {
    return { ...this.options }
  }

  /**
   * 更新加载器选项
   */
  updateOptions(options: Partial<PluginLoaderOptions>): void {
    this.options = { ...this.options, ...options }
  }
}
