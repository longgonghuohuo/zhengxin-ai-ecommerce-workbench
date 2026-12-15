import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import dayjs from 'dayjs'
import { Eye, Images, LoaderCircle, RefreshCw, Trash2, WandSparkles } from 'lucide-react'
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
import { Card, CardContent } from '@/components/ui/card'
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
  useDeleteMainImageReplicatorTask,
  useMainImageReplicatorTasks,
  useRetryMainImageReplicatorTask,
} from '../hooks'
import type { MainImageReplicatorTask, MainImageReplicatorTaskStatus } from '../types'
import { TASK_STATUS_META } from '../utils'

export const MainImageReplicatorHistoryPage = () => {
  const navigate = useNavigate()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [status, setStatus] = useState<MainImageReplicatorTaskStatus | 'all'>('all')
  const [deleting, setDeleting] = useState<MainImageReplicatorTask | null>(null)
  const params = { page, pageSize, ...(status === 'all' ? {} : { status }) }
  const { data, isLoading } = useMainImageReplicatorTasks(params)
  const retryTask = useRetryMainImageReplicatorTask()
  const deleteTask = useDeleteMainImageReplicatorTask()

  const confirmDelete = async () => {
    if (!deleting) return
    try {
      await deleteTask.mutateAsync(deleting.ID)
      setDeleting(null)
    } catch (error) {
      console.warn('[main-image-replicator] history delete rejected:', error)
    }
  }

  return (
    <div className="w-full space-y-4">
      <PageHeader
        title="我的生成记录"
        description="这里只显示当前登录用户提交的主图视觉复刻任务；生成图同时保留在素材库。"
      >
        <Button
          onClick={() => navigate('/mainImageReplicator/generate')}
          className="bg-orange-600 text-white hover:bg-orange-500"
        >
          <WandSparkles className="mr-2 h-4 w-4" />
          新建一组主图
        </Button>
      </PageHeader>

      <Card>
        <CardContent className="space-y-4 pt-6">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex items-center gap-3">
              <span className="grid h-10 w-10 place-items-center rounded-xl bg-stone-950 text-white">
                <Images className="h-5 w-5" />
              </span>
              <div>
                <p className="font-black">生成任务</p>
                <p className="text-muted-foreground text-xs">每个任务固定包含 5 个输出槽位</p>
              </div>
            </div>
            <Select
              value={status}
              onValueChange={(value) => {
                setStatus(value as MainImageReplicatorTaskStatus | 'all')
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

          <div className="overflow-hidden rounded-xl border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>任务</TableHead>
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
                {!isLoading && (data?.list.length ?? 0) === 0 && (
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
                        <p className="font-black">任务 #{task.ID}</p>
                        <p className="text-muted-foreground mt-0.5 max-w-56 truncate text-xs">
                          {task.productDescription || '未填写商品说明'}
                        </p>
                      </TableCell>
                      <TableCell>
                        产品 {task.productCount} 张 / 参考 {task.referenceCount} 张
                      </TableCell>
                      <TableCell className="font-bold tabular-nums">
                        {task.resultCount} / {task.outputCount}
                      </TableCell>
                      <TableCell>
                        <p className="max-w-40 truncate text-sm">{task.imageModelName || '—'}</p>
                        <p className="text-muted-foreground max-w-40 truncate text-xs">
                          {task.visionModelName || '等待视觉规划'}
                        </p>
                      </TableCell>
                      <TableCell>
                        <Badge className={meta.className}>{meta.label}</Badge>
                      </TableCell>
                      <TableCell>{dayjs(task.CreatedAt).format('YYYY-MM-DD HH:mm')}</TableCell>
                      <TableCell>
                        <div className="flex justify-end gap-1">
                          <Button
                            variant="ghost"
                            size="icon"
                            onClick={() =>
                              navigate(`/mainImageReplicator/generate?taskId=${task.ID}`)
                            }
                            aria-label="查看任务详情"
                          >
                            <Eye className="h-4 w-4" />
                          </Button>
                          {retryable && (
                            <Button
                              variant="ghost"
                              size="icon"
                              onClick={() => retryTask.mutate(task.ID)}
                              disabled={retryTask.isPending}
                              aria-label="重试未完成结果"
                            >
                              <RefreshCw className="h-4 w-4" />
                            </Button>
                          )}
                          <Button
                            variant="ghost"
                            size="icon"
                            onClick={() => setDeleting(task)}
                            disabled={running}
                            aria-label="删除生成记录"
                          >
                            <Trash2 className="h-4 w-4" />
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
        </CardContent>
      </Card>

      <AlertDialog open={deleting !== null} onOpenChange={(open) => !open && setDeleting(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除生成记录？</AlertDialogTitle>
            <AlertDialogDescription>
              将删除任务 #{deleting?.ID}{' '}
              的记录与结果关联，产品图、参考图和已生成主图仍保留在素材库。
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

export default MainImageReplicatorHistoryPage
