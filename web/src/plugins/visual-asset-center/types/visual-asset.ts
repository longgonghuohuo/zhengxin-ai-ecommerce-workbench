import type { MediaAsset } from '@/plugins/media-library/types'
import type { NuwaModel, PageInfo } from '@/types'

export type ProductStatus = 'active' | 'archived'
export type AssetType = 'main' | 'detail' | 'source'
export type AssetVersionStatus = 'draft' | 'active' | 'archived'
export type DetailGenerationStatus = 'queued' | 'processing' | 'succeeded' | 'failed'

export interface Product extends NuwaModel {
  orgId: number | null
  sourceOrgId: number | null
  ownerId: number
  name: string
  code: string
  brand: string
  category: string
  platform: string
  storeName: string
  status: ProductStatus
  tags: string[]
}

export interface SKU extends NuwaModel {
  orgId: number | null
  productId: number
  ownerId: number
  code: string
  name: string
  attributes: Record<string, string>
  status: ProductStatus
}

export interface DetailSection extends NuwaModel {
  orgId: number | null
  productId: number
  ownerId: number
  sectionKey: string
  name: string
  kind: 'preset' | 'custom'
  sortOrder: number
}

export interface ProductDetail {
  product: Product
  skus: SKU[]
  sections: DetailSection[]
}

export interface AssetVersion extends NuwaModel {
  orgId: number | null
  sourceOrgId: number | null
  productId: number
  skuId: number | null
  sectionId: number | null
  mediaAssetId: number
  ownerId: number
  assetType: AssetType
  version: number
  status: AssetVersionStatus
  parentVersionId: number | null
  source: 'upload' | 'ai-generated'
  title: string
  note: string
  activatedAt: string | null
}

export interface AssetVersionItem extends AssetVersion {
  asset: MediaAsset
}

export interface AssetPublication extends NuwaModel {
  orgId: number | null
  assetVersionId: number
  ownerId: number
  platform: string
  storeName: string
  listingId: string
  placement: string
  startedAt: string
  endedAt: string | null
  note: string
}

export interface PredictionSummary {
  taskId: number
  taskImageId: number
  score: number
  grade: string
  primaryAdvice: string
  predictionStatus: string
}

export interface VersionPerformance extends AssetVersionItem {
  prediction: PredictionSummary | null
  impressions: number
  clicks: number
  orders: number
  gmvCents: number
  actualCtr: number
  conversionRate: number
  predictionRank: number | null
  actualCtrRank: number | null
  rankDelta: number | null
}

export interface ClosedLoop {
  productId: number
  versions: VersionPerformance[]
}

export interface MetricRowError {
  row: number
  message: string
}

export interface MetricImportResult {
  batchId: number
  totalRows: number
  importedRows: number
  skippedRows: number
  errorRows: number
  errors: MetricRowError[]
}

export interface DetailGeneration extends NuwaModel {
  orgId: number | null
  sourceOrgId: number | null
  productId: number
  skuId: number | null
  sectionId: number
  ownerId: number
  productAssetIds: number[]
  referenceAssetId: number
  generatedAssetId: number | null
  generatedVersionId: number | null
  status: DetailGenerationStatus
  prompt: string
  modelId: number | null
  modelName: string
  errorMessage: string
  startedAt: string | null
  finishedAt: string | null
}

export interface DetailGenerationConfig {
  available: boolean
  unavailableReason?: string
  modelName?: string
  maxProductImages: number
}

export interface ProductInput {
  name: string
  code: string
  brand: string
  category: string
  platform: string
  storeName: string
  tags: string[]
}

export interface ProductSearch extends PageInfo {
  status?: ProductStatus
  category?: string
}

export interface SKUInput {
  productId: number
  code: string
  name: string
  attributes: Record<string, string>
}

export interface SectionInput {
  productId: number
  name: string
  sortOrder: number
}

export interface CreateAssetVersionInput {
  productId: number
  skuId?: number
  sectionId?: number
  mediaAssetId: number
  assetType: AssetType
  parentVersionId?: number
  source?: 'upload' | 'ai-generated'
  title?: string
  note?: string
}

export interface AssetVersionSearch extends PageInfo {
  productId: number
  skuId?: number
  sectionId?: number
  assetType?: AssetType
  status?: AssetVersionStatus
}

export interface CreatePublicationInput {
  assetVersionId: number
  platform: string
  storeName: string
  listingId: string
  placement: string
  startedAt: string
  endedAt?: string
  note: string
}

export interface CreateDetailGenerationInput {
  productId: number
  skuId?: number
  sectionId: number
  productAssetIds: number[]
  referenceAssetId: number
  prompt?: string
}

export interface DetailGenerationSearch extends PageInfo {
  productId: number
  sectionId?: number
  status?: DetailGenerationStatus
}
