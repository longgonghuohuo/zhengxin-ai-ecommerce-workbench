export interface ApiKey {
  id: number
  name: string
  keyPreview?: string
  description?: string
  allowedAgents: string[]
  isActive: boolean
  lastUsedAt: string | null
  usageCount: number
  createdAt: string
  updatedAt: string
}

export interface CreateApiKeyRequest {
  name: string
  description?: string
  allowedAgents: string[]
}

export interface UpdateApiKeyRequest {
  id: number
  name?: string
  description?: string
  allowedAgents?: string[]
  isActive?: boolean
}

export interface ApiKeySearch {
  page: number
  pageSize: number
  keyword?: string
}

export interface ApiKeyResponse extends ApiKey {}
