import service from '@/lib/axios'
import { getErrorMessage } from '@/lib/http-error'
import type { CustomAxiosRequestConfig } from '@/lib/axios'
import type {
  GenericAnalysisPayload,
  NeigongApiPayload,
  ProductAnalysisConfig,
  ProductAnalysisKnowledgeBaseOption,
} from '../types'

const PREFIX = '/productAnalysis'

const errorData = (error: unknown): Record<string, unknown> | undefined => {
  if (!error || typeof error !== 'object') return undefined
  const data = (error as { data?: unknown }).data
  return data && typeof data === 'object' ? (data as Record<string, unknown>) : undefined
}

export const getProductAnalysisConfig = (): Promise<ProductAnalysisConfig> =>
  service.get(
    `${PREFIX}/getConfig`,
    { donNotShowLoading: true, donNotShowError: true } as CustomAxiosRequestConfig
  )

export const getProductAnalysisKnowledgeBases = async (): Promise<
  ProductAnalysisKnowledgeBaseOption[]
> => {
  const result = await service.get<never, ProductAnalysisKnowledgeBaseOption[]>(
    `${PREFIX}/getKnowledgeBaseOptions`,
    { donNotShowLoading: true, donNotShowError: true } as CustomAxiosRequestConfig
  )
  return result ?? []
}

// 从鉴权接口下载示例使用说明。
export const downloadProductAnalysisGuide = async (): Promise<Blob> => {
  const response = await service.get(`${PREFIX}/downloadUsageGuide`, {
    responseType: 'blob',
    donNotShowLoading: true,
  } as CustomAxiosRequestConfig)
  const blob = response instanceof Blob ? response : (response as { data?: unknown })?.data
  if (!(blob instanceof Blob)) throw new Error('使用说明下载失败')
  return blob
}

export const analyzeProduct = async (
  formData: FormData,
  signal?: AbortSignal
): Promise<GenericAnalysisPayload> => {
  try {
    return await service.post(`${PREFIX}/analyze`, formData, {
      signal,
      timeout: 160_000,
      donNotShowLoading: true,
      donNotShowError: true,
    } as CustomAxiosRequestConfig)
  } catch (error) {
    const data = errorData(error)
    if (data) {
      return {
        ...data,
        error: typeof data.error === 'string' ? data.error : getErrorMessage(error, '分析失败'),
      }
    }
    throw error
  }
}

export const analyzeNeigongTask = async (
  task: Record<string, unknown>,
  signal?: AbortSignal
): Promise<NeigongApiPayload> => {
  try {
    return await service.post(
      `${PREFIX}/analyzeNeigong`,
      { task },
      {
        signal,
        timeout: 160_000,
        donNotShowLoading: true,
        donNotShowError: true,
      } as CustomAxiosRequestConfig
    )
  } catch (error) {
    const data = errorData(error)
    if (data?.ok === false) return data
    throw error
  }
}
