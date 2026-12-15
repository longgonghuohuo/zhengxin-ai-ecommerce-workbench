import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateBuyerShowPhotographerTaskRequest,
  BuyerShowPhotographerConfig,
  BuyerShowPhotographerTask,
  BuyerShowPhotographerTaskDetail,
  BuyerShowPhotographerTaskSearch,
} from '../types'

const PREFIX = '/buyerShowPhotographer'

export const getBuyerShowPhotographerConfig = async (): Promise<BuyerShowPhotographerConfig> =>
  await service.get(`${PREFIX}/getConfig`)

export const createBuyerShowPhotographerTask = async (
  input: CreateBuyerShowPhotographerTaskRequest
): Promise<BuyerShowPhotographerTask> => await service.post(`${PREFIX}/createTask`, input)

export const getBuyerShowPhotographerTaskDetail = async (
  id: number
): Promise<BuyerShowPhotographerTaskDetail> => {
  const result = await service.get<never, BuyerShowPhotographerTaskDetail>(
    `${PREFIX}/getTaskDetail`,
    { params: { id } }
  )
  return {
    ...result,
    products: result?.products ?? [],
    results: result?.results ?? [],
  }
}

export const getBuyerShowPhotographerTaskList = async (
  params: BuyerShowPhotographerTaskSearch
): Promise<PageResult<BuyerShowPhotographerTask>> => {
  const result = await service.get<never, PageResult<BuyerShowPhotographerTask>>(
    `${PREFIX}/getTaskList`,
    { params }
  )
  return {
    ...result,
    list: result?.list ?? [],
    total: result?.total ?? 0,
    page: result?.page ?? params.page,
    pageSize: result?.pageSize ?? params.pageSize,
  }
}

export const retryBuyerShowPhotographerTask = async (
  id: number
): Promise<BuyerShowPhotographerTask> => await service.post(`${PREFIX}/retryTask`, { id })

export const deleteBuyerShowPhotographerTask = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteTask`, { data: { id } })
}
