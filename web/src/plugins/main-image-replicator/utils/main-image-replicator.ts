import { getMediaAssetPreviewUrl } from '@/plugins/media-library/utils'
import { useAuthStore } from '@/store/auth.store'
import type { MainImageReplicatorTaskStatus } from '../types'

const SUPPORTED_IMAGE_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp'])
const MAX_IMAGE_BYTES = 10 * 1024 * 1024

export const MAIN_IMAGE_OUTPUT_COUNT = 5

export const getImageAspectRatio = (width?: number, height?: number): string => {
  if (!width || !height || width <= 0 || height <= 0) return '2 / 3'
  return `${width} / ${height}`
}

export const formatImageDimensions = (width?: number, height?: number): string => {
  if (!width || !height || width <= 0 || height <= 0) return '尺寸待识别'
  return `${width} × ${height}`
}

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
  if (files.some((file) => file.size > MAX_IMAGE_BYTES)) return '单张图片不能超过 10 MB'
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

  const objectURL = URL.createObjectURL(await response.blob())
  try {
    const anchor = document.createElement('a')
    anchor.href = objectURL
    anchor.download = filename || `main-image-${id}`
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
  } finally {
    URL.revokeObjectURL(objectURL)
  }
}

export const TASK_STATUS_META: Record<
  MainImageReplicatorTaskStatus,
  { label: string; className: string }
> = {
  queued: { label: '等待规划', className: 'bg-stone-100 text-stone-700' },
  planning: { label: '分析参考图', className: 'bg-amber-100 text-amber-800' },
  generating: { label: '生成五张主图', className: 'bg-orange-100 text-orange-800' },
  partial_succeeded: { label: '部分完成', className: 'bg-sky-100 text-sky-800' },
  succeeded: { label: '全部完成', className: 'bg-emerald-100 text-emerald-800' },
  failed: { label: '生成失败', className: 'bg-red-100 text-red-700' },
}
