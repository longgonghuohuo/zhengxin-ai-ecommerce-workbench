import { MoreHorizontal, Eye, RotateCw, Trash2, Archive, Ban } from 'lucide-react'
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
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import type { TaskItem, TaskState } from '../types'
import { formatUnixSeconds, taskStateBadgeVariant, TASK_STATE_LABELS } from './task-utils'

interface TaskTableProps {
  data: TaskItem[]
  loading?: boolean
  state: TaskState
  onView: (task: TaskItem) => void
  onRun: (task: TaskItem) => void
  onDelete: (task: TaskItem) => void
  onArchive: (task: TaskItem) => void
  onCancel: (task: TaskItem) => void
}

// 各状态允许的行内操作
const canRun = (s: string) => ['scheduled', 'retry', 'archived'].includes(s)
const canArchive = (s: string) => ['pending', 'scheduled', 'retry'].includes(s)
const canDelete = (s: string) =>
  ['pending', 'scheduled', 'retry', 'archived', 'completed'].includes(s)
const canCancel = (s: string) => s === 'active'

export const TaskTable = ({
  data,
  loading,
  state,
  onView,
  onRun,
  onDelete,
  onArchive,
  onCancel,
}: TaskTableProps) => {
  // 空状态文案跟随当前筛选状态，避免「明明有数据却像坏了」
  const emptyHint =
    state === 'active'
      ? '当前没有正在执行的任务（队列空闲）。可切换上方状态查看「待处理 / 已归档(失败) / 定时」等。'
      : state === 'completed'
        ? '没有已完成任务记录。注意：asynq 默认不保留成功任务历史，此处通常为空。'
        : `当前队列下没有「${TASK_STATE_LABELS[state]}」状态的任务。`
  return (
    <div className="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-[220px]">任务 ID</TableHead>
            <TableHead>类型</TableHead>
            <TableHead>所属插件</TableHead>
            <TableHead>状态</TableHead>
            <TableHead className="text-center">重试</TableHead>
            <TableHead>时间</TableHead>
            <TableHead>报错</TableHead>
            <TableHead className="w-[60px] text-right">操作</TableHead>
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
                {emptyHint}
              </TableCell>
            </TableRow>
          ) : (
            data.map((task) => {
              const timeText =
                task.nextProcessAt > 0
                  ? `下次：${formatUnixSeconds(task.nextProcessAt)}`
                  : task.lastFailedAt > 0
                    ? `失败：${formatUnixSeconds(task.lastFailedAt)}`
                    : task.completedAt > 0
                      ? `完成：${formatUnixSeconds(task.completedAt)}`
                      : '-'
              return (
                <TableRow key={task.id}>
                  <TableCell className="font-mono text-xs">
                    <span className="block max-w-[220px] truncate" title={task.id}>
                      {task.id}
                    </span>
                  </TableCell>
                  <TableCell>
                    <div className="flex flex-col">
                      <span className="text-sm font-medium">{task.typeName || task.type}</span>
                      <span className="font-mono text-xs text-muted-foreground">{task.type}</span>
                    </div>
                  </TableCell>
                  <TableCell>
                    {task.plugin ? (
                      <Badge variant="outline">{task.plugin}</Badge>
                    ) : (
                      <span className="text-muted-foreground">-</span>
                    )}
                  </TableCell>
                  <TableCell>
                    <div className="flex flex-col gap-1">
                      <Badge variant={taskStateBadgeVariant(task.state)}>{task.state}</Badge>
                      {task.isOrphaned && (
                        <Badge variant="destructive" className="text-[10px]">
                          孤儿任务
                        </Badge>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="text-center text-sm tabular-nums">
                    {task.retried}/{task.maxRetry}
                  </TableCell>
                  <TableCell className="text-xs text-muted-foreground">{timeText}</TableCell>
                  <TableCell className="max-w-[280px]">
                    {task.lastErr ? (
                      <span
                        className="block truncate text-xs text-destructive"
                        title={task.lastErr}
                      >
                        {task.lastErr}
                      </span>
                    ) : (
                      <span className="text-xs text-muted-foreground">—</span>
                    )}
                  </TableCell>
                  <TableCell className="text-right">
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon" className="h-8 w-8">
                          <MoreHorizontal className="h-4 w-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        <DropdownMenuItem onClick={() => onView(task)}>
                          <Eye className="mr-2 h-4 w-4" />
                          查看详情
                        </DropdownMenuItem>
                        {canRun(task.state) && (
                          <DropdownMenuItem onClick={() => onRun(task)}>
                            <RotateCw className="mr-2 h-4 w-4" />
                            立即重跑
                          </DropdownMenuItem>
                        )}
                        {canCancel(task.state) && (
                          <DropdownMenuItem onClick={() => onCancel(task)}>
                            <Ban className="mr-2 h-4 w-4" />
                            取消运行
                          </DropdownMenuItem>
                        )}
                        {canArchive(task.state) && (
                          <DropdownMenuItem onClick={() => onArchive(task)}>
                            <Archive className="mr-2 h-4 w-4" />
                            归档
                          </DropdownMenuItem>
                        )}
                        {canDelete(task.state) && (
                          <>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                              onClick={() => onDelete(task)}
                              className="text-destructive focus:text-destructive"
                            >
                              <Trash2 className="mr-2 h-4 w-4" />
                              删除
                            </DropdownMenuItem>
                          </>
                        )}
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              )
            })
          )}
        </TableBody>
      </Table>
    </div>
  )
}
