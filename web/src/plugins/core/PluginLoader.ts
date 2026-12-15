import type { PluginManifest } from './types'
import { pluginManager } from './PluginManager'

/**
 * 插件加载器
 * 负责从不同来源加载插件
 */
export class PluginLoader {
  /**
   * 从URL加载插件
   */
  static async loadFromUrl(url: string): Promise<void> {
    try {
      // 动态导入插件模块
      const pluginModule = await import(/* @vite-ignore */ url)

      // 获取插件清单
      const manifest: PluginManifest = pluginModule.manifest || pluginModule.default?.manifest

      if (!manifest) {
        throw new Error('Plugin manifest not found')
      }

      // 加载插件
      await pluginManager.loadPlugin(manifest, pluginModule)
    } catch (error) {
      console.error(`Failed to load plugin from URL ${url}:`, error)
      throw error
    }
  }

  /**
   * 从本地文件加载插件
   */
  static async loadFromFile(file: File): Promise<void> {
    try {
      // 读取文件内容
      const content = await file.text()

      // 创建临时URL
      const blob = new Blob([content], { type: 'application/javascript' })
      const url = URL.createObjectURL(blob)

      try {
        // 动态导入插件模块
        const pluginModule = await import(/* @vite-ignore */ url)

        // 获取插件清单
        const manifest: PluginManifest = pluginModule.manifest || pluginModule.default?.manifest

        if (!manifest) {
          throw new Error('Plugin manifest not found')
        }

        // 加载插件
        await pluginManager.loadPlugin(manifest, pluginModule)
      } finally {
        // 清理临时URL
        URL.revokeObjectURL(url)
      }
    } catch (error) {
      console.error(`Failed to load plugin from file ${file.name}:`, error)
      throw error
    }
  }

  /**
   * 从插件目录加载所有插件
   */
  static async loadFromDirectory(pluginDir: string = '/plugins'): Promise<void> {
    try {
      // 使用Vite的glob导入功能
      const pluginModules = import.meta.glob(
        [
          '/src/plugins/**/*.ts',
          '!/src/plugins/**/*.test.ts',
          '!/src/plugins/**/*.spec.ts',
        ],
        { eager: false }
      )

      for (const [path, moduleLoader] of Object.entries(pluginModules)) {
        // 跳过核心文件
        if (path.includes('/core/')) {
          continue
        }

        // 跳过非插件文件（工具类、hooks、stores、组件等）
        if (this.shouldSkipFile(path)) {
          continue
        }

        try {
          const pluginModule = await moduleLoader()

          // 获取插件清单
          const manifest: PluginManifest =
            (pluginModule as any).manifest || (pluginModule as any).default?.manifest

          if (!manifest) {
            continue
          }

          // 加载插件
          await pluginManager.loadPlugin(manifest, pluginModule)
        } catch (error) {
          console.error(`Failed to load plugin from ${path}:`, error)
        }
      }
    } catch (error) {
      console.error(`Failed to load plugins from directory ${pluginDir}:`, error)
      throw error
    }
  }

  /**
   * 判断是否应该跳过某个文件
   */
  private static shouldSkipFile(path: string): boolean {
    const skipPatterns = [
      '/hooks/',
      '/stores/',
      '/utils/',
      '/components/',
      '/types/',
      '/constants/',
      '/services/',
      'index.ts',
      '.d.ts',
      '.test.ts',
      '.spec.ts',
      'mock',
      'Mock',
    ]

    return skipPatterns.some((pattern) => path.includes(pattern))
  }

  /**
   * 从配置加载插件
   */
  static async loadFromConfig(config: {
    plugins: Array<{ url?: string; path?: string; enabled?: boolean }>
  }): Promise<void> {
    for (const pluginConfig of config.plugins) {
      if (pluginConfig.enabled === false) {
        continue
      }

      try {
        if (pluginConfig.url) {
          await PluginLoader.loadFromUrl(pluginConfig.url)
        } else if (pluginConfig.path) {
          // 从相对路径加载
          const pluginModule = await import(/* @vite-ignore */ pluginConfig.path)
          const manifest: PluginManifest = pluginModule.manifest || pluginModule.default?.manifest

          if (manifest) {
            await pluginManager.loadPlugin(manifest, pluginModule)
          }
        }
      } catch (error) {
        console.error(`Failed to load plugin from config:`, pluginConfig, error)
      }
    }
  }

  /**
   * 自动加载插件
   */
  static async autoLoad(): Promise<void> {
    try {
      // 1. 从插件目录加载
      await PluginLoader.loadFromDirectory()

      // 2. 从配置文件加载（可选）
      // 注意：plugins.json 是可选的远程/动态插件入口。dev 环境下对不存在的
      // 静态文件 fetch 会被回退到 index.html，因此必须先校验响应状态与
      // content-type 是 JSON 再解析，避免把 HTML 当 JSON 解析而误报错误。
      try {
        const configResponse = await fetch('/plugins.json')
        const contentType = configResponse.headers.get('content-type') ?? ''
        if (configResponse.ok && contentType.includes('application/json')) {
          const config = await configResponse.json()
          await PluginLoader.loadFromConfig(config)
        }
        // 文件不存在（404）或非 JSON 时静默跳过，这是预期行为
      } catch (error) {
        // 仅在 config 存在但解析/加载失败时记录，便于排查真实问题
        console.warn('Failed to load plugins.json config:', error)
      }

      console.log('Plugin auto-loading completed')
    } catch (error) {
      console.error('Failed to auto-load plugins:', error)
    }
  }
}

// 导出便捷方法
export const loadPlugin = PluginLoader.loadFromUrl
export const loadPluginFromFile = PluginLoader.loadFromFile
export const autoLoadPlugins = PluginLoader.autoLoad
