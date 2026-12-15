import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateDetailPageTaskRequest,
  DetailPageGeneratorConfig,
  DetailPageGeneratorTask,
  DetailPageGeneratorTaskDetail,
  DetailPageTaskSearch,
  GenerateSellingPointsRequest,
  SellingPointsResult,
} from '../types'

const PREFIX = '/detailPageGenerator'

export const getDetailPageGeneratorConfig = async (): Promise<DetailPageGeneratorConfig> => {
  const result = await service.get<never, DetailPageGeneratorConfig>(`${PREFIX}/getConfig`)
  return {
    ...result,
    modules: result?.modules ?? [],
    productSetRoles: result?.productSetRoles ?? [],
    platforms: result?.platforms ?? [],
    languages: result?.languages ?? [],
  }
}

export const createDetailPageTask = async (
  input: CreateDetailPageTaskRequest
): Promise<DetailPageGeneratorTask> => await service.post(`${PREFIX}/createTask`, input)

export const getDetailPageTaskDetail = async (
  id: number
): Promise<DetailPageGeneratorTaskDetail> => {
  const result = await service.get<never, DetailPageGeneratorTaskDetail>(
    `${PREFIX}/getTaskDetail`,
    { params: { id } }
  )
  return {
    ...result,
    task: { ...result.task, mode: result.task.mode || 'reference' },
    products: result?.products ?? [],
    references: result?.references ?? [],
    results: result?.results ?? [],
  }
}

export const getDetailPageTaskList = async (
  params: DetailPageTaskSearch
): Promise<PageResult<DetailPageGeneratorTask>> => {
  const result = await service.get<never, PageResult<DetailPageGeneratorTask>>(
    `${PREFIX}/getTaskList`,
    { params }
  )
  return {
    ...result,
    list: (result?.list ?? []).map((task) => ({ ...task, mode: task.mode || 'reference' })),
    total: result?.total ?? 0,
    page: result?.page ?? params.page,
    pageSize: result?.pageSize ?? params.pageSize,
  }
}

export const retryDetailPageTask = async (id: number): Promise<DetailPageGeneratorTask> =>
  await service.post(`${PREFIX}/retryTask`, { id })

export const retryDetailPageResult = async (id: number): Promise<DetailPageGeneratorTask> =>
  await service.post(`${PREFIX}/retryResult`, { id })

export const generateDetailPageSellingPoints = async (
  input: GenerateSellingPointsRequest
): Promise<string> => {
  const result = await service.post<never, SellingPointsResult>(
    `${PREFIX}/generateSellingPoints`,
    input
  )
  return result?.sellingPoints ?? ''
}

export const deleteDetailPageTask = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteTask`, { data: { id } })
}
