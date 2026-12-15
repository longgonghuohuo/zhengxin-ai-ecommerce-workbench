import type { PageInfo } from '@/types'

export type FissionTaskStatus =
  | 'analysis_queued'
  | 'analyzing'
  | 'analysis_ready'
  | 'planning'
  | 'plans_ready'
  | 'generating'
  | 'completed'
  | 'failed'

export type FissionPlanStatus =
  | 'draft'
  | 'blocked'
  | 'queued'
  | 'processing'
  | 'succeeded'
  | 'failed'

export type ValidationLevel = 'error' | 'warn'

export interface ValidationViolation {
  level: ValidationLevel
  rule: string
  detail: string
}

export interface FissionDirection {
  id: string
  label: string
  hint: string
}

export interface BenefitOption {
  code: string
  combo: string
  bottom: string
}

export interface RulePackOptionMenus {
  titles: string[]
  benefits: BenefitOption[]
  prices: string[]
  layouts: string[]
}

export interface RulePack {
  id: string
  name: string
  description: string
  maxBlockChars: number
  directions: FissionDirection[]
  copyRules: string[]
  visualRules: string[]
  fidelityRules: string[]
  bannedTerms: string[]
  bannedBackgroundTerms: string[]
  optionMenus: RulePackOptionMenus
}

export interface FissionCopyOptions {
  title: string
  benefitCodes: string[]
  prices: string[]
  layout: string
  backgroundColor: string
}

export const EMPTY_FISSION_COPY_OPTIONS: FissionCopyOptions = {
  title: '',
  benefitCodes: [],
  prices: [],
  layout: '',
  backgroundColor: '',
}

export interface FissionTriItem {
  form_code: string
  form_name: string
  form_detail: string
  method_code: string
  method_name: string
  method_detail: string
  evidence: string
  why_works: string
}

export interface FissionTextBlock {
  position: string
  content: string
  role: string
  style: string
}

export type FissionPlanTextRole =
  | 'brand'
  | 'title'
  | 'subtitle'
  | 'benefit'
  | 'footer'
  | 'badge'

export type FissionPlanTextZone =
  | '左上'
  | '右上'
  | '顶部'
  | '中部'
  | '底部'
  | '底部左'
  | '底部右'

export interface FissionPlanTextBlock {
  role: FissionPlanTextRole
  content: string
  zone: FissionPlanTextZone
}

export interface FissionLayoutElement { kind: 'product' | 'text' | 'person' | 'signature' | 'logo'; x: number; y: number; w: number; h: number }
export interface FissionReferenceLayout { confidence: number; has_portrait: boolean; has_identity: boolean; portrait: FissionLayoutElement | null; identity: FissionLayoutElement | null }
export interface FissionAnalysis {
  template?: FissionReferenceLayout
  overall?: string
  framework_type?: string
  layout?: string
  audience?: string
  pain_point?: string
  text_blocks?: FissionTextBlock[]
  selling_point_style?: string
  scene?: FissionTriItem
  people?: FissionTriItem
  need?: FissionTriItem
  formula?: string
  key_success?: string
  weak_point?: string
  category_guess?: string
  transferable?: string[]
  non_transferable?: string[]
}

export interface FissionAnalysisModel {
  id: number
  name: string
  displayName: string
}

export interface FissionConfig {
  promptVersion?: string
  analysisModels: FissionAnalysisModel[]
  analysisModelId: number
  planCounts: number[]
  rulePacks: RulePack[]
  analysisAvailable: boolean
  analysisUnavailableReason?: string
  analysisModel?: string
  generationAvailable: boolean
  generationUnavailableReason?: string
  generationModel?: string
}

export interface FissionAssetSummary {
  ID: number
  name: string
  originalFilename: string
  mimeType: string
  fileSize: number
  width: number
  height: number
  processingStatus: 'ready' | 'failed'
}

export interface FissionTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number
  sourceOrgId: number
  ownerId: number
  productAssetId: number
  referenceAssetId: number
  spokespersonAssetId?: number
  spokespersonSignatureAssetId?: number
  rulePack: string
  status: FissionTaskStatus
  direction: string
  planCount: number
  copyOptions: FissionCopyOptions
  analysis: FissionAnalysis
  visionModelId?: number
  visionModelName: string
  imageModelId?: number
  imageModelName: string
  promptVersion: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface FissionPlan {
  layoutReview?: {
    pipeline?: string
    promptVersion?: string
    extraPerson?: { detected?: number; regenerated?: boolean }
    placement?: {
      source?: 'locate' | 'fallback'
      overlap?: string[]
      heightRatio?: number
      side?: string
      Portrait?: { Min: { X: number; Y: number }; Max: { X: number; Y: number } }
      Signature?: { Min: { X: number; Y: number }; Max: { X: number; Y: number } }
      Corner?: string
    }
  }
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number
  taskId: number
  position: number
  newFormula: string
  title: string
  inherited: string
  changed: string
  targetsWeakness: string
  sceneDesc: string
  subjectDesc: string
  atmosphere: string
  composition: string
  textOverlay: string
  textBlocks: FissionPlanTextBlock[]
  imagePrompt: string
  validation: ValidationViolation[]
  promptEditVersion: number
  promptDirty: boolean
  status: FissionPlanStatus
  assetLockVersion?: string
  generatedAssetId?: number
  modelId?: number
  modelName: string
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface FissionPlanItem {
  plan: FissionPlan
  generated?: FissionAssetSummary
}

export interface FissionTaskDetail {
  task: FissionTask
  product: FissionAssetSummary
  reference: FissionAssetSummary
  spokesperson?: FissionAssetSummary
  spokespersonSignature?: FissionAssetSummary
  plans: FissionPlanItem[]
}

export interface FissionTaskSearch extends PageInfo {
  status?: FissionTaskStatus
  rulePack?: string
}

export interface CreateFissionTaskRequest {
  analysisModelId?: number
  productAssetId: number
  referenceAssetId: number
  spokespersonAssetId?: number
  spokespersonSignatureAssetId?: number
  rulePack: string
}

export interface CreateFissionPlansRequest {
  taskId: number
  direction: string
  count: number
  copyOptions: FissionCopyOptions
}

export interface UpdateFissionPlanBriefRequest {
  planId: number
  textBlocks: FissionPlanTextBlock[]
  sceneDesc: string
  subjectDesc: string
  composition: string
  atmosphere: string
}

export interface RetryFissionTaskRequest {
  id: number
  analysisModelId?: number
}
