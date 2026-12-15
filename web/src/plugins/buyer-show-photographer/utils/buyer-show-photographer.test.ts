import { describe, expect, it } from 'vitest'
import {
  BUYER_SHOW_OUTPUT_COUNT,
  FALLBACK_SCENE_OPTIONS,
  getSceneLabel,
  getTaskProgress,
  getUploadValidationError,
} from './buyer-show-photographer'

describe('buyer show photographer utilities', () => {
  it('keeps the output count fixed at four', () => {
    expect(BUYER_SHOW_OUTPUT_COUNT).toBe(4)
  })

  it('offers every backend scene as a fallback option', () => {
    expect(FALLBACK_SCENE_OPTIONS.map((option) => option.value)).toEqual([
      'home_lifestyle',
      'commute',
      'unboxing',
      'handheld_detail',
      'outdoor_lifestyle',
    ])
    FALLBACK_SCENE_OPTIONS.forEach((option) => {
      expect(option.label).not.toBe('')
      expect(option.description).not.toBe('')
    })
  })

  it('labels known scenes and degrades gracefully', () => {
    expect(getSceneLabel('unboxing')).toBe('桌面开箱')
    expect(getSceneLabel(undefined)).toBe('买家秀')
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

  it('bounds task progress to zero through one hundred', () => {
    expect(getTaskProgress(2, 4)).toBe(50)
    expect(getTaskProgress(8, 4)).toBe(100)
    expect(getTaskProgress(0, 0)).toBe(0)
  })
})
