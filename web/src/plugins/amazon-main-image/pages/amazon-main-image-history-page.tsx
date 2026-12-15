import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import dayjs from 'dayjs'
import { Eye, LoaderCircle, Plus, RefreshCw, Trash2 } from 'lucide-react'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { PageHeader } from '@/components/ui/page-header'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  useAmazonMainImageTasks,
  useDeleteAmazonMainImageTask,
  useRetryAmazonMainImageTask,
} from '../hooks'
import type { AmazonMainImageTask, AmazonMainImageTaskStatus } from '../types'
import { TASK_STATUS_META } from '../utils'

export const AmazonMainImageHistoryPage = () => {
  const navigate = useNavigate()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [status, setStatus] = useState<AmazonMainImageTaskStatus | 'all'>('all')
  const [deleting, setDeleting] = useState<AmazonMainImageTask | null>(null)
  const params = { page, pageSize, ...(status === 'all' ? {} : { status }) }
  const { data, isLoading, isError } = useAmazonMainImageTasks(params)
  const retryTask = useRetryAmazonMainImageTask()
  const deleteTask = useDeleteAmazonMainImageTask()

  const confirmDelete = async () => {
    if (!deleting) return
    try {
      await deleteTask.mutateAsync(deleting.ID)
      setDeleting(null)
    } catch (error) {
      console.warn('[amazon-main-image] history delete rejected:', error)
    }
  }

  return (
    <div className="w-full space-y-4">
      <PageHeader
        title="Amazon 七图记录"
        description="当前账号提交的 Amazon Listing 图片任务；已生成图片同时保留在智能素材库。"
      >
        <Button onClick={() => navigate('/amazonMainImage/generate')}>
          <Plus />
          新建任务
        </Button>
      </PageHeader>

      <section className="space-y-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 className="text-base font-semibold">生成任务</h2>
            <p className="text-muted-foreground mt-1 text-sm">每个任务固定包含七个 1:1 输出槽位</p>
          </div>
          <Select
            value={status}
            onValueChange={(value) => {
              setStatus(value as AmazonMainImageTaskStatus | 'all')
              setPage(1)
            }}
          >
            <SelectTrigger className="w-full sm:w-48">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部状态</SelectItem>
              {Object.entries(TASK_STATUS_META).map(([value, meta]) => (
                <SelectItem key={value} value={value}>
                  {meta.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <div className="overflow-hidden rounded-lg border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>产品</TableHead>
                <TableHead>输入素材</TableHead>
                <TableHead>完成结果</TableHead>
                <TableHead>模型</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>创建时间</TableHead>
                <TableHead className="text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {isLoading && (
                <TableRow>
                  <TableCell colSpan={7} className="h-32 text-center">
                    <LoaderCircle className="mx-auto h-5 w-5 animate-spin" />
                  </TableCell>
                </TableRow>
              )}
              {!isLoading && isError && (
                <TableRow>
                  <TableCell colSpan={7} className="text-destructive h-32 text-center">
                    任务记录加载失败，请稍后重试
                  </TableCell>
                </TableRow>
              )}
              {!isLoading && !isError && (data?.list.length ?? 0) === 0 && (
                <TableRow>
                  <TableCell colSpan={7} className="text-muted-foreground h-32 text-center">
                    暂无生成记录
                  </TableCell>
                </TableRow>
              )}
              {data?.list.map((task) => {
                const meta = TASK_STATUS_META[task.status]
                const running = ['queued', 'planning', 'generating'].includes(task.status)
                const retryable = ['failed', 'partial_succeeded'].includes(task.status)
                return (
                  <TableRow key={task.ID}>
                    <TableCell>
                      <p className="max-w-56 truncate text-sm font-medium">{task.productName}</p>
                      <p className="text-muted-foreground mt-0.5 max-w-56 truncate text-xs">
                        {task.amazonCategory} · #{task.ID}
                      </p>
                    </TableCell>
                    <TableCell>
                      产品 {task.productCount} / 参考 {task.referenceCount}
                    </TableCell>
                    <TableCell className="font-medium tabular-nums">
                      {task.resultCount} / {task.outputCount}
                    </TableCell>
                    <TableCell>
                      <p className="max-w-40 truncate text-sm">{task.imageModelName || '—'}</p>
                      <p className="text-muted-foreground max-w-40 truncate text-xs">
                        {task.visionModelName || '等待视觉规划'}
                      </p>
                    </TableCell>
                    <TableCell>
                      <Badge variant={meta.variant}>{meta.label}</Badge>
                    </TableCell>
                    <TableCell>{dayjs(task.CreatedAt).format('YYYY-MM-DD HH:mm')}</TableCell>
                    <TableCell>
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => navigate(`/amazonMainImage/generate?taskId=${task.ID}`)}
                          aria-label="查看任务详情"
                          title="查看"
                        >
                          <Eye />
                        </Button>
                        {retryable && (
                          <Button
                            variant="ghost"
                            size="icon"
                            onClick={() => retryTask.mutate(task.ID)}
                            disabled={retryTask.isPending}
                            aria-label="重试未完成结果"
                            title="重试未完成项"
                          >
                            <RefreshCw />
                          </Button>
                        )}
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => setDeleting(task)}
                          disabled={running}
                          aria-label="删除生成记录"
                          title="删除"
                        >
                          <Trash2 />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </div>

        <CustomPagination
          current={page}
          pageSize={pageSize}
          total={data?.total ?? 0}
          onChange={(nextPage, nextPageSize) => {
            setPage(nextPage)
            setPageSize(nextPageSize)
          }}
          disabled={isLoading}
        />
      </section>

      <AlertDialog open={deleting !== null} onOpenChange={(open) => !open && setDeleting(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除生成记录？</AlertDialogTitle>
            <AlertDialogDescription>
              将删除“{deleting?.productName}
              ”的任务记录与结果关联。输入图片和已生成图片仍保留在素材库。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={confirmDelete} disabled={deleteTask.isPending}>
              删除记录
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

export default AmazonMainImageHistoryPage
