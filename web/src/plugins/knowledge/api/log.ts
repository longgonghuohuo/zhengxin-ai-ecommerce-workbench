import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  KnowledgeActivityLog,
  KnowledgeActivityLogSearch,
  KnowledgeActivitySummary,
  KnowledgeActivitySummaryRequest,
} from '../types'

const knowledgeLogApiBase = '/knowledge/log'

export const getKnowledgeActivitySummary = (
  params: KnowledgeActivitySummaryRequest
): Promise<KnowledgeActivitySummary> => {
  return service.get(`${knowledgeLogApiBase}/getKnowledgeActivitySummary`, { params })
}

export const getKnowledgeActivityList = (
  params: KnowledgeActivityLogSearch
): Promise<PageResult<KnowledgeActivityLog>> => {
  return service.get(`${knowledgeLogApiBase}/getKnowledgeActivityList`, { params })
}
