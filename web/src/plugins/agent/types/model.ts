import type { NuwaModel } from '@/types'

export type ModelType = 'llm' | 'embedding' | 'rerank'

export interface ModelManager extends NuwaModel {
  id: string
  name: string
  displayName: string
  status: number
  modelType: ModelType
  baseUrl: string
  provider: string
  multiplier: number
  reasoning?: boolean | null
  reasoningEffortSupported?: boolean | null
  thinkingTypeSupported?: boolean | null
  claudeEffortSupported?: boolean | null
}

export interface CreateModelRequest {
  name: string
  displayName: string
  modelType: ModelType
  baseUrl: string
  provider: string
  multiplier?: number
  status?: number
}

export interface UpdateModelRequest extends Partial<CreateModelRequest> {
  id: string
}

export interface ModelSearch {
  page: number
  pageSize: number
  name?: string
  provider?: string
  modelType?: ModelType
  status?: number
}

export type ModelResponse = ModelManager
