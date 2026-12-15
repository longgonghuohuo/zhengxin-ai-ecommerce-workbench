import type { AxiosResponse } from 'axios'
import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type { WhiteBgAsset, WhiteBgConfig, WhiteBgInput, WhiteBgTask } from '../types'
const PREFIX = '/whiteBgRetouch'
export const getConfig = async (): Promise<WhiteBgConfig> => {
  const config = await service.get<never, WhiteBgConfig>(`${PREFIX}/getConfig`)
  return { ...config, categories: config?.categories ?? [] }
}
export const createTask = async (input: WhiteBgInput & { requestKey: string }): Promise<WhiteBgTask> =>
  service.post(`${PREFIX}/createTask`, input)
export const getTask = async (id: number): Promise<WhiteBgTask> =>
  service.get(`${PREFIX}/getTaskDetail`, { params: { id } })
export const getTasks = async (page: number): Promise<PageResult<WhiteBgTask>> => {
  const result = await service.get<never, PageResult<WhiteBgTask>>(`${PREFIX}/getTaskList`, {
    params: { page, pageSize: 12 },
  })
  return { ...result, list: result?.list ?? [] }
}
export const uploadProducts = async (files: File[]): Promise<WhiteBgAsset[]> => {
  const form = new FormData()
  files.forEach((file) => form.append('files', file))
  return (
    (await service.post<never, WhiteBgAsset[]>(`${PREFIX}/uploadProducts`, form, {
      timeout: 180000,
    })) ?? []
  )
}
export const publishShowcase = async (id: number, title: string): Promise<WhiteBgTask> =>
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
