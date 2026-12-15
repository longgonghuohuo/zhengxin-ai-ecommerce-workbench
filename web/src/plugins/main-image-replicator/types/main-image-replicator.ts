import type { PageInfo } from '@/types'

export type MainImageReplicatorTaskStatus =
  'queued' | 'planning' | 'generating' | 'partial_succeeded' | 'succeeded' | 'failed'

export type MainImageReplicatorResultStatus = 'queued' | 'processing' | 'succeeded' | 'failed'

export interface MainImageReplicatorConfig {
  maxProductImages: number
  maxReferenceImages: number
  outputCount: number
  outputWidth: number
  outputHeight: number
  outputSizingMode?: 'reference_aspect_ratio'
  outputAspectTolerance?: number
  planningAvailable: boolean
  planningUnavailableReason?: string
  visionModel?: string
  generationAvailable: boolean
  generationUnavailableReason?: string
  imageModel?: string
}

export interface MainImageReplicatorTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  sourceOrgId: number | null
  ownerId: number
  status: MainImageReplicatorTaskStatus
  productCount: number
  referenceCount: number
  outputCount: number
  resultCount: number
  productDescription: string
  styleInstruction: string
  plan: MainImageVisualPlan
  planVersion: string
  visionModelId?: number
  visionModelName: string
  imageModelId?: number
  imageModelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface MainImageAssetSummary {
  ID: number
  name: string
  originalFilename: string
  mimeType: string
  fileSize: number
  width: number
  height: number
  processingStatus: 'pending' | 'processing' | 'ready' | 'failed'
}

export interface MainImageReplicatorResult {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  taskId: number
  slot: number
  referenceAssetId: number
  generatedAssetId?: number
  referenceWidth?: number
  referenceHeight?: number
  outputWidth?: number
  outputHeight?: number
  outputAspectRatio?: string
  visualRole: string
  planSummary: string
  prompt: string
  status: MainImageReplicatorResultStatus
  modelId?: number
  modelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface MainImageReplicatorResultItem {
  result: MainImageReplicatorResult
  reference: MainImageAssetSummary
  generated?: MainImageAssetSummary
}

export interface MainImageVisualPlanSlot {
  slot: number
  referencePosition: number
  referenceWidth?: number
  referenceHeight?: number
  referenceAspectRatio?: string
  referenceOrientation?: 'square' | 'portrait' | 'landscape'
  outputWidth?: number
  outputHeight?: number
  visualRole: string
  salesIntent?: string
  derivationReason?: string
  shotType?: string
  cameraAngle?: string
  subjectPlacement?: string
  subjectScale?: string
  composition: string
  scene: string
  lighting: string
  colorPalette?: string
  sellingPoint: string
  sellingPointEvidence?: string
  textLayout: string
  mandatoryElements?: string[]
  forbiddenElements?: string[]
  generationPrompt: string
}

export interface MainImageVisualPlan {
  summary?: string
  setStrategy?: string
  productFacts?: string[]
  slots?: MainImageVisualPlanSlot[]
}

export interface MainImageReplicatorTaskDetail {
  task: MainImageReplicatorTask
  products: MainImageAssetSummary[]
  references: MainImageAssetSummary[]
  results: MainImageReplicatorResultItem[]
}

export interface CreateMainImageReplicatorTaskRequest {
  productAssetIds: number[]
  referenceAssetIds: number[]
  productDescription: string
  styleInstruction: string
}

export interface MainImageReplicatorTaskSearch extends PageInfo {
  status?: MainImageReplicatorTaskStatus
}
