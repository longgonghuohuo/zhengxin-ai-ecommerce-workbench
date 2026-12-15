import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  ApparelOperationCatalog,
  ApparelTask,
  ApparelTaskDetail,
  ApparelTaskListItem,
  ApparelTaskSearch,
  CreateApparelTaskRequest,
} from '../types'

const PREFIX = '/apparelVisual'

/** 拆包一律在本层完成，页面拿到的就是业务数据。 */
export const getApparelOperationList = async (): Promise<ApparelOperationCatalog> => {
  const result = await service.get<never, ApparelOperationCatalog>(
    `${PREFIX}/getApparelOperationList`
  )
  return { ...result, operations: result?.operations ?? [] }
}

export const createApparelTask = async (input: CreateApparelTaskRequest): Promise<ApparelTask> =>
  await service.post(`${PREFIX}/createApparelTask`, input)

export const getApparelTaskList = async (
  params: ApparelTaskSearch
): Promise<PageResult<ApparelTaskListItem>> => {
  const result = await service.get<never, PageResult<ApparelTaskListItem>>(
    `${PREFIX}/getApparelTaskList`,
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

export const findApparelTask = async (id: number): Promise<ApparelTaskDetail> => {
  const result = await service.get<never, ApparelTaskDetail>(`${PREFIX}/findApparelTask`, {
    params: { id },
  })
  return { ...result, assets: result?.assets ?? [], results: result?.results ?? [] }
}

export const retryApparelResult = async (resultId: number): Promise<void> => {
  await service.post(`${PREFIX}/retryApparelResult`, { resultId })
}

export const cancelApparelTask = async (id: number): Promise<void> => {
  await service.post(`${PREFIX}/cancelApparelTask`, { id })
}
