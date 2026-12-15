import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  confirmViralVideoTask,
  createViralVideoTask,
  deleteViralVideoTask,
  getViralVideoConfig,
  getViralVideoTask,
  getViralVideoTasks,
  retryViralVideoTask,
} from '../api'
import type { CreateViralVideoTaskRequest, ViralVideoTaskSearch } from '../types'

export const VIRAL_VIDEO_QUERY_KEY = 'viral-video-replicator'

const messageOf = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[viral-video-replicator] ${scope}:`, error)
  toast.error(messageOf(error, fallback))
}

const useIdentity = () =>
  useAuthStore((state) => (state.user ? `${state.user.org_id ?? 'none'}:${state.user.ID}` : null))

const useInvalidate = () => {
  const identity = useIdentity()
  const client = useQueryClient()
  return () => client.invalidateQueries({ queryKey: [VIRAL_VIDEO_QUERY_KEY, identity] })
}

export const useViralVideoConfig = () => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [VIRAL_VIDEO_QUERY_KEY, identity, 'config'],
    queryFn: getViralVideoConfig,
    enabled: identity !== null,
    staleTime: 30_000,
  })
}

export const useViralVideoTask = (id: number | null) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [VIRAL_VIDEO_QUERY_KEY, identity, 'task', id],
    queryFn: () => getViralVideoTask(id as number),
    enabled: identity !== null && id !== null,
    refetchInterval: (query) => {
      const status = query.state.data?.task.status
      return status && ['generating', 'finalizing'].includes(status) ? 3000 : false
    },
  })
}

export const useViralVideoTasks = (params: ViralVideoTaskSearch) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [VIRAL_VIDEO_QUERY_KEY, identity, 'tasks', params],
    queryFn: () => getViralVideoTasks(params),
    enabled: identity !== null,
    refetchInterval: (query) =>
      query.state.data?.list.some((item) => ['generating', 'finalizing'].includes(item.status))
        ? 5000
        : false,
  })
}

export const useCreateViralVideoTask = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (input: CreateViralVideoTaskRequest) => createViralVideoTask(input),
    onSuccess: () => {
      toast.success('复刻方案已生成，确认前不会调用付费模型')
      invalidate()
    },
    onError: reportError('create task failed', '复刻方案创建失败'),
  })
}

export const useConfirmViralVideoTask = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: ({ id, prompt }: { id: number; prompt: string }) =>
      confirmViralVideoTask(id, prompt),
    onSuccess: () => {
      toast.success('已确认，真实视频生成任务已提交')
      invalidate()
    },
    onError: reportError('confirm task failed', '确认生成失败'),
  })
}

export const useRetryViralVideoTask = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: retryViralVideoTask,
    onSuccess: (task) => {
      const message =
        task.status === 'generating'
          ? '已恢复既有付费子任务的监控'
          : task.status === 'finalizing'
            ? '已复用既有模型输出并恢复封装'
            : '失败任务已重置，请重新确认'
      toast.success(message)
      invalidate()
    },
    onError: reportError('retry task failed', '任务重置失败'),
  })
}

export const useDeleteViralVideoTask = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: deleteViralVideoTask,
    onSuccess: () => {
      toast.success('任务记录已删除')
      invalidate()
    },
    onError: reportError('delete task failed', '任务删除失败'),
  })
}
