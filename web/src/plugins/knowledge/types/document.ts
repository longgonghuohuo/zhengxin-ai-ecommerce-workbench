import type { SplitterConfig } from './knowledge'

// ================= 文档请求/响应类型 =================

export interface GetDocumentListRequest {
  knowledgeBaseID: number
  page?: number
  pageSize?: number
  keyword?: string
}

export interface UploadDocumentRequest {
  fileUrls: string[]
  knowledgeBaseID: number
  splitterConfig?: SplitterConfig
}

export interface BatchDeleteDocumentsRequest {
  documentIDs: number[]
}

export interface DocumentResponse {
  ID: number
  title?: string
  knowledgeBaseID: number
  processStatus: number
  CreatedAt: string
  UpdatedAt: string
  name?: string
  content?: string
  status?: number
  processingStatus?: number
  errorMessage?: string
  metadata?: Record<string, unknown>
  chunkCount?: number
  fileSize?: number
  fileType?: string
  filePath?: string
  totalPages?: number
}

// ================= 文档块相关类型 =================

export interface ChunkInfo {
  ID: number
  content: string
  documentID: number
  vectorID?: string
  metadata?: Record<string, unknown>
  position?: number
  tokens?: number
  CreatedAt: string
  UpdatedAt: string
}

export interface CreateChunkRequest {
  documentID?: number
  knowledgeBaseID: number
  content: string
}

export interface UpdateChunkRequest {
  ID: number
  content: string
}

export interface DeleteChunkRequest {
  chunkID: number
}

export interface AttachmentUploadResult {
  url: string
  name: string
}

export interface BatchDeleteChunksRequest {
  chunkIDs: number[]
}

export type ChunkResponse = ChunkInfo

export interface DocumentProcessStatus {
  ID: number
  status: number
  processingStatus: number
  processStatus?: number
  progress?: number
  errorMessage?: string
  lastUpdated: string
}
