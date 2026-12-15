import { saveAs } from 'file-saver'
import JSZip from 'jszip'
import { getMediaAssetPreviewUrl } from '@/plugins/media-library/utils'
import { useAuthStore } from '@/store/auth.store'
import type { AmazonMainImageResultItem, AmazonMainImageTaskStatus } from '../types'

const SUPPORTED_IMAGE_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp'])
const MAX_IMAGE_BYTES = 10 * 1024 * 1024

export const isSupportedAmazonImageAsset = (mimeType: string): boolean =>
  SUPPORTED_IMAGE_TYPES.has(mimeType)

export const AMAZON_MAIN_IMAGE_OUTPUT_COUNT = 7

export const getUploadValidationError = (
  currentCount: number,
  files: File[],
  maxCount: number
): string | undefined => {
  if (files.length === 0) return '请选择图片文件'
  if (currentCount + files.length > maxCount) return `最多只能选择 ${maxCount} 张图片`
  if (files.some((file) => !isSupportedAmazonImageAsset(file.type))) {
    return '仅支持 JPG、PNG、WebP 图片'
  }
  if (files.some((file) => file.size > MAX_IMAGE_BYTES)) return '单张图片不能超过 10 MB'
  return undefined
}

export const getTaskProgress = (completed: number, total: number): number => {
  if (total <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((completed / total) * 100)))
}

const fetchMediaAssetBlob = async (id: number): Promise<Blob> => {
  const token = useAuthStore.getState().token
  const response = await fetch(getMediaAssetPreviewUrl(id), {
    headers: token ? { 'x-token': token } : undefined,
  })
  if (!response.ok) throw new Error(`素材下载失败: HTTP ${response.status}`)
  const contentType = response.headers.get('content-type') ?? ''
  if (!contentType.startsWith('image/')) throw new Error(`素材下载响应不是图片: ${contentType}`)
  return await response.blob()
}

export const downloadMediaAsset = async (id: number, filename: string): Promise<void> => {
  saveAs(await fetchMediaAssetBlob(id), filename || `amazon-listing-image-${id}.png`)
}

const slugify = (value: string): string =>
  value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 64)

export const getArchiveFilename = (productName: string, taskID: number): string => {
  const slug = slugify(productName)
  return `amazon-listing-${slug ? `${slug}-` : ''}task-${taskID}.zip`
}

const extensionFor = (filename: string, mimeType: string): string => {
  const match = filename.match(/\.([a-zA-Z0-9]+)$/)
  if (match) return match[1].toLowerCase()
  if (mimeType === 'image/jpeg') return 'jpg'
  if (mimeType === 'image/webp') return 'webp'
  return 'png'
}

export const downloadAmazonListingArchive = async (
  items: AmazonMainImageResultItem[],
  productName: string,
  taskID: number
): Promise<void> => {
  const completed = items.filter((item) => item.generated)
  if (completed.length === 0) throw new Error('当前没有可下载的生成图')

  const zip = new JSZip()
  await Promise.all(
    completed.map(async (item) => {
      const generated = item.generated!
      const extension = extensionFor(generated.originalFilename, generated.mimeType)
      const role = slugify(item.result.visualRole) || `slot-${item.result.slot}`
      zip.file(
        `${String(item.result.slot).padStart(2, '0')}-${role}.${extension}`,
        await fetchMediaAssetBlob(generated.ID)
      )
    })
  )
  saveAs(await zip.generateAsync({ type: 'blob' }), getArchiveFilename(productName, taskID))
}

export const TASK_STATUS_META: Record<
  AmazonMainImageTaskStatus,
  { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }
> = {
  queued: { label: '等待规划', variant: 'secondary' },
  planning: { label: '规划七图', variant: 'secondary' },
  generating: { label: '生成图片', variant: 'default' },
  partial_succeeded: { label: '部分完成', variant: 'outline' },
  succeeded: { label: '全部完成', variant: 'default' },
  failed: { label: '生成失败', variant: 'destructive' },
}
