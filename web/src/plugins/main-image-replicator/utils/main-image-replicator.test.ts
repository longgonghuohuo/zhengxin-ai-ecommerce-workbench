import { describe, expect, it } from 'vitest'
import {
  formatImageDimensions,
  getImageAspectRatio,
  getTaskProgress,
  getUploadValidationError,
  MAIN_IMAGE_OUTPUT_COUNT,
} from './main-image-replicator'

describe('main image replicator utilities', () => {
  it('keeps the output count fixed at five', () => {
    expect(MAIN_IMAGE_OUTPUT_COUNT).toBe(5)
  })

  it('preserves source dimensions in the CSS aspect ratio', () => {
    expect(getImageAspectRatio(800, 800)).toBe('800 / 800')
    expect(getImageAspectRatio(800, 1200)).toBe('800 / 1200')
    expect(getImageAspectRatio(0, 0)).toBe('2 / 3')
    expect(formatImageDimensions(1024, 1536)).toBe('1024 × 1536')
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

  it('rejects source images larger than ten megabytes', () => {
    const files = [
      new File([new Uint8Array(10 * 1024 * 1024 + 1)], 'large.png', { type: 'image/png' }),
    ]
    expect(getUploadValidationError(0, files, 5)).toContain('10 MB')
  })

  it('bounds task progress to zero through one hundred', () => {
    expect(getTaskProgress(2, 5)).toBe(40)
    expect(getTaskProgress(8, 5)).toBe(100)
    expect(getTaskProgress(0, 0)).toBe(0)
  })
})
