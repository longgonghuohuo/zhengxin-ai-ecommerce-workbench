import { BellOff, Pencil, Play, Trash2 } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { Skeleton } from '@/components/ui/skeleton'
import { getChannelMeta } from './channel-icons'
import type { NotificationChannel } from '../types'

interface ChannelTableProps {
  data: NotificationChannel[]
  loading?: boolean
  togglingId?: number | null
  testingId?: number | null
  onEdit: (channel: NotificationChannel) => void
  onDelete: (channel: NotificationChannel) => void
  onToggle: (channel: NotificationChannel, enabled: boolean) => void
  onTest: (channel: NotificationChannel) => void
}

export const ChannelTable = ({
  data,
  loading,
  togglingId,
  testingId,
  onEdit,
  onDelete,
  onToggle,
  onTest,
}: ChannelTableProps) => {
  return (
    <div className="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow className="bg-muted/40">
            <TableHead className="font-semibold">名称</TableHead>
            <TableHead className="font-semibold">类型</TableHead>
            <TableHead className="font-semibold">目标地址</TableHead>
            <TableHead className="text-center font-semibold">启用</TableHead>
            <TableHead className="font-semibold">备注</TableHead>
            <TableHead className="w-[150px] text-right font-semibold">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {loading && data.length === 0 ? (
            [0, 1, 2].map((i) => (
              <TableRow key={i}>
                <TableCell colSpan={6}>
                  <Skeleton className="h-5 w-full" />
                </TableCell>
              </TableRow>
            ))
          ) : data.length === 0 ? (
            <TableRow>
              <TableCell colSpan={6} className="h-32 text-center">
                <div className="flex flex-col items-center justify-center gap-2 text-muted-foreground">
                  <BellOff className="h-8 w-8 opacity-40" />
                  <span className="text-sm">暂无通知渠道，点击右上角新建</span>
                </div>
              </TableCell>
            </TableRow>
          ) : (
            data.map((channel) => {
              const meta = getChannelMeta(channel.type)
              const target =
                channel.type === 'email' ? channel.recipients : channel.webhookUrl
              return (
              <TableRow key={channel.ID}>
                <TableCell className="font-medium">{channel.name}</TableCell>
                <TableCell>
                  <div className="flex items-center gap-2">
                    <meta.Icon className="h-5 w-5 shrink-0" />
                    <span className="text-sm">{meta.label}</span>
                  </div>
                </TableCell>
                <TableCell className="max-w-[260px]">
                  <span
                    className="block truncate font-mono text-xs text-muted-foreground"
                    title={target}
                  >
                    {target || '-'}
                  </span>
                </TableCell>
                <TableCell className="text-center">
                  <Switch
                    checked={channel.enabled}
                    disabled={togglingId === channel.ID}
                    onCheckedChange={(checked) => onToggle(channel, checked)}
                  />
                </TableCell>
                <TableCell className="text-xs text-muted-foreground">
                  {channel.remark || '-'}
                </TableCell>
                <TableCell className="text-right">
                  <div className="flex justify-end gap-1">
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8"
                      title="测试发送"
                      disabled={testingId === channel.ID}
                      onClick={() => onTest(channel)}
                    >
                      <Play className="h-4 w-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8"
                      title="编辑"
                      onClick={() => onEdit(channel)}
                    >
                      <Pencil className="h-4 w-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 text-destructive hover:text-destructive"
                      title="删除"
                      onClick={() => onDelete(channel)}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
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
