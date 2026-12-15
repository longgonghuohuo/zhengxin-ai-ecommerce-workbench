import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  PromptDictWord,
  PromptDictWordSearch,
  CreatePromptDictWordRequest,
  UpdatePromptDictWordRequest,
  PromptDictTreeNode,
  BatchImportPromptDictRequest,
  BatchImportPromptDictResult,
  TranslatePromptRequest,
  TranslatePromptResult,
} from '../types'

export const createPromptDictWord = async (
  data: CreatePromptDictWordRequest
): Promise<PromptDictWord> => {
  return await service.post('/aiImageGen/promptDict/create', data)
}

export const updatePromptDictWord = async (
  data: UpdatePromptDictWordRequest
): Promise<void> => {
  await service.put('/aiImageGen/promptDict/update', data)
}

export const deletePromptDictWord = async (id: number): Promise<void> => {
  await service.delete('/aiImageGen/promptDict/delete', { params: { id } })
}

export const getPromptDictWord = async (id: number): Promise<PromptDictWord> => {
  return await service.get('/aiImageGen/promptDict/get', { params: { id } })
}

export const getPromptDictWordList = async (
  params: PromptDictWordSearch
): Promise<PageResult<PromptDictWord>> => {
  return await service.get('/aiImageGen/promptDict/list', { params })
}

export const getAllPromptDictWords = async (): Promise<PromptDictWord[]> => {
  return await service.get('/aiImageGen/promptDict/all')
}

export const getPromptDictTree = async (): Promise<PromptDictTreeNode[]> => {
  return await service.get('/aiImageGen/promptDict/tree')
}

export const batchImportPromptDict = async (
  data: BatchImportPromptDictRequest
): Promise<BatchImportPromptDictResult> => {
  return await service.post('/aiImageGen/promptDict/batchImport', data)
}

export const translatePrompt = async (
  data: TranslatePromptRequest
): Promise<TranslatePromptResult> => {
  return await service.post('/aiImageGen/promptDict/translate', data)
}

// 母提示词批量繁殖：一段母提示词 → N 条同风格变体提示词
export const expandPrompts = async (data: {
  masterPrompt: string
  instruction?: string
  count: number
  forVideo?: boolean
}): Promise<{ prompts: string[] }> => {
  return await service.post('/aiImageGen/promptDict/expandPrompts', data)
}
