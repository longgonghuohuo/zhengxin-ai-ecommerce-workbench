export interface ProductAnalysisConfig {
  available: boolean
  reason: 'available' | 'engine_not_configured' | 'default_model_not_ready'
  maxUploadBytes: number
  maxKnowledgeBaseIDs: number
  maxKnowledgeContextChars: number
}

export interface ProductAnalysisKnowledgeBaseOption {
  id: number
  name: string
  description: string
  contentType: 'document' | 'qa' | string
  documentCount: number
}

export interface GenericAnalysisPayload {
  module?: string
  result?: string
  error?: string
  code?: string
  fileSummary?: Record<string, number>
}

export type NeigongApiPayload = Record<string, unknown>
