import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import * as api from '../api'
import type { SKUInput, SKUStatus } from '../types'
export const isActive = (status: SKUStatus) =>
  ['queued', 'planning', 'generating', 'checking'].includes(status)
export const useSKUIdentity = () =>
  useAuthStore((s) => (s.user ? `${s.user.org_id ?? 'none'}:${s.user.ID}` : null))
export const errorText = (error: unknown): string =>
  error instanceof Error
    ? error.message
    : typeof error === 'object' && error && 'msg' in error
      ? String(error.msg)
      : '请求失败，请重试'
const report = (error: unknown) => {
  console.warn('[sku-image-generator]', error)
  toast.error(errorText(error))
}
export const useSKUConfig = () => {
  const identity = useSKUIdentity()
  return useQuery({
    queryKey: ['sku-image', identity, 'config'],
    queryFn: api.getConfig,
    enabled: !!identity,
    staleTime: 30000,
  })
}
export const useSKUTask = (id: number | null) => {
  const identity = useSKUIdentity()
  return useQuery({
    queryKey: ['sku-image', identity, 'task', id],
    queryFn: () => api.getTask(id!),
    enabled: !!identity && id !== null,
    refetchInterval: (q) => (q.state.data && isActive(q.state.data.status) ? 2500 : false),
  })
}
export const useSKUTasks = (page: number) => {
  const identity = useSKUIdentity()
  return useQuery({
    queryKey: ['sku-image', identity, 'history', page],
    queryFn: () => api.getTasks(page),
    enabled: !!identity,
    refetchInterval: (q) => (q.state.data?.list.some((t) => isActive(t.status)) ? 4000 : false),
  })
}
export const useCreateSKU = () => {
  const identity = useSKUIdentity()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: SKUInput & { requestKey: string }) => api.createTask(input),
    onSuccess: async () => {
      toast.success('SKU 图任务已提交')
      await client.invalidateQueries({ queryKey: ['sku-image', identity] })
    },
    onError: report,
  })
}
export const useUploadSKU = () => {
  const identity = useSKUIdentity()
  const client = useQueryClient()
  return useMutation({
    mutationFn: api.uploadProducts,
    onSuccess: async () => {
      toast.success('产品图已上传')
      await client.invalidateQueries({ queryKey: ['sku-image', identity, 'assets'] })
    },
    onError: report,
  })
}
export const useDownloadSKU = () =>
  useMutation({
    mutationFn: async (id: number) => {
      const blob = await api.downloadAsset(id)
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = `sku-${id}.${blob.type === 'image/jpeg' ? 'jpg' : blob.type === 'image/webp' ? 'webp' : 'png'}`
      document.body.append(anchor)
      anchor.click()
      anchor.remove()
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    },
    onError: report,
  })
