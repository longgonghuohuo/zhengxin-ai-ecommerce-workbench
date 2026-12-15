import type { DocumentResponse } from './document'

// ================= 知识库基础类型 =================

export interface SplitterConfig {
  type?: string
  chunkSize?: number
  overlapSize?: number
  customSeparators?: string[]
}

export interface SplitterPreset {
  type: string
  name: string
  description?: string
  chunkSize: number
  overlapSize: number
  separators?: string[]
  recommended?: string[]
}

// ================= 知识库请求/响应类型 =================

export interface CreateKnowledgeBaseRequest {
  name: string
  description?: string
  tags?: string
  status?: number
  contentType?: 'document' | 'qa'
  visibilityScope?: 'private' | 'organization'
}

export interface UpdateKnowledgeBaseRequest {
  id: number
  name?: string
  description?: string
  tags?: string
  status?: number
  contentType?: 'document' | 'qa'
  visibilityScope?: 'private' | 'organization'
}

export interface KnowledgeBaseSearch {
  page?: number
  pageSize?: number
  name?: string
  keyword?: string
  tags?: string
  contentType?: 'document' | 'qa'
}

export interface SearchRequest {
  query: string
  topK?: number
  scoreThreshold?: number
  knowledgeBaseIDs: number[]
}

export interface SearchKnowledgeBaseRequest {
  query: string
  knowledgeBaseIDs: number[]
  topK?: number
  scoreThreshold?: number
}

export interface KnowledgeBaseResponse {
  ID: number
  name: string
  tags?: string
  documentCount?: number
  chunkCount?: number
  CreatedAt: string
  UpdatedAt: string
  description?: string
  status?: number
  contentType?: 'document' | 'qa'
  visibilityScope?: 'private' | 'organization'
}

// ================= 搜索/检索响应类型 =================

export interface SearchResult {
  id: number
  content: string
  metadata?: Record<string, unknown>
  score?: number
  source?: string
}

export interface KnowledgeRetrieveResult {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  score: number
  query: string
  source: number
  resourceType?: 'chunk' | 'qa'
  resourceID?: number
  qaItemID?: number | null
  matchedQuestion?: string
  answer?: string
  document: string
  kb?: KnowledgeBaseResponse
  document_info?: DocumentResponse | null
}

export type RetrieveKnowledgeBaseResponse = KnowledgeRetrieveResult[]

export type SearchKnowledgeBaseResponse = KnowledgeRetrieveResult[]
