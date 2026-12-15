import { useState } from 'react'
import {
  Archive,
  Download,
  ImageOff,
  LoaderCircle,
  RefreshCw,
  Sparkles,
  TriangleAlert,
} from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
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
import { Progress } from '@/components/ui/progress'
import { Skeleton } from '@/components/ui/skeleton'
import { AuthImage } from '@/plugins/media-library/components'
import type { AmazonMainImageTaskDetail } from '../types'
import {
  AMAZON_MAIN_IMAGE_OUTPUT_COUNT,
  downloadAmazonListingArchive,
  downloadMediaAsset,
  getTaskProgress,
  TASK_STATUS_META,
} from '../utils'

interface ResultGalleryProps {
  detail?: AmazonMainImageTaskDetail
  isLoading: boolean
  isError: boolean
  retryingTask: boolean
  retryingResultID?: number
  onRetryTask: () => void
  onRetryResult: (resultID: number) => void
}

export const ResultGallery = ({
  detail,
  isLoading,
  isError,
  retryingTask,
  retryingResultID,
  onRetryTask,
  onRetryResult,
}: ResultGalleryProps) => {
  const [downloadingID, setDownloadingID] = useState<number>()
  const [downloadingAll, setDownloadingAll] = useState(false)
  const [retryCandidateID, setRetryCandidateID] = useState<number>()

  if (isLoading) {
    return (
      <section className="space-y-4 border-t pt-6">
        <Skeleton className="h-8 w-52" />
        <div className="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-7">
          {Array.from({ length: AMAZON_MAIN_IMAGE_OUTPUT_COUNT }).map((_, index) => (
            <Skeleton key={index} className="aspect-square rounded-md" />
          ))}
        </div>
      </section>
    )
  }

  if (isError) {
    return (
      <Alert variant="destructive">
        <TriangleAlert className="h-4 w-4" />
        <AlertTitle>任务详情加载失败</AlertTitle>
        <AlertDescription>请刷新重试；持续失败时检查插件权限和服务日志。</AlertDescription>
      </Alert>
    )
  }

  if (!detail) {
    return (
      <section className="space-y-3 border-t pt-6">
        <div>
          <h2 className="text-lg font-semibold">Listing 图片结果</h2>
          <p className="text-muted-foreground mt-1 text-sm">1 张白底主图和 6 张英文卖点副图</p>
        </div>
        <div className="text-muted-foreground flex min-h-32 flex-col items-center justify-center rounded-md border border-dashed text-sm">
          <ImageOff className="mb-2 h-6 w-6" />
          提交任务后，七个槽位会在这里逐张更新
        </div>
      </section>
    )
  }

  const meta = TASK_STATUS_META[detail.task.status]
  const active = ['queued', 'planning', 'generating'].includes(detail.task.status)
  const retryable = ['failed', 'partial_succeeded'].includes(detail.task.status)
  const terminal = ['failed', 'partial_succeeded', 'succeeded'].includes(detail.task.status)
  const progress = getTaskProgress(detail.task.resultCount, detail.task.outputCount)
  const completedCount = detail.results.filter((item) => item.generated).length

  const downloadAll = async () => {
    setDownloadingAll(true)
    try {
      await downloadAmazonListingArchive(detail.results, detail.task.productName, detail.task.ID)
    } catch (error) {
      console.warn('[amazon-main-image] archive download failed:', error)
      toast.error(error instanceof Error ? error.message : '整包下载失败')
    } finally {
      setDownloadingAll(false)
    }
  }

  return (
    <section className="space-y-4 border-t pt-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-lg font-semibold">Listing 图片结果</h2>
            <Badge variant={meta.variant}>
              {active && <LoaderCircle className="animate-spin" />}
              {meta.label}
            </Badge>
          </div>
          <p className="text-muted-foreground mt-1 text-sm">
            任务 #{detail.task.ID} · {detail.task.productName} · {completedCount}/7 张可下载
          </p>
        </div>
        <Button
          variant="outline"
          disabled={completedCount === 0 || downloadingAll}
          onClick={downloadAll}
        >
          {downloadingAll ? <LoaderCircle className="animate-spin" /> : <Archive />}
          下载全部 ZIP
        </Button>
      </div>

      {active && (
        <div className="rounded-md border p-4">
          <div className="mb-2 flex items-center justify-between gap-3 text-sm">
            <span>
              {detail.task.status === 'planning' ? '正在规划七图结构' : '正在逐张生成图片'}
            </span>
            <span className="font-medium tabular-nums">
              {detail.task.resultCount} / {detail.task.outputCount}
            </span>
          </div>
          <Progress value={progress} />
        </div>
      )}

      {retryable && (
        <Alert variant={detail.task.status === 'failed' ? 'destructive' : 'default'}>
          <TriangleAlert className="h-4 w-4" />
          <AlertTitle>
            {detail.task.status === 'failed' ? '本次生成失败' : '部分图片未完成'}
          </AlertTitle>
          <AlertDescription className="mt-1 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <span>{detail.task.errorMessage || '已完成图片会保留，只重试未完成槽位。'}</span>
            <Button size="sm" variant="outline" disabled={retryingTask} onClick={onRetryTask}>
              {retryingTask ? <LoaderCircle className="animate-spin" /> : <RefreshCw />}
              重试未完成项
            </Button>
          </AlertDescription>
        </Alert>
      )}

      {detail.task.plan?.summary && (
        <div className="bg-muted/40 rounded-md border px-4 py-3 text-sm leading-6">
          <span className="font-medium">视觉策略：</span>
          {detail.task.plan.summary}
        </div>
      )}

      <div className="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-7">
        {detail.results.map((item) => {
          const canRetryResult = terminal && ['failed', 'succeeded'].includes(item.result.status)
          const retryingThis = retryingResultID === item.result.ID
          return (
            <article key={item.result.ID} className="overflow-hidden rounded-md border bg-card">
              <div className="bg-muted relative aspect-square">
                {item.generated ? (
                  <AuthImage
                    assetId={item.generated.ID}
                    alt={`${item.result.visualRole} ${item.result.slot}`}
                    className="h-full w-full object-cover"
                  />
                ) : (
                  <div className="text-muted-foreground flex h-full flex-col items-center justify-center gap-2 px-4 text-center text-sm">
                    {item.result.status === 'failed' ? (
                      <TriangleAlert className="h-6 w-6" />
                    ) : (
                      <Sparkles className="h-6 w-6 animate-pulse" />
                    )}
                    {item.result.status === 'failed' ? '该槽位生成失败' : '等待生成'}
                  </div>
                )}
                <Badge className="absolute top-2 left-2">
                  {item.result.slot === 1 ? 'Main' : `#${item.result.slot}`}
                </Badge>
              </div>
              <div className="space-y-2 p-3">
                <div>
                  <p className="truncate text-sm font-semibold">{item.result.visualRole}</p>
                  <p className="text-muted-foreground mt-1 line-clamp-2 min-h-8 text-xs leading-4">
                    {item.result.slot === 1
                      ? 'Pure white background · No text'
                      : item.result.headline || item.result.planSummary || '等待英文文案规划'}
                  </p>
                </div>
                <div className="flex items-center justify-end gap-1 border-t pt-2">
                  {canRetryResult && (
                    <Button
                      size="icon"
                      variant="ghost"
                      disabled={retryingThis}
                      onClick={() => setRetryCandidateID(item.result.ID)}
                      aria-label={`重新生成第 ${item.result.slot} 张图片`}
                      title="重新生成"
                    >
                      {retryingThis ? <LoaderCircle className="animate-spin" /> : <RefreshCw />}
                    </Button>
                  )}
                  {item.generated && (
                    <Button
                      size="icon"
                      variant="ghost"
                      disabled={downloadingID === item.generated.ID}
                      onClick={() => {
                        setDownloadingID(item.generated?.ID)
                        void downloadMediaAsset(
                          item.generated!.ID,
                          item.generated!.originalFilename ||
                            `amazon-listing-${item.result.slot}.png`
                        )
                          .catch((error: unknown) => {
                            console.warn('[amazon-main-image] download failed:', error)
                            toast.error(error instanceof Error ? error.message : '图片下载失败')
                          })
                          .finally(() => setDownloadingID(undefined))
                      }}
                      aria-label={`下载第 ${item.result.slot} 张图片`}
                      title="下载"
                    >
                      {downloadingID === item.generated.ID ? (
                        <LoaderCircle className="animate-spin" />
                      ) : (
                        <Download />
                      )}
                    </Button>
                  )}
                </div>
              </div>
            </article>
          )
        })}
      </div>

      <AlertDialog
        open={retryCandidateID !== undefined}
        onOpenChange={(open) => !open && setRetryCandidateID(undefined)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认重新生成这张图片？</AlertDialogTitle>
            <AlertDialogDescription>
              这会发起一次新的付费 GPT Image 2
              调用。当前图片仍保留在素材库，任务槽位将在新图片生成成功后指向新结果。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              disabled={retryingResultID !== undefined}
              onClick={() => {
                if (retryCandidateID !== undefined) onRetryResult(retryCandidateID)
                setRetryCandidateID(undefined)
              }}
            >
              确认重新生成
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </section>
  )
}
