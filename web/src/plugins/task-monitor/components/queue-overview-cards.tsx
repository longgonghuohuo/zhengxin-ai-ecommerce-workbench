import { Activity, Clock, AlertTriangle, CheckCircle2, Pause, Play } from 'lucide-react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { cn } from '@/lib/utils'
import type { QueueMetrics } from '../types'

interface QueueOverviewCardsProps {
  data: QueueMetrics[]
  loading?: boolean
  onPause?: (queue: string) => void
  onResume?: (queue: string) => void
  busyQueue?: string // 正在执行暂停/恢复操作的队列名（禁用按钮）
}

const metricRow = (label: string, value: number, highlight?: string) => (
  <div className="flex items-center justify-between text-sm">
    <span className="text-muted-foreground">{label}</span>
    <span className={cn('font-medium tabular-nums', highlight)}>{value}</span>
  </div>
)

export const QueueOverviewCards = ({
  data,
  loading,
  onPause,
  onResume,
  busyQueue,
}: QueueOverviewCardsProps) => {
  if (loading && data.length === 0) {
    return (
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
        {[0, 1, 2].map((i) => (
          <Card key={i}>
            <CardHeader>
              <Skeleton className="h-5 w-24" />
            </CardHeader>
            <CardContent className="space-y-2">
              {[0, 1, 2, 3].map((j) => (
                <Skeleton key={j} className="h-4 w-full" />
              ))}
            </CardContent>
          </Card>
        ))}
      </div>
    )
  }

  if (data.length === 0) {
    return (
      <Card>
        <CardContent className="py-10 text-center text-muted-foreground">
          暂无队列数据
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
      {data.map((q) => {
        const needAttention = q.retry > 0 || q.archived > 0 || q.failed > 0
        const busy = busyQueue === q.queue
        return (
          <Card key={q.queue}>
            <CardHeader className="pb-3">
              <CardTitle className="flex items-center justify-between gap-2 text-base">
                <span className="flex min-w-0 items-center gap-2">
                  <Activity className="h-4 w-4 shrink-0 text-primary" />
                  <span className="truncate">{q.queue}</span>
                </span>
                <div className="flex shrink-0 items-center gap-1">
                  {needAttention && (
                    <Badge variant="destructive" className="gap-1">
                      <AlertTriangle className="h-3 w-3" />
                      需关注
                    </Badge>
                  )}
                  {q.paused && (
                    <Badge variant="secondary" className="gap-1">
                      <Pause className="h-3 w-3" />
                      暂停
                    </Badge>
                  )}
                  <Badge variant="outline">size {q.size}</Badge>
                </div>
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-1.5">
              {metricRow('运行中 active', q.active, 'text-primary')}
              {metricRow('待处理 pending', q.pending)}
              {metricRow('已调度 scheduled', q.scheduled)}
              {metricRow('重试中 retry', q.retry, q.retry > 0 ? 'text-amber-600' : undefined)}
              {metricRow(
                '已归档 archived（死信）',
                q.archived,
                q.archived > 0 ? 'text-red-600 font-semibold' : undefined
              )}
              {metricRow('已完成 completed', q.completed)}

              <div className="my-2 border-t" />

              <div className="grid grid-cols-2 gap-2 text-xs text-muted-foreground">
                <span className="flex items-center gap-1">
                  <CheckCircle2 className="h-3 w-3 text-green-600" />
                  今日处理 {q.processed}
                </span>
                <span className="flex items-center gap-1">
                  <AlertTriangle className="h-3 w-3 text-red-600" />
                  <span className={q.failed > 0 ? 'font-semibold text-red-600' : undefined}>
                    今日失败 {q.failed}
                  </span>
                </span>
                <span className="flex items-center gap-1">
                  <Clock className="h-3 w-3" />
                  延迟 {q.latencyMs}ms
                </span>
                <span>累计处理 {q.processedTotal}</span>
              </div>

              {(onPause || onResume) && (
                <div className="mt-3 flex justify-end border-t pt-3">
                  {q.paused ? (
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={busy}
                      onClick={() => onResume?.(q.queue)}
                    >
                      <Play className="mr-1.5 h-3.5 w-3.5" />
                      恢复
                    </Button>
                  ) : (
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={busy}
                      onClick={() => onPause?.(q.queue)}
                    >
                      <Pause className="mr-1.5 h-3.5 w-3.5" />
                      暂停
                    </Button>
                  )}
                </div>
              )}
            </CardContent>
          </Card>
        )
      })}
    </div>
  )
}
