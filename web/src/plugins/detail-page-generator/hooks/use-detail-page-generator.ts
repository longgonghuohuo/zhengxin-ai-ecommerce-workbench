import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createDetailPageTask,
  deleteDetailPageTask,
  generateDetailPageSellingPoints,
  getDetailPageGeneratorConfig,
  getDetailPageTaskDetail,
  getDetailPageTaskList,
  retryDetailPageResult,
  retryDetailPageTask,
} from '../api'
import type {
  CreateDetailPageTaskRequest,
  DetailPageTaskSearch,
  GenerateSellingPointsRequest,
} from '../types'

export const DETAIL_PAGE_GENERATOR_QUERY_KEY = 'detail-page-generator'

const errorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[detail-page-generator] ${scope}:`, error)
  toast.error(errorMessage(error, fallback))
}

export const useDetailPageIdentity = () =>
  useAuthStore((state) =>
    state.user
      ? `${state.user.tenant_id ?? 'none'}:${state.user.org_id ?? 'none'}:${state.user.ID}:${state.user.authorityId}`
      : null
  )

export const useDetailPageGeneratorConfig = () => {
  const orgId = useDetailPageIdentity()
  return useQuery({
    queryKey: [DETAIL_PAGE_GENERATOR_QUERY_KEY, orgId, 'config'],
    queryFn: getDetailPageGeneratorConfig,
    enabled: orgId !== null,
    staleTime: 30_000,
  })
}

export const useDetailPageTask = (id: number | null) => {
  const orgId = useDetailPageIdentity()
  return useQuery({
    queryKey: [DETAIL_PAGE_GENERATOR_QUERY_KEY, orgId, 'task', id],
    queryFn: () => getDetailPageTaskDetail(id as number),
    enabled: orgId !== null && id !== null,
    refetchInterval: (query) => {
      const detail = query.state.data
      if (!detail) return 2500
      const taskActive = detail.task.status === 'queued' || detail.task.status === 'processing'
      const mediaActive = detail.results.some(
        (item) =>
          item.generated && ['pending', 'processing'].includes(item.generated.processingStatus)
      )
      return taskActive || mediaActive ? 2500 : false
    },
  })
}

export const useDetailPageTasks = (params: DetailPageTaskSearch) => {
  const orgId = useDetailPageIdentity()
  return useQuery({
    queryKey: [DETAIL_PAGE_GENERATOR_QUERY_KEY, orgId, 'tasks', params],
    queryFn: () => getDetailPageTaskList(params),
    enabled: orgId !== null,
    refetchInterval: (query) =>
      query.state.data?.list.some((task) => ['queued', 'processing'].includes(task.status))
        ? 4000
        : false,
  })
}

const useInvalidateDetailPageGenerator = () => {
  const orgId = useDetailPageIdentity()
  const queryClient = useQueryClient()
  return () => queryClient.invalidateQueries({ queryKey: [DETAIL_PAGE_GENERATOR_QUERY_KEY, orgId] })
}

export const useCreateDetailPageTask = () => {
  const invalidate = useInvalidateDetailPageGenerator()
  return useMutation({
    mutationFn: (input: CreateDetailPageTaskRequest) => createDetailPageTask(input),
    onSuccess: () => {
      toast.success('详情页生成任务已提交')
      invalidate()
    },
    onError: reportError('create task failed', '任务提交失败'),
  })
}

export const useRetryDetailPageTask = () => {
  const invalidate = useInvalidateDetailPageGenerator()
  return useMutation({
    mutationFn: retryDetailPageTask,
    onSuccess: () => {
      toast.success('失败任务已重新提交')
      invalidate()
    },
    onError: reportError('retry task failed', '任务重试失败'),
  })
}

export const useRetryDetailPageResult = () => {
  const invalidate = useInvalidateDetailPageGenerator()
  return useMutation({
    mutationFn: retryDetailPageResult,
    onSuccess: () => {
      toast.success('这一张已重新提交生成')
      invalidate()
    },
    onError: reportError('retry result failed', '单张重试失败'),
  })
}

export const useGenerateSellingPoints = () =>
  useMutation({
    mutationFn: (input: GenerateSellingPointsRequest) => generateDetailPageSellingPoints(input),
    onError: reportError('generate selling points failed', '卖点生成失败'),
  })

export const useDeleteDetailPageTask = () => {
  const invalidate = useInvalidateDetailPageGenerator()
  return useMutation({
    mutationFn: deleteDetailPageTask,
    onSuccess: () => {
      toast.success('任务记录已删除，素材图片已保留')
      invalidate()
    },
    onError: reportError('delete task failed', '任务删除失败'),
  })
}
