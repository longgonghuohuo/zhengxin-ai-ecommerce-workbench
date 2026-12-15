import type { PageInfo } from '@/types'

export interface QaQuestion {
  ID: number
  qaItemID: number
  knowledgeBaseID: number
  question: string
  isPrimary: boolean
  CreatedAt: string
  UpdatedAt: string
}

export interface QaItem {
  ID: number
  knowledgeBaseID: number
  standardQuestion: string
  answer: string
  questionCount?: number
  questions?: QaQuestion[]
  CreatedAt: string
  UpdatedAt: string
}

export interface CreateQaItemRequest {
  knowledgeBaseID: number
  standardQuestion: string
  similarQuestions: string[]
  answer: string
}

export interface UpdateQaItemRequest {
  id: number
  standardQuestion: string
  similarQuestions: string[]
  answer: string
}

export interface QaItemSearch extends PageInfo {
  knowledgeBaseID: number
  keyword?: string
}

export interface ImportQaError {
  row: number
  message: string
}

export interface ImportQaResult {
  success: number
  failed: number
  errors?: ImportQaError[]
}
