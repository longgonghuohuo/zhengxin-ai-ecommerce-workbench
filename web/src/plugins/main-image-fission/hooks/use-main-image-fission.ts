import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createFissionPlans,
  createFissionTask,
  deleteFissionTask,
  generateAllFissionPlans,
  generateFissionPlan,
  getFissionConfig,
  getFissionTask,
  getFissionTasks,
  retryFissionPlan,
  retryFissionTask,
  updateFissionPlanBrief,
} from '../api'
import type { FissionTaskSearch } from '../types'
import { isTaskPolling } from '../utils'

export const MAIN_IMAGE_FISSION_QUERY_KEY = 'main-image-fission'

const useOrgId = () => useAuthStore((state) => state.user?.org_id ?? null)

const errorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[main-image-fission] ${scope}:`, error)
  toast.error(errorMessage(error, fallback))
}

export const useFissionConfig = () => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [MAIN_IMAGE_FISSION_QUERY_KEY, orgId, 'config'],
    queryFn: getFissionConfig,
    enabled: orgId !== null,
    staleTime: 30_000,
  })
}

export const useFissionTask = (id: number | null) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [MAIN_IMAGE_FISSION_QUERY_KEY, orgId, 'task', id],
    queryFn: () => getFissionTask(id as number),
    enabled: orgId !== null && id !== null,
    refetchInterval: (query) => {
      const detail = query.state.data
      if (!detail) return 2500
      const mediaActive = detail.plans.some(
        (item) => item.generated && item.generated.processingStatus !== 'ready'
      )
      return isTaskPolling(detail.task.status) || mediaActive ? 2500 : false
    },
  })
}

export const useFissionTasks = (params: FissionTaskSearch) => {
  const orgId = useOrgId()
  return useQuery({
    queryKey: [MAIN_IMAGE_FISSION_QUERY_KEY, orgId, 'tasks', params],
    queryFn: () => getFissionTasks(params),
    enabled: orgId !== null,
    refetchInterval: (query) =>
      query.state.data?.list.some((task) => isTaskPolling(task.status)) ? 4000 : false,
  })
}

const useInvalidateFission = () => {
  const orgId = useOrgId()
  const queryClient = useQueryClient()
  return () => queryClient.invalidateQueries({ queryKey: [MAIN_IMAGE_FISSION_QUERY_KEY, orgId] })
}

const useFissionMutation = <TInput, TResult>(options: {
  mutationFn: (input: TInput) => Promise<TResult>
  success: string
  scope: string
  fallback: string
}) => {
  const invalidate = useInvalidateFission()
  return useMutation({
    mutationFn: options.mutationFn,
    onSuccess: () => toast.success(options.success),
    onError: reportError(options.scope, options.fallback),
    onSettled: () => {
      void invalidate()
    },
  })
}

export const useCreateFissionTask = () =>
  useFissionMutation({ mutationFn: createFissionTask, success: '参考图拆解任务已提交', scope: 'create task failed', fallback: '拆解任务提交失败' })

export const useCreateFissionPlans = () =>
  useFissionMutation({ mutationFn: createFissionPlans, success: '裂变方案扩展已提交', scope: 'create plans failed', fallback: '方案扩展提交失败' })

export const useUpdateFissionPlanBrief = () =>
  useFissionMutation({ mutationFn: updateFissionPlanBrief, success: '方案简报与服务端校验已更新', scope: 'update brief failed', fallback: '方案简报保存失败' })

export const useGenerateFissionPlan = () =>
  useFissionMutation({ mutationFn: generateFissionPlan, success: '方案已进入生成队列', scope: 'generate plan failed', fallback: '方案生成提交失败' })

export const useGenerateAllFissionPlans = () =>
  useFissionMutation({ mutationFn: generateAllFissionPlans, success: '全部合规方案已进入生成队列', scope: 'generate all plans failed', fallback: '批量生成提交失败' })

export const useRetryFissionTask = () =>
  useFissionMutation({ mutationFn: retryFissionTask, success: '失败任务已重新提交', scope: 'retry task failed', fallback: '任务重试失败' })

export const useRetryFissionPlan = () =>
  useFissionMutation({ mutationFn: retryFissionPlan, success: '失败方案已重新提交', scope: 'retry plan failed', fallback: '方案重试失败' })

export const useDeleteFissionTask = () =>
  useFissionMutation({ mutationFn: deleteFissionTask, success: '任务记录已删除，素材图片已保留', scope: 'delete task failed', fallback: '任务删除失败' })
