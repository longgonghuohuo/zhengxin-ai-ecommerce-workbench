import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  ModelManager,
  ModelResponse,
  CreateModelRequest,
  UpdateModelRequest,
  ModelSearch
} from '../types'

export const createModel = async (data: CreateModelRequest): Promise<ModelResponse> => {
  return service.post('/model/createModel', data)
}

export const getModelById = async (id: string): Promise<ModelResponse> => {
  return service.get('/model/getModelById', { params: { id } })
}

export const getModelList = async (params: ModelSearch): Promise<PageResult<ModelResponse>> => {
  return service.get('/model/getModelList', { params })
}

export const updateModel = async (data: UpdateModelRequest): Promise<void> => {
  return service.put('/model/updateModel', data)
}

export const deleteModel = async (id: string): Promise<void> => {
  return service.delete('/model/deleteModel', { params: { id } })
}

export const deleteModelByIds = async (ids: number[]): Promise<void> => {
  return service.delete('/model/deleteModelByIds', { data: { ids } })
}