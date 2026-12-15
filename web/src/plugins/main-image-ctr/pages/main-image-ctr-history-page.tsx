import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import dayjs from 'dayjs'
import { Eye, ImageIcon, LoaderCircle, RefreshCw, Search, Trash2 } from 'lucide-react'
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
import { Input } from '@/components/ui/input'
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
import { useDeleteMainImageCTRTask, useMainImageCTRTasks, useRetryMainImageCTRTask } from '../hooks'
import type { MainImageCTRStatus, MainImageCTRTask } from '../types'

const statusMeta: Record<MainImageCTRStatus, { label: string; className: string }> = {
  queued: { label: '排队中', className: 'bg-slate-100 text-slate-700' },
  processing: { label: '诊断中', className: 'bg-blue-100 text-blue-700' },
  succeeded: { label: '已完成', className: 'bg-emerald-100 text-emerald-800' },
  failed: { label: '失败', className: 'bg-red-100 text-red-700' },
  billing_failed: { label: '计费待处理', className: 'bg-amber-100 text-amber-800' },
}

export const MainImageCTRHistoryPage = () => {
  const navigate = useNavigate()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [keyword, setKeyword] = useState('')
  const [status, setStatus] = useState<MainImageCTRStatus | 'all'>('all')
  const [deleting, setDeleting] = useState<MainImageCTRTask | null>(null)
  const params = {
    page,
    pageSize,
    keyword,
    ...(status === 'all' ? {} : { status }),
  }
  const { data, isLoading } = useMainImageCTRTasks(params)
  const retryTask = useRetryMainImageCTRTask()
  const deleteTask = useDeleteMainImageCTRTask()

  const confirmDelete = async () => {
    if (!deleting) return
    try {
      await deleteTask.mutateAsync(deleting.ID)
      setDeleting(null)
    } catch (error) {
      console.warn('[main-image-ctr] history delete rejected:', error)
    }
  }

  return (
    <div className="w-full space-y-4">
      <PageHeader
        title="诊断历史"
        description="查看过去的主图点击潜力诊断、恢复失败任务或回到结果页。"
      >
        <Button onClick={() => navigate('/visual-assets/main-image-ctr/workspace')}>
          <ImageIcon className="mr-2 h-4 w-4" />
          新建诊断
        </Button>
      </PageHeader>

      <Card>
        <CardContent className="space-y-4 pt-6">
          <div className="flex flex-col gap-3 sm:flex-row">
            <div className="relative flex-1">
              <Search className="text-muted-foreground absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2" />
              <Input
                value={keyword}
                onChange={(event) => {
                  setKeyword(event.target.value)
                  setPage(1)
                }}
                placeholder="搜索商品或类目"
                className="pl-9"
              />
            </div>
            <Select
              value={status}
              onValueChange={(value) => {
                setStatus(value as MainImageCTRStatus | 'all')
                setPage(1)
              }}
            >
              <SelectTrigger className="w-full sm:w-44">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部状态</SelectItem>
                {Object.entries(statusMeta).map(([value, meta]) => (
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
                  <TableHead>商品</TableHead>
                  <TableHead>平台 / 流量位</TableHead>
                  <TableHead>图片</TableHead>
                  <TableHead>最高分</TableHead>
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
                {!isLoading && data?.list.length === 0 && (
                  <TableRow>
                    <TableCell colSpan={7} className="text-muted-foreground h-32 text-center">
                      暂无诊断记录
                    </TableCell>
                  </TableRow>
                )}
                {data?.list.map((task) => {
                  const meta = statusMeta[task.status]
                  const running =
                    task.status === 'queued' ||
                    task.status === 'processing' ||
                    task.status === 'billing_failed'
                  return (
                    <TableRow key={task.ID}>
                      <TableCell>
                        <p className="font-medium">{task.productName}</p>
                        <p className="text-muted-foreground mt-0.5 text-xs">
                          {task.productCategory}
                        </p>
                      </TableCell>
                      <TableCell>
                        {task.platform} / {task.placement}
                      </TableCell>
                      <TableCell>{task.imageCount} 张</TableCell>
                      <TableCell className="font-bold tabular-nums">
                        {task.status === 'succeeded' ? task.highestScore : '—'}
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
                              navigate(`/visual-assets/main-image-ctr/workspace?taskId=${task.ID}`)
                            }
                            aria-label="查看详情"
                          >
                            <Eye className="h-4 w-4" />
                          </Button>
                          {(task.status === 'failed' || task.status === 'billing_failed') && (
                            <Button
                              variant="ghost"
                              size="icon"
                              onClick={() => retryTask.mutate(task.ID)}
                              disabled={retryTask.isPending}
                              aria-label="重试任务"
                            >
                              <RefreshCw className="h-4 w-4" />
                            </Button>
                          )}
                          <Button
                            variant="ghost"
                            size="icon"
                            onClick={() => setDeleting(task)}
                            disabled={running}
                            aria-label="删除任务"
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
            <AlertDialogTitle>删除诊断记录？</AlertDialogTitle>
            <AlertDialogDescription>
              将删除“{deleting?.productName}”的诊断结果和生成记录，素材库中的原图与生成图会保留。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={confirmDelete} disabled={deleteTask.isPending}>
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
