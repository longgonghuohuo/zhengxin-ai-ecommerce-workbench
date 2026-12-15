import type { AxiosResponse } from 'axios'
import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type { LowAngleAsset, LowAngleConfig, LowAngleInput, LowAngleTask } from '../types'
const PREFIX = '/lowAngleFashion'
export const getConfig = async (): Promise<LowAngleConfig> => {
  const config = await service.get<never, LowAngleConfig>(`${PREFIX}/getConfig`)
  return { ...config, categories: config?.categories ?? [] }
}
export const createTask = async (
  input: LowAngleInput & { requestKey: string }
): Promise<LowAngleTask> => service.post(`${PREFIX}/createTask`, input)
export const getTask = async (id: number): Promise<LowAngleTask> =>
  service.get(`${PREFIX}/getTaskDetail`, { params: { id } })
export const getTasks = async (page: number): Promise<PageResult<LowAngleTask>> => {
  const result = await service.get<never, PageResult<LowAngleTask>>(`${PREFIX}/getTaskList`, {
    params: { page, pageSize: 12 },
  })
  return { ...result, list: result?.list ?? [] }
}
export const uploadProducts = async (files: File[]): Promise<LowAngleAsset[]> => {
  const form = new FormData()
  files.forEach((file) => form.append('files', file))
  return (
    (await service.post<never, LowAngleAsset[]>(`${PREFIX}/uploadProducts`, form, {
      timeout: 180000,
    })) ?? []
  )
}
export const publishShowcase = async (id: number, title: string): Promise<LowAngleTask> =>
  service.post(`${PREFIX}/publishShowcase`, { id, title })
export const assetURL = (id: number): string =>
  `${import.meta.env.VITE_BASE_API || '/api'}${PREFIX}/getAsset?id=${encodeURIComponent(id)}`
export const downloadAsset = async (id: number): Promise<Blob> => {
  const response = await service.get<Blob, AxiosResponse<Blob>>(`${PREFIX}/getAsset`, {
    params: { id, download: true },
    responseType: 'blob',
  })
  const blob = response.data
  if (!blob.type.startsWith('image/')) throw new Error('图片下载失败，请检查权限或重新登录')
  return blob
}
