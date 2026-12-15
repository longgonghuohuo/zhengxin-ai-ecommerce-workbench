import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateAmazonMainImageTaskRequest,
  AmazonMainImageConfig,
  AmazonMainImageResult,
  AmazonMainImageTask,
  AmazonMainImageTaskDetail,
  AmazonMainImageTaskSearch,
} from '../types'

const PREFIX = '/amazonMainImage'

export const getAmazonMainImageConfig = async (): Promise<AmazonMainImageConfig> =>
  await service.get(`${PREFIX}/getConfig`)

export const createAmazonMainImageTask = async (
  input: CreateAmazonMainImageTaskRequest
): Promise<AmazonMainImageTask> => await service.post(`${PREFIX}/createTask`, input)

export const getAmazonMainImageTaskDetail = async (
  id: number
): Promise<AmazonMainImageTaskDetail> => {
  const result = await service.get<never, AmazonMainImageTaskDetail>(`${PREFIX}/getTaskDetail`, {
    params: { id },
  })
  return {
    ...result,
    products: result?.products ?? [],
    references: result?.references ?? [],
    results: result?.results ?? [],
  }
}

export const getAmazonMainImageTaskList = async (
  params: AmazonMainImageTaskSearch
): Promise<PageResult<AmazonMainImageTask>> => {
  const result = await service.get<never, PageResult<AmazonMainImageTask>>(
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

export const retryAmazonMainImageTask = async (id: number): Promise<AmazonMainImageTask> =>
  await service.post(`${PREFIX}/retryTask`, { id })

export const retryAmazonMainImageResult = async (id: number): Promise<AmazonMainImageResult> =>
  await service.post(`${PREFIX}/retryResult`, { id })

export const deleteAmazonMainImageTask = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteTask`, { data: { id } })
}
