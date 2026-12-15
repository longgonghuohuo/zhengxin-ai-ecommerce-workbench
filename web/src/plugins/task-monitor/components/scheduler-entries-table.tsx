import { Pencil, Trash2, Play, X } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { Skeleton } from '@/components/ui/skeleton'
import type { ScheduledTask } from '../types'
import { formatUnixSeconds } from './task-utils'

// 统一行：把「调度器实时条目」与「页面创建但已停用(不在调度器里)的」合并成一种结构。
export interface UnifiedScheduleRow {
  key: string
  type: string
  typeName: string
  plugin: string
  cron: string
  payload: string
  nextAt: number
  prevAt: number
  source: 'managed' | 'code' // managed=页面创建(可编辑) / code=插件代码(只读)
  enabled: boolean
  lastError: string // 最近一次报错信息，空=暂无
  lastErrorAt: number // 最近报错时间（unix 秒，0=无）
  failCount: number // 累计失败次数
  dbTask?: ScheduledTask // 仅 source=managed 时存在，用于编辑/启停/删除
}

interface SchedulerEntriesTableProps {
  data: UnifiedScheduleRow[]
  loading?: boolean
  togglingId?: number | null
  enqueuingKey?: string | null
  onEdit: (task: ScheduledTask) => void
  onDelete: (task: ScheduledTask) => void
  onToggle: (task: ScheduledTask, enabled: boolean) => void
  onEnqueueNow: (row: UnifiedScheduleRow) => void
  onClearError: (row: UnifiedScheduleRow) => void
}

// 单表展示当前进程的全部定时任务（含各插件代码注册的 + 页面创建的）。
export const SchedulerEntriesTable = ({
  data,
  loading,
  togglingId,
  enqueuingKey,
  onEdit,
  onDelete,
  onToggle,
  onEnqueueNow,
  onClearError,
}: SchedulerEntriesTableProps) => {
  return (
    <div className="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>任务类型</TableHead>
            <TableHead>所属插件</TableHead>
            <TableHead className="w-[130px]">cron</TableHead>
            <TableHead>下次执行</TableHead>
            <TableHead>上次执行</TableHead>
            <TableHead>最近报错</TableHead>
            <TableHead className="w-[100px]">来源</TableHead>
            <TableHead className="w-[170px] text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {loading && data.length === 0 ? (
            [0, 1, 2, 3, 4].map((i) => (
              <TableRow key={i}>
                <TableCell colSpan={8}>
                  <Skeleton className="h-5 w-full" />
                </TableCell>
              </TableRow>
            ))
          ) : data.length === 0 ? (
            <TableRow>
              <TableCell colSpan={8} className="h-24 text-center text-muted-foreground">
                没有匹配的定时任务（确认后端在运行，或调整筛选条件）
              </TableCell>
            </TableRow>
          ) : (
            data.map((row) => (
              <TableRow key={row.key} className={row.enabled ? '' : 'opacity-60'}>
                <TableCell>
                  <div className="font-medium">{row.typeName}</div>
                  <div className="text-xs text-muted-foreground">{row.type}</div>
                </TableCell>
                <TableCell>
                  <Badge variant="outline">{row.plugin}</Badge>
                </TableCell>
                <TableCell className="font-mono text-xs">{row.cron}</TableCell>
                <TableCell className="text-sm">
                  {row.enabled ? (
                    formatUnixSeconds(row.nextAt)
                  ) : (
                    <span className="text-muted-foreground">已停用</span>
                  )}
                </TableCell>
                <TableCell className="text-sm text-muted-foreground">
                  {row.prevAt > 0 ? formatUnixSeconds(row.prevAt) : '从未'}
                </TableCell>
                <TableCell className="max-w-[260px]">
                  {row.lastError ? (
                    <div className="flex items-start gap-1">
                      <div className="flex min-w-0 flex-col gap-0.5" title={row.lastError}>
                        <span className="truncate text-xs text-destructive">{row.lastError}</span>
                        <span className="text-xs text-muted-foreground">
                          {formatUnixSeconds(row.lastErrorAt)} · 累计失败 {row.failCount} 次
                        </span>
                      </div>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-6 w-6 shrink-0 text-muted-foreground"
                        title="清除报错记录（修复后用）"
                        onClick={() => onClearError(row)}
                      >
                        <X className="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  ) : (
                    <span className="text-xs text-muted-foreground">—</span>
                  )}
                </TableCell>
                <TableCell>
                  {row.source === 'managed' ? (
                    <Badge>页面创建</Badge>
                  ) : (
                    <Badge variant="secondary">插件代码</Badge>
                  )}
                </TableCell>
                <TableCell className="text-right">
                  <div className="flex items-center justify-end gap-1">
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8"
                      title="立即执行一次"
                      disabled={enqueuingKey === row.key}
                      onClick={() => onEnqueueNow(row)}
                    >
                      <Play className="h-4 w-4" />
                    </Button>
                    {row.dbTask ? (
                      <>
                        <Switch
                          checked={row.dbTask.enabled}
                          disabled={togglingId === row.dbTask.ID}
                          onCheckedChange={(checked) => onToggle(row.dbTask!, checked)}
                        />
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8"
                          onClick={() => onEdit(row.dbTask!)}
                        >
                          <Pencil className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8 text-destructive hover:text-destructive"
                          onClick={() => onDelete(row.dbTask!)}
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </>
                    ) : (
                      <span className="text-xs text-muted-foreground">只读</span>
                    )}
                  </div>
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  )
}
