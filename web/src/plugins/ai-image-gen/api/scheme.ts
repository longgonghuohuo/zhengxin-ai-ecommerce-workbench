import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AssemblePromptRequest,
  AssembledPrompt,
  CreateSchemePlanRequest,
  GenerateSchemesRequest,
  SchemePlan,
  SchemePlanSearch,
  SchemeScene,
  UpdateSchemeRequest,
} from '../types'

export const getSchemeScenes = async (): Promise<SchemeScene[]> => {
  return await service.get('/aiImageGen/scheme/listSchemeScenes')
}

export const createSchemePlan = async (
  data: CreateSchemePlanRequest
): Promise<SchemePlan> => {
  return await service.post('/aiImageGen/scheme/createSchemePlan', data)
}

export const getSchemePlan = async (id: number): Promise<SchemePlan> => {
  return await service.get('/aiImageGen/scheme/findSchemePlan', { params: { id } })
}

export const getSchemePlanList = async (
  params: SchemePlanSearch
): Promise<PageResult<SchemePlan>> => {
  return await service.get('/aiImageGen/scheme/getSchemePlanList', { params })
}

export const deleteSchemePlan = async (id: number): Promise<void> => {
  await service.delete('/aiImageGen/scheme/deleteSchemePlan', { params: { id } })
}

export const updateScheme = async (data: UpdateSchemeRequest): Promise<void> => {
  await service.put('/aiImageGen/scheme/updateScheme', data)
}

export const generateSchemes = async (
  data: GenerateSchemesRequest
): Promise<{ submitted: number }> => {
  return await service.post('/aiImageGen/scheme/generateSchemes', data)
}

export const previewAssembledPrompt = async (
  data: AssemblePromptRequest
): Promise<AssembledPrompt> => {
  return await service.post('/aiImageGen/scheme/previewAssembledPrompt', data)
}
