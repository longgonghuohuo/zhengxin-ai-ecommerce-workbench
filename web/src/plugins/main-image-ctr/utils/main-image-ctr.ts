import type { MainImageCTRStatus } from '../types/main-image-ctr'

export const getUploadValidationError = (
  currentCount: number,
  files: Array<Pick<File, 'type' | 'size'>>
): string | undefined => {
  if (currentCount + files.length > 10) return '一次最多选择 10 张主图'
  const allowedTypes = new Set(['image/jpeg', 'image/png', 'image/webp'])
  if (files.some((file) => !allowedTypes.has(file.type))) return '仅支持 JPG、PNG、WebP 图片'
  if (files.some((file) => file.size > 10 * 1024 * 1024)) return '单张图片不能超过 10 MB'
  return undefined
}

export const calculateAnalysisPoints = (imageCount: number, pointsPerImage: number): number =>
  Math.max(0, imageCount) * Math.max(0, pointsPerImage)

export const isTerminalStatus = (status?: MainImageCTRStatus): boolean =>
  status === 'succeeded' || status === 'failed' || status === 'billing_failed'
