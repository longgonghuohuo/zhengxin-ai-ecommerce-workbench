import { describe, expect, it } from 'vitest'
import { managerStatusLabel } from './status'

describe('managerStatusLabel', () => {
  it.each([
    ['confirmed', '已确认'],
    ['no_owner', '确认未分配'],
    ['pending', '待人工确认'],
    ['historical', '历史归属'],
  ] as const)('maps %s without disguising ownership', (status, expected) => {
    expect(managerStatusLabel(status)).toBe(expected)
  })
})
