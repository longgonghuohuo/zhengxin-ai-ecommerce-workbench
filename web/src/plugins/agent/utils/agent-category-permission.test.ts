import { describe, expect, it } from 'vitest'
import { canManageAgentCategories } from './agent-category-permission'

describe('canManageAgentCategories', () => {
  it.each([
    [888, true],
    [1112, true],
    [8886, true],
    [9999, true],
    [8881, false],
    [9527, false],
    [98881, false],
    [99990, false],
    [undefined, false],
  ])('authorityID=%s returns %s', (authorityID, expected) => {
    expect(canManageAgentCategories(authorityID)).toBe(expected)
  })
})
