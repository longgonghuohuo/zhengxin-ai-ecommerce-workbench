import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateMainImageReplicatorTaskRequest,
  MainImageReplicatorConfig,
  MainImageReplicatorTask,
  MainImageReplicatorTaskDetail,
  MainImageReplicatorTaskSearch,
} from '../types'

const PREFIX = '/mainImageReplicator'

export const getMainImageReplicatorConfig = async (): Promise<MainImageReplicatorConfig> =>
  await service.get(`${PREFIX}/getConfig`)

export const createMainImageReplicatorTask = async (
  input: CreateMainImageReplicatorTaskRequest
): Promise<MainImageReplicatorTask> => await service.post(`${PREFIX}/createTask`, input)

export const getMainImageReplicatorTaskDetail = async (
  id: number
): Promise<MainImageReplicatorTaskDetail> => {
  const result = await service.get<never, MainImageReplicatorTaskDetail>(
    `${PREFIX}/getTaskDetail`,
    { params: { id } }
  )
  return {
    ...result,
    products: result?.products ?? [],
    references: result?.references ?? [],
    results: result?.results ?? [],
  }
}

export const getMainImageReplicatorTaskList = async (
  params: MainImageReplicatorTaskSearch
): Promise<PageResult<MainImageReplicatorTask>> => {
  const result = await service.get<never, PageResult<MainImageReplicatorTask>>(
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

export const retryMainImageReplicatorTask = async (id: number): Promise<MainImageReplicatorTask> =>
  await service.post(`${PREFIX}/retryTask`, { id })

export const deleteMainImageReplicatorTask = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteTask`, { data: { id } })
}
