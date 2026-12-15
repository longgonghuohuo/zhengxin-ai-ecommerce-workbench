import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import { getErrorMessage } from '@/lib/http-error'
import {
  analyzeProduct,
  analyzeReference,
  batchGenerate,
  createStyleTable,
  deleteStyleTable,
  getStyleTableList,
  getStylePresetList,
  getTaskStatus,
} from '../api'
import type { StyleTableSearch } from '../types'

/** 身份与筛选一起进 key：切换组织/账号时不复用旧的私有数据。 */
const useStyleOwnerKey = () => {
  const userId = useAuthStore((s) => s.user?.ID ?? 0)
  const orgId = useAuthStore((s) => s.user?.org_id ?? 0)
  return [orgId, userId] as const
}

export const useStyleTables = (params: StyleTableSearch, enabled = true) => {
  const owner = useStyleOwnerKey()
  return useQuery({
    queryKey: ['style-clone', 'tables', ...owner, params],
    queryFn: () => getStyleTableList(params),
    enabled,
  })
}

export const useStylePresets = (enabled = true) => {
  const owner = useStyleOwnerKey()
  return useQuery({
    queryKey: ['style-clone', 'presets', ...owner],
    queryFn: getStylePresetList,
    enabled,
  })
}

export const useAnalyzeReference = () =>
  useMutation({
    mutationFn: analyzeReference,
    onError: (error: Error) => {
      console.warn('[style-clone] reference analysis failed:', error)
      toast.error(getErrorMessage(error, '拆解参考图失败'))
    },
  })

export const useAnalyzeProduct = () =>
  useMutation({
    mutationFn: analyzeProduct,
    onError: (error: Error) => {
      console.warn('[style-clone] product analysis failed:', error)
      toast.error(getErrorMessage(error, '识别产品失败'))
    },
  })

export const useCreateStyleTable = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: createStyleTable,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['style-clone', 'tables'] })
      toast.success('已存入风格库')
    },
    onError: (error: Error) => toast.error(error.message || '保存失败'),
  })
}

export const useDeleteStyleTable = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: deleteStyleTable,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['style-clone', 'tables'] })
      toast.success('已删除')
    },
    onError: (error: Error) => toast.error(error.message || '删除失败'),
  })
}

export const useBatchGenerate = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: batchGenerate,
    onSuccess: (data) => {
      // 出图是异步任务，结果落在 ai_image_gen 的生成历史里，顺手让那边的列表失效
      queryClient.invalidateQueries({ queryKey: ['ai-images'] })
      toast.success(`已下发 ${data.items.length} 版出图任务`)
    },
    onError: (error: Error) => toast.error(error.message || '出图下发失败'),
  })
}

/**
 * useTaskStatus 轮询本次下发的出图任务。
 *
 * 出图是异步的（gpt-image 单张 15~90 秒），不轮询的话用户只看到一句"已下发"，
 * 图生成完也无处可见。全部跑完（没有 pending/processing）就自动停止轮询，不空转。
 */
export const useTaskStatus = (taskIds: number[]) => {
  const owner = useStyleOwnerKey()
  return useQuery({
    queryKey: ['style-clone', 'task-status', ...owner, taskIds],
    queryFn: () => getTaskStatus(taskIds),
    enabled: taskIds.length > 0,
    refetchInterval: (query) => {
      const items = query.state.data?.items ?? []
      if (items.length === 0) return 3000
      const running = items.some((i) => i.status === 'pending' || i.status === 'processing')
      return running ? 3000 : false
    },
  })
}
