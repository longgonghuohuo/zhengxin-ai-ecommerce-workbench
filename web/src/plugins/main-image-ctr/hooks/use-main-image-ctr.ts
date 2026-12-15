import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createMainImageCTRGeneration,
  createMainImageCTRTask,
  deleteMainImageCTRTask,
  getMainImageCTRConfig,
  getMainImageCTRTaskDetail,
  getMainImageCTRTaskList,
  retryMainImageCTRGeneration,
  retryMainImageCTRTask,
} from '../api'
import type { MainImageCTRTaskListSearch } from '../types'
import { isTerminalStatus } from '../utils/main-image-ctr'

export const MAIN_IMAGE_CTR_QUERY_KEY = 'main-image-ctr'

const errorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[main-image-ctr] ${scope}:`, error)
  toast.error(errorMessage(error, fallback))
}

const useOrgId = () => useAuthStore((state) => state.user?.org_id ?? null)

export const useMainImageCTRConfig = () =>
  useQuery({
    queryKey: [MAIN_IMAGE_CTR_QUERY_KEY, 'config'],
    queryFn: getMainImageCTRConfig,
    staleTime: 5 * 60_000,
  })

export const useMainImageCTRTask = (id: number | null) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [MAIN_IMAGE_CTR_QUERY_KEY, orgId, 'detail', id],
    queryFn: () => getMainImageCTRTaskDetail(id as number),
    enabled: id !== null && orgId !== null,
    refetchInterval: (query) => {
      const detail = query.state.data
      if (!detail || !isTerminalStatus(detail.task.status)) return 2000
      return detail.generations.some((generation) => !isTerminalStatus(generation.status))
        ? 2000
        : false
    },
  })
}

export const useMainImageCTRTasks = (params: MainImageCTRTaskListSearch) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [MAIN_IMAGE_CTR_QUERY_KEY, orgId, 'list', params],
    queryFn: () => getMainImageCTRTaskList(params),
    enabled: orgId !== null,
    refetchInterval: (query) =>
      query.state.data?.list.some((task) => !isTerminalStatus(task.status)) ? 3000 : false,
  })
}

const useInvalidateMainImageCTR = () => {
  const queryClient = useQueryClient()
  const orgId = useOrgId()
  return () => queryClient.invalidateQueries({ queryKey: [MAIN_IMAGE_CTR_QUERY_KEY, orgId] })
}

export const useCreateMainImageCTRTask = () => {
  const invalidate = useInvalidateMainImageCTR()
  return useMutation({
    mutationFn: createMainImageCTRTask,
    onSuccess: () => {
      toast.success('诊断任务已创建')
      invalidate()
    },
    onError: reportError('create task failed', '创建诊断任务失败'),
  })
}

export const useRetryMainImageCTRTask = () => {
  const invalidate = useInvalidateMainImageCTR()
  return useMutation({
    mutationFn: retryMainImageCTRTask,
    onSuccess: () => {
      toast.success('诊断任务已重新入队')
      invalidate()
    },
    onError: reportError('retry task failed', '重试诊断任务失败'),
  })
}

export const useDeleteMainImageCTRTask = () => {
  const invalidate = useInvalidateMainImageCTR()
  return useMutation({
    mutationFn: deleteMainImageCTRTask,
    onSuccess: () => {
      toast.success('诊断记录已删除，素材仍保留')
      invalidate()
    },
    onError: reportError('delete task failed', '删除诊断记录失败'),
  })
}

export const useCreateMainImageCTRGeneration = () => {
  const invalidate = useInvalidateMainImageCTR()
  return useMutation({
    mutationFn: createMainImageCTRGeneration,
    onSuccess: () => {
      toast.success('优化图片已进入生成队列')
      invalidate()
    },
    onError: reportError('create generation failed', '创建生图任务失败'),
  })
}

export const useRetryMainImageCTRGeneration = () => {
  const invalidate = useInvalidateMainImageCTR()
  return useMutation({
    mutationFn: retryMainImageCTRGeneration,
    onSuccess: () => {
      toast.success('生图任务已重新入队')
      invalidate()
    },
    onError: reportError('retry generation failed', '重试生图任务失败'),
  })
}
