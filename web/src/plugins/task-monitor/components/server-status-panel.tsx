import { Server, Cpu, Activity, Clock, AlertCircle } from 'lucide-react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import type { ServerInfoItem } from '../types'
import { formatUnixSeconds } from './task-utils'

interface ServerStatusPanelProps {
  data: ServerInfoItem[]
  loading?: boolean
}

// Worker 存活面板：展示每个 asynq 服务进程的 host/pid/并发/消费队列/启动时间/活跃数。
export const ServerStatusPanel = ({ data, loading }: ServerStatusPanelProps) => {
  if (loading && data.length === 0) {
    return (
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
        {[0, 1].map((i) => (
          <Card key={i}>
            <CardHeader>
              <Skeleton className="h-5 w-32" />
            </CardHeader>
            <CardContent className="space-y-2">
              {[0, 1, 2].map((j) => (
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
      <Card className="border-amber-300 bg-amber-50/60 dark:bg-amber-950/20">
        <CardContent className="flex items-center gap-3 py-6 text-sm">
          <AlertCircle className="h-5 w-5 shrink-0 text-amber-600" />
          <div>
            <div className="font-medium text-amber-700 dark:text-amber-400">
              没有 worker 在线（后端可能没在跑）
            </div>
            <div className="text-muted-foreground">
              当前没有任何存活的 asynq 服务进程，任务将不会被消费。请确认后端 worker 已启动。
            </div>
          </div>
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
      {data.map((srv) => {
        const queueEntries = Object.entries(srv.queues ?? {}).sort((a, b) => b[1] - a[1])
        return (
          <Card key={srv.id}>
            <CardHeader className="pb-3">
              <CardTitle className="flex items-center justify-between text-base">
                <span className="flex min-w-0 items-center gap-2">
                  <Server className="h-4 w-4 shrink-0 text-primary" />
                  <span className="truncate" title={`${srv.host}:${srv.pid}`}>
                    {srv.host}
                  </span>
                </span>
                <Badge variant={srv.status === 'active' ? 'default' : 'secondary'} className="gap-1">
                  <Activity className="h-3 w-3" />
                  {srv.status || 'unknown'}
                </Badge>
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-2 text-sm">
              <div className="flex items-center justify-between">
                <span className="text-muted-foreground">PID</span>
                <span className="font-mono tabular-nums">{srv.pid}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="flex items-center gap-1 text-muted-foreground">
                  <Cpu className="h-3 w-3" />
                  并发 / 活跃
                </span>
                <span className="font-medium tabular-nums">
                  <span className={srv.activeWorkers > 0 ? 'text-primary' : undefined}>
                    {srv.activeWorkers}
                  </span>
                  <span className="text-muted-foreground"> / {srv.concurrency}</span>
                </span>
              </div>
              <div className="flex items-center justify-between">
                <span className="flex items-center gap-1 text-muted-foreground">
                  <Clock className="h-3 w-3" />
                  启动时间
                </span>
                <span className="text-xs">{formatUnixSeconds(srv.startedAt)}</span>
              </div>

              <div className="my-2 border-t" />

              <div>
                <div className="mb-1.5 text-xs text-muted-foreground">
                  消费队列{srv.strictPriority ? '（严格优先级）' : ''}
                </div>
                <div className="flex flex-wrap gap-1.5">
                  {queueEntries.length === 0 ? (
                    <span className="text-xs text-muted-foreground">-</span>
                  ) : (
                    queueEntries.map(([name, weight]) => (
                      <Badge key={name} variant="outline" className="font-normal">
                        {name}
                        <span className="ml-1 text-muted-foreground">{weight}</span>
                      </Badge>
                    ))
                  )}
                </div>
              </div>
            </CardContent>
          </Card>
        )
      })}
    </div>
  )
}
