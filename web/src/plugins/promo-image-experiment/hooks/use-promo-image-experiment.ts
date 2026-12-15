import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  checkPromoPower,
  confirmPromoIntake,
  createPromoExperiment,
  createPromoIntake,
  createPromoProduct,
  createPromoVariant,
  deletePromoExperiment,
  fillPromoMetrics,
  findPromoIntake,
  getFissionPlanOptions,
  getFissionTaskOptions,
  getPromoExperimentList,
  getPromoProductList,
  getPromoVariantList,
  importFissionPlans,
  settlePromoExperiment,
  updatePromoProduct,
} from '../api'
import type {
  CreatePromoIntakeInput,
  ImportFissionPlansRequest,
  PromoExperimentSearch,
  PromoProductSearch,
} from '../types'

export const PROMO_EXPERIMENT_QUERY_KEY = 'promo-image-experiment'

const errorMessage = (error: unknown, fallback: string) => {
  if (error instanceof Error && error.message) return error.message
  if (typeof error === 'object' && error !== null && 'msg' in error) {
    const message = (error as { msg?: unknown }).msg
    if (typeof message === 'string') return message
  }
  return fallback
}

const reportError = (scope: string, fallback: string) => (error: unknown) => {
  console.warn(`[promo-image-experiment] ${scope}:`, error)
  toast.error(errorMessage(error, fallback))
}

/** query key 必须带组织与用户，否则切换组织后会读到别人的缓存。 */
const useIdentity = () =>
  useAuthStore((state) => (state.user ? `${state.user.org_id ?? 'none'}:${state.user.ID}` : null))

export const usePromoProducts = (params: PromoProductSearch) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [PROMO_EXPERIMENT_QUERY_KEY, identity, 'products', params],
    queryFn: () => getPromoProductList(params),
    enabled: identity !== null,
  })
}

export const usePromoExperiments = (params: PromoExperimentSearch) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [PROMO_EXPERIMENT_QUERY_KEY, identity, 'experiments', params],
    queryFn: () => getPromoExperimentList(params),
    enabled: identity !== null,
  })
}

export const usePromoVariants = (experimentId: number | null) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [PROMO_EXPERIMENT_QUERY_KEY, identity, 'variants', experimentId],
    queryFn: () => getPromoVariantList(experimentId as number),
    // 图不是这里生成的，没有需要轮询的中间态。
    enabled: identity !== null && experimentId !== null,
  })
}

/** 可导入的裂变任务：图在「爆款主图裂变」里生成，这里只挑已经出图的。 */
export const useFissionTaskOptions = () => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [PROMO_EXPERIMENT_QUERY_KEY, identity, 'fission-tasks'],
    queryFn: () => getFissionTaskOptions(),
    enabled: identity !== null,
  })
}

export const useFissionPlanOptions = (taskId: number | null) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [PROMO_EXPERIMENT_QUERY_KEY, identity, 'fission-plans', taskId],
    queryFn: () => getFissionPlanOptions(taskId as number),
    enabled: identity !== null && taskId !== null,
  })
}

/** 进料解析是异步的，未出结果前保持轮询，出结果或失败就停。 */
export const usePromoIntake = (id: number | null) => {
  const identity = useIdentity()
  return useQuery({
    queryKey: [PROMO_EXPERIMENT_QUERY_KEY, identity, 'intake', id],
    queryFn: () => findPromoIntake(id as number),
    enabled: identity !== null && id !== null,
    refetchInterval: (query) => (query.state.data?.status === 'parsing' ? 2000 : false),
  })
}

const useInvalidate = () => {
  const queryClient = useQueryClient()
  return () => {
    queryClient.invalidateQueries({ queryKey: [PROMO_EXPERIMENT_QUERY_KEY] }).catch((error) => {
      console.warn('[promo-image-experiment] 刷新缓存失败:', error)
    })
  }
}

export const useCreatePromoProduct = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: createPromoProduct,
    onSuccess: () => {
      toast.success('产品事实已保存')
      invalidate()
    },
    onError: reportError('创建产品事实', '创建产品事实失败'),
  })
}

export const useUpdatePromoProduct = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: updatePromoProduct,
    onSuccess: () => {
      toast.success('产品事实已更新')
      invalidate()
    },
    onError: reportError('更新产品事实', '更新产品事实失败'),
  })
}

export const useCreatePromoIntake = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (input: CreatePromoIntakeInput) => createPromoIntake(input),
    onSuccess: () => {
      toast.success('已收到，正在整理成表')
      invalidate()
    },
    onError: reportError('提交进料', '提交进料失败'),
  })
}

export const useConfirmPromoIntake = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: confirmPromoIntake,
    onSuccess: () => {
      toast.success('已确认并入库')
      invalidate()
    },
    onError: reportError('确认进料', '确认进料失败'),
  })
}

export const useCreatePromoExperiment = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: createPromoExperiment,
    onSuccess: () => {
      toast.success('实验已创建')
      invalidate()
    },
    onError: reportError('创建实验', '创建实验失败'),
  })
}

export const useDeletePromoExperiment = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: deletePromoExperiment,
    onSuccess: () => {
      toast.success('实验已删除')
      invalidate()
    },
    onError: reportError('删除实验', '删除实验失败'),
  })
}

export const useCheckPromoPower = () =>
  useMutation({
    mutationFn: checkPromoPower,
    onError: reportError('功效预检', '功效预检失败'),
  })

export const useSettlePromoExperiment = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: settlePromoExperiment,
    onSuccess: () => {
      toast.success('已结单，判定结果已写入证据库')
      invalidate()
    },
    onError: reportError('实验结单', '实验结单失败'),
  })
}

export const useCreatePromoVariant = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: createPromoVariant,
    onSuccess: () => {
      toast.success('版本已登记')
      invalidate()
    },
    onError: reportError('登记版本', '登记版本失败'),
  })
}

export const useImportFissionPlans = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (input: ImportFissionPlansRequest) => importFissionPlans(input),
    onSuccess: () => {
      toast.success('方案已上测试台，回填真实数据后才能参与判定')
      invalidate()
    },
    onError: reportError('导入裂变方案', '导入裂变方案失败'),
  })
}

export const useFillPromoMetrics = () => {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: fillPromoMetrics,
    onSuccess: () => {
      toast.success('真实数据已回填')
      invalidate()
    },
    onError: reportError('回填真实数据', '回填真实数据失败'),
  })
}
