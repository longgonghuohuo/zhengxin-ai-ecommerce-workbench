import type { NuwaModel, PageInfo } from '@/types'

/**
 * 主体：生成的「原料/参照物」（产品/人物/IP 形象等，生成时必须 1:1 忠实还原），
 * 供 AI 生图垫图与 agent 会话 @主体 使用。后端表 aig_subjects，组织级隔离。
 */
export interface Subject extends NuwaModel {
  name: string
  /** 白底/正面主图 URL */
  coverUrl: string
  /** 多角度参照图 URL 列表（含主图）；后端已解析为数组，恒非 null */
  imageList: string[]
  /** 还原要求/规格（生成时拼进提示词） */
  notes: string
  /** 默认生成提示词 */
  genPrompt: string
  /** 被引用生成次数（会话@主体/生成页垫图均累计） */
  usageCount: number
  /** 状态：1=启用 2=归档 */
  status: number
  orgId?: number | null
  createdBy?: number | null
}

export interface CreateSubjectRequest {
  name: string
  coverUrl?: string
  /** 提交时字段名是 images（后端存 JSON，读出来叫 imageList） */
  images?: string[]
  notes?: string
  genPrompt?: string
}

export interface UpdateSubjectRequest extends CreateSubjectRequest {
  ID: number
  /** 1=启用 2=归档；不传或 0=不改 */
  status?: number
}

export interface SubjectSearch extends PageInfo {
  keyword?: string
  /** 1=启用 2=归档；不传=全部 */
  status?: number
}

export const SUBJECT_STATUS_ACTIVE = 1
export const SUBJECT_STATUS_ARCHIVED = 2
