import service from '@/lib/axios'
import type {
  ApiKey,
  CreateApiKeyRequest,
  UpdateApiKeyRequest,
  ApiKeySearch
} from '../types'

export interface CreateApiKeyResponse {
  id: number
  name: string
  key: string
  description?: string
  allowedAgents: string[]
  isActive: boolean
  createdAt: string
}

export interface GetApiKeysResponse {
  list: ApiKey[]
  total: number
  page: number
  pageSize: number
}

export const createApiKey = async (data: CreateApiKeyRequest): Promise<CreateApiKeyResponse> => {
  return service.post('/agent/createApiKey', data)
}

export const getApiKeyList = async (params: ApiKeySearch): Promise<GetApiKeysResponse> => {
  return service.get('/agent/getApiKeyList', { params })
}

export const updateApiKey = async (data: UpdateApiKeyRequest): Promise<void> => {
  return service.put('/agent/updateApiKey', data)
}

export const deleteApiKey = async (id: number): Promise<void> => {
  return service.delete('/agent/deleteApiKey', { data: { id } })
}
