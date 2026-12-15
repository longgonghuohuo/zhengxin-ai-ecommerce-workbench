import type { PageInfo } from '@/types'

export interface KnowledgeLogOperator {
  ID: number
  userName?: string
  nickName?: string
  headerImg?: string
}

export interface KnowledgeActivityLog {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  knowledgeBaseID: number
  orgId?: number
  resourceType: string
  resourceID: number
  action: string
  source: string
  level: string
  message: string
  detail?: string
  documentID?: number | null
  chunkID?: number | null
  operatorID?: number | null
  operator?: KnowledgeLogOperator | null
  documentDelta: number
  chunkDelta: number
}

export interface KnowledgeActivityTrendPoint {
  date: string
  activityCount: number
  documentCount: number
  chunkCount: number
}

export interface KnowledgeActivityActionStat {
  action: string
  count: number
}

export interface KnowledgeActivitySummary {
  startDate?: string
  endDate?: string
  currentDocumentCount: number
  currentChunkCount: number
  activityCount: number
  activityDays: number
  successCount: number
  failureCount: number
  uploadCount: number
  reprocessCount: number
  deleteCount: number
  chunkEditCount: number
  trend: KnowledgeActivityTrendPoint[]
  actionStats: KnowledgeActivityActionStat[]
}

export interface KnowledgeActivitySummaryRequest {
  knowledgeBaseID?: number
  startDate?: string
  endDate?: string
}

export interface KnowledgeActivityLogSearch extends PageInfo {
  knowledgeBaseID?: number
  action?: string
  resourceType?: string
  source?: string
  startDate?: string
  endDate?: string
}
