import { describe, expect, it } from 'vitest'
import { countSummaryChars, meetingSummaryStatusLabel } from './meeting-summary-review'

describe('meeting summary review contract', () => {
  it('keeps all four review states distinct', () => {
    expect(meetingSummaryStatusLabel('pending')).toBe('待审核')
    expect(meetingSummaryStatusLabel('confirmed')).toBe('已确认')
    expect(meetingSummaryStatusLabel('rejected')).toBe('已驳回')
    expect(meetingSummaryStatusLabel('missing')).toBe('原文缺失')
  })

  it('counts Chinese characters for the 50-character gate', () => {
    expect(countSummaryChars('  客户先验证样例  ')).toBe(7)
    expect(countSummaryChars('摘'.repeat(51))).toBe(51)
  })
})
