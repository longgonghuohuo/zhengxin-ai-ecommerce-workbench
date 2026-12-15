import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  CreateKnowledgeBaseRequest,
  UpdateKnowledgeBaseRequest,
  KnowledgeBaseSearch,
  SearchRequest,
  SearchKnowledgeBaseRequest,
  KnowledgeRetrieveResult,
  KnowledgeBaseResponse,
  SplitterPreset,
} from '../types'

// ================= API 路径常量 =================

const knowledgeApiBase = '/knowledge'

// ==================== 知识库 API ====================

/**
 * 创建知识库
 * @param data 知识库创建请求参数
 * @returns 创建的知识库信息
 */
export const createKnowledgeBase = (data: CreateKnowledgeBaseRequest): Promise<void> => {
  return service.post(`${knowledgeApiBase}/createKnowledgeBase`, data)
}

/**
 * 删除知识库
 * @param id 知识库ID
 */
export const deleteKnowledgeBase = (id: number): Promise<void> => {
  return service.delete(`${knowledgeApiBase}/deleteKnowledgeBase`, { params: { id } })
}

/**
 * 更新知识库
 * @param data 知识库更新请求参数
 * @returns 更新后的知识库信息
 */
export const updateKnowledgeBase = (data: UpdateKnowledgeBaseRequest): Promise<void> => {
  return service.put(`${knowledgeApiBase}/updateKnowledgeBase`, data)
}

/**
 * 获取知识库详情
 * @param id 知识库ID
 * @returns 知识库信息
 */
export const getKnowledgeBase = (id: number): Promise<KnowledgeBaseResponse> => {
  return service.get(`${knowledgeApiBase}/getKnowledgeBase`, { params: { id } })
}

/**
 * 获取知识库列表
 * @param params 查询参数
 * @returns 知识库分页列表
 */
export const getKnowledgeBaseList = (
  params: KnowledgeBaseSearch
): Promise<PageResult<KnowledgeBaseResponse>> => {
  return service.get(`${knowledgeApiBase}/getKnowledgeBaseList`, { params })
}

/**
 * 检索知识库
 * @param payload 检索请求参数
 * @returns 检索结果
 */
export const retrieveKnowledgeBase = (
  payload: SearchRequest
): Promise<KnowledgeRetrieveResult[]> => {
  return service.post(`${knowledgeApiBase}/retrieveKnowledgeBase`, payload)
}

/**
 * 搜索知识库
 * @param payload 搜索请求参数
 * @returns 搜索结果
 */
export const searchKnowledgeBase = (
  payload: SearchKnowledgeBaseRequest
): Promise<KnowledgeRetrieveResult[]> => {
  return service.post(`${knowledgeApiBase}/retrieveKnowledgeBase`, payload)
}

/**
 * 获取文本分割器预设配置
 * @returns 分割器预设列表
 */
export const getSplitterPresets = (): Promise<SplitterPreset[]> => {
  return service.get(`${knowledgeApiBase}/document/getSplitterPresets`)
}
