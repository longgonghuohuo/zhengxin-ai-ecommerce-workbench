/** 会话/任务时间的口语化展示：今天显示时刻，昨天与更早显示日期。 */
export function formatRelativeDay(value?: string | null): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''

  const now = new Date()
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const startOfThatDay = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  const dayDiff = Math.round((startOfToday.getTime() - startOfThatDay.getTime()) / 86400000)

  const clock = date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  if (dayDiff <= 0) return clock
  if (dayDiff === 1) return `昨天 ${clock}`
  return date.toLocaleDateString('zh-CN', { month: 'numeric', day: 'numeric' })
}

/** 定时任务的执行时刻（hour/minute 数字 → HH:mm）。 */
export function formatScheduleClock(hour: number, minute: number): string {
  const hh = String(Math.max(0, hour)).padStart(2, '0')
  const mm = String(Math.max(0, minute)).padStart(2, '0')
  return `${hh}:${mm}`
}

const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

/** 定时任务的频率描述：每天 08:00 / 每周一 09:00。 */
export function formatScheduleCadence(
  scheduleType: 'daily' | 'weekly',
  weekday: number,
  hour: number,
  minute: number
): string {
  const clock = formatScheduleClock(hour, minute)
  if (scheduleType === 'weekly') return `每${WEEKDAYS[weekday] ?? '周'} ${clock}`
  return `每天 ${clock}`
}

/** 上次运行时间是否落在今天（用于「今日已运行」判断）。 */
export function isRunToday(lastRunAt?: string | null): boolean {
  if (!lastRunAt) return false
  const date = new Date(lastRunAt)
  if (Number.isNaN(date.getTime())) return false
  const now = new Date()
  return (
    date.getFullYear() === now.getFullYear() &&
    date.getMonth() === now.getMonth() &&
    date.getDate() === now.getDate()
  )
}
