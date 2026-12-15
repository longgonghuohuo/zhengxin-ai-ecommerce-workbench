export interface AnalyzeReferenceRequest {
  imageUrls: string[]
}

export interface ReferenceImageAnalysis {
  index: number
  imageUrl: string
  summary: string
  dimensions: Record<string, string>
  uniqueElements: string[]
  forbiddenReuse: string[]
}

export interface ConsensusGene {
  key: string
  name: string
  rule: string
  sourceIndexes: number[]
  confidence: number
}

export interface AnalyzeReferenceResponse {
  /** 逐维度的中文短句，key 为维度 key */
  fields: Record<string, string>
  perImage: ReferenceImageAnalysis[]
  consensusGenes: ConsensusGene[]
  styleSummary: string
  regenPrompt: string
  analysisVersion: string
  analysisProof: string
  /** 后端从 B 类维度提炼的「视觉基因」，可直接用于出图 */
  stylePrompt: string
}

export type ProductCategory =
  | 'adult_apparel'
  | 'child_apparel'
  | 'footwear'
  | 'jewelry_accessory'
  | 'bag'
  | 'furniture'
  | 'appliance_electronics'
  | 'beauty_personal_care'
  | 'food_beverage'
  | 'packaged_goods'
  | 'other'

export type DisplayMode =
  'auto' | 'model_worn' | 'human_interaction' | 'product_only' | 'no_people_scene'

export interface AnalyzeProductRequest {
  imageUrls: string[]
  productInfo?: string
}

export interface ProductSemanticAnalysis {
  version: string
  productCategory: ProductCategory
  productType: string
  targetAudience: string
  recommendedMode: Exclude<DisplayMode, 'auto'>
  modelRequired: boolean
  modelProfile: string
  mustPreserve: string[]
  forbiddenChanges: string[]
  confidence: number
  rationale: string
}

export interface AnalyzeProductResponse {
  analysis: ProductSemanticAnalysis
  analysisProof: string
}

export interface StyleTable {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  coverUrl: string
  referenceImageUrls: string[]
  fields: Record<string, string>
  perImage: ReferenceImageAnalysis[]
  consensusGenes: ConsensusGene[]
  styleSummary: string
  regenPrompt: string
  stylePrompt: string
  analysisVersion: string
  usageCount: number
  orgId?: number | null
  createdBy?: number | null
}

export interface CreateStyleTableRequest {
  name: string
  coverUrl: string
  referenceImageUrls: string[]
  fields: Record<string, string>
  perImage: ReferenceImageAnalysis[]
  consensusGenes: ConsensusGene[]
  styleSummary: string
  regenPrompt: string
  stylePrompt: string
  analysisVersion: string
  analysisProof: string
}

export interface StyleTableSearch {
  page: number
  pageSize: number
  keyword?: string
}

/** 画面文字模式：纯图 / 带文案 */
export type TextMode = 'none' | 'withText'

export interface BatchGenerateRequest {
  modelId: number
  model: string
  stylePresetKey?: string
  stylePresetVersion?: string
  styleTableId?: number
  stylePrompt?: string
  productImageUrls: string[]
  productInfo?: string
  productAnalysis: ProductSemanticAnalysis
  productAnalysisProof: string
  displayMode: DisplayMode
  aspectRatio: string
  count: number
  textMode: TextMode
}

export interface BatchGenerateItem {
  taskId: number
  prompt: string
}

export interface BatchGenerateResponse {
  items: BatchGenerateItem[]
}

/** 出图任务状态。出图是异步的，页面靠轮询把成图显示出来。 */
export type TaskStatus = 'pending' | 'processing' | 'completed' | 'failed'

export interface TaskStatusItem {
  id: number
  status: TaskStatus
  imageUrls: string[]
  errorMessage: string
}

export interface TaskStatusResponse {
  items: TaskStatusItem[]
}

/** 官方编排的摄影风格；独立于有分析签名的私有 StyleTable。 */
export interface StylePreset {
  key: string
  version: string
  name: string
  category: string
  tags: string[]
  description: string
  referenceImageUrls: string[]
  rules: Array<{ dimension: string; rule: string }>
  samples: Array<{ imageUrl: string; observation: string }>
  suitableFor: string[]
  avoid: string[]
  provenance: string
  stylePrompt: string
}
