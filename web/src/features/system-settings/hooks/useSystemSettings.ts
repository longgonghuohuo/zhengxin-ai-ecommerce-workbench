/**
 * 系统设置模块自定义hooks
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { getSystemConfig, setSystemConfig, reloadSystem, testEmail, generateUUID } from '../api'
import type { SystemConfig } from '../types'

/**
 * 系统配置管理Hook
 */
export function useSystemConfig() {
  const queryClient = useQueryClient()

  // 获取系统配置
  const {
    data: config,
    isLoading,
    error,
    refetch,
  } = useQuery({
    queryKey: ['systemConfig'],
    queryFn: getSystemConfig,
    staleTime: 5 * 60 * 1000, // 5分钟
  })

  // 更新系统配置
  const updateMutation = useMutation({
    mutationFn: setSystemConfig,
    onSuccess: () => {
      toast.success('配置保存成功')
      queryClient.invalidateQueries({ queryKey: ['systemConfig'] })
    },
    onError: (error: Error) => {
      toast.error(`配置保存失败: ${error.message}`)
    },
  })

  // 重载系统
  const reloadMutation = useMutation({
    mutationFn: reloadSystem,
    onSuccess: () => {
      toast.success('系统重载成功')
    },
    onError: (error: Error) => {
      toast.error(`系统重载失败: ${error.message}`)
    },
  })

  // 测试邮件
  const testEmailMutation = useMutation({
    mutationFn: testEmail,
    onSuccess: () => {
      toast.success('测试邮件发送成功')
    },
    onError: (error: Error) => {
      toast.error(`测试邮件发送失败: ${error.message}`)
    },
  })

  return {
    config,
    isLoading,
    error,
    refetch,
    updateConfig: updateMutation.mutate,
    reloadSystem: reloadMutation.mutate,
    testEmail: testEmailMutation.mutate,
    isUpdating: updateMutation.isPending,
    isReloading: reloadMutation.isPending,
    isTesting: testEmailMutation.isPending,
    generateUUID,
  }
}
