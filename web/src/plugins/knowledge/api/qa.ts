import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateQaItemRequest,
  ImportQaResult,
  QaItem,
  QaItemSearch,
  UpdateQaItemRequest,
} from '../types'

const qaApiBase = '/knowledge/qa'

export const getQaItemList = (params: QaItemSearch): Promise<PageResult<QaItem>> => {
  return service.get(`${qaApiBase}/getQaItemList`, { params })
}

export const getQaItem = (id: number): Promise<QaItem> => {
  return service.get(`${qaApiBase}/getQaItem`, { params: { id } })
}

export const createQaItem = (data: CreateQaItemRequest): Promise<void> => {
  return service.post(`${qaApiBase}/createQaItem`, data)
}

export const updateQaItem = (data: UpdateQaItemRequest): Promise<void> => {
  return service.put(`${qaApiBase}/updateQaItem`, data)
}

export const deleteQaItem = (id: number): Promise<void> => {
  return service.delete(`${qaApiBase}/deleteQaItem`, { params: { id } })
}

export const importQaCsv = async (knowledgeBaseID: number, file: File): Promise<ImportQaResult> => {
  const formData = new FormData()
  formData.append('knowledgeBaseID', String(knowledgeBaseID))
  formData.append('file', file)

  return service.post(`${qaApiBase}/importQaCsv`, formData)
}

export const downloadQaTemplate = async (): Promise<void> => {
  const response = await service({
    url: `${qaApiBase}/downloadQaTemplate`,
    method: 'get',
    responseType: 'blob',
  })

  const blobData = response instanceof Blob ? response : (response as { data?: Blob }).data
  if (!(blobData instanceof Blob)) {
    throw new Error('模板下载失败')
  }

  const blob = blobData
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = 'qa_knowledge_import_template.csv'
  link.click()
  window.URL.revokeObjectURL(url)
}

export const exportQaCsv = async (knowledgeBaseID: number): Promise<void> => {
  const response = await service({
    url: `${qaApiBase}/exportQaCsv`,
    method: 'get',
    params: { knowledgeBaseID },
    responseType: 'blob',
  })

  const rawResponse = response as { data?: Blob; headers?: Record<string, string> } | Blob
  const blobData = rawResponse instanceof Blob ? rawResponse : rawResponse.data
  if (!(blobData instanceof Blob)) {
    throw new Error('导出失败')
  }

  const disposition =
    rawResponse instanceof Blob ? '' : rawResponse.headers?.['content-disposition'] || ''
  const matchedFileName = disposition.match(/filename="?([^";]+)"?/)
  const fileName = matchedFileName?.[1] || `qa_knowledge_${knowledgeBaseID}_export.csv`

  const url = window.URL.createObjectURL(blobData)
  const link = document.createElement('a')
  link.href = url
  link.download = decodeURIComponent(fileName)
  link.click()
  window.URL.revokeObjectURL(url)
}
