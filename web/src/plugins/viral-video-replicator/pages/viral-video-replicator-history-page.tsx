import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { AlertCircle, ArrowLeft, ExternalLink, Film, RefreshCcw, Trash2 } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { useDeleteViralVideoTask, useRetryViralVideoTask, useViralVideoTasks } from '../hooks'
import type { ViralVideoTaskStatus } from '../types'

const statusOptions: Array<{ value: string; label: string }> = [
  { value: 'all', label: '全部状态' },
  { value: 'awaiting_confirmation', label: '待确认' },
  { value: 'generating', label: '生成中' },
  { value: 'finalizing', label: '封装中' },
  { value: 'succeeded', label: '已完成' },
  { value: 'failed', label: '失败' },
]

const replacementLabel = { product: '换商品', subject: '换主体', scene: '换场景' }
const statusLabel: Record<string, string> = {
  awaiting_confirmation: '待确认',
  generating: '生成中',
  finalizing: '封装中',
  succeeded: '已完成',
  failed: '失败',
}

export const ViralVideoReplicatorHistoryPage = () => {
  const navigate = useNavigate()
  const [status, setStatus] = useState('all')
  const [page, setPage] = useState(1)
  const query = useViralVideoTasks({
    page,
    pageSize: 12,
    status: status === 'all' ? undefined : (status as ViralVideoTaskStatus),
  })
  const retryMutation = useRetryViralVideoTask()
  const deleteMutation = useDeleteViralVideoTask()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const tasks = query.data?.list ?? []
  const total = query.data?.total ?? 0
  const pages = Math.max(1, Math.ceil(total / 12))

  const deleteTask = async (id: number) => {
    const approved = await confirm({
      title: '删除任务记录？',
      description: '只删除业务任务记录，不会自动删除输入媒体、模型子任务或已生成文件。',
      confirmText: '删除记录',
      variant: 'destructive',
    })
    if (approved) deleteMutation.mutate(id)
  }

  return (
    <div className="min-h-full w-full space-y-5">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-3">
          <Button
            variant="outline"
            size="icon"
            onClick={() => navigate('/viralVideoReplicator/workbench')}
          >
            <ArrowLeft className="size-4" />
          </Button>
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">爆款短视频生成记录</h1>
            <p className="text-sm text-muted-foreground">
              当前企业共 {total} 条任务，处理状态从后台真实读取。
            </p>
          </div>
        </div>
        <Select
          value={status}
          onValueChange={(value) => {
            setStatus(value)
            setPage(1)
          }}
        >
          <SelectTrigger className="w-full sm:w-44">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {statusOptions.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {query.isLoading ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <Skeleton key={index} className="h-56 w-full" />
          ))}
        </div>
      ) : query.isError ? (
        <Card>
          <CardContent className="flex min-h-64 flex-col items-center justify-center text-center">
            <AlertCircle className="mb-3 size-9 text-destructive" />
            <p className="font-medium">生成记录加载失败</p>
            <p className="mt-1 text-sm text-muted-foreground">
              {query.error instanceof Error ? query.error.message : '请稍后重试'}
            </p>
            <Button variant="outline" className="mt-4" onClick={() => void query.refetch()}>
              重试
            </Button>
          </CardContent>
        </Card>
      ) : tasks.length === 0 ? (
        <Card>
          <CardContent className="flex min-h-64 flex-col items-center justify-center text-center">
            <Film className="mb-3 size-9 text-muted-foreground" />
            <p className="font-medium">还没有匹配的任务</p>
            <p className="mt-1 text-sm text-muted-foreground">
              从工作台上传短视频并先生成复刻方案。
            </p>
          </CardContent>
        </Card>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {tasks.map((task) => (
            <Card key={task.ID} className="overflow-hidden">
              <CardHeader>
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <CardTitle className="truncate text-base">{task.name}</CardTitle>
                    <CardDescription className="mt-1">
                      #{task.ID} · {new Date(task.CreatedAt).toLocaleString()}
                    </CardDescription>
                  </div>
                  <Badge variant={task.status === 'failed' ? 'destructive' : 'secondary'}>
                    {statusLabel[task.status] ?? task.status}
                  </Badge>
                </div>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-2 gap-2 text-sm">
                  <div className="rounded-md border p-2">
                    <span className="text-muted-foreground">需求</span>
                    <div className="mt-1 font-medium">{replacementLabel[task.replacementType]}</div>
                  </div>
                  <div className="rounded-md border p-2">
                    <span className="text-muted-foreground">输出</span>
                    <div className="mt-1 font-medium">
                      {task.plan?.output?.ratio ?? '-'} · {task.resolution}
                    </div>
                  </div>
                </div>
                {task.finalVideoUrl && (
                  <video
                    controls
                    preload="metadata"
                    className="aspect-[9/16] max-h-72 w-full rounded-md border bg-muted object-contain"
                    src={task.finalVideoUrl}
                  />
                )}
                {task.errorMessage && (
                  <p className="line-clamp-3 text-sm text-destructive">{task.errorMessage}</p>
                )}
                <div className="flex flex-wrap gap-2">
                  <Button
                    size="sm"
                    onClick={() => navigate(`/viralVideoReplicator/workbench?taskId=${task.ID}`)}
                  >
                    <ExternalLink className="mr-2 size-4" />
                    查看过程
                  </Button>
                  {task.status === 'failed' && (
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={retryMutation.isPending}
                      onClick={() => retryMutation.mutate(task.ID)}
                    >
                      <RefreshCcw className="mr-2 size-4" />
                      安全恢复
                    </Button>
                  )}
                  {['awaiting_confirmation', 'succeeded', 'failed'].includes(task.status) && (
                    <Button
                      size="sm"
                      variant="ghost"
                      disabled={deleteMutation.isPending}
                      onClick={() => void deleteTask(task.ID)}
                    >
                      <Trash2 className="mr-2 size-4" />
                      删除
                    </Button>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {pages > 1 && (
        <div className="flex items-center justify-center gap-3">
          <Button
            variant="outline"
            disabled={page <= 1}
            onClick={() => setPage((value) => value - 1)}
          >
            上一页
          </Button>
          <span className="text-sm text-muted-foreground">
            {page} / {pages}
          </span>
          <Button
            variant="outline"
            disabled={page >= pages}
            onClick={() => setPage((value) => value + 1)}
          >
            下一页
          </Button>
        </div>
      )}
      <ConfirmDialog />
    </div>
  )
}
