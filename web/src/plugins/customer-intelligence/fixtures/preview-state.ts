import type { PendingMeetingReview, TimelineEvent } from '../types'

const customerPoolKey = 'customer-intelligence-preview-customer-pool'
const pendingMeetingsKey = 'customer-intelligence-preview-pending-meetings'

const readJSON = <T,>(key: string, fallback: T): T => {
  if (typeof window === 'undefined') return fallback
  try {
    const raw = window.localStorage.getItem(key)
    return raw ? (JSON.parse(raw) as T) : fallback
  } catch (error) {
    console.warn(`[customer-intelligence] 读取本地预览状态失败: ${key}`, error)
    return fallback
  }
}

const writeJSON = (key: string, value: unknown) => {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(key, JSON.stringify(value))
  } catch (error) {
    console.warn(`[customer-intelligence] 保存本地预览状态失败: ${key}`, error)
  }
}

export const getPreviewPoolCustomerUIDs = (): string[] => readJSON<string[]>(customerPoolKey, [])

export const movePreviewCustomerToPool = (customerUid: string) => {
  const current = new Set(getPreviewPoolCustomerUIDs())
  current.add(customerUid)
  writeJSON(customerPoolKey, Array.from(current))
}

export const restorePreviewCustomer = (customerUid: string) => {
  writeJSON(customerPoolKey, getPreviewPoolCustomerUIDs().filter((item) => item !== customerUid))
}

export const getPreviewPendingMeetings = (): PendingMeetingReview[] =>
  readJSON<PendingMeetingReview[]>(pendingMeetingsKey, [])

export const movePreviewMeetingToPending = (event: TimelineEvent) => {
  const current = getPreviewPendingMeetings().filter((item) => item.source_record_id !== event.event_id)
  current.unshift({
    review_id: `preview-return-${event.event_id}`,
    review_type: 'customer_match',
    status: 'pending',
    reason: '从客户详情人工移回待匹配会议池',
    source_type: event.source_system === 'feishu_minutes' ? 'feishu_minutes' : 'feishu_meeting',
    source_record_id: event.event_id,
    occurred_at: event.occurred_at,
    title: event.title,
  })
  writeJSON(pendingMeetingsKey, current)
}

export const removePreviewPendingMeeting = (reviewId: string) => {
  writeJSON(pendingMeetingsKey, getPreviewPendingMeetings().filter((item) => item.review_id !== reviewId))
}
