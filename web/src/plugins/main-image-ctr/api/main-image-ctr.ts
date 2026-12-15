import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateMainImageCTRGenerationInput,
  CreateMainImageCTRTaskInput,
  MainImageCTRConfig,
  MainImageCTRGeneration,
  MainImageCTRTask,
  MainImageCTRTaskDetail,
  MainImageCTRTaskListSearch,
} from '../types'

const PREFIX = '/mainImageCTR'

const normalizeTask = (task: MainImageCTRTask): MainImageCTRTask => ({
  ...task,
  confidence: task.confidence ?? '',
  errorMessage: task.errorMessage ?? '',
})

const normalizeDetail = (detail: MainImageCTRTaskDetail): MainImageCTRTaskDetail => ({
  task: normalizeTask(detail.task),
  images: (detail.images ?? []).map((image) => ({
    ...image,
    strengths: image.strengths ?? [],
    suggestions: image.suggestions ?? [],
  })),
  generations: detail.generations ?? [],
})

export const getMainImageCTRConfig = async (): Promise<MainImageCTRConfig> => {
  const result = await service.get<never, MainImageCTRConfig>(`${PREFIX}/getConfig`)
  return {
    ...result,
    platforms: result?.platforms ?? [],
    placements: result?.placements ?? [],
  }
}

export const createMainImageCTRTask = async (
  input: CreateMainImageCTRTaskInput
): Promise<MainImageCTRTask> => normalizeTask(await service.post(`${PREFIX}/createTask`, input))

export const getMainImageCTRTaskList = async (
  params: MainImageCTRTaskListSearch
): Promise<PageResult<MainImageCTRTask>> => {
  const result = await service.get<never, PageResult<MainImageCTRTask>>(`${PREFIX}/getTaskList`, {
    params,
  })
  return {
    ...result,
    list: (result?.list ?? []).map(normalizeTask),
    total: result?.total ?? 0,
    page: result?.page ?? params.page,
    pageSize: result?.pageSize ?? params.pageSize,
  }
}

export const getMainImageCTRTaskDetail = async (id: number): Promise<MainImageCTRTaskDetail> =>
  normalizeDetail(
    await service.get<never, MainImageCTRTaskDetail>(`${PREFIX}/getTaskDetail`, { params: { id } })
  )

export const retryMainImageCTRTask = async (id: number): Promise<MainImageCTRTask> =>
  normalizeTask(await service.post(`${PREFIX}/retryTask`, { id }))

export const deleteMainImageCTRTask = async (id: number): Promise<void> => {
  await service.delete(`${PREFIX}/deleteTask`, { data: { id } })
}

export const createMainImageCTRGeneration = async (
  input: CreateMainImageCTRGenerationInput
): Promise<MainImageCTRGeneration> => await service.post(`${PREFIX}/createGeneration`, input)

export const retryMainImageCTRGeneration = async (id: number): Promise<MainImageCTRGeneration> =>
  await service.post(`${PREFIX}/retryGeneration`, { id })
