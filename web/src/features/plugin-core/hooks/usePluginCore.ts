/**
 * 插件核心模块自定义hooks
 */

import { useState, useEffect, useCallback, useRef } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { PluginManager } from '../PluginManager'
import { pluginCoreAPI } from '../api'
import type {
  Plugin,
  PluginManagerOptions,
  PluginInstallOptions,
  PluginManagerState,
  PluginStatus,
} from '../types'

/**
 * 插件管理器实例
 */
let pluginManagerInstance: PluginManager | null = null

/**
 * 获取插件管理器实例
 */
function getPluginManager(options?: PluginManagerOptions): PluginManager {
  if (!pluginManagerInstance) {
    pluginManagerInstance = new PluginManager(options)
  }
  return pluginManagerInstance
}

/**
 * 插件核心管理Hook
 */
export function usePluginCore(options?: PluginManagerOptions) {
  const [manager] = useState(() => getPluginManager(options))
  const [state, setState] = useState<PluginManagerState>(manager.getState())
  const queryClient = useQueryClient()

  // 监听管理器状态变化
  useEffect(() => {
    const eventBus = manager.getEventBus()

    const updateState = () => {
      setState(manager.getState())
    }

    // 监听各种插件事件
    const events = [
      'plugin:installed',
      'plugin:uninstalled',
      'plugin:activated',
      'plugin:deactivated',
      'plugin:updated',
      'plugin:error',
    ]

    events.forEach((event) => {
      eventBus.on(event, updateState)
    })

    return () => {
      events.forEach((event) => {
        eventBus.off(event, updateState)
      })
    }
  }, [manager])

  // 安装插件
  const installPlugin = useCallback(
    async (source: File | string | Blob, options?: PluginInstallOptions) => {
      try {
        const plugin = await manager.installPlugin(source, options)
        toast.success(`插件 ${plugin.manifest.name} 安装成功`)
        queryClient.invalidateQueries({ queryKey: ['plugins'] })
        return plugin
      } catch (error) {
        const message = error instanceof Error ? error.message : '安装失败'
        toast.error(`插件安装失败: ${message}`)
        throw error
      }
    },
    [manager, queryClient]
  )

  // 卸载插件
  const uninstallPlugin = useCallback(
    async (pluginId: string) => {
      try {
        await manager.uninstallPlugin(pluginId)
        toast.success('插件卸载成功')
        queryClient.invalidateQueries({ queryKey: ['plugins'] })
      } catch (error) {
        const message = error instanceof Error ? error.message : '卸载失败'
        toast.error(`插件卸载失败: ${message}`)
        throw error
      }
    },
    [manager, queryClient]
  )

  // 激活插件
  const activatePlugin = useCallback(
    async (pluginId: string) => {
      try {
        await manager.activatePlugin(pluginId)
        toast.success('插件激活成功')
        queryClient.invalidateQueries({ queryKey: ['plugins'] })
      } catch (error) {
        const message = error instanceof Error ? error.message : '激活失败'
        toast.error(`插件激活失败: ${message}`)
        throw error
      }
    },
    [manager, queryClient]
  )

  // 停用插件
  const deactivatePlugin = useCallback(
    async (pluginId: string) => {
      try {
        await manager.deactivatePlugin(pluginId)
        toast.success('插件停用成功')
        queryClient.invalidateQueries({ queryKey: ['plugins'] })
      } catch (error) {
        const message = error instanceof Error ? error.message : '停用失败'
        toast.error(`插件停用失败: ${message}`)
        throw error
      }
    },
    [manager, queryClient]
  )

  // 更新插件
  const updatePlugin = useCallback(
    async (pluginId: string, source: File | string | Blob) => {
      try {
        const plugin = await manager.updatePlugin(pluginId, source)
        toast.success(`插件 ${plugin.manifest.name} 更新成功`)
        queryClient.invalidateQueries({ queryKey: ['plugins'] })
        return plugin
      } catch (error) {
        const message = error instanceof Error ? error.message : '更新失败'
        toast.error(`插件更新失败: ${message}`)
        throw error
      }
    },
    [manager, queryClient]
  )

  return {
    // 状态
    state,
    plugins: state.plugins,
    activePlugins: state.activePlugins,
    registry: state.registry,
    status: state.status,
    error: state.error,

    // 方法
    installPlugin,
    uninstallPlugin,
    activatePlugin,
    deactivatePlugin,
    updatePlugin,
    getPlugin: manager.getPlugin.bind(manager),
    getAllPlugins: manager.getAllPlugins.bind(manager),
    getActivePlugins: manager.getActivePlugins.bind(manager),

    // 管理器实例
    manager,
  }
}

/**
 * 插件列表Hook
 */
export function usePluginList() {
  const {
    data: plugins = [],
    isLoading,
    error,
    refetch,
  } = useQuery({
    queryKey: ['plugins', 'installed'],
    queryFn: async () => {
      const response = await pluginCoreAPI.getInstalledPlugins()
      return response.list || (response as any).plugins || []
    },
    staleTime: 5 * 60 * 1000, // 5分钟
  })

  return {
    plugins,
    isLoading,
    error,
    refetch,
  }
}

/**
 * 插件详情Hook
 */
export function usePluginDetail(pluginId: string) {
  const {
    data: plugin,
    isLoading,
    error,
    refetch,
  } = useQuery({
    queryKey: ['plugins', pluginId],
    queryFn: () => pluginCoreAPI.getPluginDetail(pluginId),
    enabled: !!pluginId,
    staleTime: 2 * 60 * 1000, // 2分钟
  })

  return {
    plugin,
    isLoading,
    error,
    refetch,
  }
}

/**
 * 插件操作Hook
 */
export function usePluginActions() {
  const queryClient = useQueryClient()

  // 安装插件
  const installMutation = useMutation({
    mutationFn: pluginCoreAPI.installPlugin,
    onSuccess: (plugin) => {
      toast.success(`插件 ${plugin.manifest.name} 安装成功`)
      queryClient.invalidateQueries({ queryKey: ['plugins'] })
    },
    onError: (error: Error) => {
      toast.error(`插件安装失败: ${error.message}`)
    },
  })

  // 卸载插件
  const uninstallMutation = useMutation({
    mutationFn: pluginCoreAPI.uninstallPlugin,
    onSuccess: () => {
      toast.success('插件卸载成功')
      queryClient.invalidateQueries({ queryKey: ['plugins'] })
    },
    onError: (error: Error) => {
      toast.error(`插件卸载失败: ${error.message}`)
    },
  })

  // 激活插件
  const activateMutation = useMutation({
    mutationFn: pluginCoreAPI.activatePlugin,
    onSuccess: () => {
      toast.success('插件激活成功')
      queryClient.invalidateQueries({ queryKey: ['plugins'] })
    },
    onError: (error: Error) => {
      toast.error(`插件激活失败: ${error.message}`)
    },
  })

  // 停用插件
  const deactivateMutation = useMutation({
    mutationFn: pluginCoreAPI.deactivatePlugin,
    onSuccess: () => {
      toast.success('插件停用成功')
      queryClient.invalidateQueries({ queryKey: ['plugins'] })
    },
    onError: (error: Error) => {
      toast.error(`插件停用失败: ${error.message}`)
    },
  })

  // 更新插件
  const updateMutation = useMutation({
    mutationFn: ({ pluginId, file }: { pluginId: string; file: File }) =>
      pluginCoreAPI.updatePlugin(pluginId, file),
    onSuccess: (plugin) => {
      toast.success(`插件 ${plugin.manifest.name} 更新成功`)
      queryClient.invalidateQueries({ queryKey: ['plugins'] })
    },
    onError: (error: Error) => {
      toast.error(`插件更新失败: ${error.message}`)
    },
  })

  return {
    install: installMutation.mutate,
    uninstall: uninstallMutation.mutate,
    activate: activateMutation.mutate,
    deactivate: deactivateMutation.mutate,
    update: updateMutation.mutate,

    isInstalling: installMutation.isPending,
    isUninstalling: uninstallMutation.isPending,
    isActivating: activateMutation.isPending,
    isDeactivating: deactivateMutation.isPending,
    isUpdating: updateMutation.isPending,
  }
}

/**
 * 插件配置Hook
 */
export function usePluginConfig(pluginId: string) {
  const {
    data: config,
    isLoading,
    error,
    refetch,
  } = useQuery({
    queryKey: ['plugins', pluginId, 'config'],
    queryFn: () => pluginCoreAPI.getPluginConfig(pluginId),
    enabled: !!pluginId,
    staleTime: 5 * 60 * 1000, // 5分钟
  })

  const updateMutation = useMutation({
    mutationFn: (newConfig: Record<string, any>) =>
      pluginCoreAPI.updatePluginConfig(pluginId, { config: newConfig }),
    onSuccess: () => {
      toast.success('插件配置更新成功')
      refetch()
    },
    onError: (error: Error) => {
      toast.error(`配置更新失败: ${error.message}`)
    },
  })

  return {
    config,
    isLoading,
    error,
    updateConfig: updateMutation.mutate,
    isUpdating: updateMutation.isPending,
    refetch,
  }
}

/**
 * 插件状态监控Hook
 */
export function usePluginStatus(pluginId: string, interval = 30000) {
  const {
    data: status,
    isLoading,
    error,
  } = useQuery({
    queryKey: ['plugins', pluginId, 'status'],
    queryFn: () => pluginCoreAPI.getPluginStatus(pluginId),
    enabled: !!pluginId,
    refetchInterval: interval,
    staleTime: interval / 2,
  })

  return {
    status,
    isLoading,
    error,
  }
}

/**
 * 插件统计Hook
 */
export function usePluginStats() {
  const {
    data: stats,
    isLoading,
    error,
    refetch,
  } = useQuery({
    queryKey: ['plugins', 'stats'],
    queryFn: pluginCoreAPI.getPluginStats,
    staleTime: 60 * 1000, // 1分钟
    refetchInterval: 60 * 1000, // 每分钟刷新
  })

  return {
    stats,
    isLoading,
    error,
    refetch,
  }
}

/**
 * 插件验证Hook
 */
export function usePluginValidator() {
  const [validationResult, setValidationResult] = useState<{
    valid: boolean
    manifest?: any
    errors?: string[]
  } | null>(null)

  const validateMutation = useMutation({
    mutationFn: pluginCoreAPI.validatePlugin,
    onSuccess: (result: any) => {
      setValidationResult(result)
      if (result.valid) {
        toast.success('插件验证通过')
      } else {
        toast.error('插件验证失败')
      }
    },
    onError: (error: Error) => {
      toast.error(`插件验证失败: ${error.message}`)
      setValidationResult({
        valid: false,
        errors: [error.message],
      })
    },
  })

  const clearValidation = useCallback(() => {
    setValidationResult(null)
  }, [])

  return {
    validate: validateMutation.mutate,
    validationResult,
    isValidating: validateMutation.isPending,
    clearValidation,
  }
}

/**
 * 插件事件监听Hook
 */
export function usePluginEvents() {
  const [events, setEvents] = useState<any[]>([])
  const managerRef = useRef<PluginManager | null>(null)

  useEffect(() => {
    if (!managerRef.current) {
      managerRef.current = getPluginManager()
    }

    const eventBus = managerRef.current.getEventBus()

    const handleEvent = (data: any, event: any) => {
      setEvents((prev) => [
        ...prev.slice(-99),
        {
          // 保留最近100个事件
          ...event,
          data,
          timestamp: Date.now(),
        },
      ])
    }

    // 监听所有插件事件
    const eventTypes = [
      'plugin:installed',
      'plugin:uninstalled',
      'plugin:activated',
      'plugin:deactivated',
      'plugin:updated',
      'plugin:error',
      'plugin:loaded',
      'plugin:unloaded',
    ]

    eventTypes.forEach((eventType) => {
      eventBus.on(eventType, handleEvent)
    })

    return () => {
      eventTypes.forEach((eventType) => {
        eventBus.off(eventType, handleEvent)
      })
    }
  }, [])

  const clearEvents = useCallback(() => {
    setEvents([])
  }, [])

  return {
    events,
    clearEvents,
  }
}
