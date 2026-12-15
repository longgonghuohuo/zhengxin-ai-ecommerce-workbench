import type { NuwaModel, PageInfo } from '@/types'

export type MediaProcessingStatus = 'ready' | 'failed'

export interface MediaAsset extends NuwaModel {
  orgId: number | null
  sourceOrgId: number | null
  ownerId: number
  name: string
  originalFilename: string
  mimeType: string
  fileSize: number
  width: number
  height: number
  processingStatus: MediaProcessingStatus
  storageProvider: 'local' | 'qiniu' | string
  description: string
  tags: string[]
  aiMetadata: Record<string, unknown>
}

export interface MediaAssetListSearch extends PageInfo {
  processingStatus?: MediaProcessingStatus
}

export interface UploadMediaAssetsInput {
  files: File[]
  collectionId?: number
}

export interface UploadMediaAssetsResultItem {
  asset: MediaAsset | null
  error?: string
  duplicate: boolean
}

export interface UploadMediaAssetsResult {
  items: UploadMediaAssetsResultItem[]
}
