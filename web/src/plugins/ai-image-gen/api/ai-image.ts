import service from '@/lib/axios'
import type { AiImageResponse, CreateAiImageRequest, AiImageSearch, SupportedModel, BatchCreateAiImageRequest } from '../types'
import type { PageResult } from '@/types'
import type { FileUploadResponse } from '@/features/file/types/file'

const API_BASE = '/aiImageGen/aiImage'

export const createAiImage = async (data: CreateAiImageRequest): Promise<AiImageResponse> => {
  return await service.post(`${API_BASE}/createAiImage`, data)
}

export const batchCreateAiImage = async (data: BatchCreateAiImageRequest): Promise<AiImageResponse[]> => {
  return await service.post(`${API_BASE}/batchCreateAiImage`, data)
}

export const getAiImageList = async (
  params: AiImageSearch
): Promise<PageResult<AiImageResponse>> => {
  return await service.get(`${API_BASE}/getAiImageList`, { params })
}

export const getAiImage = async (id: number): Promise<AiImageResponse> => {
  return await service.get(`${API_BASE}/getAiImage`, { params: { id } })
}

export const deleteAiImage = async (id: number): Promise<void> => {
  await service.delete(`${API_BASE}/deleteAiImage`, { params: { id } })
}

export const deleteFailedAiImages = async (): Promise<{ deleted: number }> => {
  return await service.delete(`${API_BASE}/deleteFailedAiImages`)
}

export const batchDeleteAiImages = async (ids: number[]): Promise<{ deleted: number }> => {
  return await service.post(`${API_BASE}/batchDeleteAiImages`, { ids })
}

export const getSupportedModels = async (): Promise<SupportedModel[]> => {
  return await service.get(`${API_BASE}/getSupportedModels`)
}

export const uploadAiImageAsset = async (
  file: File,
  pathPrefix = 'ai-image-mask'
): Promise<string> => {
  const formData = new FormData()
  formData.append('file', file)

  const response = (await service.post('/fileUploadAndDownload/upload', formData, {
    headers: {
      path: pathPrefix,
    },
  })) as FileUploadResponse

  return response.file.url
}
