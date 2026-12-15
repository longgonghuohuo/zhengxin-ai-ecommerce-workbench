import type { PageInfo, PageResult as SharedPageResult } from '@/types'

export type ViralVideoReplacementType = 'product' | 'subject' | 'scene'
export type ViralVideoResolution = 'auto' | '480p' | '720p' | '1080p' | '4K'
export type ViralVideoGenerationMode = 'reference_video' | 'storyboard' | 'keyframe'

export interface ViralVideoModelCapability {
  name: string
  driver: 'volcengine-ark' | 'newapi-compatible' | 'kie' | 'xai' | string
  mode: ViralVideoGenerationMode
  fidelity: 'high' | 'medium' | 'limited'
  nativeReferenceVideo: boolean
  maxReferenceImages: number
  maxStoryboardFrames: number
  allowedResolutions: ViralVideoResolution[]
  defaultResolution: ViralVideoResolution
  outputResolution: string
  minDuration: number
  maxDuration: number
  outputDurations: number[]
  notes: string[]
}
export type ViralVideoTaskStatus =
  'awaiting_confirmation' | 'generating' | 'finalizing' | 'succeeded' | 'failed'

export interface ViralVideoPlanStage {
  key: string
  name: string
  status: 'pending' | 'waiting' | 'running' | 'completed' | 'failed'
  note: string
}

export interface ViralVideoWorkflowPlan {
  summary: string
  goNoGo: 'go' | 'no_go'
  score: number
  evidence: { duration: number; width: number; height: number; ratio: string; images: number }
  invariants: string[]
  replacement: string[]
  risks: string[]
  prompt: string
  stages: ViralVideoPlanStage[]
  output: { duration: number; ratio: string; orientation: string; resolution: string }
  model: ViralVideoModelCapability
  estimatedPoints: number
  pricingKnown: boolean
}

export interface ViralVideoQA {
  decodePassed?: boolean
  videoStream?: boolean
  audioRequested?: boolean
  audioPreserved?: boolean
  durationSeconds?: number
  durationDelta?: number
  finalizationNote?: string
}

export interface ViralVideoTask {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  orgId: number | null
  sourceOrgId: number | null
  ownerId: number
  name: string
  status: ViralVideoTaskStatus
  replacementType: ViralVideoReplacementType
  sourceVideoUrl: string
  sourceFilename: string
  sourceDuration: number
  sourceWidth: number
  sourceHeight: number
  referenceImageUrls: string[]
  storyboardFrameUrls: string[]
  brief: string
  model: string
  generationMode: ViralVideoGenerationMode
  modelCapability: ViralVideoModelCapability
  targetDuration: number
  resolution: ViralVideoResolution
  preserveAudio: boolean
  plan: ViralVideoWorkflowPlan
  planVersion: string
  confirmedPrompt: string
  confirmedAt?: string
  aiVideoId?: number
  generatedVideoUrl: string
  finalVideoUrl: string
  qa: ViralVideoQA
  errorMessage: string
  startedAt?: string
  finishedAt?: string
}

export interface ViralVideoConfig {
  minDurationSeconds: number
  maxDurationSeconds: number
  maxReferenceImages: number
  maxStoryboardFrames: number
  replacementTypes: ViralVideoReplacementType[]
  models: string[]
  modelCapabilities: ViralVideoModelCapability[]
  defaultModel?: string
  ffmpegAvailable: boolean
  ffmpegVersion?: string
  ffmpegReason?: string
}

export interface CreateViralVideoTaskRequest {
  name: string
  replacementType: ViralVideoReplacementType
  sourceVideoUrl: string
  sourceFilename: string
  sourceDuration: number
  sourceWidth: number
  sourceHeight: number
  referenceImageUrls: string[]
  storyboardFrameUrls: string[]
  brief: string
  model: string
  resolution: ViralVideoResolution
  preserveAudio: boolean
}

export interface ViralVideoTaskSearch extends PageInfo {
  status?: ViralVideoTaskStatus
}

export type PageResult<T> = SharedPageResult<T>
