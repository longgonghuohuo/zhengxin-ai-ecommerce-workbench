import type { TaskState } from '../types'

// 格式化 unix 秒时间戳，0 表示无
export const formatUnixSeconds = (seconds: number): string => {
  if (!seconds || seconds <= 0) return '-'
  const d = new Date(seconds * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(
    d.getHours()
  )}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

// 尝试格式化 JSON 字符串，失败则原样返回
export const formatJson = (raw: string): string => {
  if (!raw) return ''
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

// 状态中文标签
export const TASK_STATE_LABELS: Record<TaskState, string> = {
  active: '运行中',
  pending: '待处理',
  scheduled: '已调度',
  retry: '重试中',
  archived: '已归档',
  completed: '已完成',
}

// 状态对应 Badge 样式
export const taskStateBadgeVariant = (
  state: string
): 'default' | 'secondary' | 'destructive' | 'outline' => {
  switch (state) {
    case 'active':
      return 'default'
    case 'retry':
      return 'destructive'
    case 'archived':
      return 'secondary'
    case 'completed':
      return 'outline'
    default:
      return 'secondary'
  }
}

// 可选的状态列表（用于过滤下拉）
export const TASK_STATES: TaskState[] = [
  'active',
  'pending',
  'scheduled',
  'retry',
  'archived',
  'completed',
]

// 队列列表（按优先级顺序）
export const QUEUE_NAMES = ['critical', 'default', 'low'] as const

// 各状态支持的批量操作
export const batchActionsForState = (
  state: TaskState
): { value: 'delete-all' | 'archive-all' | 'run-all'; label: string }[] => {
  const actions: { value: 'delete-all' | 'archive-all' | 'run-all'; label: string }[] = []
  if (['pending', 'scheduled', 'retry', 'archived', 'completed'].includes(state)) {
    actions.push({ value: 'delete-all', label: '清空（全部删除）' })
  }
  if (['pending', 'scheduled', 'retry'].includes(state)) {
    actions.push({ value: 'archive-all', label: '全部归档' })
  }
  if (['scheduled', 'retry', 'archived'].includes(state)) {
    actions.push({ value: 'run-all', label: '全部立即执行' })
  }
  return actions
}
