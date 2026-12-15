import service from '@/lib/axios'
import type {
  CreateWecomBotRequest,
  ListWecomBotParams,
  UpdateWecomBotRequest,
  WecomBotItem,
} from '../types'

export const getWecomBotList = async (
  params: ListWecomBotParams
): Promise<WecomBotItem[]> =>
  service.get('/agent/wecom/bot/getWecomBotList', { params })

export const getWecomBot = async (id: number): Promise<WecomBotItem> =>
  service.get('/agent/wecom/bot/getWecomBot', { params: { ID: id } })

export const createWecomBot = async (
  data: CreateWecomBotRequest
): Promise<WecomBotItem> => service.post('/agent/wecom/bot/createWecomBot', data)

export const updateWecomBot = async (
  data: UpdateWecomBotRequest
): Promise<WecomBotItem> => service.post('/agent/wecom/bot/updateWecomBot', data)

export const deleteWecomBot = async (id: number): Promise<void> =>
  service.post('/agent/wecom/bot/deleteWecomBot', { ID: id })

export const testWecomBot = async (id: number): Promise<void> =>
  service.post('/agent/wecom/bot/testWecomBot', { ID: id })
