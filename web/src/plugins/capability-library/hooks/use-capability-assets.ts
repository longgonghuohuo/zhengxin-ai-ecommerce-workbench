import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createCapabilityAsset,
  deleteCapabilityAsset,
  findCapabilityAsset,
  getCapabilityAssetList,
  getCapabilityFilters,
  importCapabilityAssets,
  updateCapabilityAsset,
} from '../api'
import type { CapabilityAssetSearch } from '../types'

export const CAPABILITY_LIBRARY_QUERY_KEY = 'capability-library'

export const capabilityErrorMessage = (error: unknown, fallback: string) =>
  error instanceof Error && error.message ? error.message : fallback

const useCapabilityScope = () => {
  const orgID = useAuthStore((state) => state.user?.org_id ?? null)
  const authorityID = useAuthStore((state) => state.user?.authorityId ?? null)
  return { orgID, authorityID }
}

const useInvalidateCapabilities = () => {
  const queryClient = useQueryClient()
  const scope = useCapabilityScope()
  return () => queryClient.invalidateQueries({ queryKey: [CAPABILITY_LIBRARY_QUERY_KEY, scope] })
}

export const useCapabilityAssets = (params: CapabilityAssetSearch) => {
  const scope = useCapabilityScope()
  return useQuery({
    queryKey: [CAPABILITY_LIBRARY_QUERY_KEY, scope, 'assets', params],
    queryFn: () => getCapabilityAssetList(params),
  })
}

export const useCapabilityAsset = (id?: number) => {
  const scope = useCapabilityScope()
  return useQuery({
    queryKey: [CAPABILITY_LIBRARY_QUERY_KEY, scope, 'asset', id],
    queryFn: () => findCapabilityAsset(id as number),
    enabled: Boolean(id),
  })
}

export const useCapabilityFilters = () => {
  const scope = useCapabilityScope()
  return useQuery({
    queryKey: [CAPABILITY_LIBRARY_QUERY_KEY, scope, 'filters'],
    queryFn: getCapabilityFilters,
  })
}

export const useCreateCapabilityAsset = () => {
  const invalidate = useInvalidateCapabilities()
  return useMutation({
    mutationFn: createCapabilityAsset,
    onSuccess: () => {
      toast.success('能力资产已创建')
      invalidate()
    },
    onError: (error) => toast.error(capabilityErrorMessage(error, '创建能力资产失败')),
  })
}

export const useUpdateCapabilityAsset = () => {
  const invalidate = useInvalidateCapabilities()
  return useMutation({
    mutationFn: updateCapabilityAsset,
    onSuccess: () => {
      toast.success('公共母版已更新')
      invalidate()
    },
    onError: (error) => toast.error(capabilityErrorMessage(error, '更新能力资产失败')),
  })
}

export const useDeleteCapabilityAsset = () => {
  const invalidate = useInvalidateCapabilities()
  return useMutation({
    mutationFn: deleteCapabilityAsset,
    onSuccess: () => {
      toast.success('能力资产已删除')
      invalidate()
    },
    onError: (error) => toast.error(capabilityErrorMessage(error, '删除能力资产失败')),
  })
}

export const useImportCapabilityAssets = () => {
  const invalidate = useInvalidateCapabilities()
  return useMutation({
    mutationFn: importCapabilityAssets,
    onSuccess: (result) => {
      toast.success(`导入完成：新建 ${result.created}，更新 ${result.updated}`)
      invalidate()
    },
    onError: (error) => toast.error(capabilityErrorMessage(error, '导入能力资产失败')),
  })
}
