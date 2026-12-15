import { describe, expect, it } from 'vitest'
import type { SKUComponent } from '../types'
import { compositionError, removeComponent } from './composition'
const product = (assetId: number): SKUComponent => ({
  assetId,
  role: 'product',
  referenceTo: 0,
  quantity: 1,
  name: '',
})
describe('SKU composition editing', () => {
  it('never silently turns an orphaned reference into another sale unit', () => {
    const items = [
      product(1),
      { ...product(2), role: 'reference' as const, referenceTo: 1, quantity: 0 },
    ]
    const result = removeComponent(items, 0)
    expect(result[0].role).toBe('reference')
    expect(result[0].quantity).toBe(0)
    expect(compositionError(result)).toContain('选择对应商品')
  })
  it('reindexes remaining references after deletion', () => {
    const result = removeComponent(
      [product(1), product(2), { ...product(3), role: 'reference', referenceTo: 2, quantity: 0 }],
      0
    )
    expect(result[1].referenceTo).toBe(1)
    expect(compositionError(result)).toBeUndefined()
  })
  it('rejects fractional quantities and reference chains', () => {
    expect(compositionError([{ ...product(1), quantity: 1.5 }])).toContain('整数')
    expect(
      compositionError([
        { ...product(1), role: 'reference', referenceTo: 2 },
        { ...product(2), role: 'reference', referenceTo: 1 },
      ])
    ).toBeTruthy()
  })
  it('preserves an already photographed kit as one set', () => {
    expect(compositionError([{ ...product(1), role: 'set', quantity: 1 }])).toBeUndefined()
  })
})
