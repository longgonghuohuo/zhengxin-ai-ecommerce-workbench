import type { NuwaModel, PageInfo } from '@/types'

// 提示词类型（沿用 OpenPromptStudio 的分类）
export type PromptSubType = 'normal' | 'style' | 'quality' | 'command'

export interface PromptDictWord extends NuwaModel {
  text: string
  langZh: string
  subType: PromptSubType
  dir: string
  alias: string
  desc: string
  sort: number
  enabled: boolean
  createdBy?: number
}

export interface CreatePromptDictWordRequest {
  text: string
  langZh?: string
  subType?: PromptSubType
  dir?: string
  alias?: string
  desc?: string
  sort?: number
  enabled?: boolean
}

export interface UpdatePromptDictWordRequest extends CreatePromptDictWordRequest {
  id: number
}

export interface PromptDictWordSearch extends PageInfo {
  subType?: PromptSubType | ''
  dir?: string
}

// 词典分类树节点
export interface PromptDictTreeNode {
  name: string
  fullPath: string
  children: PromptDictTreeNode[]
  words: PromptDictWord[]
}

export interface BatchImportPromptDictItem {
  text: string
  langZh?: string
  subType?: string
  dir?: string
  alias?: string
  desc?: string
}

export interface BatchImportPromptDictRequest {
  items: BatchImportPromptDictItem[]
  overwrite?: boolean
}

export interface BatchImportPromptDictResult {
  created: number
  updated: number
  skipped: number
}

export interface TranslatePromptRequest {
  text: string
  target?: 'zh' | 'en'
}

export interface TranslatePromptResult {
  source: string
  result: string
  lang: 'zh' | 'en'
}
