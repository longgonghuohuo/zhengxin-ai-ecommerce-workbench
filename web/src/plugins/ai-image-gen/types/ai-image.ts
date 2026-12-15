import type { NuwaModel, PageInfo } from '@/types'

export type AiImageStatus = 'pending' | 'processing' | 'completed' | 'failed' | 'unknown'
export type AiImageBillingStatus = 'pending' | 'processing' | 'succeeded' | 'failed' | 'unknown'
export type AiImageDeleteBlockedReason =
  | 'generation_in_progress'
  | 'billing_in_progress'
  | 'billing_outcome_unknown'
  | 'billing_pending_after_provider'
  | ''

export interface AiImage extends NuwaModel {
  modelId?: number | null
  model: string
  taskId: string
  action: 'generate' | 'edit'
  prompt: string
  aspectRatio: string
  sourceImages: string
  resultImages: string
  status: AiImageStatus
  errorMessage: string
  createdBy?: number | null
  completedAt?: string | null
}

export interface AiImageResponse extends AiImage {
  sourceImageList: string[]
  resultImageList: string[]
  billingStatus: AiImageBillingStatus
  billingQuantity: number
  billingIntendedPoints: number
  chargedPoints: number
  billingErrorCode: string
  billingAttemptedAt?: string | null
  billedAt?: string | null
  canDelete: boolean
  deleteBlockedReason: AiImageDeleteBlockedReason
}

export interface CreateAiImageRequest {
  modelId?: number
  model: string
  action: 'generate' | 'edit'
  prompt: string
  imageUrls?: string[]
  aspectRatio?: AspectRatio
  maskBase64?: string
  /** 业务来源标识（如 xhs 配图槽位）；用于「只看这张图」的生成历史过滤 */
  bizRef?: string
}

export interface BatchCreateAiImageRequest {
  modelId?: number
  model: string
  action: 'generate' | 'edit'
  prompt: string
  imageUrls: string[]
  aspectRatio: AspectRatio
  maskBase64?: string
}

export interface AiImageSearch extends PageInfo {
  keyword?: string
  model?: string
  action?: 'generate' | 'edit'
  status?: AiImageStatus
  /** 业务来源标识；传了就只看该来源（如某张配图）的生成历史 */
  bizRef?: string
}

export type AspectRatio =
  | '1:1'
  | '5:4'
  | '4:5'
  | '4:3'
  | '3:4'
  | '3:2'
  | '2:3'
  | '16:9'
  | '9:16'
  | '21:9'

// 用不同宽高比生成（小红书默认竖版 3:4）。名称在前、比例在后，和参考样式一致。
export const ASPECT_RATIO_OPTIONS: { label: string; value: AspectRatio }[] = [
  { label: '竖版 3:4', value: '3:4' },
  { label: '竖版 2:3', value: '2:3' },
  { label: '标准 4:5', value: '4:5' },
  { label: '方形 1:1', value: '1:1' },
  { label: '故事 9:16', value: '9:16' },
  { label: '横屏 5:4', value: '5:4' },
  { label: '横屏 4:3', value: '4:3' },
  { label: '宽幅 3:2', value: '3:2' },
  { label: '宽屏 16:9', value: '16:9' },
  { label: '超宽屏 21:9', value: '21:9' },
]

export const ACTION_OPTIONS = [
  { label: '生成图片', value: 'generate' },
  { label: '编辑图片', value: 'edit' },
]

export const STATUS_OPTIONS = [
  { label: '等待中', value: 'pending' },
  { label: '处理中', value: 'processing' },
  { label: '已完成', value: 'completed' },
  { label: '失败', value: 'failed' },
]

// 图片任务可能已经触发供应商计费，但因进程中断而无法确认最终结果。
// 该状态必须与“失败”区分，避免界面诱导用户直接重试并造成重复扣费。
export const AI_IMAGE_STATUS_OPTIONS = [
  ...STATUS_OPTIONS,
  { label: '结果未知', value: 'unknown' },
]

export interface SupportedModel {
  id: number
  providerId: number
  name: string
  displayName: string
  provider: string
  enabled: boolean
  actions: string[]
}
