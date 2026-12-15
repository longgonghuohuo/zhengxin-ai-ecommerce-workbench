import { describe, expect, it } from 'vitest'
import {
  calculateAnalysisPoints,
  getUploadValidationError,
  isTerminalStatus,
} from './main-image-ctr'

describe('main image CTR utilities', () => {
  it('validates the 10-image, MIME, and 10MB limits', () => {
    const image = { type: 'image/png', size: 1024 }
    expect(getUploadValidationError(9, [image, image])).toBe('一次最多选择 10 张主图')
    expect(getUploadValidationError(0, [{ type: 'image/gif', size: 1024 }])).toBe(
      '仅支持 JPG、PNG、WebP 图片'
    )
    expect(getUploadValidationError(0, [{ type: 'image/jpeg', size: 10 * 1024 * 1024 + 1 }])).toBe(
      '单张图片不能超过 10 MB'
    )
    expect(getUploadValidationError(9, [image])).toBeUndefined()
  })

  it('calculates analysis points from server pricing', () => {
    expect(calculateAnalysisPoints(3, 3)).toBe(9)
  })

  it('stops polling only for terminal task states', () => {
    expect(isTerminalStatus('queued')).toBe(false)
    expect(isTerminalStatus('processing')).toBe(false)
    expect(isTerminalStatus('succeeded')).toBe(true)
    expect(isTerminalStatus('failed')).toBe(true)
    expect(isTerminalStatus('billing_failed')).toBe(true)
  })
})
