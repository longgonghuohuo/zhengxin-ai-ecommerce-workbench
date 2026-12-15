import service from '@/lib/axios'
import type {
  CreateViralVideoTaskRequest,
  PageResult,
  ViralVideoConfig,
  ViralVideoTask,
  ViralVideoTaskSearch,
} from '../types'

const PREFIX = '/viralVideoReplicator'

export const getViralVideoConfig = async (): Promise<ViralVideoConfig> =>
  await service.get(`${PREFIX}/getConfig`)

export const createViralVideoTask = async (
  input: CreateViralVideoTaskRequest
): Promise<ViralVideoTask> => await service.post(`${PREFIX}/createTask`, input)

export const getViralVideoTask = async (id: number): Promise<{ task: ViralVideoTask }> =>
  await service.get(`${PREFIX}/getTaskDetail`, { params: { id } })

export const getViralVideoTasks = async (
  params: ViralVideoTaskSearch
): Promise<PageResult<ViralVideoTask>> => {
  const result = await service.get<never, PageResult<ViralVideoTask>>(`${PREFIX}/getTaskList`, {
    params,
  })
  return {
    list: result?.list ?? [],
    total: result?.total ?? 0,
    page: result?.page ?? params.page,
    pageSize: result?.pageSize ?? params.pageSize,
  }
}

export const confirmViralVideoTask = async (id: number, prompt: string): Promise<ViralVideoTask> =>
  await service.post(`${PREFIX}/confirmTask`, { id, prompt })

export const retryViralVideoTask = async (id: number): Promise<ViralVideoTask> =>
  await service.post(`${PREFIX}/retryTask`, { id })

export const deleteViralVideoTask = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteTask`, { data: { id } })
}
