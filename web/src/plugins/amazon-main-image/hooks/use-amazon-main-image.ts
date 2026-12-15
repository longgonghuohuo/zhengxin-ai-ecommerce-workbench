import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createAmazonMainImageTask,
  deleteAmazonMainImageTask,
  getAmazonMainImageConfig,
  getAmazonMainImageTaskDetail,
  getAmazonMainImageTaskList,
  retryAmazonMainImageResult,
  retryAmazonMainImageTask,
} from '../api'
import type { CreateAmazonMainImageTaskRequest, AmazonMainImageTaskSearch } from '../types'

export const AMAZON_MAIN_IMAGE_QUERY_KEY = 'amazon-main-image'

const errorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[amazon-main-image] ${scope}:`, error)
  toast.error(errorMessage(error, fallback))
}

const useIdentity = () =>
  useAuthStore((state) => (state.user ? `${state.user.org_id ?? 'none'}:${state.user.ID}` : null))

export const useAmazonMainImageConfig = () => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [AMAZON_MAIN_IMAGE_QUERY_KEY, identity, 'config'],
    queryFn: getAmazonMainImageConfig,
    enabled: identity !== null,
    staleTime: 30_000,
  })
}

export const useAmazonMainImageTask = (id: number | null) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [AMAZON_MAIN_IMAGE_QUERY_KEY, identity, 'task', id],
    queryFn: () => getAmazonMainImageTaskDetail(id as number),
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

export const useAmazonMainImageTasks = (params: AmazonMainImageTaskSearch) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [AMAZON_MAIN_IMAGE_QUERY_KEY, identity, 'tasks', params],
    queryFn: () => getAmazonMainImageTaskList(params),
    enabled: identity !== null,
    refetchInterval: (query) =>
      query.state.data?.list.some((task) =>
        ['queued', 'planning', 'generating'].includes(task.status)
      )
        ? 4000
        : false,
  })
}

const useInvalidateAmazonMainImage = () => {
  const identity = useIdentity()
  const queryClient = useQueryClient()
  return () => queryClient.invalidateQueries({ queryKey: [AMAZON_MAIN_IMAGE_QUERY_KEY, identity] })
}

export const useCreateAmazonMainImageTask = () => {
  const invalidate = useInvalidateAmazonMainImage()
  return useMutation({
    mutationFn: (input: CreateAmazonMainImageTaskRequest) => createAmazonMainImageTask(input),
    onSuccess: () => {
      toast.success('亚马逊七图生成任务已提交')
      invalidate()
    },
    onError: reportError('create task failed', '任务提交失败'),
  })
}

export const useRetryAmazonMainImageTask = () => {
  const invalidate = useInvalidateAmazonMainImage()
  return useMutation({
    mutationFn: retryAmazonMainImageTask,
    onSuccess: () => {
      toast.success('未完成结果已重新提交')
      invalidate()
    },
    onError: reportError('retry task failed', '任务重试失败'),
  })
}

export const useRetryAmazonMainImageResult = () => {
  const invalidate = useInvalidateAmazonMainImage()
  return useMutation({
    mutationFn: retryAmazonMainImageResult,
    onSuccess: () => {
      toast.success('该图片已重新提交')
      invalidate()
    },
    onError: reportError('retry result failed', '单张图片重试失败'),
  })
}

export const useDeleteAmazonMainImageTask = () => {
  const invalidate = useInvalidateAmazonMainImage()
  return useMutation({
    mutationFn: deleteAmazonMainImageTask,
    onSuccess: () => {
      toast.success('生成记录已删除，素材库图片已保留')
      invalidate()
    },
    onError: reportError('delete task failed', '生成记录删除失败'),
  })
}
