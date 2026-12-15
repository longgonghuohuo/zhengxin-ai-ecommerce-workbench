export interface SKUComponent {
  assetId: number
  role: 'product' | 'set' | 'reference'
  referenceTo: number
  quantity: number
  name: string
}
export interface SKUInput {
  components: SKUComponent[]
  name: string
  specification: string
  aspectRatio: '1:1' | '2:3' | '3:2'
  platform: string
  theme: string
  style: string
  includeText: boolean
  requirements: string
}
export type SKUStatus = 'queued' | 'planning' | 'generating' | 'checking' | 'succeeded' | 'failed'
export interface SKUCheck {
  status?: 'passed' | 'needs_review' | 'failed'
  summary?: string
  items?: { key: string; status: string; detail: string }[]
}
export interface SKUTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  status: SKUStatus
  input: SKUInput
  plan: {
    summary?: string
    composition?: string
    background?: string
    title?: string
    subtitle?: string
    observations?: { position: number; description: string; unknown: string[] }[]
  }
  check: SKUCheck
  errorMessage: string
  resultAssetId?: number | null
  promptVersion: string
  visionModelName: string
  imageModelName: string
}
export interface SKUConfig {
  available: boolean
  reason: string
  maxImages: number
  visionModel: string
  imageModel: string
}
export interface SKUAsset {
  ID: number
  name: string
}
