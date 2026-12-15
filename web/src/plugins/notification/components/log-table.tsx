import { FileClock } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { cn } from '@/lib/utils'
import type {
  NotificationLog,
  NotificationLevel,
  NotificationLogStatus,
} from '../types'

interface LogTableProps {
  data: NotificationLog[]
  loading?: boolean
}

// 级别 -> 中文 + 彩色样式（info 灰 / warning 黄 / error 红）
const LEVEL_META: Record<
  NotificationLevel,
  { label: string; className: string }
> = {
  info: { label: '信息', className: 'bg-muted text-muted-foreground border-transparent' },
  warning: {
    label: '警告',
    className: 'bg-amber-100 text-amber-700 border-transparent dark:bg-amber-500/15 dark:text-amber-400',
  },
  error: {
    label: '错误',
    className: 'bg-red-100 text-red-700 border-transparent dark:bg-red-500/15 dark:text-red-400',
  },
}

// 状态 -> 中文 + 彩色样式（sent 绿 / partial 黄 / failed 红 / skipped 灰）
const STATUS_META: Record<
  NotificationLogStatus,
  { label: string; className: string }
> = {
  sent: {
    label: '已发送',
    className: 'bg-emerald-100 text-emerald-700 border-transparent dark:bg-emerald-500/15 dark:text-emerald-400',
  },
  partial: {
    label: '部分成功',
    className: 'bg-amber-100 text-amber-700 border-transparent dark:bg-amber-500/15 dark:text-amber-400',
  },
  failed: {
    label: '失败',
    className: 'bg-red-100 text-red-700 border-transparent dark:bg-red-500/15 dark:text-red-400',
  },
  skipped: {
    label: '已跳过',
    className: 'bg-muted text-muted-foreground border-transparent',
  },
}

const formatTime = (s: string) => {
  if (!s) return '-'
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return s
  return d.toLocaleString('zh-CN', { hour12: false })
}

const LevelBadge = ({ level }: { level: NotificationLevel }) => {
  const meta = LEVEL_META[level] ?? {
    label: level,
    className: 'bg-muted text-muted-foreground border-transparent',
  }
  return <Badge className={cn(meta.className)}>{meta.label}</Badge>
}

const StatusBadge = ({ status }: { status: NotificationLogStatus }) => {
  const meta = STATUS_META[status] ?? {
    label: status,
    className: 'bg-muted text-muted-foreground border-transparent',
  }
  return <Badge className={cn(meta.className)}>{meta.label}</Badge>
}

export const LogTable = ({ data, loading }: LogTableProps) => {
  return (
    <div className="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow className="bg-muted/40">
            <TableHead className="w-[160px] font-semibold">时间</TableHead>
            <TableHead className="w-[80px] font-semibold">级别</TableHead>
            <TableHead className="font-semibold">标题</TableHead>
            <TableHead className="font-semibold">内容</TableHead>
            <TableHead className="font-semibold">渠道</TableHead>
            <TableHead className="w-[90px] font-semibold">状态</TableHead>
            <TableHead className="w-[100px] text-center font-semibold">
              成功/失败
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {loading && data.length === 0 ? (
            [0, 1, 2, 3, 4].map((i) => (
              <TableRow key={i}>
                <TableCell colSpan={7}>
                  <Skeleton className="h-5 w-full" />
                </TableCell>
              </TableRow>
            ))
          ) : data.length === 0 ? (
            <TableRow>
              <TableCell colSpan={7} className="h-32 text-center">
                <div className="flex flex-col items-center justify-center gap-2 text-muted-foreground">
                  <FileClock className="h-8 w-8 opacity-40" />
                  <span className="text-sm">暂无通知记录</span>
                </div>
              </TableCell>
            </TableRow>
          ) : (
            data.map((log) => (
              <TableRow key={log.id}>
                <TableCell className="whitespace-nowrap text-xs text-muted-foreground">
                  {formatTime(log.createdAt)}
                </TableCell>
                <TableCell>
                  <LevelBadge level={log.level} />
                </TableCell>
                <TableCell className="max-w-[200px]">
                  <span className="block truncate font-medium" title={log.title}>
                    {log.title}
                  </span>
                </TableCell>
                <TableCell className="max-w-[260px]">
                  <span
                    className="block truncate text-sm text-muted-foreground"
                    title={log.content}
                  >
                    {log.content || '-'}
                  </span>
                </TableCell>
                <TableCell className="max-w-[160px]">
                  <span
                    className="block truncate text-xs text-muted-foreground"
                    title={log.channelsTried}
                  >
                    {log.channelsTried || '-'}
                  </span>
                </TableCell>
                <TableCell>
                  <StatusBadge status={log.status} />
                </TableCell>
                <TableCell className="text-center text-xs">
                  <span className="text-emerald-600 dark:text-emerald-400">
                    {log.successCount}
                  </span>
                  <span className="text-muted-foreground"> / </span>
                  <span
                    className={cn(
                      log.failCount > 0
                        ? 'text-red-600 dark:text-red-400'
                        : 'text-muted-foreground'
                    )}
                  >
                    {log.failCount}
                  </span>
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  )
}
