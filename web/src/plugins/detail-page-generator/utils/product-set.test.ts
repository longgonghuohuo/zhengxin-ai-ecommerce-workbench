import { describe, expect, it } from 'vitest'
import { getProductSetValidationError, buildGenerationRequest } from './product-set'

describe('product set submission', () => {
  it('bounds total count and per-role count and rejects duplicate roles', () => {
    expect(getProductSetValidationError([], 8, 3)).toBeTruthy()
    expect(
      getProductSetValidationError([{ code: 'white_background', count: 4 }], 8, 3)
    ).toBeTruthy()
    expect(
      getProductSetValidationError(
        [
          { code: 'white_background', count: 1 },
          { code: 'white_background', count: 2 },
        ],
        8,
        3
      )
    ).toBeTruthy()
    expect(
      getProductSetValidationError(
        [
          { code: 'white_background', count: 3 },
          { code: 'usage_scene', count: 3 },
          { code: 'detail_closeup', count: 3 },
        ],
        8,
        3
      )
    ).toBeTruthy()
    expect(
      getProductSetValidationError(
        [
          { code: 'white_background', count: 2 },
          { code: 'usage_scene', count: 3 },
        ],
        8,
        3
      )
    ).toBe('')
  })
  it('keeps product sets free from reference and module request fields', () => {
    const request = buildGenerationRequest({
      mode: 'product_set',
      productAssetIds: [1],
      referenceAssetIds: [2],
      prompt: 'keep fabric',
      moduleCodes: ['hero'],
      productSetItems: [{ code: 'white_background', count: 2 }],
      platform: 'taobao',
      language: 'zh',
    })
    expect(request).not.toHaveProperty('referenceAssetIds')
    expect(request).not.toHaveProperty('moduleCodes')
    expect(request.productSetItems).toEqual([{ code: 'white_background', count: 2 }])
  })
})
