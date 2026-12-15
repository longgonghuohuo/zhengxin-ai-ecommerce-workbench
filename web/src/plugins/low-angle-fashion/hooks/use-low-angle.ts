import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import { showcaseKey } from '@/plugins/visual-showcase'
import * as api from '../api'
import type { LowAngleInput, LowAngleStatus } from '../types'

export const PLUGIN_KEY = 'low_angle_fashion'
export const isActive = (status: LowAngleStatus) =>
  ['queued', 'analyzing', 'generating', 'checking'].includes(status)
export const useLowAngleIdentity = () =>
  useAuthStore((s) => (s.user ? `${s.user.org_id ?? 'none'}:${s.user.ID}` : null))
export const useIsSuperAdmin = () => useAuthStore((s) => s.user?.authorityId === 888)
export const errorText = (error: unknown): string =>
  error instanceof Error
    ? error.message
    : typeof error === 'object' && error && 'msg' in error
      ? String(error.msg)
      : '请求失败，请重试'
const report = (error: unknown) => {
  console.warn('[low-angle-fashion]', error)
  toast.error(errorText(error))
}
export const useLowAngleConfig = () => {
  const identity = useLowAngleIdentity()
  return useQuery({
    queryKey: ['low-angle', identity, 'config'],
    queryFn: api.getConfig,
    enabled: !!identity,
    staleTime: 30000,
  })
}
export const useLowAngleTask = (id: number | null) => {
  const identity = useLowAngleIdentity()
  return useQuery({
    queryKey: ['low-angle', identity, 'task', id],
    queryFn: () => api.getTask(id!),
    enabled: !!identity && id !== null,
    refetchInterval: (q) => (q.state.data && isActive(q.state.data.status) ? 2500 : false),
  })
}
export const useLowAngleTasks = (page: number) => {
  const identity = useLowAngleIdentity()
  return useQuery({
    queryKey: ['low-angle', identity, 'history', page],
    queryFn: () => api.getTasks(page),
    enabled: !!identity,
    refetchInterval: (q) => (q.state.data?.list.some((t) => isActive(t.status)) ? 4000 : false),
  })
}
export const useCreateLowAngle = () => {
  const identity = useLowAngleIdentity()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: LowAngleInput & { requestKey: string }) => api.createTask(input),
    onSuccess: async () => {
      toast.success('低角度广告任务已提交')
      await client.invalidateQueries({ queryKey: ['low-angle', identity] })
    },
    onError: report,
  })
}
export const useUploadLowAngle = () =>
  useMutation({
    mutationFn: api.uploadProducts,
    onSuccess: () => toast.success('商品图已上传'),
    onError: report,
  })
export const usePublishShowcase = () => {
  const identity = useLowAngleIdentity()
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ id, title }: { id: number; title: string }) => api.publishShowcase(id, title),
    onSuccess: async () => {
      toast.success('已设为效果案例，所有组织进入页面即可看到')
      await Promise.all([
        client.invalidateQueries({ queryKey: ['low-angle', identity] }),
        client.invalidateQueries({ queryKey: showcaseKey(PLUGIN_KEY) }),
      ])
    },
    onError: report,
  })
}
export const useDownloadLowAngle = () =>
  useMutation({
    mutationFn: async (id: number) => {
      const blob = await api.downloadAsset(id)
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = `low-angle-${id}.${blob.type === 'image/jpeg' ? 'jpg' : blob.type === 'image/webp' ? 'webp' : 'png'}`
      document.body.append(anchor)
      anchor.click()
      anchor.remove()
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    },
    onError: report,
  })
