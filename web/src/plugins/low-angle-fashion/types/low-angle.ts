export type LowAngleCategory = 'auto' | 'general' | 'beauty' | 'footwear' | 'accessories'
export interface LowAngleInput {
  assetIds: number[]
  category: LowAngleCategory
  aspectRatio: '1:1' | '2:3' | '3:2'
  modelStyle: 'auto' | 'female' | 'male'
  outfit: 'vivid' | 'red' | 'teal' | 'monochrome'
  pose: 'wide' | 'stride' | 'crouch'
  requirements: string
}
export type LowAngleStatus =
  'queued' | 'analyzing' | 'generating' | 'checking' | 'succeeded' | 'failed'
export interface LowAngleAnalysis {
  category?: string
  product?: string
  angle?: string
  mustKeep?: string[]
  defects?: string[]
  unknown?: string[]
}
export interface LowAngleCheck {
  status?: 'passed' | 'needs_review' | 'failed'
  summary?: string
  items?: { key: string; status: string; detail: string }[]
}
export interface LowAngleTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  status: LowAngleStatus
  input: LowAngleInput
  analysis: LowAngleAnalysis
  check: LowAngleCheck
  errorMessage: string
  resultAssetId?: number | null
  showcaseId?: number | null
  promptVersion: string
  visionModelName: string
  imageModelName: string
}
export interface LowAngleConfig {
  available: boolean
  reason: string
  maxImages: number
  visionModel: string
  imageModel: string
  categories: { value: LowAngleCategory; label: string }[]
}
export interface LowAngleAsset {
  ID: number
  name: string
}
