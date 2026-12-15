import type { NuwaModel, PageInfo } from '@/types'

export type OptimizeMode = 'system' | 'user'
export type OptimizeTemplateType = 'system' | 'user' | 'iterate'

export interface PromptOptimizeTemplate extends NuwaModel {
  name: string
  type: OptimizeTemplateType
  content: string
  description: string
  builtIn: boolean
  sort: number
  enabled: boolean
  createdBy?: number
}

export interface OptimizePromptRequest {
  originalPrompt: string
  mode?: OptimizeMode
  templateId?: number
  requirements?: string
  modelId: number
}

export interface IteratePromptRequest {
  lastPrompt: string
  originalPrompt?: string
  instruction: string
  mode?: OptimizeMode
  templateId?: number
  modelId: number
}

export interface TestMessage {
  role: 'user' | 'assistant'
  content: string
}

export interface CompareTestRequest {
  originalPrompt: string
  optimizedPrompt: string
  testInput?: string
  messages?: TestMessage[]
  variables?: Record<string, string>
  mode?: OptimizeMode
  modelId: number
  testModelId?: number
}

export interface PromptOptimizeFavorite extends NuwaModel {
  title: string
  mode: string
  originalPrompt: string
  optimizedPrompt: string
  modelName: string
  createdBy?: number
}

export interface CreateOptimizeFavoriteRequest {
  title: string
  mode?: string
  originalPrompt?: string
  optimizedPrompt: string
  modelName?: string
}

export interface OptimizePromptResponse {
  optimizedPrompt: string
}

export interface CompareTestResponse {
  originalOutput: string
  optimizedOutput: string
}

export interface OptimizeTemplateListResponse {
  list: PromptOptimizeTemplate[]
  total: number
}

export interface CreateOptimizeTemplateRequest {
  name: string
  type: OptimizeTemplateType
  content: string
  description?: string
  sort?: number
  enabled?: boolean
}

export interface UpdateOptimizeTemplateRequest extends CreateOptimizeTemplateRequest {
  id: number
}

export interface OptimizeTemplateSearch extends PageInfo {
  type?: OptimizeTemplateType | ''
}
