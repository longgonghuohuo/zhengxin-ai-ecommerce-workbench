import type { PageInfo } from '@/types'

export type AmazonMainImageTaskStatus =
  'queued' | 'planning' | 'generating' | 'partial_succeeded' | 'succeeded' | 'failed'

export type AmazonMainImageResultStatus = 'queued' | 'processing' | 'succeeded' | 'failed'

export interface AmazonMainImageConfig {
  maxProductImages: number
  maxReferenceImages: number
  outputCount: number
  outputWidth: number
  outputHeight: number
  planningAvailable: boolean
  planningUnavailableReason?: string
  visionModel?: string
  generationAvailable: boolean
  generationUnavailableReason?: string
  imageModel?: string
  marketplace: string
  outputLocale: string
  skillVersion: string
}

export interface AmazonMainImageTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  sourceOrgId: number | null
  ownerId: number
  status: AmazonMainImageTaskStatus
  productCount: number
  referenceCount: number
  outputCount: number
  resultCount: number
  productName: string
  amazonCategory: string
  productFacts: string
  targetAudience: string
  useScenarios: string
  styleInstruction: string
  plan: AmazonMainImageVisualPlan
  planVersion: string
  visionModelId?: number
  visionModelName: string
  imageModelId?: number
  imageModelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface AmazonMainImageAssetSummary {
  ID: number
  name: string
  originalFilename: string
  mimeType: string
  fileSize: number
  width: number
  height: number
  processingStatus: 'pending' | 'processing' | 'ready' | 'failed'
}

export interface AmazonMainImageResult {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  taskId: number
  slot: number
  referenceAssetId?: number
  generatedAssetId?: number
  visualRole: string
  headline: string
  supportingCopy: string
  planSummary: string
  prompt: string
  status: AmazonMainImageResultStatus
  modelId?: number
  modelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface AmazonMainImageResultItem {
  result: AmazonMainImageResult
  reference?: AmazonMainImageAssetSummary
  generated?: AmazonMainImageAssetSummary
}

export interface AmazonMainImageVisualPlanSlot {
  slot: number
  referencePosition: number
  imageType: 'main' | 'secondary'
  visualRole: string
  headline: string
  supportingCopy: string
  composition: string
  scene: string
  lighting: string
  sellingPoint: string
  textLayout: string
  generationPrompt: string
}

export interface AmazonMainImageVisualPlan {
  summary?: string
  slots?: AmazonMainImageVisualPlanSlot[]
}

export interface AmazonMainImageTaskDetail {
  task: AmazonMainImageTask
  products: AmazonMainImageAssetSummary[]
  references: AmazonMainImageAssetSummary[]
  results: AmazonMainImageResultItem[]
}

export interface CreateAmazonMainImageTaskRequest {
  productAssetIds: number[]
  referenceAssetIds: number[]
  productName: string
  amazonCategory: string
  productFacts: string
  targetAudience: string
  useScenarios: string
  styleInstruction: string
}

export interface AmazonMainImageTaskSearch extends PageInfo {
  status?: AmazonMainImageTaskStatus
}
