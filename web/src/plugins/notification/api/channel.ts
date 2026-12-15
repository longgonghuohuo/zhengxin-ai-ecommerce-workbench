import service from '@/lib/axios'
import type {
  NotificationChannel,
  CreateChannelRequest,
  UpdateChannelRequest,
  DeleteChannelRequest,
  ToggleChannelRequest,
  TestSendRequest,
} from '../types'

// 统一路由前缀
const PREFIX = '/notification'

// 获取全部通知渠道（列表可能返回 null，统一兜底空数组）
export const listChannels = async (): Promise<NotificationChannel[]> => {
  const response: NotificationChannel[] = await service({
    url: `${PREFIX}/listChannels`,
    method: 'get',
  })
  return response ?? []
}

// 创建渠道，返回新建的渠道
export const createChannel = async (
  data: CreateChannelRequest
): Promise<NotificationChannel> => {
  const response: NotificationChannel = await service({
    url: `${PREFIX}/createChannel`,
    method: 'post',
    data,
  })
  return response
}

// 更新渠道，返回更新后的渠道
export const updateChannel = async (
  data: UpdateChannelRequest
): Promise<NotificationChannel> => {
  const response: NotificationChannel = await service({
    url: `${PREFIX}/updateChannel`,
    method: 'post',
    data,
  })
  return response
}

// 删除渠道
export const deleteChannel = (data: DeleteChannelRequest): Promise<void> =>
  service({ url: `${PREFIX}/deleteChannel`, method: 'post', data })

// 启停渠道，返回更新后的渠道
export const toggleChannel = async (
  data: ToggleChannelRequest
): Promise<NotificationChannel> => {
  const response: NotificationChannel = await service({
    url: `${PREFIX}/toggleChannel`,
    method: 'post',
    data,
  })
  return response
}

// 给指定渠道发送一条测试消息
export const testSend = (data: TestSendRequest): Promise<void> =>
  service({ url: `${PREFIX}/testSend`, method: 'post', data })
