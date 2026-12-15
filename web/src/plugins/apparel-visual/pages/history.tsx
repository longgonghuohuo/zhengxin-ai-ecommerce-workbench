import { useState } from 'react'
import { Ban, LoaderCircle } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert'
import { getErrorMessage } from '@/lib/http-error'
import { ResultGrid, TaskInputAssets } from '../components'
import { useApparelTask } from '../hooks'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { AuthImage } from '@/plugins/media-library/components'
import { useApparelOperations, useApparelTasks, useCancelApparelTask } from '../hooks'
import type { ApparelOperation, ApparelTaskStatus } from '../types'

const STATUS_LABEL: Record<ApparelTaskStatus, string> = {
  queued: '排队中',
  generating: '生成中',
  partial_succeeded: '部分成功',
  succeeded: '已完成',
  failed: '失败',
  canceled: '已取消',
}

const STATUS_VARIANT: Record<ApparelTaskStatus, 'default' | 'secondary' | 'destructive'> = {
  queued: 'secondary',
  generating: 'secondary',
  partial_succeeded: 'secondary',
  succeeded: 'default',
  failed: 'destructive',
  canceled: 'secondary',
}

const ALL = 'all'

export const HistoryPage = () => {
  const [selectedTaskId, setSelectedTaskId] = useState<number | null>(null)
  const detail = useApparelTask(selectedTaskId)
  const [operation, setOperation] = useState<string>(ALL)
  const [page, setPage] = useState(1)
  const pageSize = 10

  const { data: catalog } = useApparelOperations()
  const { data, isLoading, isError, refetch, error } = useApparelTasks({
    page,
    pageSize,
    operation: operation === ALL ? undefined : (operation as ApparelOperation),
  })
  const cancel = useCancelApparelTask()

  const tasks = data?.list ?? []
  const total = data?.total ?? 0
  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const operationTitle = (value: ApparelOperation) =>
    catalog?.operations.find((item) => item.operation === value)?.title ?? value

  return (
    <div className="w-full space-y-5">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">生成记录</h1>
          <p className="text-muted-foreground mt-1 text-sm">
            共 {total} 个任务，可回溯输入素材、模型与结果。
          </p>
        </div>
        <Select
          value={operation}
          onValueChange={(value) => {
            setOperation(value)
            setPage(1)
          }}
        >
          <SelectTrigger className="w-48">
            <SelectValue placeholder="全部操作" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>全部操作</SelectItem>
            {(catalog?.operations ?? []).map((item) => (
              <SelectItem key={item.operation} value={item.operation}>
                {item.title}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </header>

      {isLoading && <Skeleton className="h-72 w-full rounded-2xl" />}
      {isError && (
        <Alert variant="destructive">
          <AlertTitle>任务加载失败</AlertTitle>
          <AlertDescription>
            {getErrorMessage(error)}
            <Button variant="outline" onClick={() => void refetch()}>
              重试
            </Button>
          </AlertDescription>
        </Alert>
      )}

      {!isLoading && !isError && (
        <div className="bg-card overflow-x-auto rounded-2xl border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-24">预览</TableHead>
                <TableHead>操作</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>成功 / 总数</TableHead>
                <TableHead>模型</TableHead>
                <TableHead>创建时间</TableHead>
                <TableHead className="text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {tasks.length === 0 && (
                <TableRow>
                  <TableCell colSpan={7} className="text-muted-foreground py-12 text-center">
                    还没有生成记录
                  </TableCell>
                </TableRow>
              )}
              {tasks.map((task) => (
                <TableRow key={task.ID}>
                  <TableCell>
                    <div className="bg-muted h-14 w-14 overflow-hidden rounded-lg border">
                      {task.previewAssetId ? (
                        <AuthImage
                          assetId={task.previewAssetId}
                          alt={`任务 ${task.ID}`}
                          className="h-full w-full object-cover"
                        />
                      ) : (
                        <div className="text-muted-foreground grid h-full place-items-center">
                          {['queued', 'generating'].includes(task.status) ? (
                            <LoaderCircle className="h-4 w-4 animate-spin" />
                          ) : (
                            <span className="text-[10px]">无图</span>
                          )}
                        </div>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="font-medium">{operationTitle(task.operation)}</TableCell>
                  <TableCell>
                    <Badge variant={STATUS_VARIANT[task.status]} className="rounded-full">
                      {STATUS_LABEL[task.status]}
                    </Badge>
                    {task.errorMessage && (
                      <p className="text-muted-foreground mt-1 max-w-xs text-xs">
                        {task.errorMessage}
                      </p>
                    )}
                  </TableCell>
                  <TableCell>
                    {task.resultCount} / {task.outputCount}
                  </TableCell>
                  <TableCell className="text-muted-foreground text-sm">
                    {task.imageModelName || '—'}
                  </TableCell>
                  <TableCell className="text-muted-foreground text-sm">
                    {new Date(task.CreatedAt).toLocaleString('zh-CN')}
                  </TableCell>
                  <TableCell className="text-right">
                    <Button
                      type="button"
                      size="sm"
                      variant="ghost"
                      onClick={() => setSelectedTaskId(task.ID)}
                    >
                      查看结果
                    </Button>
                    {task.canManage === true && ['queued', 'generating'].includes(task.status) && (
                      <AlertDialog>
                        <AlertDialogTrigger asChild>
                          <Button type="button" size="sm" variant="ghost">
                            <Ban className="mr-1.5 h-3.5 w-3.5" />
                            取消
                          </Button>
                        </AlertDialogTrigger>
                        <AlertDialogContent>
                          <AlertDialogHeader>
                            <AlertDialogTitle>取消任务 #{task.ID}？</AlertDialogTitle>
                            <AlertDialogDescription>
                              尚未开始的图片会被取消；已开始的生成继续处理，费用按最终结果结算。处理中断或结果不明时需核对后处理。
                            </AlertDialogDescription>
                          </AlertDialogHeader>
                          <AlertDialogFooter>
                            <AlertDialogCancel>再想想</AlertDialogCancel>
                            <AlertDialogAction onClick={() => cancel.mutate(task.ID)}>
                              确认取消
                            </AlertDialogAction>
                          </AlertDialogFooter>
                        </AlertDialogContent>
                      </AlertDialog>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      {totalPages > 1 && (
        <div className="flex items-center justify-end gap-2">
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={page <= 1}
            onClick={() => setPage((value) => Math.max(1, value - 1))}
          >
            上一页
          </Button>
          <span className="text-muted-foreground text-sm">
            {page} / {totalPages}
          </span>
          <Button
            type="button"
            size="sm"
            variant="outline"
            disabled={page >= totalPages}
            onClick={() => setPage((value) => Math.min(totalPages, value + 1))}
          >
            下一页
          </Button>
        </div>
      )}
      <Sheet
        open={selectedTaskId !== null}
        onOpenChange={(open) => {
          if (!open) setSelectedTaskId(null)
        }}
      >
        <SheetContent className="w-full overflow-y-auto sm:w-[820px] sm:max-w-[820px]">
          <SheetHeader>
            <SheetTitle>任务 #{selectedTaskId}</SheetTitle>
            <SheetDescription>
              查看输入素材、过程图片与生成结果，点击图片可放大对照。
            </SheetDescription>
          </SheetHeader>
          <div className="space-y-4 px-4 pb-4">
            {detail.isLoading && <Skeleton className="h-80 w-full" />}
            {detail.isError && (
              <Alert variant="destructive">
                <AlertTitle>结果读取失败</AlertTitle>
                <AlertDescription>
                  {getErrorMessage(detail.error)}
                  <Button variant="outline" onClick={() => void detail.refetch()}>
                    重试
                  </Button>
                </AlertDescription>
              </Alert>
            )}
            {detail.data && (
              <>
                <p className="text-muted-foreground text-sm">
                  {operationTitle(detail.data.task.operation)} · 已完成{' '}
                  {detail.data.task.resultCount} / {detail.data.task.outputCount} 张
                  {detail.data.task.imageModelName ? ` · ${detail.data.task.imageModelName}` : ''}
                </p>
                <TaskInputAssets
                  assets={detail.data.assets}
                  roleOrder={catalog?.operations
                    .find((item) => item.operation === detail.data.task.operation)
                    ?.slots.map((slot) => slot.role)}
                  userInstruction={detail.data.task.userInstruction}
                />
                <section className="space-y-1 rounded-2xl border border-dashed p-4">
                  <h3 className="text-sm font-semibold">过程图片</h3>
                  <p className="text-muted-foreground text-xs leading-5">
                    本任务未保存独立的过程图片。实际使用的图片见上方输入素材，最终输出见下方生成结果。
                  </p>
                </section>
                <h3 className="text-sm font-semibold">生成结果</h3>
                <ResultGrid
                  results={detail.data.results}
                  canManage={detail.data.canManage === true}
                  outputCount={detail.data.task.outputCount}
                  aspectRatio={`${detail.data.task.outputWidth} / ${detail.data.task.outputHeight}`}
                  canRetry={catalog?.availability.generationAvailable === true}
                />
              </>
            )}
          </div>
        </SheetContent>
      </Sheet>
    </div>
  )
}

export default HistoryPage
