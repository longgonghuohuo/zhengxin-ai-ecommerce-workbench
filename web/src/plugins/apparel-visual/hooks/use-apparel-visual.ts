import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  cancelApparelTask,
  createApparelTask,
  findApparelTask,
  getApparelOperationList,
  getApparelTaskList,
  retryApparelResult,
} from '../api'
import type { ApparelTaskSearch, CreateApparelTaskRequest } from '../types'

export const APPAREL_VISUAL_QUERY_KEY = 'apparel-visual'

/** 任务仍在推进的状态，用于决定要不要继续轮询。 */
const ACTIVE_TASK_STATUSES = ['queued', 'generating']

const errorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[apparel-visual] ${scope}:`, error)
  toast.error(errorMessage(error, fallback))
}

/**
 * queryKey 必须包含组织身份，否则切换组织后会读到上一个组织的缓存。
 */
const useIdentity = () =>
  useAuthStore((state) =>
    state.user
      ? `${state.user.tenant_id ?? 'none'}:${state.user.org_id ?? 'none'}:${state.user.ID}:${state.user.authorityId}`
      : null
  )

export const useApparelOperations = () => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [APPAREL_VISUAL_QUERY_KEY, identity, 'operations'],
    queryFn: getApparelOperationList,
    enabled: identity !== null,
    staleTime: 30_000,
  })
}

export const useApparelTask = (id: number | null) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [APPAREL_VISUAL_QUERY_KEY, identity, 'task', id],
    queryFn: () => findApparelTask(id as number),
    enabled: identity !== null && id !== null,
    refetchInterval: (query) => {
      const detail = query.state.data
      if (!detail) return 2500
      return ACTIVE_TASK_STATUSES.includes(detail.task.status) ? 2500 : false
    },
  })
}

export const useApparelTasks = (params: ApparelTaskSearch) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [APPAREL_VISUAL_QUERY_KEY, identity, 'tasks', params],
    queryFn: () => getApparelTaskList(params),
    enabled: identity !== null,
    refetchInterval: (query) =>
      query.state.data?.list.some((task) => ACTIVE_TASK_STATUSES.includes(task.status))
        ? 3000
        : false,
  })
}

export const useCreateApparelTask = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: CreateApparelTaskRequest) => createApparelTask(input),
    onSuccess: () => {
      toast.success('已提交，正在生成')
      void queryClient.invalidateQueries({ queryKey: [APPAREL_VISUAL_QUERY_KEY] })
    },
    onError: reportError('创建任务', '创建任务失败'),
  })
}

export const useRetryApparelResult = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (resultId: number) => retryApparelResult(resultId),
    onSuccess: () => {
      toast.success('已重新排队')
      void queryClient.invalidateQueries({ queryKey: [APPAREL_VISUAL_QUERY_KEY] })
    },
    onError: reportError('重试结果', '重试失败'),
  })
}

export const useCancelApparelTask = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => cancelApparelTask(id),
    onSuccess: () => {
      toast.success('已取消')
      void queryClient.invalidateQueries({ queryKey: [APPAREL_VISUAL_QUERY_KEY] })
    },
    onError: reportError('取消任务', '取消失败'),
  })
}
