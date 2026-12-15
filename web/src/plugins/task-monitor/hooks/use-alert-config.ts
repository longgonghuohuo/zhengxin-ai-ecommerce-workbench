import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  getAlertConfig,
  updateAlertConfig,
  listNotificationChannels,
} from '../api'
import { TASK_MONITOR_QUERY_KEY } from './use-queues'

const ALERT_CONFIG_KEY = [TASK_MONITOR_QUERY_KEY, 'alert-config']
const NOTIFICATION_CHANNELS_KEY = [TASK_MONITOR_QUERY_KEY, 'notification-channels']

const errMsg = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

// 告警配置（单行）
export const useAlertConfig = () => {
  return useQuery({
    queryKey: ALERT_CONFIG_KEY,
    queryFn: getAlertConfig,
  })
}

// 可选告警渠道列表（复用通知中心渠道，缓存稍长）
export const useNotificationChannels = () => {
  return useQuery({
    queryKey: NOTIFICATION_CHANNELS_KEY,
    queryFn: listNotificationChannels,
    staleTime: 60 * 1000,
  })
}

// 更新告警配置
export const useUpdateAlertConfig = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: updateAlertConfig,
    onSuccess: () => {
      toast.success('已保存')
      qc.invalidateQueries({ queryKey: ALERT_CONFIG_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '保存失败')),
  })
}
