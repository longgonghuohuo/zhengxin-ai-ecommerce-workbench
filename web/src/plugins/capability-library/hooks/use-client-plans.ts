import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createClientPlan,
  deleteClientPlan,
  findClientPlan,
  getClientPlanList,
  updateClientPlan,
} from '../api'
import type { ClientPlanSearch } from '../types'
import { CAPABILITY_LIBRARY_QUERY_KEY, capabilityErrorMessage } from './use-capability-assets'

const usePlanScope = () => {
  const orgID = useAuthStore((state) => state.user?.org_id ?? null)
  const authorityID = useAuthStore((state) => state.user?.authorityId ?? null)
  return { orgID, authorityID }
}

const useInvalidatePlans = () => {
  const queryClient = useQueryClient()
  const scope = usePlanScope()
  return () =>
    queryClient.invalidateQueries({
      queryKey: [CAPABILITY_LIBRARY_QUERY_KEY, scope, 'plans'],
    })
}

export const useClientPlans = (params: ClientPlanSearch) => {
  const scope = usePlanScope()
  return useQuery({
    queryKey: [CAPABILITY_LIBRARY_QUERY_KEY, scope, 'plans', params],
    queryFn: () => getClientPlanList(params),
  })
}

export const useClientPlan = (id?: number) => {
  const scope = usePlanScope()
  return useQuery({
    queryKey: [CAPABILITY_LIBRARY_QUERY_KEY, scope, 'plan', id],
    queryFn: () => findClientPlan(id as number),
    enabled: Boolean(id),
  })
}

export const useCreateClientPlan = () => {
  const invalidate = useInvalidatePlans()
  return useMutation({
    mutationFn: createClientPlan,
    onSuccess: () => {
      toast.success('客户方案已创建')
      invalidate()
    },
    onError: (error) => toast.error(capabilityErrorMessage(error, '创建客户方案失败')),
  })
}

export const useUpdateClientPlan = () => {
  const invalidate = useInvalidatePlans()
  return useMutation({
    mutationFn: updateClientPlan,
    onSuccess: () => {
      toast.success('客户方案已更新')
      invalidate()
    },
    onError: (error) => toast.error(capabilityErrorMessage(error, '更新客户方案失败')),
  })
}

export const useDeleteClientPlan = () => {
  const invalidate = useInvalidatePlans()
  return useMutation({
    mutationFn: deleteClientPlan,
    onSuccess: () => {
      toast.success('客户方案已删除')
      invalidate()
    },
    onError: (error) => toast.error(capabilityErrorMessage(error, '删除客户方案失败')),
  })
}
