import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import { showcaseKey } from '@/plugins/visual-showcase'
import * as api from '../api'
import type { WhiteBgInput, WhiteBgStatus } from '../types'

export const PLUGIN_KEY = 'white_bg_retouch'
export const isActive = (status: WhiteBgStatus) =>
  ['queued', 'analyzing', 'generating', 'checking'].includes(status)
export const useWhiteBgIdentity = () =>
  useAuthStore((s) => (s.user ? `${s.user.org_id ?? 'none'}:${s.user.ID}` : null))
export const useIsSuperAdmin = () => useAuthStore((s) => s.user?.authorityId === 888)
export const errorText = (error: unknown): string =>
  error instanceof Error
    ? error.message
    : typeof error === 'object' && error && 'msg' in error
      ? String(error.msg)
      : '请求失败，请重试'
const report = (error: unknown) => {
  console.warn('[white-bg-retouch]', error)
  toast.error(errorText(error))
}
export const useWhiteBgConfig = () => {
  const identity = useWhiteBgIdentity()
  return useQuery({
    queryKey: ['white-bg', identity, 'config'],
    queryFn: api.getConfig,
    enabled: !!identity,
    staleTime: 30000,
  })
}
export const useWhiteBgTask = (id: number | null) => {
  const identity = useWhiteBgIdentity()
  return useQuery({
    queryKey: ['white-bg', identity, 'task', id],
    queryFn: () => api.getTask(id!),
    enabled: !!identity && id !== null,
    refetchInterval: (q) => (q.state.data && isActive(q.state.data.status) ? 2500 : false),
  })
}
export const useWhiteBgTasks = (page: number) => {
  const identity = useWhiteBgIdentity()
  return useQuery({
    queryKey: ['white-bg', identity, 'history', page],
    queryFn: () => api.getTasks(page),
    enabled: !!identity,
    refetchInterval: (q) => (q.state.data?.list.some((t) => isActive(t.status)) ? 4000 : false),
  })
}
export const useCreateWhiteBg = () => {
  const identity = useWhiteBgIdentity()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: WhiteBgInput & { requestKey: string }) => api.createTask(input),
    onSuccess: async () => {
      toast.success('白底精修任务已提交')
      await client.invalidateQueries({ queryKey: ['white-bg', identity] })
    },
    onError: report,
  })
}
export const useUploadWhiteBg = () =>
  useMutation({
    mutationFn: api.uploadProducts,
    onSuccess: () => toast.success('商品图已上传'),
    onError: report,
  })
export const usePublishShowcase = () => {
  const identity = useWhiteBgIdentity()
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ id, title }: { id: number; title: string }) => api.publishShowcase(id, title),
    onSuccess: async () => {
      toast.success('已设为效果案例，所有组织进入页面即可看到')
      await Promise.all([
        client.invalidateQueries({ queryKey: ['white-bg', identity] }),
        client.invalidateQueries({ queryKey: showcaseKey(PLUGIN_KEY) }),
      ])
    },
    onError: report,
  })
}
export const useDownloadWhiteBg = () =>
  useMutation({
    mutationFn: async (id: number) => {
      const blob = await api.downloadAsset(id)
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = `white-bg-${id}.${blob.type === 'image/jpeg' ? 'jpg' : blob.type === 'image/webp' ? 'webp' : 'png'}`
      document.body.append(anchor)
      anchor.click()
      anchor.remove()
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    },
    onError: report,
  })
