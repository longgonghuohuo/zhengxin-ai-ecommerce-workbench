import service from '@/lib/axios'
import type { AiVideoResponse, CreateAiVideoRequest, AiVideoSearch, SupportedModel } from '../types'
import type { PageResult } from '@/types'

const API_BASE = '/aiImageGen/aiVideo'

export const createAiVideo = async (data: CreateAiVideoRequest): Promise<AiVideoResponse> => {
  return await service.post(`${API_BASE}/createAiVideo`, data)
}

export const getAiVideoList = async (
  params: AiVideoSearch
): Promise<PageResult<AiVideoResponse>> => {
  return await service.get(`${API_BASE}/getAiVideoList`, { params })
}

export const getAiVideo = async (id: number): Promise<AiVideoResponse> => {
  return await service.get(`${API_BASE}/getAiVideo`, { params: { id } })
}

export const deleteAiVideo = async (id: number): Promise<void> => {
  await service.delete(`${API_BASE}/deleteAiVideo`, { params: { id } })
}

export const deleteFailedAiVideos = async (): Promise<{ deleted: number }> => {
  return await service.delete(`${API_BASE}/deleteFailedAiVideos`)
}

export const batchDeleteAiVideos = async (ids: number[]): Promise<{ deleted: number }> => {
  return await service.post(`${API_BASE}/batchDeleteAiVideos`, { ids })
}

export const getSupportedVideoModels = async (): Promise<SupportedModel[]> => {
  return await service.get(`${API_BASE}/getSupportedVideoModels`)
}
