import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  listChannels,
  createChannel,
  updateChannel,
  deleteChannel,
  toggleChannel,
  testSend,
} from '../api'

export const NOTIFICATION_QUERY_KEY = 'notification'

const CHANNELS_KEY = [NOTIFICATION_QUERY_KEY, 'channels']

const errMsg = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

// 渠道列表
export const useChannels = () => {
  return useQuery({
    queryKey: CHANNELS_KEY,
    queryFn: listChannels,
  })
}

// 创建渠道
export const useCreateChannel = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createChannel,
    onSuccess: () => {
      toast.success('创建成功')
      qc.invalidateQueries({ queryKey: CHANNELS_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '创建失败')),
  })
}

// 更新渠道
export const useUpdateChannel = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: updateChannel,
    onSuccess: () => {
      toast.success('更新成功')
      qc.invalidateQueries({ queryKey: CHANNELS_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '更新失败')),
  })
}

// 删除渠道
export const useDeleteChannel = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteChannel,
    onSuccess: () => {
      toast.success('删除成功')
      qc.invalidateQueries({ queryKey: CHANNELS_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '删除失败')),
  })
}

// 启停渠道
export const useToggleChannel = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: toggleChannel,
    onSuccess: (ch) => {
      toast.success(ch.enabled ? '已启用' : '已停用')
      qc.invalidateQueries({ queryKey: CHANNELS_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '操作失败')),
  })
}

// 测试发送
export const useTestSend = () => {
  return useMutation({
    mutationFn: testSend,
    onSuccess: () => toast.success('已发送测试消息'),
    onError: (e) => toast.error(errMsg(e, '测试发送失败')),
  })
}
