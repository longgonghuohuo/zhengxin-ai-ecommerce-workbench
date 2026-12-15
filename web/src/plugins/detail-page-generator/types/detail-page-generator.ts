import type { PageInfo } from '@/types'

export type DetailPageTaskStatus = 'queued' | 'processing' | 'succeeded' | 'failed'

/** reference: 对照参考详情页逐张复刻；module: 按内置详情模块编排出图。 */
export type DetailPageTaskMode = 'reference' | 'module' | 'product_set'
export type ProductSetRole = 'white_background' | 'usage_scene' | 'detail_closeup' | 'selling_point'
export interface ProductSetItem {
  code: ProductSetRole
  count: number
}

export interface DetailPageModule {
  code: string
  name: string
  subtitle: string
}

export interface DetailPagePlatform {
  code: string
  name: string
  aspectRatio: string
}

export interface DetailPageLanguage {
  code: string
  name: string
}

export interface DetailPageGeneratorConfig {
  maxProductImages: number
  maxReferenceImages: number
  maxModules: number
  maxProductSetImages: number
  maxProductSetPerRole: number
  productSetRoles: DetailPageModule[]
  generationAvailable: boolean
  generationUnavailableReason?: string
  generationModel?: string
  modules: DetailPageModule[]
  platforms: DetailPagePlatform[]
  languages: DetailPageLanguage[]
}

export interface DetailPageGeneratorTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number
  sourceOrgId: number
  ownerId: number
  status: DetailPageTaskStatus
  productCount: number
  referenceCount: number
  resultCount: number
  prompt: string
  mode: DetailPageTaskMode
  platform: string
  language: string
  sellingPoints: string
  moduleCount: number
  settingsExtra: string
  modelId?: number
  modelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface DetailPageAssetSummary {
  ID: number
  name: string
  originalFilename: string
  mimeType: string
  fileSize: number
  width: number
  height: number
  processingStatus: 'pending' | 'processing' | 'ready' | 'failed'
}

export interface DetailPageGeneratorResult {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  taskId: number
  referenceAssetId: number
  moduleCode: string
  slotIndex: number
  generatedAssetId?: number
  status: DetailPageTaskStatus
  prompt: string
  modelId?: number
  modelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface DetailPageGeneratorResultItem {
  result: DetailPageGeneratorResult
  /** module 模式没有参考图，后端此时不下发该字段。 */
  reference?: DetailPageAssetSummary
  moduleName?: string
  generated?: DetailPageAssetSummary
}

export interface DetailPageGeneratorTaskDetail {
  task: DetailPageGeneratorTask
  products: DetailPageAssetSummary[]
  references: DetailPageAssetSummary[]
  results: DetailPageGeneratorResultItem[]
}

export interface CreateDetailPageTaskRequest {
  mode: DetailPageTaskMode
  productAssetIds: number[]
  referenceAssetIds?: number[]
  prompt: string
  platform?: string
  language?: string
  sellingPoints?: string
  moduleCodes?: string[]
  productSetItems?: ProductSetItem[]
}

export interface GenerateSellingPointsRequest {
  mode?: 'module' | 'product_set'
  productAssetIds: number[]
  platform: string
  language: string
  hint?: string
}

export interface SellingPointsResult {
  sellingPoints: string
}

export interface DetailPageTaskSearch extends PageInfo {
  mode?: DetailPageTaskMode
  status?: DetailPageTaskStatus
}
