import type { DetailPageTaskStatus } from '../types'
const SUPPORTED_IMAGE_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp'])
const MAX_IMAGE_BYTES = 20 * 1024 * 1024

export const getOutputCount = (productCount: number, referenceCount: number): number =>
  productCount > 0 ? Math.max(0, referenceCount) : 0

export const getUploadValidationError = (
  currentCount: number,
  files: File[],
  maxCount: number
): string | undefined => {
  if (files.length === 0) return '请选择图片文件'
  if (currentCount + files.length > maxCount) return `最多只能选择 ${maxCount} 张图片`
  if (files.some((file) => !SUPPORTED_IMAGE_TYPES.has(file.type))) {
    return '仅支持 JPG、PNG、WebP 图片'
  }
  if (files.some((file) => file.size > MAX_IMAGE_BYTES)) return '单张图片不能超过 20 MB'
  return undefined
}

export const getTaskProgress = (completed: number, total: number): number => {
  if (total <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((completed / total) * 100)))
}

export const downloadMediaAsset = async (id: number, filename: string): Promise<void> => {
  const token = useAuthStore.getState().token
  const response = await fetch(getMediaAssetPreviewUrl(id), {
    headers: token ? { 'x-token': token } : undefined,
  })
  if (!response.ok) throw new Error(`素材下载失败: HTTP ${response.status}`)
  const contentType = response.headers.get('content-type') ?? ''
  if (!contentType.startsWith('image/')) throw new Error(`素材下载响应不是图片: ${contentType}`)
  const extension = { 'image/png': 'png', 'image/jpeg': 'jpg', 'image/webp': 'webp' }[
    contentType.split(';')[0].trim() as 'image/png' | 'image/jpeg' | 'image/webp'
  ]
  const downloadName = filename || `detail-page-${id}`

  const objectURL = URL.createObjectURL(await response.blob())
  try {
    const anchor = document.createElement('a')
    anchor.href = objectURL
    anchor.download =
      extension && !/\.[a-z0-9]+$/i.test(downloadName)
        ? `${downloadName}.${extension}`
        : downloadName
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
  } finally {
    URL.revokeObjectURL(objectURL)
  }
}

export const TASK_STATUS_LABELS = {
  queued: '等待生成',
  processing: '正在生成',
  succeeded: '生成完成',
  failed: '生成失败',
} as const

/**
 * 后端只有四个状态，故意没有 partial：任务级 failed 是「还有东西要你处理」的信号，
 * 也让「整任务重试」保持可用（worker 会跳过已成功的结果，只重跑失败的那几个）。
 * 「部分完成」纯粹是展示层派生，不回写后端。
 */
export const deriveTaskStatusLabel = (
  status: DetailPageTaskStatus,
  successCount: number
): string => {
  if (status === 'failed' && successCount > 0) return '部分完成'
  return TASK_STATUS_LABELS[status]
}
import { useAuthStore } from '@/store/auth.store'
import { getMediaAssetPreviewUrl } from '@/plugins/media-library/utils'
