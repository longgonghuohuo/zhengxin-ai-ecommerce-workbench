import service from '@/lib/axios'
import type {
  CreateFeishuBotRequest,
  FeishuBotItem,
  ListFeishuBotParams,
  UpdateFeishuBotRequest,
} from '../types'

export const getFeishuBotList = async (
  params: ListFeishuBotParams
): Promise<FeishuBotItem[]> =>
  service.get('/agent/feishu/bot/getFeishuBotList', { params })

export const getFeishuBot = async (id: number): Promise<FeishuBotItem> =>
  service.get('/agent/feishu/bot/getFeishuBot', { params: { ID: id } })

export const createFeishuBot = async (
  data: CreateFeishuBotRequest
): Promise<FeishuBotItem> => service.post('/agent/feishu/bot/createFeishuBot', data)

export const updateFeishuBot = async (
  data: UpdateFeishuBotRequest
): Promise<FeishuBotItem> => service.post('/agent/feishu/bot/updateFeishuBot', data)

export const deleteFeishuBot = async (id: number): Promise<void> =>
  service.post('/agent/feishu/bot/deleteFeishuBot', { ID: id })

export const testFeishuBot = async (id: number): Promise<void> =>
  service.post('/agent/feishu/bot/testFeishuBot', { ID: id })
