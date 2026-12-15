export type WhiteBgCategory =
  | 'auto'
  | 'general'
  | 'jewelry'
  | 'hardware'
  | 'beauty'
  | 'electronics'
  | 'footwear'
  | 'apparel_flat'
export interface WhiteBgInput {
  assetIds: number[]
  category: WhiteBgCategory
  aspectRatio: '1:1' | '2:3' | '3:2'
  shadow: 'none' | 'soft'
  requirements: string
}
export type WhiteBgStatus =
  | 'queued'
  | 'analyzing'
  | 'generating'
  | 'checking'
  | 'succeeded'
  | 'failed'
export interface WhiteBgAnalysis {
  category?: string
  product?: string
  angle?: string
  mustKeep?: string[]
  defects?: string[]
  unknown?: string[]
}
export interface WhiteBgCheck {
  status?: 'passed' | 'needs_review' | 'failed'
  summary?: string
  items?: { key: string; status: string; detail: string }[]
}
export interface WhiteBgTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  status: WhiteBgStatus
  input: WhiteBgInput
  analysis: WhiteBgAnalysis
  check: WhiteBgCheck
  errorMessage: string
  resultAssetId?: number | null
  showcaseId?: number | null
  promptVersion: string
  visionModelName: string
  imageModelName: string
}
export interface WhiteBgConfig {
  available: boolean
  reason: string
  maxImages: number
  visionModel: string
  imageModel: string
  categories: { value: WhiteBgCategory; label: string }[]
}
export interface WhiteBgAsset {
  ID: number
  name: string
}
