import { useState, useEffect } from 'react'
import { toast } from 'sonner'
import type { InstalledPlugin } from '../types'
import { PluginStatus } from '../types'
import { getInstalledPlugins } from '../api'
import { enablePlugin } from '../api'
import { disablePlugin } from '../api'

interface PluginStats {
  total: number
  active: number
  inactive: number
  error: number
}

export function useInstalledPlugins() {
  const [plugins, setPlugins] = useState<InstalledPlugin[]>([])
  const [loading, setLoading] = useState(false)
  const [activating, setActivating] = useState(false)
  const [deactivating, setDeactivating] = useState(false)
  const [uninstalling, setUninstalling] = useState(false)

  // 计算统计信息
  const safePlugins = Array.isArray(plugins) ? plugins : []
  const stats: PluginStats = {
    total: safePlugins.length,
    active: safePlugins.filter((p) => p.status === PluginStatus.Active).length,
    inactive: safePlugins.filter((p) => p.status === PluginStatus.Inactive).length,
    error: safePlugins.filter((p) => p.status === PluginStatus.Error).length,
  }

  // 获取已安装插件列表
  const fetchPlugins = async () => {
    setLoading(true)
    try {
      const response = await getInstalledPlugins()
      setPlugins(response || [])
    } catch (error: any) {
      console.error('获取插件列表失败:', error)
      toast.error('获取插件列表失败')
    } finally {
      setLoading(false)
    }
  }

  // 激活插件
  const activatePlugin = async (pluginId: string) => {
    setActivating(true)
    try {
      await enablePlugin(pluginId)

      // 更新本地状态
      setPlugins((prev) =>
        prev.map((plugin) =>
          plugin.id === pluginId
            ? {
                ...plugin,
                status: PluginStatus.Active,
                lastActiveDate: new Date().toISOString(),
              }
            : plugin
        )
      )

      toast.success('插件激活成功')
    } catch (error: any) {
      const errorMessage = error.response?.data?.message || error.message || '激活失败'
      toast.error(errorMessage)
    } finally {
      setActivating(false)
    }
  }

  // 停用插件
  const deactivatePlugin = async (pluginId: string) => {
    setDeactivating(true)
    try {
      await disablePlugin(pluginId)

      // 更新本地状态
      setPlugins((prev) =>
        prev.map((plugin) =>
          plugin.id === pluginId ? { ...plugin, status: PluginStatus.Inactive } : plugin
        )
      )

      toast.success('插件停用成功')
    } catch (error: any) {
      const errorMessage = error.response?.data?.message || error.message || '停用失败'
      toast.error(errorMessage)
    } finally {
      setDeactivating(false)
    }
  }

  // 卸载插件
  const uninstallPlugin = async (pluginId: string) => {
    setUninstalling(true)
    try {
      await uninstallPlugin(pluginId)

      // 从本地状态中移除
      setPlugins((prev) => prev.filter((plugin) => plugin.id !== pluginId))

      toast.success('插件卸载成功')
    } catch (error: any) {
      const errorMessage = error.response?.data?.message || error.message || '卸载失败'
      toast.error(errorMessage)
    } finally {
      setUninstalling(false)
    }
  }

  // 刷新插件列表
  const refreshPlugins = async () => {
    await fetchPlugins()
  }

  // 初始化加载
  useEffect(() => {
    fetchPlugins()
  }, [])

  return {
    plugins,
    loading,
    stats,
    activating,
    deactivating,
    uninstalling,
    activatePlugin,
    deactivatePlugin,
    uninstallPlugin,
    refreshPlugins,
  }
}
