import type { PageInfo } from '@/types'

export type BuyerShowPhotographerTaskStatus =
  'queued' | 'generating' | 'partial_succeeded' | 'succeeded' | 'failed'

export type BuyerShowPhotographerResultStatus = 'queued' | 'processing' | 'succeeded' | 'failed'

/** 与后端 model.Scene* 常量一一对应 */
export type BuyerShowScene =
  'home_lifestyle' | 'commute' | 'unboxing' | 'handheld_detail' | 'outdoor_lifestyle'

export interface BuyerShowSceneOption {
  value: BuyerShowScene
  label: string
  description: string
}

export interface BuyerShowPhotographerConfig {
  maxProductImages: number
  outputCount: number
  outputWidth: number
  outputHeight: number
  scenes: BuyerShowSceneOption[]
  visualRoles: string[]
  generationAvailable: boolean
  generationUnavailableReason?: string
  imageModel?: string
}

export interface BuyerShowPhotographerTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  ownerId: number
  status: BuyerShowPhotographerTaskStatus
  scene: BuyerShowScene
  productCount: number
  outputCount: number
  resultCount: number
  productDescription: string
  styleInstruction: string
  promptVersion: string
  imageModelId?: number
  imageModelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface BuyerShowAssetSummary {
  ID: number
  name: string
  originalFilename: string
  mimeType: string
  fileSize: number
  width: number
  height: number
  /** 与主线 media_library 的 ProcessingStatusReady/Failed 对齐，只有这两态 */
  processingStatus: 'ready' | 'failed'
}

export interface BuyerShowPhotographerResult {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  taskId: number
  slot: number
  generatedAssetId?: number
  visualRole: string
  prompt: string
  status: BuyerShowPhotographerResultStatus
  modelId?: number
  modelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface BuyerShowPhotographerResultItem {
  result: BuyerShowPhotographerResult
  generated?: BuyerShowAssetSummary
}

export interface BuyerShowPhotographerTaskDetail {
  task: BuyerShowPhotographerTask
  products: BuyerShowAssetSummary[]
  results: BuyerShowPhotographerResultItem[]
}

export interface CreateBuyerShowPhotographerTaskRequest {
  productAssetIds: number[]
  scene: BuyerShowScene
  productDescription: string
  styleInstruction: string
}

export interface BuyerShowPhotographerTaskSearch extends PageInfo {
  status?: BuyerShowPhotographerTaskStatus
}
