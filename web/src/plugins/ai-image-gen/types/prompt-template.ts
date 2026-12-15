import type { NuwaModel, PageInfo } from '@/types'

export interface PromptTemplate extends NuwaModel {
  title: string
  description: string
  content: string
  category: string
  sort: number
  createdBy?: number
}

export interface CreatePromptTemplateRequest {
  title: string
  description?: string
  content: string
  category?: string
  sort?: number
}

export interface UpdatePromptTemplateRequest {
  id: number
  title: string
  description?: string
  content: string
  category?: string
  sort?: number
}

export interface PromptTemplateSearch extends PageInfo {
  keyword?: string
  category?: string
}
