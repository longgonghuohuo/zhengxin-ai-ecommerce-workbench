import { useState } from 'react'
import { Download, ImageOff, LoaderCircle, RefreshCw, Sparkles, TriangleAlert } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { Skeleton } from '@/components/ui/skeleton'
import { AuthImage } from '@/plugins/media-library/components'
import type { MainImageReplicatorTaskDetail } from '../types'
import {
  downloadMediaAsset,
  formatImageDimensions,
  getImageAspectRatio,
  getTaskProgress,
  MAIN_IMAGE_OUTPUT_COUNT,
  TASK_STATUS_META,
} from '../utils'

interface ResultGalleryProps {
  detail?: MainImageReplicatorTaskDetail
  isLoading: boolean
  isError: boolean
  retrying: boolean
  onRetry: () => void
}

export const ResultGallery = ({
  detail,
  isLoading,
  isError,
  retrying,
  onRetry,
}: ResultGalleryProps) => {
  const [downloadingID, setDownloadingID] = useState<number>()

  if (isLoading) {
    return (
      <section className="mt-8 border-t border-stone-300/70 pt-8 dark:border-border">
        <Skeleton className="h-9 w-52" />
        <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-5">
          {Array.from({ length: MAIN_IMAGE_OUTPUT_COUNT }).map((_, index) => (
            <Skeleton key={index} className="aspect-[2/3] rounded-2xl" />
          ))}
        </div>
      </section>
    )
  }

  if (isError) {
    return (
      <Alert variant="destructive" className="mt-8">
        <TriangleAlert className="h-4 w-4" />
        <AlertTitle>任务详情加载失败</AlertTitle>
        <AlertDescription>请刷新重试；持续失败时检查该插件接口权限和服务日志。</AlertDescription>
      </Alert>
    )
  }

  if (!detail) {
    return (
      <section className="mt-8 border-t border-stone-300/70 pt-8 dark:border-border">
        <p className="text-xs font-black tracking-[0.2em] text-orange-600">OUTPUT SET</p>
        <h2 className="mt-1 text-2xl font-black tracking-tight">五张主图输出</h2>
        <div className="text-muted-foreground mt-4 flex min-h-44 flex-col items-center justify-center rounded-[24px] border border-dashed bg-white/60 text-sm dark:bg-card/50">
          <ImageOff className="mb-3 h-7 w-7" />
          提交任务后，五张生成图会按逐图对标方案和参考比例陆续出现
        </div>
      </section>
    )
  }

  const meta = TASK_STATUS_META[detail.task.status]
  const active = ['queued', 'planning', 'generating'].includes(detail.task.status)
  const retryable = ['failed', 'partial_succeeded'].includes(detail.task.status)
  const progress = getTaskProgress(detail.task.resultCount, detail.task.outputCount)

  return (
    <section className="mt-8 border-t border-stone-300/70 pt-8 dark:border-border">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="text-xs font-black tracking-[0.2em] text-orange-600">OUTPUT SET</p>
          <h2 className="mt-1 text-3xl font-black tracking-tight">五张主图输出</h2>
          <p className="text-muted-foreground mt-1 text-sm">
            任务 #{detail.task.ID} · {detail.task.imageModelName || '等待分配图片模型'}
          </p>
        </div>
        <Badge className={`rounded-full px-3 py-1 ${meta.className}`}>
          {active && <LoaderCircle className="mr-1.5 h-3.5 w-3.5 animate-spin" />}
          {meta.label}
        </Badge>
      </div>

      {active && (
        <div className="mt-4 rounded-2xl border bg-white/80 p-4 dark:bg-card">
          <div className="mb-2 flex items-center justify-between gap-3 text-sm">
            <span>
              {detail.task.status === 'planning'
                ? '正在拆解构图与卖点布局'
                : '正在独立生成五个视觉槽位'}
            </span>
            <span className="font-bold tabular-nums">
              {detail.task.resultCount} / {detail.task.outputCount}
            </span>
          </div>
          <Progress value={progress} />
        </div>
      )}

      {retryable && (
        <Alert
          variant={detail.task.status === 'failed' ? 'destructive' : 'default'}
          className="mt-4"
        >
          <TriangleAlert className="h-4 w-4" />
          <AlertTitle>
            {detail.task.status === 'failed' ? '本次生成失败' : '部分主图未完成'}
          </AlertTitle>
          <AlertDescription className="mt-1 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <span>{detail.task.errorMessage || '可保留已完成结果，仅重试未完成项。'}</span>
            <Button size="sm" variant="outline" disabled={retrying} onClick={onRetry}>
              {retrying ? (
                <LoaderCircle className="mr-1.5 h-4 w-4 animate-spin" />
              ) : (
                <RefreshCw className="mr-1.5 h-4 w-4" />
              )}
              重试未完成项
            </Button>
          </AlertDescription>
        </Alert>
      )}

      {detail.task.plan?.summary && (
        <p className="mt-4 rounded-2xl border border-orange-200 bg-orange-50/70 px-4 py-3 text-sm leading-6 text-stone-700 dark:border-orange-900/50 dark:bg-orange-950/20 dark:text-stone-200">
          <span className="font-bold">整套视觉策略：</span>
          {detail.task.plan.summary}
        </p>
      )}

      {detail.task.plan?.setStrategy && (
        <p className="mt-2 rounded-2xl border bg-white/70 px-4 py-3 text-sm leading-6 dark:bg-card/70">
          <span className="font-bold">五图销售顺序：</span>
          {detail.task.plan.setStrategy}
        </p>
      )}

      <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-5">
        {detail.results.map((item) => {
          const canvasWidth =
            item.generated?.width || item.result.outputWidth || item.reference.width
          const canvasHeight =
            item.generated?.height || item.result.outputHeight || item.reference.height
          const targetDimensions = formatImageDimensions(
            item.result.outputWidth || item.reference.width,
            item.result.outputHeight || item.reference.height
          )
          return (
            <article
              key={item.result.ID}
              className="overflow-hidden rounded-[22px] border bg-white shadow-[0_18px_45px_-34px_rgba(28,25,23,0.8)] dark:bg-card"
            >
              <div
                className="relative bg-stone-100 dark:bg-muted"
                style={{ aspectRatio: getImageAspectRatio(canvasWidth, canvasHeight) }}
              >
                {item.generated ? (
                  <AuthImage
                    assetId={item.generated.ID}
                    alt={`生成主图 ${item.result.slot}`}
                    className="h-full w-full object-contain"
                  />
                ) : (
                  <div className="text-muted-foreground flex h-full flex-col items-center justify-center gap-3 px-4 text-center text-sm">
                    {item.result.status === 'failed' ? (
                      <TriangleAlert className="h-7 w-7" />
                    ) : (
                      <Sparkles className="h-7 w-7 animate-pulse text-orange-500" />
                    )}
                    {item.result.status === 'failed' ? '该槽位生成失败' : '等待生成'}
                  </div>
                )}
                <span className="absolute top-3 left-3 grid h-8 min-w-8 place-items-center rounded-full bg-stone-950 px-2 text-xs font-black text-white shadow">
                  #{item.result.slot}
                </span>
              </div>
              <div className="p-3">
                <p className="truncate text-sm font-black">{item.result.visualRole}</p>
                <p className="text-muted-foreground mt-1 line-clamp-2 min-h-8 text-xs leading-4">
                  {item.result.planSummary || item.result.errorMessage || '等待视觉规划'}
                </p>
                <div className="mt-3 flex items-center justify-between gap-2 border-t pt-3">
                  <span className="text-muted-foreground text-[11px] leading-4">
                    参考 {formatImageDimensions(item.reference.width, item.reference.height)}
                    <br />→{' '}
                    {item.generated
                      ? formatImageDimensions(item.generated.width, item.generated.height)
                      : targetDimensions}
                  </span>
                  {item.generated && (
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={downloadingID === item.generated.ID}
                      onClick={() => {
                        setDownloadingID(item.generated?.ID)
                        void downloadMediaAsset(
                          item.generated!.ID,
                          item.generated!.originalFilename || `main-image-${item.result.slot}`
                        )
                          .catch((error: unknown) => {
                            console.warn('[main-image-replicator] download failed:', error)
                            toast.error(error instanceof Error ? error.message : '主图下载失败')
                          })
                          .finally(() => setDownloadingID(undefined))
                      }}
                    >
                      {downloadingID === item.generated.ID ? (
                        <LoaderCircle className="mr-1 h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <Download className="mr-1 h-3.5 w-3.5" />
                      )}
                      下载
                    </Button>
                  )}
                </div>
              </div>
            </article>
          )
        })}
      </div>
    </section>
  )
}
