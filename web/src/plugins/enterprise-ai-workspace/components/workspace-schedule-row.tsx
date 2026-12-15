import { ArrowRight, CircleAlert } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'
import type { ScheduledTask } from '@/plugins/agent/types/scheduled-task'
import {
  formatRelativeDay,
  formatScheduleCadence,
  formatScheduleClock,
  isRunToday,
} from '../lib/workspace-format'

interface WorkspaceScheduleRowProps {
  task: ScheduledTask
  onOpen: (task: ScheduledTask) => void
}

/**
 * 定时任务行：状态只陈述可证明的事实——
 * 已停用 / 上次运行失败(lastError) / 今日已运行(lastRunAt 在今天) / 待运行。
 */
export function WorkspaceScheduleRow({ task, onOpen }: WorkspaceScheduleRowProps) {
  const failed = Boolean(task.lastError)
  const ranToday = isRunToday(task.lastRunAt)

  const status = !task.enabled
    ? { label: '已停用', className: 'bg-muted text-muted-foreground' }
    : failed
      ? { label: '上次运行失败', className: 'bg-destructive/10 text-destructive' }
      : ranToday
        ? { label: '今日已运行', className: 'bg-primary/10 text-primary' }
        : { label: '待运行', className: 'bg-muted text-muted-foreground' }

  const actionLabel = task.sessionID ? '查看结果' : '管理任务'

  return (
    <button
      type="button"
      className="flex w-full items-center gap-4 border-b px-4 py-3 text-left transition last:border-b-0 hover:bg-muted/40"
      onClick={() => onOpen(task)}
      aria-label={`${task.name}：${status.label}`}
    >
      <span className="w-12 shrink-0 text-sm tabular-nums text-muted-foreground">
        {formatScheduleClock(task.hour, task.minute)}
      </span>
      <span
        className={cn(
          'size-2 shrink-0 rounded-full',
          !task.enabled ? 'bg-muted-foreground/40' : failed ? 'bg-destructive' : ranToday ? 'bg-primary' : 'bg-muted-foreground/60'
        )}
        aria-hidden="true"
      />
      <span className="min-w-0 flex-1">
        <span className="flex items-center gap-2">
          <span className="truncate text-sm font-medium">{task.name}</span>
          <Badge variant="secondary" className={cn('shrink-0 border-0 text-xs', status.className)}>
            {failed && <CircleAlert className="mr-1 size-3" aria-hidden="true" />}
            {status.label}
          </Badge>
        </span>
        <span className="mt-0.5 block truncate text-xs text-muted-foreground">
          {formatScheduleCadence(task.scheduleType, task.weekday, task.hour, task.minute)}
          {task.lastRunAt && ` · 上次 ${formatRelativeDay(task.lastRunAt)}`}
          {failed && task.lastError && ` · ${task.lastError}`}
        </span>
      </span>
      <span className="flex shrink-0 items-center gap-1 text-sm font-medium text-primary">
        {actionLabel}
        <ArrowRight className="size-4" aria-hidden="true" />
      </span>
    </button>
  )
}
