import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AnalyzeReferenceRequest,
  AnalyzeReferenceResponse,
  AnalyzeProductRequest,
  AnalyzeProductResponse,
  BatchGenerateRequest,
  BatchGenerateResponse,
  CreateStyleTableRequest,
  StyleTable,
  StylePreset,
  StyleTableSearch,
  TaskStatusResponse,
} from '../types'

const API_BASE = '/styleClone'
// Analysis uses its own progress button, inline error and mutation toast.
const ANALYSIS_REQUEST_OPTIONS = { donNotShowLoading: true, donNotShowError: true }

export const analyzeReference = async (
  data: AnalyzeReferenceRequest
): Promise<AnalyzeReferenceResponse> =>
  await service.post(`${API_BASE}/analyzeReference`, data, {
    // The server allows 240 seconds for multi-image analysis.
    timeout: 270_000,
    ...ANALYSIS_REQUEST_OPTIONS,
  })

export const analyzeProduct = async (
  data: AnalyzeProductRequest
): Promise<AnalyzeProductResponse> =>
  await service.post(`${API_BASE}/analyzeProduct`, data, {
    timeout: 210_000,
    ...ANALYSIS_REQUEST_OPTIONS,
  })

export const createStyleTable = async (data: CreateStyleTableRequest): Promise<StyleTable> =>
  await service.post(`${API_BASE}/createStyleTable`, data)

export const getStyleTableList = async (
  params: StyleTableSearch
): Promise<PageResult<StyleTable>> => {
  const result: PageResult<StyleTable> = await service.get(`${API_BASE}/getStyleTableList`, {
    params,
  })
  return { ...result, list: result.list ?? [] }
}

export const getStyleTable = async (id: number): Promise<StyleTable> =>
  await service.get(`${API_BASE}/getStyleTable`, { params: { id } })

export const deleteStyleTable = async (id: number): Promise<void> => {
  await service.delete(`${API_BASE}/deleteStyleTable`, { params: { id } })
}

export const batchGenerate = async (data: BatchGenerateRequest): Promise<BatchGenerateResponse> =>
  await service.post(`${API_BASE}/batchGenerate`, data)

export const getTaskStatus = async (taskIds: number[]): Promise<TaskStatusResponse> =>
  await service.post(`${API_BASE}/getTaskStatus`, { taskIds })

export const getStylePresetList = async (): Promise<StylePreset[]> =>
  (await service.get<never, StylePreset[]>(`${API_BASE}/getStylePresetList`)) ?? []
