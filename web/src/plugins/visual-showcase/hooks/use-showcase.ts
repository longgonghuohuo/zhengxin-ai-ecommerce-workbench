import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import * as api from '../api'
import type { UpdateShowcaseRequest } from '../types'

export const showcaseKey = (pluginKey: string) => ['visual-showcase', pluginKey] as const

const report = (error: unknown) => {
  console.warn('[visual-showcase]', error)
  toast.error(error instanceof Error ? error.message : '案例操作失败，请重试')
}

/** 案例是全局可见的，但读取需要角色被授权两条 GET；未授权时 query 会失败，由组件静默隐藏。 */
export const useShowcases = (pluginKey: string, includeHidden = false) => {
  const identity = useAuthStore((s) => (s.user ? `${s.user.org_id ?? 'none'}:${s.user.ID}` : null))
  return useQuery({
    queryKey: [...showcaseKey(pluginKey), identity, includeHidden],
    queryFn: () => api.getShowcaseList(pluginKey, includeHidden),
    enabled: !!identity,
    staleTime: 60000,
    retry: false,
  })
}
export const useUpdateShowcase = (pluginKey: string) => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: UpdateShowcaseRequest) => api.updateShowcase(input),
    onSuccess: async () => {
      toast.success('案例已更新')
      await client.invalidateQueries({ queryKey: showcaseKey(pluginKey) })
    },
    onError: report,
  })
}
export const useDeleteShowcase = (pluginKey: string) => {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => api.deleteShowcase(id),
    onSuccess: async () => {
      toast.success('案例已删除')
      await client.invalidateQueries({ queryKey: showcaseKey(pluginKey) })
    },
    onError: report,
  })
}
