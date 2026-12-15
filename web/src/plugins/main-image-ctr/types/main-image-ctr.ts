import type { NuwaModel, PageInfo } from '@/types'

export type MainImageCTRStatus = 'queued' | 'processing' | 'succeeded' | 'failed' | 'billing_failed'

export type BillingStatus = 'pending' | 'charged' | 'failed'
export type Confidence = 'high' | 'medium' | 'low' | ''
export type Grade = 'A' | 'B' | 'C' | 'D' | ''

export interface MainImageCTRConfig {
  analysisPointsPerImage: number
  generationPoints: number
  maxImages: number
  maxFileSizeMB: number
  platforms: string[]
  placements: string[]
  goal: 'click_through_rate'
  analysisAvailable: boolean
  analysisUnavailableReason?: string
  analysisModel?: string
  generationAvailable: boolean
  generationUnavailableReason?: string
  generationModel?: string
}

export interface MainImageCTRTask extends NuwaModel {
  orgId: number | null
  sourceOrgId: number | null
  ownerId: number
  productId: number | null
  status: MainImageCTRStatus
  productName: string
  productCategory: string
  platform: string
  productPrice: string
  targetAudience: string
  sellingPoints: string
  usageScene: string
  placement: string
  goal: 'click_through_rate'
  imageCount: number
  confidence: Confidence
  highestScore: number
  recommendedPosition: number
  analysisPoints: number
  billingStatus: BillingStatus
  modelId: number | null
  modelName: string
  promptVersion: string
  errorMessage: string
  startedAt: string | null
  finishedAt: string | null
}

export interface MainImageCTRTaskImage extends NuwaModel {
  taskId: number
  assetId: number
  assetVersionId: number | null
  position: number
  role: 'primary' | 'backup' | ''
  confidence: Confidence
  score: number
  grade: Grade
  primaryAdvice: string
  recognitionScore: number
  sellingPointScore: number
  platformFitScore: number
  professionalScore: number
  clickMotivationScore: number
  visualAppealScore: number
  strengths: string[]
  suggestions: string[]
  generationPrompt: string
}

export interface MainImageCTRGeneration extends NuwaModel {
  taskImageId: number
  orgId: number | null
  ownerId: number
  sourceAssetId: number
  generatedAssetId: number | null
  status: MainImageCTRStatus
  prompt: string
  modelId: number | null
  modelName: string
  points: number
  billingStatus: BillingStatus
  errorMessage: string
  startedAt: string | null
  finishedAt: string | null
}

export interface MainImageCTRTaskDetail {
  task: MainImageCTRTask
  images: MainImageCTRTaskImage[]
  generations: MainImageCTRGeneration[]
}

export interface CreateMainImageCTRTaskInput {
  assetIds: number[]
  productId?: number
  assetVersionIds?: number[]
  productName: string
  productCategory: string
  platform: string
  productPrice: string
  targetAudience: string
  sellingPoints: string
  usageScene: string
  placement: string
  goal: 'click_through_rate'
}

export interface MainImageCTRTaskListSearch extends PageInfo {
  status?: MainImageCTRStatus
  productId?: number
}

export interface CreateMainImageCTRGenerationInput {
  taskImageId: number
  prompt: string
}

export interface MainImageCTRFormValues {
  productName: string
  productCategory: string
  platform: string
  productPrice: string
  targetAudience: string
  sellingPoints: string
  usageScene: string
  placement: string
}
