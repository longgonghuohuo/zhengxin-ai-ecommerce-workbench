import { Pencil, Trash2 } from 'lucide-react'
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

interface ScheduledTaskTableProps {
  data: ScheduledTask[]
  loading?: boolean
  togglingId?: number | null
  onEdit: (task: ScheduledTask) => void
  onDelete: (task: ScheduledTask) => void
  onToggle: (task: ScheduledTask, enabled: boolean) => void
}

const formatDate = (raw: string | null): string => {
  if (!raw) return '-'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return '-'
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(
    d.getHours()
  )}:${pad(d.getMinutes())}`
}

export const ScheduledTaskTable = ({
  data,
  loading,
  togglingId,
  onEdit,
  onDelete,
  onToggle,
}: ScheduledTaskTableProps) => {
  return (
    <div className="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>名称</TableHead>
            <TableHead>Task Type</TableHead>
            <TableHead>Cron</TableHead>
            <TableHead>队列</TableHead>
            <TableHead>上次入队</TableHead>
            <TableHead className="text-center">启用</TableHead>
            <TableHead className="w-[120px] text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {loading && data.length === 0 ? (
            [0, 1, 2].map((i) => (
              <TableRow key={i}>
                <TableCell colSpan={7}>
                  <Skeleton className="h-5 w-full" />
                </TableCell>
              </TableRow>
            ))
          ) : data.length === 0 ? (
            <TableRow>
              <TableCell colSpan={7} className="h-24 text-center text-muted-foreground">
                暂无定时任务
              </TableCell>
            </TableRow>
          ) : (
            data.map((task) => (
              <TableRow key={task.ID}>
                <TableCell>
                  <div className="flex flex-col">
                    <span className="font-medium">{task.name}</span>
                    {task.remark && (
                      <span className="text-xs text-muted-foreground">{task.remark}</span>
                    )}
                  </div>
                </TableCell>
                <TableCell className="font-mono text-xs">{task.taskType}</TableCell>
                <TableCell className="font-mono text-xs">{task.cron}</TableCell>
                <TableCell>
                  <Badge variant="outline">{task.queue || 'default'}</Badge>
                </TableCell>
                <TableCell className="text-xs text-muted-foreground">
                  {formatDate(task.lastEnqueueAt)}
                </TableCell>
                <TableCell className="text-center">
                  <Switch
                    checked={task.enabled}
                    disabled={togglingId === task.ID}
                    onCheckedChange={(checked) => onToggle(task, checked)}
                  />
                </TableCell>
                <TableCell className="text-right">
                  <div className="flex justify-end gap-1">
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8"
                      onClick={() => onEdit(task)}
                    >
                      <Pencil className="h-4 w-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 text-destructive hover:text-destructive"
                      onClick={() => onDelete(task)}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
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
