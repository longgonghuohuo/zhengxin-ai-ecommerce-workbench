import service from '@/lib/axios'
import type {
  AlertConfig,
  UpdateAlertConfigRequest,
  NotificationChannelItem,
} from '../types'

// 统一路由前缀（与 ./task 保持一致）
const PREFIX = '/taskMonitor'

// 获取告警配置（后端无行时自动建默认并返回）
export const getAlertConfig = async (): Promise<AlertConfig> => {
  const response: AlertConfig = await service({
    url: `${PREFIX}/getAlertConfig`,
    method: 'get',
  })
  return response
}

// 更新告警配置，返回更新后的配置
export const updateAlertConfig = async (
  data: UpdateAlertConfigRequest
): Promise<AlertConfig> => {
  const response: AlertConfig = await service({
    url: `${PREFIX}/updateAlertConfig`,
    method: 'post',
    data,
  })
  return response
}

// 获取可选告警渠道列表（复用通知中心渠道，空数组兜底）
export const listNotificationChannels = async (): Promise<NotificationChannelItem[]> => {
  const response: NotificationChannelItem[] = await service({
    url: `${PREFIX}/listNotificationChannels`,
    method: 'get',
  })
  return response ?? []
}
