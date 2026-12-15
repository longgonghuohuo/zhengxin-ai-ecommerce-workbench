import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createBuyerShowPhotographerTask,
  deleteBuyerShowPhotographerTask,
  getBuyerShowPhotographerConfig,
  getBuyerShowPhotographerTaskDetail,
  getBuyerShowPhotographerTaskList,
  retryBuyerShowPhotographerTask,
} from '../api'
import type {
  CreateBuyerShowPhotographerTaskRequest,
  BuyerShowPhotographerTaskSearch,
} from '../types'

export const BUYER_SHOW_PHOTOGRAPHER_QUERY_KEY = 'buyer-show-photographer'

const errorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[buyer-show-photographer] ${scope}:`, error)
  toast.error(errorMessage(error, fallback))
}

const useIdentity = () =>
  useAuthStore((state) => (state.user ? `${state.user.org_id ?? 'none'}:${state.user.ID}` : null))

export const useBuyerShowPhotographerConfig = () => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [BUYER_SHOW_PHOTOGRAPHER_QUERY_KEY, identity, 'config'],
    queryFn: getBuyerShowPhotographerConfig,
    enabled: identity !== null,
    staleTime: 30_000,
  })
}

export const useBuyerShowPhotographerTask = (id: number | null) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [BUYER_SHOW_PHOTOGRAPHER_QUERY_KEY, identity, 'task', id],
    queryFn: () => getBuyerShowPhotographerTaskDetail(id as number),
    enabled: identity !== null && id !== null,
    refetchInterval: (query) => {
      const detail = query.state.data
      if (!detail) return 2500
      // 素材库只有 ready/failed 两态，入库即终态，因此只需跟任务状态轮询。
      return ['queued', 'generating'].includes(detail.task.status) ? 2500 : false
    },
  })
}

export const useBuyerShowPhotographerTasks = (params: BuyerShowPhotographerTaskSearch) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [BUYER_SHOW_PHOTOGRAPHER_QUERY_KEY, identity, 'tasks', params],
    queryFn: () => getBuyerShowPhotographerTaskList(params),
    enabled: identity !== null,
    refetchInterval: (query) =>
      query.state.data?.list.some((task) => ['queued', 'generating'].includes(task.status))
        ? 4000
        : false,
  })
}

const useInvalidateBuyerShowPhotographer = () => {
  const identity = useIdentity()
  const queryClient = useQueryClient()
  return () =>
    queryClient.invalidateQueries({ queryKey: [BUYER_SHOW_PHOTOGRAPHER_QUERY_KEY, identity] })
}

export const useCreateBuyerShowPhotographerTask = () => {
  const invalidate = useInvalidateBuyerShowPhotographer()
  return useMutation({
    mutationFn: (input: CreateBuyerShowPhotographerTaskRequest) =>
      createBuyerShowPhotographerTask(input),
    onSuccess: () => {
      toast.success('4 张买家秀生成任务已提交')
      invalidate()
    },
    onError: reportError('create task failed', '任务提交失败'),
  })
}

export const useRetryBuyerShowPhotographerTask = () => {
  const invalidate = useInvalidateBuyerShowPhotographer()
  return useMutation({
    mutationFn: retryBuyerShowPhotographerTask,
    onSuccess: () => {
      toast.success('未完成结果已重新提交')
      invalidate()
    },
    onError: reportError('retry task failed', '任务重试失败'),
  })
}

export const useDeleteBuyerShowPhotographerTask = () => {
  const invalidate = useInvalidateBuyerShowPhotographer()
  return useMutation({
    mutationFn: deleteBuyerShowPhotographerTask,
    onSuccess: () => {
      toast.success('生成记录已删除，素材库图片已保留')
      invalidate()
    },
    onError: reportError('delete task failed', '生成记录删除失败'),
  })
}
