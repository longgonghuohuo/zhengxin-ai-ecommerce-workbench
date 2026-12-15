import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  searchPlugins,
  getPluginDetail,
  getInstalledPlugins,
  getPluginStats,
  installPlugin,
  uninstallPlugin,
  enablePlugin,
  disablePlugin,
  updatePlugin,
  packagePlugin,
  parsePluginFile,
} from '../api'
import type {
  PluginSearchParams,
  PluginInstallRequest,
  PluginPackageRequest,
  PluginDetail,
} from '../types'

// 插件市场钩子
export function usePluginMarket() {
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useState<PluginSearchParams>({
    page: 1,
    pageSize: 12,
    sortBy: 'downloadCount',
    sortOrder: 'desc',
  })

  // 搜索插件
  const searchQuery = useQuery({
    queryKey: ['plugins', searchParams],
    queryFn: () => searchPlugins(searchParams),
    staleTime: 30000,
  })

  // 获取已安装插件
  const installedPluginsQuery = useQuery({
    queryKey: ['installed-plugins'],
    queryFn: () => getInstalledPlugins(),
    staleTime: 60000,
  })

  // 获取插件统计
  const statsQuery = useQuery({
    queryKey: ['plugin-stats'],
    queryFn: () => getPluginStats(),
    staleTime: 60000,
  })

  // 安装插件
  const installMutation = useMutation({
    mutationFn: installPlugin,
    onSuccess: (response) => {
      if (response?.success) {
        toast.success(response.message || '插件安装成功')
        // 刷新已安装插件列表
        queryClient.invalidateQueries({ queryKey: ['installed-plugins'] })
        queryClient.invalidateQueries({ queryKey: ['plugin-stats'] })
      } else {
        toast.error(response?.message || '插件安装失败')
      }
    },
    onError: (error: any) => {
      toast.error(error.message || '插件安装失败')
    },
  })

  // 卸载插件
  const uninstallMutation = useMutation({
    mutationFn: uninstallPlugin,
    onSuccess: () => {
      toast.success('插件卸载成功')
      queryClient.invalidateQueries({ queryKey: ['installed-plugins'] })
      queryClient.invalidateQueries({ queryKey: ['plugin-stats'] })
    },
    onError: (error: any) => {
      toast.error(error.message || '插件卸载失败')
    },
  })

  // 启用插件
  const enableMutation = useMutation({
    mutationFn: enablePlugin,
    onSuccess: () => {
      toast.success('插件启用成功')
      queryClient.invalidateQueries({ queryKey: ['installed-plugins'] })
    },
    onError: (error: any) => {
      toast.error(error.message || '插件启用失败')
    },
  })

  // 禁用插件
  const disableMutation = useMutation({
    mutationFn: disablePlugin,
    onSuccess: () => {
      toast.success('插件禁用成功')
      queryClient.invalidateQueries({ queryKey: ['installed-plugins'] })
    },
    onError: (error: any) => {
      toast.error(error.message || '插件禁用失败')
    },
  })

  // 更新插件
  const updateMutation = useMutation({
    mutationFn: updatePlugin,
    onSuccess: () => {
      toast.success('插件更新成功')
      queryClient.invalidateQueries({ queryKey: ['installed-plugins'] })
      queryClient.invalidateQueries({ queryKey: ['plugin-stats'] })
    },
    onError: (error: any) => {
      toast.error(error.message || '插件更新失败')
    },
  })

  // 打包插件
  const packageMutation = useMutation({
    mutationFn: packagePlugin,
    onSuccess: (response) => {
      if (response?.success) {
        toast.success(response.message || '插件打包成功')
      } else {
        toast.error(response?.message || '插件打包失败')
      }
    },
    onError: (error: any) => {
      toast.error(error.message || '插件打包失败')
    },
  })

  // 操作方法
  const handleSearch = (params: Partial<PluginSearchParams>) => {
    setSearchParams((prev) => ({ ...prev, ...params, page: 1 }))
  }

  const handleInstall = (request: PluginInstallRequest) => {
    installMutation.mutate(request)
  }

  const handleUninstall = (pluginId: string) => {
    uninstallMutation.mutate(pluginId)
  }

  const handleEnable = (pluginId: string) => {
    enableMutation.mutate(pluginId)
  }

  const handleDisable = (pluginId: string) => {
    disableMutation.mutate(pluginId)
  }

  const handleUpdate = (pluginId: string) => {
    updateMutation.mutate(pluginId)
  }

  const handlePackage = (request: PluginPackageRequest) => {
    packageMutation.mutate(request)
  }

  return {
    // 数据
    plugins: searchQuery.data || [],
    installedPlugins: installedPluginsQuery.data || [],
    stats: statsQuery.data,
    searchParams,

    // 加载状态
    loading: searchQuery.isLoading,
    installing: installMutation.isPending,
    uninstalling: uninstallMutation.isPending,
    enabling: enableMutation.isPending,
    disabling: disableMutation.isPending,
    updating: updateMutation.isPending,
    packaging: packageMutation.isPending,

    // 操作方法
    handleSearch,
    handleInstall,
    handleUninstall,
    handleEnable,
    handleDisable,
    handleUpdate,
    handlePackage,

    // 刷新方法
    refetch: searchQuery.refetch,
    refetchInstalled: installedPluginsQuery.refetch,
    refetchStats: statsQuery.refetch,
  }
}

// 插件详情钩子
export function usePluginDetail(pluginId: string | null) {
  return useQuery({
    queryKey: ['plugin-detail', pluginId],
    queryFn: () => (pluginId ? getPluginDetail(pluginId) : null),
    enabled: !!pluginId,
    staleTime: 300000, // 5分钟
  })
}

// 插件配置钩子
export function usePluginConfig() {
  const [config, setConfig] = useState<Record<string, any>>({})

  const updateConfig = (key: string, value: any) => {
    setConfig((prev) => ({ ...prev, [key]: value }))
  }

  const resetConfig = () => {
    setConfig({})
  }

  return {
    config,
    updateConfig,
    resetConfig,
  }
}

// 插件文件验证钩子
export function usePluginFileValidation() {
  const [validationResult, setValidationResult] = useState<{
    valid: boolean
    info?: any
    error?: string
  } | null>(null)

  const validateFile = async (file: File) => {
    const result = await parsePluginFile(file)
    setValidationResult(result)
    return result
  }

  const clearValidation = () => {
    setValidationResult(null)
  }

  return {
    validationResult,
    validateFile,
    clearValidation,
  }
}
