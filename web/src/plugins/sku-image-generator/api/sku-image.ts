import type { AxiosResponse } from 'axios'
import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type { SKUAsset, SKUConfig, SKUInput, SKUTask } from '../types'
const PREFIX = '/skuImageGenerator'
export const getConfig = async (): Promise<SKUConfig> => service.get(`${PREFIX}/getConfig`)
export const createTask = async (input: SKUInput & { requestKey: string }): Promise<SKUTask> =>
  service.post(`${PREFIX}/createTask`, input)
export const getTask = async (id: number): Promise<SKUTask> =>
  service.get(`${PREFIX}/getTaskDetail`, { params: { id } })
export const getTasks = async (page: number): Promise<PageResult<SKUTask>> => {
  const result = await service.get<never, PageResult<SKUTask>>(`${PREFIX}/getTaskList`, {
    params: { page, pageSize: 12 },
  })
  return { ...result, list: result?.list ?? [] }
}
export const uploadProducts = async (files: File[]): Promise<SKUAsset[]> => {
  const form = new FormData()
  files.forEach((file) => form.append('files', file))
  return (
    (await service.post<never, SKUAsset[]>(`${PREFIX}/uploadProducts`, form, {
      timeout: 180000,
    })) ?? []
  )
}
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
