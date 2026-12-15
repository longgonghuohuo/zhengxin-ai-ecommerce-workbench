import { describe, expect, it } from 'vitest'
import { getMediaAssetPreviewUrl } from './media-library'

describe('getMediaAssetPreviewUrl', () => {
  it('builds preview url with asset id', () => {
    expect(getMediaAssetPreviewUrl(42)).toMatch(/\/mediaLibrary\/previewAsset\?id=42$/)
  })

  it('uses api base prefix', () => {
    expect(getMediaAssetPreviewUrl(1).startsWith('/api')).toBe(true)
  })
})
