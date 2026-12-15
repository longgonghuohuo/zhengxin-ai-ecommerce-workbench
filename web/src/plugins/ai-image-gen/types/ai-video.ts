import type { PageInfo } from '@/types'

export interface AiVideoResponse {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  model: string
  taskId: string
  action: 'generate' | 'edit'
  prompt: string
  aspectRatio?: string
  orientation?: string
  durationSec?: number
  resolution?: string
  firstFrameUrl?: string
  lastFrameUrl?: string
  referenceImageUrls?: string[]
  referenceVideoUrls?: string[]
  sourceImageList: string[]
  resultVideoList: string[]
  status: 'pending' | 'processing' | 'completed' | 'failed'
  errorMessage: string
  createdBy?: number | null
  completedAt?: string | null
}

export interface CreateAiVideoRequest {
  model: string
  action: 'generate' | 'edit'
  prompt: string
  imageUrls?: string[]
  firstFrameUrl?: string
  lastFrameUrl?: string
  aspectRatio?: '1:1' | '3:2' | '2:3' | '16:9' | '9:16' | '4:3' | '3:4'
  orientation?: 'landscape' | 'portrait'
  durationSec?: number
  resolution?: '480p' | '720p' | '1080p' | '4K' | '768P' | '2K'
}

export interface AiVideoSearch extends PageInfo {
  keyword?: string
  model?: string
  action?: 'generate' | 'edit'
  status?: 'pending' | 'processing' | 'completed' | 'failed'
}
