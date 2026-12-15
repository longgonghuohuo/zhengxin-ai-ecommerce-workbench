import { useState, useEffect, useRef } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  getServerState,
  getSystemConfig,
  setSystemConfig,
  reloadSystem,
  getSystemHealthLevel,
  validateSystemConfig,
} from '../api'
import type { SystemConfig, ServerState, SystemStats, HealthLevel } from '../types'

/**
 * 系统监控Hook
 */
export function useSystemMonitor() {
  const queryClient = useQueryClient()

  // 自动刷新状态
  const [autoRefresh, setAutoRefresh] = useState(true)
  const [refreshInterval, setRefreshInterval] = useState(10000) // 10秒
  const intervalRef = useRef<NodeJS.Timeout | null>(null)

  // 查询服务器状态
  const serverStateQuery = useQuery({
    queryKey: ['server-state'],
    queryFn: getServerState,
    staleTime: 5000, // 5秒内不重新请求
    refetchInterval: autoRefresh ? refreshInterval : false,
  })

  // 查询系统配置
  const systemConfigQuery = useQuery({
    queryKey: ['system-config'],
    queryFn: getSystemConfig,
    staleTime: 5 * 60 * 1000, // 5分钟内不重新请求
  })

  // 更新系统配置
  const updateConfigMutation = useMutation({
    mutationFn: setSystemConfig,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['system-config'] })
      toast.success('系统配置更新成功')
    },
    onError: (error: any) => {
      toast.error(error.message || '系统配置更新失败')
    },
  })

  // 重载系统
  const reloadSystemMutation = useMutation({
    mutationFn: reloadSystem,
    onSuccess: () => {
      toast.success('系统重载成功')
      // 重载后刷新配置
      queryClient.invalidateQueries({ queryKey: ['system-config'] })
    },
    onError: (error: any) => {
      toast.error(error.message || '系统重载失败')
    },
  })

  // 手动刷新服务器状态
  const refreshServerState = () => {
    serverStateQuery.refetch()
  }

  // 切换自动刷新
  const toggleAutoRefresh = (enabled: boolean) => {
    setAutoRefresh(enabled)
  }

  // 更新刷新间隔
  const updateRefreshInterval = (interval: number) => {
    setRefreshInterval(interval)
  }

  // 更新系统配置
  const handleUpdateConfig = (config: SystemConfig) => {
    const validation = validateSystemConfig(config)
    if (!validation.valid) {
      toast.error(`配置验证失败：${validation.errors.join(', ')}`)
      return
    }

    updateConfigMutation.mutate({ config })
  }

  // 重载系统
  const handleReloadSystem = () => {
    reloadSystemMutation.mutate({})
  }

  return {
    // 数据
    serverState: serverStateQuery.data?.server || null,
    systemConfig: systemConfigQuery.data || null,

    // 状态
    loading: serverStateQuery.isLoading,
    configLoading: systemConfigQuery.isLoading,
    updating: updateConfigMutation.isPending,
    reloading: reloadSystemMutation.isPending,

    // 自动刷新
    autoRefresh,
    refreshInterval,

    // 操作方法
    refreshServerState,
    toggleAutoRefresh,
    updateRefreshInterval,
    handleUpdateConfig,
    handleReloadSystem,

    // 刷新方法
    refetchServerState: serverStateQuery.refetch,
    refetchSystemConfig: systemConfigQuery.refetch,
  }
}

/**
 * 系统状态统计Hook
 */
export function useSystemStats(serverState: ServerState | null): SystemStats {
  const [stats, setStats] = useState<SystemStats>({
    cpuUsage: 0,
    ramUsage: 0,
    diskUsage: 0,
    healthLevel: 'good' as HealthLevel,
  })

  useEffect(() => {
    if (!serverState) return

    // 计算平均CPU使用率
    const avgCpuUsage =
      serverState.cpu.cpus.reduce((sum, usage) => sum + usage, 0) / serverState.cpu.cpus.length

    // 计算平均磁盘使用率
    const avgDiskUsage =
      serverState.disk && serverState.disk.length > 0
        ? serverState.disk.reduce((sum, disk) => sum + disk.usedPercent, 0) / serverState.disk.length
        : 0

    const newStats: SystemStats = {
      cpuUsage: avgCpuUsage,
      ramUsage: serverState.ram.usedPercent,
      diskUsage: avgDiskUsage,
      healthLevel: getSystemHealthLevel(avgCpuUsage, serverState.ram.usedPercent, avgDiskUsage),
    }

    setStats(newStats)
  }, [serverState])

  return stats
}

/**
 * 系统配置表单Hook
 */
export function useSystemConfigForm() {
  // 这个Hook可以在将来扩展，用于处理系统配置表单的状态管理
  return {}
}
