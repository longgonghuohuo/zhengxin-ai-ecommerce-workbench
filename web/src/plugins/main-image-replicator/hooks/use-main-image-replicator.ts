import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createMainImageReplicatorTask,
  deleteMainImageReplicatorTask,
  getMainImageReplicatorConfig,
  getMainImageReplicatorTaskDetail,
  getMainImageReplicatorTaskList,
  retryMainImageReplicatorTask,
} from '../api'
import type { CreateMainImageReplicatorTaskRequest, MainImageReplicatorTaskSearch } from '../types'

export const MAIN_IMAGE_REPLICATOR_QUERY_KEY = 'main-image-replicator'

const errorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[main-image-replicator] ${scope}:`, error)
  toast.error(errorMessage(error, fallback))
}

const useIdentity = () =>
  useAuthStore((state) => (state.user ? `${state.user.org_id ?? 'none'}:${state.user.ID}` : null))

export const useMainImageReplicatorConfig = () => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [MAIN_IMAGE_REPLICATOR_QUERY_KEY, identity, 'config'],
    queryFn: getMainImageReplicatorConfig,
    enabled: identity !== null,
    staleTime: 30_000,
  })
}

export const useMainImageReplicatorTask = (id: number | null) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [MAIN_IMAGE_REPLICATOR_QUERY_KEY, identity, 'task', id],
    queryFn: () => getMainImageReplicatorTaskDetail(id as number),
    enabled: identity !== null && id !== null,
    refetchInterval: (query) => {
      const detail = query.state.data
      if (!detail) return 2500
      const taskActive = ['queued', 'planning', 'generating'].includes(detail.task.status)
      const mediaActive = detail.results.some(
        (item) =>
          item.generated && ['pending', 'processing'].includes(item.generated.processingStatus)
      )
      return taskActive || mediaActive ? 2500 : false
    },
  })
}

export const useMainImageReplicatorTasks = (params: MainImageReplicatorTaskSearch) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [MAIN_IMAGE_REPLICATOR_QUERY_KEY, identity, 'tasks', params],
    queryFn: () => getMainImageReplicatorTaskList(params),
    enabled: identity !== null,
    refetchInterval: (query) =>
      query.state.data?.list.some((task) =>
        ['queued', 'planning', 'generating'].includes(task.status)
      )
        ? 4000
        : false,
  })
}

const useInvalidateMainImageReplicator = () => {
  const identity = useIdentity()
  const queryClient = useQueryClient()
  return () =>
    queryClient.invalidateQueries({ queryKey: [MAIN_IMAGE_REPLICATOR_QUERY_KEY, identity] })
}

export const useCreateMainImageReplicatorTask = () => {
  const invalidate = useInvalidateMainImageReplicator()
  return useMutation({
    mutationFn: (input: CreateMainImageReplicatorTaskRequest) =>
      createMainImageReplicatorTask(input),
    onSuccess: () => {
      toast.success('五张主图生成任务已提交')
      invalidate()
    },
    onError: reportError('create task failed', '任务提交失败'),
  })
}

export const useRetryMainImageReplicatorTask = () => {
  const invalidate = useInvalidateMainImageReplicator()
  return useMutation({
    mutationFn: retryMainImageReplicatorTask,
    onSuccess: () => {
      toast.success('未完成结果已重新提交')
      invalidate()
    },
    onError: reportError('retry task failed', '任务重试失败'),
  })
}

export const useDeleteMainImageReplicatorTask = () => {
  const invalidate = useInvalidateMainImageReplicator()
  return useMutation({
    mutationFn: deleteMainImageReplicatorTask,
    onSuccess: () => {
      toast.success('生成记录已删除，素材库图片已保留')
      invalidate()
    },
    onError: reportError('delete task failed', '生成记录删除失败'),
  })
}
