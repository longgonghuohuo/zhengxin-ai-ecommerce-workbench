import service from '@/lib/axios'
import { uploadFileDirectlyToQiniu } from '@/lib/upload'
import type { PageResult } from '@/types'
import type {
  AttachmentUploadResult,
  BatchDeleteDocumentsRequest,
  BatchDeleteChunksRequest,
  ChunkResponse,
  CreateChunkRequest,
  DeleteChunkRequest,
  DocumentProcessStatus,
  DocumentResponse,
  GetDocumentListRequest,
  UpdateChunkRequest,
  UploadDocumentRequest,
} from '../types'

const knowledgeApiBase = '/knowledge'
const documentApi = `${knowledgeApiBase}/document`
const chunkApi = `${knowledgeApiBase}/chunk`

export const getDocumentList = (
  params: GetDocumentListRequest
): Promise<PageResult<DocumentResponse>> => {
  return service.get(`${documentApi}/getDocumentList`, {
    params: {
      ...params,
      title: params.keyword,
    },
  })
}

export const getDocumentDetail = (id: number): Promise<DocumentResponse> => {
  return service.get(`${documentApi}/getDocumentDetail`, { params: { id } })
}

export const deleteDocument = (id: number): Promise<void> => {
  return service.delete(`${documentApi}/deleteDocumentByIds`, {
    data: { documentIDs: [id] },
  })
}

export const uploadDocument = (data: UploadDocumentRequest): Promise<void> => {
  return service.post(`${documentApi}/uploadDocument`, data)
}

export const getProcessStatus = (id: number): Promise<DocumentProcessStatus> => {
  return service.get(`${documentApi}/getProcessStatus`, { params: { id } })
}

export const reprocessDocument = (id: number): Promise<void> => {
  return service.post(`${documentApi}/reprocessDocument`, null, {
    params: { id },
  })
}

export const batchDeleteDocuments = (data: BatchDeleteDocumentsRequest): Promise<void> => {
  return service.delete(`${documentApi}/deleteDocumentByIds`, { data })
}

export const getChunkList = (params: {
  documentID: number
  page?: number
  pageSize?: number
  content?: string
}): Promise<PageResult<ChunkResponse>> => {
  return service.get(`${chunkApi}/getChunkList`, { params })
}

export const getChunkDetail = (id: number): Promise<ChunkResponse> => {
  return service.get(`${chunkApi}/getChunkDetail`, { params: { id } })
}

export const createChunk = (data: CreateChunkRequest): Promise<void> => {
  return service.post(`${chunkApi}/createChunk`, data)
}

export const updateChunk = (data: UpdateChunkRequest): Promise<void> => {
  return service.put(`${chunkApi}/updateChunk`, data)
}

export const deleteChunk = (data: DeleteChunkRequest): Promise<void> => {
  return service.delete(`${chunkApi}/deleteChunk`, { data })
}

export const batchDeleteChunks = (data: BatchDeleteChunksRequest): Promise<void> => {
  return service.delete(`${chunkApi}/batchDeleteChunks`, { data })
}

/**
 * 上传知识附件：七牛直传（不走后端中转），支持大文件与上传进度回调
 */
export const uploadKnowledgeAttachment = async (
  file: File,
  onProgress?: (percent: number) => void
): Promise<AttachmentUploadResult> => {
  const url = await uploadFileDirectlyToQiniu(file, 'knowledge/attachments', onProgress)

  return {
    url,
    name: file.name,
  }
}
