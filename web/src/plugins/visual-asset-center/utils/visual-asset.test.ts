import { describe, expect, it } from 'vitest'
import type { AssetVersionItem } from '../types'
import {
  formatPercent,
  pickCTRVersionPrefill,
  rankConclusion,
  resolveCTRVersionIDs,
} from './visual-asset'

const version = (id: number, number: number, mediaAssetId: number) =>
  ({ ID: id, version: number, mediaAssetId, status: 'draft' }) as AssetVersionItem

describe('visual asset performance helpers', () => {
  it('formats API ratio as percentage', () => {
    expect(formatPercent(0.1275)).toBe('12.75%')
  })

  it('describes ranking movement without pretending score is CTR', () => {
    expect(rankConclusion(3, 1)).toContain('真实表现比预测高 2 位')
    expect(rankConclusion(null, 1)).toContain('等待预测和真实数据')
  })

  it('keeps the explicitly selected version when one image has multiple versions', () => {
    const versions = [version(2, 2, 10), version(1, 1, 10), version(3, 1, 20)]

    expect(pickCTRVersionPrefill(versions, [1, 3]).map((item) => item.ID)).toEqual([1, 3])
    expect(resolveCTRVersionIDs([10, 20], versions, [1, 3])).toEqual([1, 3])
  })

  it('falls back to the newest version and refuses a partial link', () => {
    const versions = [version(1, 1, 10), version(2, 2, 10), version(3, 1, 20)]

    expect(pickCTRVersionPrefill(versions, []).map((item) => item.ID)).toEqual([2, 3])
    expect(resolveCTRVersionIDs([10, 999], versions, [])).toBeUndefined()
  })
})
