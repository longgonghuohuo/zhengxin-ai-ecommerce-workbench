import type { NuwaModel } from '@/types'

export type AgentCategoryTone = 'blue' | 'cyan' | 'green' | 'amber' | 'rose' | 'slate'

export interface AgentCategory extends NuwaModel {
  key: string
  name: string
  description?: string
  icon?: string
  tone: AgentCategoryTone
  sortOrder: number
  status: number
  createdBy?: number
  updatedBy?: number
}

export interface AgentCategoryInput {
  key: string
  name: string
  description?: string
  icon?: string
  tone: AgentCategoryTone
  sortOrder: number
  status: number
}

export interface AssignAgentCategoryRequest {
  agentUUIDs: string[]
  categoryID: number
}

export interface AssignAgentCategoryResult {
  updated: number
}
