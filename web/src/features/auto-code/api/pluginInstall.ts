import service from '@/lib/axios'

/**
 * 插件安装请求
 */
export interface PluginInstallRequest {
  /** 插件文件 */
  file?: File
  /** 插件URL */
  url?: string
  /** 插件ID（市场安装） */
  pluginId?: string
  /** 安装选项 */
  options?: {
    autoActivate?: boolean
    force?: boolean
    skipDependencyCheck?: boolean
  }
}

/**
 * 插件安装响应
 */
export interface PluginInstallResponse {
  success: boolean
  message: string
  data?: Array<Record<string, unknown>>
  plugin?: {
    id: string
    name: string
    version: string
  }
  logs?: string[]
  downloadUrl?: string
}

/**
 * 已安装插件信息
 */
export interface InstalledPluginInfo {
  id: string
  name: string
  version: string
  description?: string
  author?: string
  status: 'active' | 'inactive' | 'error'
  installDate: string
  lastActiveDate?: string
  config?: Record<string, unknown>
  errorMessage?: string
}

/**
 * 插件统计信息
 */
export interface PluginStatsInfo {
  total: number
  active: number
  inactive: number
  error: number
}

/**
 * 插件安装 API
 */
export const pluginInstallApi = {
  /**
   * 安装插件（文件上传）
   */
  installFromFile: async (file: File): Promise<PluginInstallResponse> => {
    const formData = new FormData()
    formData.append('plug', file)

    const response = (await service.post('/autoCode/installPlugin', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    })) as PluginInstallResponse

    return {
      success: response.success ?? false,
      message: response.message || '安装完成',
      data: response.data,
      plugin: response.plugin,
      logs: response.logs || [],
    }
  },

  /**
   * 安装插件（URL下载）
   */
  installFromUrl: async (url: string): Promise<PluginInstallResponse> => {
    return service.post('/autoCode/installPluginFromURL', { url })
  },

  /**
   * 安装插件（市场安装）
   */
  installFromMarket: async (pluginId: string): Promise<PluginInstallResponse> => {
    throw new Error(`暂未实现插件市场安装: ${pluginId}`)
  },

  /**
   * 获取已安装插件列表
   */
  getInstalledPlugins: async (): Promise<InstalledPluginInfo[]> => {
    try {
      return await service.get('/plugin/installed')
    } catch (error) {
      console.error('获取已安装插件列表失败:', error)
      return []
    }
  },

  /**
   * 激活插件
   */
  activatePlugin: async (pluginId: string): Promise<{ success: boolean; message: string }> => {
    await service.post('/plugin/activate', { pluginId })
    return {
      success: true,
      message: '激活成功',
    }
  },

  /**
   * 停用插件
   */
  deactivatePlugin: async (pluginId: string): Promise<{ success: boolean; message: string }> => {
    await service.post('/plugin/deactivate', { pluginId })
    return {
      success: true,
      message: '停用成功',
    }
  },

  /**
   * 卸载插件
   */
  uninstallPlugin: async (pluginId: string): Promise<{ success: boolean; message: string }> => {
    await service.post('/plugin/uninstall', { pluginId })
    return {
      success: true,
      message: '卸载成功',
    }
  },

  /**
   * 获取插件统计信息
   */
  getPluginStats: async (): Promise<PluginStatsInfo> => {
    try {
      const plugins = await pluginInstallApi.getInstalledPlugins()
      return {
        total: plugins.length,
        active: plugins.filter((p: InstalledPluginInfo) => p.status === 'active').length,
        inactive: plugins.filter((p: InstalledPluginInfo) => p.status === 'inactive').length,
        error: plugins.filter((p: InstalledPluginInfo) => p.status === 'error').length,
      }
    } catch (error) {
      console.error('获取插件统计信息失败:', error)
      return { total: 0, active: 0, inactive: 0, error: 0 }
    }
  },

  /**
   * 打包插件
   */
  packagePlugin: async (
    pluginName: string
  ): Promise<{ success: boolean; message: string; downloadUrl?: string }> => {
    const response = (await service.post(
      `/autoCode/pubPlug?plugName=${encodeURIComponent(pluginName)}`
    )) as { downloadUrl?: string }
    return {
      success: true,
      message: '打包完成',
      downloadUrl: response.downloadUrl,
    }
  },

  /**
   * 初始化插件菜单
   */
  initPluginMenu: async (data: {
    plugName: string
    parentMenu: string
    menus: number[]
  }): Promise<{ success: boolean; message: string }> => {
    await service.post('/autoCode/initMenu', data)
    return {
      success: true,
      message: '菜单初始化完成',
    }
  },

  /**
   * 初始化插件API
   */
  initPluginApi: async (data: {
    plugName: string
    apis: number[]
  }): Promise<{ success: boolean; message: string }> => {
    await service.post('/autoCode/initAPI', data)
    return {
      success: true,
      message: 'API初始化完成',
    }
  },
}

/**
 * 插件安装工具函数
 */
export const pluginInstallUtils = {
  /**
   * 验证插件文件
   */
  validatePluginFile: (file: File): { valid: boolean; error?: string } => {
    if (!file) {
      return { valid: false, error: '请选择文件' }
    }

    if (!file.name.endsWith('.zip')) {
      return { valid: false, error: '只支持ZIP格式的插件文件' }
    }

    if (file.size > 100 * 1024 * 1024) {
      // 100MB
      return { valid: false, error: '文件大小不能超过100MB' }
    }

    return { valid: true }
  },

  /**
   * 验证插件URL
   */
  validatePluginUrl: (url: string): { valid: boolean; error?: string } => {
    if (!url) {
      return { valid: false, error: '请输入URL' }
    }

    try {
      new URL(url)
    } catch {
      return { valid: false, error: '请输入有效的URL' }
    }

    if (!url.endsWith('.zip') && !url.includes('github.com') && !url.includes('plugin')) {
      return { valid: false, error: '请输入有效的插件下载链接' }
    }

    return { valid: true }
  },

  /**
   * 格式化文件大小
   */
  formatFileSize: (bytes: number): string => {
    if (bytes === 0) return '0 B'

    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))

    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  },

  /**
   * 解析安装结果
   */
  parseInstallResult: (
    response: PluginInstallResponse
  ): {
    success: boolean
    message: string
    details: string[]
  } => {
    const details: string[] = []

    if (response.data && Array.isArray(response.data)) {
      response.data.forEach((item, index) => {
        const message = typeof item.msg === 'string' ? item.msg : '安装完成'
        details.push(`${index + 1}. ${message}`)
      })
    }

    if (response.logs && response.logs.length > 0) {
      details.push(...response.logs)
    }

    return {
      success: response.success,
      message: response.message,
      details,
    }
  },
}
