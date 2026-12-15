import type { MeetingSummaryStatus } from '../types'

export const meetingSummaryStatusLabel = (status: MeetingSummaryStatus): string =>
  ({
    pending: '待审核',
    confirmed: '已确认',
    rejected: '已驳回',
    missing: '原文缺失',
  })[status]

export const countSummaryChars = (value: string): number => Array.from(value.trim()).length
