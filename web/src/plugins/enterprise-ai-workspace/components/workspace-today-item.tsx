import { ArrowRight, Bot, CalendarClock, CheckCircle2, LayoutTemplate, WandSparkles } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { resolveTodayAction, todayStatusMeta } from '../lib/workspace-today-action'
import { formatRelativeDay } from '../lib/workspace-format'
import type { WorkspaceTodayItem } from '../types'

interface WorkspaceTodayItemRowProps {
  item: WorkspaceTodayItem
  /** 页面工具的可达路径；无权限为 null */
  toolPath: string | null
  onNavigate: (target: string) => void
}

const TYPE_ICON = {
  agent: Bot,
  skill: WandSparkles,
  tool: LayoutTemplate,
  scheduled: CalendarClock,
} as const

const TYPE_LABEL = {
  agent: '智能体',
  skill: 'Skill',
  tool: '页面工具',
  scheduled: '定时任务',
} as const

/** 今日工作条目：状态只陈述可证明的事实，动作按载体区分。 */
export function WorkspaceTodayItemRow({ item, toolPath, onNavigate }: WorkspaceTodayItemRowProps) {
  const Icon = TYPE_ICON[item.capabilityType] ?? Bot
  const status = todayStatusMeta(item.status)
  const action = resolveTodayAction(item, toolPath)
  const done = item.status === 'done'

  return (
    <div
      className={cn(
        'flex items-center gap-4 border-b px-4 py-3 last:border-b-0',
        done && 'bg-primary/[0.03]'
      )}
    >
      <div
        className={cn(
          'flex size-9 shrink-0 items-center justify-center rounded-lg',
          done ? 'bg-primary/10 text-primary' : 'bg-muted text-muted-foreground'
        )}
        aria-hidden="true"
      >
        {done ? <CheckCircle2 className="size-5" /> : <Icon className="size-4" />}
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className={cn('truncate text-sm font-medium', done && 'text-muted-foreground line-through')}>
            {item.title}
          </span>
          <Badge
            variant="secondary"
            className={cn(
              'border-0 text-xs',
              status.tone === 'done' && 'bg-primary/10 text-primary',
              status.tone === 'pending' && 'bg-amber-500/10 text-amber-700 dark:text-amber-400',
              status.tone === 'muted' && 'bg-muted text-muted-foreground'
            )}
          >
            {status.label}
          </Badge>
        </div>
        <p className="mt-0.5 truncate text-xs text-muted-foreground">
          <span>{TYPE_LABEL[item.capabilityType] ?? item.capabilityType}</span>
          {item.agentName && ` · ${item.agentName}`}
          {item.description && ` · ${item.description}`}
          {item.lastRunAt && ` · 上次 ${formatRelativeDay(item.lastRunAt)}`}
        </p>
      </div>
      <Button
        type="button"
        size="sm"
        variant={done ? 'ghost' : 'outline'}
        className="shrink-0"
        disabled={!action.target}
        onClick={() => action.target && onNavigate(action.target)}
        aria-label={`${item.title}：${action.label}`}
      >
        {action.label}
        <ArrowRight className="ml-1 size-4" aria-hidden="true" />
      </Button>
    </div>
  )
}
