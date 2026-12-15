import { describe, expect, it } from 'vitest'
import {
  getArchiveFilename,
  getTaskProgress,
  getUploadValidationError,
  isSupportedAmazonImageAsset,
  AMAZON_MAIN_IMAGE_OUTPUT_COUNT,
} from './amazon-main-image'

describe('amazon main image utilities', () => {
  it('keeps the output count fixed at seven', () => {
    expect(AMAZON_MAIN_IMAGE_OUTPUT_COUNT).toBe(7)
  })

  it('builds a stable Amazon listing archive filename', () => {
    expect(getArchiveFilename('Rattan Lounge Chair', 42)).toBe(
      'amazon-listing-rattan-lounge-chair-task-42.zip'
    )
    expect(getArchiveFilename('', 42)).toBe('amazon-listing-task-42.zip')
  })

  it('rejects uploads beyond the remaining slots', () => {
    const files = [
      new File(['a'], 'a.png', { type: 'image/png' }),
      new File(['b'], 'b.png', { type: 'image/png' }),
    ]
    expect(getUploadValidationError(4, files, 5)).toContain('最多')
  })

  it('rejects unsupported image formats', () => {
    const files = [new File(['x'], 'x.gif', { type: 'image/gif' })]
    expect(getUploadValidationError(0, files, 5)).toContain('JPG')
  })

  it('filters non-image media-library assets', () => {
    expect(isSupportedAmazonImageAsset('image/webp')).toBe(true)
    expect(isSupportedAmazonImageAsset('video/mp4')).toBe(false)
    expect(isSupportedAmazonImageAsset('application/pdf')).toBe(false)
  })

  it('rejects source images larger than ten megabytes', () => {
    const files = [
      new File([new Uint8Array(10 * 1024 * 1024 + 1)], 'large.png', { type: 'image/png' }),
    ]
    expect(getUploadValidationError(0, files, 5)).toContain('10 MB')
  })

  it('bounds task progress to zero through one hundred', () => {
    expect(getTaskProgress(2, 7)).toBe(29)
    expect(getTaskProgress(8, 7)).toBe(100)
    expect(getTaskProgress(0, 0)).toBe(0)
  })
})
