import service from '@/lib/axios'
import type {
  PromptTemplate,
  CreatePromptTemplateRequest,
  UpdatePromptTemplateRequest,
  PromptTemplateSearch,
} from '../types'
import type { PageResult } from '@/types'

export const createPromptTemplate = async (
  data: CreatePromptTemplateRequest
): Promise<PromptTemplate> => {
  return await service.post('/aiImageGen/promptTemplate/create', data)
}

export const updatePromptTemplate = async (
  data: UpdatePromptTemplateRequest
): Promise<void> => {
  await service.put('/aiImageGen/promptTemplate/update', data)
}

export const deletePromptTemplate = async (id: number): Promise<void> => {
  await service.delete('/aiImageGen/promptTemplate/delete', { params: { id } })
}

export const getPromptTemplate = async (id: number): Promise<PromptTemplate> => {
  return await service.get('/aiImageGen/promptTemplate/get', { params: { id } })
}

export const getPromptTemplateList = async (
  params: PromptTemplateSearch
): Promise<PageResult<PromptTemplate>> => {
  return await service.get('/aiImageGen/promptTemplate/list', { params })
}

export const getAllPromptTemplates = async (): Promise<PromptTemplate[]> => {
  return await service.get('/aiImageGen/promptTemplate/all')
}
