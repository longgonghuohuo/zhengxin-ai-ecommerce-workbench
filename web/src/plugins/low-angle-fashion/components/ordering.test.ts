import { describe, expect, it } from 'vitest'
import { inputError, makePrimary, removeAt } from './ordering'

describe('low-angle image ordering', () => {
  it('moves the chosen image to the primary slot without losing others', () => {
    expect(makePrimary([1, 2, 3], 2)).toEqual([3, 1, 2])
    expect(makePrimary([1, 2, 3], 0)).toEqual([1, 2, 3])
    expect(makePrimary([1, 2, 3], 9)).toEqual([1, 2, 3])
  })
  it('validates count and duplicates', () => {
    expect(inputError([])).toContain('1–4')
    expect(inputError([1, 2, 3, 4, 5])).toContain('最多')
    expect(inputError([1, 1])).toContain('重复')
    expect(inputError([1, 2])).toBeUndefined()
    expect(removeAt([1, 2, 3], 1)).toEqual([1, 3])
  })
})
