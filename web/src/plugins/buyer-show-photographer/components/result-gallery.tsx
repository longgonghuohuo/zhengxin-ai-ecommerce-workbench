import { useState } from 'react'
import { Download, ImageOff, LoaderCircle, RefreshCw, Sparkles, TriangleAlert } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { Skeleton } from '@/components/ui/skeleton'
import { AuthImage } from '@/plugins/media-library/components'
import { downloadMediaAsset } from '@/plugins/detail-page-generator/utils'
import type { BuyerShowPhotographerTaskDetail } from '../types'
import { BUYER_SHOW_OUTPUT_COUNT, getSceneLabel, getTaskProgress, TASK_STATUS_META } from '../utils'

interface ResultGalleryProps {
  detail?: BuyerShowPhotographerTaskDetail
  isLoading: boolean
  isError: boolean
  retrying: boolean
  onRetry: () => void
}

const RESULT_STATUS_TEXT: Record<string, string> = {
  queued: '排队中',
  processing: '生成中',
  succeeded: '已完成',
  failed: '该镜头生成失败',
}

export const ResultGallery = ({
  detail,
  isLoading,
  isError,
  retrying,
  onRetry,
}: ResultGalleryProps) => {
  const [downloadingId, setDownloadingId] = useState<number | null>(null)

  // 素材预览端点是私有路由,裸 <a download> 取不到,统一走带 token 的 blob 下载
  const download = async (resultId: number, assetId: number, slot: number) => {
    if (downloadingId !== null) return
    setDownloadingId(resultId)
    try {
      await downloadMediaAsset(assetId, `buyer-show-${slot}`)
    } catch (error) {
      console.warn('[buyer-show-photographer] 下载生成结果失败:', assetId, error)
      toast.error(error instanceof Error && error.message ? error.message : '图片下载失败')
    } finally {
      setDownloadingId(null)
    }
  }

  if (isLoading) {
    return (
      <section className="mt-8 border-t border-stone-300/70 pt-8 dark:border-border">
        <Skeleton className="h-9 w-52" />
        <div className="mt-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {Array.from({ length: BUYER_SHOW_OUTPUT_COUNT }).map((_, index) => (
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
        <h2 className="mt-1 text-2xl font-black tracking-tight">
          {BUYER_SHOW_OUTPUT_COUNT} 张买家秀输出
        </h2>
        <div className="text-muted-foreground mt-4 flex min-h-44 flex-col items-center justify-center rounded-[24px] border border-dashed bg-white/60 text-sm dark:bg-card/50">
          <ImageOff className="mb-3 h-7 w-7" />
          提交任务后，{BUYER_SHOW_OUTPUT_COUNT} 张成品图会按各自镜头角色陆续出现
        </div>
      </section>
    )
  }

  const meta = TASK_STATUS_META[detail.task.status]
  const active = ['queued', 'generating'].includes(detail.task.status)
  const retryable = ['failed', 'partial_succeeded'].includes(detail.task.status)
  const progress = getTaskProgress(detail.task.resultCount, detail.task.outputCount)

  return (
    <section className="mt-8 border-t border-stone-300/70 pt-8 dark:border-border">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="text-xs font-black tracking-[0.2em] text-orange-600">OUTPUT SET</p>
          <h2 className="mt-1 text-3xl font-black tracking-tight">
            {detail.task.outputCount} 张买家秀输出
          </h2>
          <p className="text-muted-foreground mt-1 text-sm">
            任务 #{detail.task.ID} · {getSceneLabel(detail.task.scene)} ·{' '}
            {detail.task.imageModelName || '等待分配图片模型'}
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
            <span>正在按 {detail.task.outputCount} 个镜头角色独立生成</span>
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
            {detail.task.status === 'failed' ? '本次生成失败' : '部分买家秀未完成'}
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

      <div className="mt-5 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {detail.results.map((item) => (
          <article
            key={item.result.ID}
            className="overflow-hidden rounded-[22px] border bg-white shadow-[0_18px_45px_-34px_rgba(28,25,23,0.8)] dark:bg-card"
          >
            <div className="relative aspect-[2/3] bg-stone-100 dark:bg-muted">
              {item.generated ? (
                <AuthImage
                  assetId={item.generated.ID}
                  alt={`买家秀 ${item.result.slot} · ${item.result.visualRole}`}
                  className="h-full w-full object-cover"
                />
              ) : (
                <div className="text-muted-foreground flex h-full flex-col items-center justify-center gap-3 px-4 text-center text-sm">
                  {item.result.status === 'failed' ? (
                    <TriangleAlert className="h-7 w-7" />
                  ) : (
                    <Sparkles className="h-7 w-7 animate-pulse text-orange-500" />
                  )}
                  {RESULT_STATUS_TEXT[item.result.status] ?? '等待生成'}
                </div>
              )}
              <span className="absolute top-3 left-3 grid h-8 min-w-8 place-items-center rounded-full bg-stone-950 px-2 text-xs font-black text-white shadow">
                #{item.result.slot}
              </span>
            </div>
            <div className="p-3">
              <p className="truncate text-sm font-black">{item.result.visualRole}</p>
              <p className="text-muted-foreground mt-1 line-clamp-2 min-h-8 text-xs leading-4">
                {item.result.errorMessage || RESULT_STATUS_TEXT[item.result.status] || '等待生成'}
              </p>
              <div className="mt-3 flex items-center justify-between gap-2 border-t pt-3">
                <span className="text-muted-foreground text-[11px]">
                  {getSceneLabel(detail.task.scene)}
                </span>
                {item.generated && (
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    aria-label={`下载买家秀 ${item.result.slot}`}
                    disabled={downloadingId !== null}
                    onClick={() =>
                      void download(item.result.ID, item.generated!.ID, item.result.slot)
                    }
                  >
                    {downloadingId === item.result.ID ? (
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
        ))}
      </div>
    </section>
  )
}
