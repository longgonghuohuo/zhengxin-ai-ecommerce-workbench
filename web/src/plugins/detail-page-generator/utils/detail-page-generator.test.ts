import { describe, expect, it } from 'vitest'
import {
  deriveTaskStatusLabel,
  getOutputCount,
  getTaskProgress,
  getUploadValidationError,
} from './detail-page-generator'

describe('detail page generator utilities', () => {
  it('maps one output to every reference image', () => {
    expect(getOutputCount(3, 5)).toBe(5)
    expect(getOutputCount(0, 5)).toBe(0)
  })

  it('rejects files that exceed the remaining slots', () => {
    const files = [
      new File(['a'], 'a.png', { type: 'image/png' }),
      new File(['b'], 'b.png', { type: 'image/png' }),
    ]
    expect(getUploadValidationError(5, files, 6)).toContain('最多')
  })

  it('rejects unsupported image types', () => {
    const files = [new File(['x'], 'x.gif', { type: 'image/gif' })]
    expect(getUploadValidationError(0, files, 6)).toContain('JPG')
  })

  it('calculates bounded task progress', () => {
    expect(getTaskProgress(2, 4)).toBe(50)
    expect(getTaskProgress(8, 4)).toBe(100)
    expect(getTaskProgress(0, 0)).toBe(0)
  })
})

describe('deriveTaskStatusLabel', () => {
  it('shows 部分完成 when a failed task still produced images', () => {
    expect(deriveTaskStatusLabel('failed', 6)).toBe('部分完成')
  })

  it('keeps 生成失败 when nothing succeeded', () => {
    expect(deriveTaskStatusLabel('failed', 0)).toBe('生成失败')
  })

  it('leaves non-failed statuses untouched', () => {
    expect(deriveTaskStatusLabel('succeeded', 8)).toBe('生成完成')
    expect(deriveTaskStatusLabel('processing', 2)).toBe('正在生成')
    expect(deriveTaskStatusLabel('queued', 0)).toBe('等待生成')
  })
})
