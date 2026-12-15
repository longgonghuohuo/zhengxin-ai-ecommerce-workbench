import { Download, ImageOff, LoaderCircle, RefreshCw, Sparkles, TriangleAlert } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { Skeleton } from '@/components/ui/skeleton'
import { AuthImage } from '@/plugins/media-library/components'
import type { DetailPageGeneratorTaskDetail } from '../types'
import { deriveTaskStatusLabel, downloadMediaAsset, getTaskProgress } from '../utils'

interface GenerationResultsProps {
  detail?: DetailPageGeneratorTaskDetail
  isLoading: boolean
  isError: boolean
  canRetry?: boolean
  retrying: boolean
  retryingResultId: number | null
  onRetry: () => void
  onRetryResult: (resultId: number) => void
}

export const GenerationResults = ({
  detail,
  isLoading,
  isError,
  retrying,
  canRetry = true,
  retryingResultId,
  onRetry,
  onRetryResult,
}: GenerationResultsProps) => {
  if (isLoading) {
    return (
      <section className="border-t pt-8">
        <Skeleton className="h-9 w-52" />
        <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 3 }).map((_, index) => (
            <Skeleton key={index} className="aspect-[4/5] rounded-2xl" />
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
        <AlertDescription>
          请刷新页面重试；如果持续失败，请检查接口权限和服务日志。
        </AlertDescription>
      </Alert>
    )
  }

  if (!detail) {
    return (
      <section className="border-t pt-8">
        <h2 className="font-serif text-2xl font-semibold">生成结果</h2>
        <div className="bg-card text-muted-foreground mt-4 flex min-h-44 flex-col items-center justify-center rounded-2xl border border-dashed text-sm">
          <ImageOff className="mb-3 h-7 w-7" />
          上传素材、选好模块并提交任务后，生成图会出现在这里
        </div>
      </section>
    )
  }

  const isModuleMode = detail.task.mode !== 'reference'
  const isSetMode = detail.task.mode === 'product_set'
  // module 模式一个模块一张图，reference 模式一张参考一张图。
  const expectedCount = isModuleMode ? detail.task.moduleCount : detail.task.referenceCount
  const successCount = detail.results.filter((item) => item.result.status === 'succeeded').length
  const progress = getTaskProgress(detail.task.resultCount, expectedCount)
  const active = detail.task.status === 'queued' || detail.task.status === 'processing'
  const partial = detail.task.status === 'failed' && successCount > 0

  return (
    <section className="border-t pt-8">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="text-primary text-xs font-bold tracking-[0.18em]">GENERATED SET</p>
          <h2 className="mt-1 font-serif text-3xl font-semibold">生成结果</h2>
          <p className="text-muted-foreground mt-1 text-sm">
            任务 #{detail.task.ID} · {detail.task.modelName || '等待分配模型'}
          </p>
        </div>
        <Badge
          variant={detail.task.status === 'failed' && !partial ? 'destructive' : 'secondary'}
          className="rounded-full px-3 py-1"
        >
          {active && <LoaderCircle className="mr-1.5 h-3.5 w-3.5 animate-spin" />}
          {deriveTaskStatusLabel(detail.task.status, successCount)}
        </Badge>
      </div>

      {active && (
        <div className="bg-card mt-4 rounded-2xl border p-4">
          <div className="mb-2 flex items-center justify-between text-sm">
            <span>
              {isSetMode
                ? '正在逐张生成商品套图'
                : isModuleMode
                  ? '正在逐个模块生成'
                  : '正在逐张分析参考图并生成'}
            </span>
            <span className="font-semibold">
              {detail.task.resultCount} / {expectedCount}
            </span>
          </div>
          <Progress value={progress} />
        </div>
      )}

      {detail.task.status === 'failed' && (
        <Alert variant="destructive" className="mt-4">
          <TriangleAlert className="h-4 w-4" />
          <AlertTitle>{partial ? '部分完成' : '本次生成未完成'}</AlertTitle>
          <AlertDescription className="mt-1 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <span>
              {detail.task.errorMessage || '图片模型调用失败，请查看服务日志。'}
              {partial && ` 已成功的 ${successCount} 张已保留。`}
            </span>
            <Button size="sm" variant="outline" disabled={retrying || !canRetry} onClick={onRetry}>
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

      <div className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {detail.results.map((item, index) => (
          <article
            key={item.result.ID}
            className="bg-card overflow-hidden rounded-[22px] border shadow-sm"
          >
            {item.reference ? (
              <div className="grid grid-cols-[88px_minmax(0,1fr)] border-b">
                <div className="bg-muted relative border-r p-2">
                  <AuthImage
                    assetId={item.reference.ID}
                    alt={`参考图 ${index + 1}`}
                    className="aspect-[3/4] w-full rounded-lg object-cover"
                  />
                  <span className="bg-background absolute top-3 left-3 rounded-full px-2 py-0.5 text-[10px] font-semibold shadow">
                    参考
                  </span>
                </div>
                <div className="flex min-w-0 flex-col justify-center p-4">
                  <span className="text-muted-foreground text-xs">第 {index + 1} 张</span>
                  <p className="mt-1 truncate text-sm font-semibold">{item.reference.name}</p>
                  <p className="text-muted-foreground mt-1 text-xs">一对一复刻构图与视觉节奏</p>
                </div>
              </div>
            ) : (
              <div className="flex min-w-0 items-center justify-between gap-3 border-b p-4">
                <div className="min-w-0">
                  <span className="text-muted-foreground text-xs">第 {index + 1} 张</span>
                  <p className="mt-1 truncate text-sm font-semibold">
                    {item.moduleName || item.result.moduleCode || '详情模块'}
                    {isSetMode && item.result.slotIndex > 0
                      ? ` · 第 ${item.result.slotIndex} 张`
                      : ''}
                  </p>
                </div>
                <Badge variant="outline" className="shrink-0 rounded-full">
                  {isSetMode ? '套图' : '模块'}
                </Badge>
              </div>
            )}
            <div className="bg-muted/30 relative aspect-[2/3]">
              {item.generated ? (
                <AuthImage
                  assetId={item.generated.ID}
                  alt={`生成详情页 ${index + 1}`}
                  className="h-full w-full object-cover"
                />
              ) : (
                <div className="text-muted-foreground flex h-full flex-col items-center justify-center gap-3 text-sm">
                  {item.result.status === 'failed' ? (
                    <TriangleAlert className="h-7 w-7" />
                  ) : (
                    <Sparkles className="h-7 w-7 animate-pulse" />
                  )}
                  {item.result.status === 'failed' ? '该张生成失败，等待重试' : '正在生成这一张'}
                </div>
              )}
            </div>
            <div className="flex items-center justify-between gap-3 p-3">
              <span className="text-muted-foreground truncate text-xs">
                {item.result.errorMessage || item.result.modelName || '等待模型处理'}
              </span>
              <div className="flex shrink-0 items-center gap-2">
                {item.result.status === 'failed' && (
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={retryingResultId === item.result.ID || !canRetry}
                    onClick={() => onRetryResult(item.result.ID)}
                  >
                    {retryingResultId === item.result.ID ? (
                      <LoaderCircle className="mr-1.5 h-4 w-4 animate-spin" />
                    ) : (
                      <RefreshCw className="mr-1.5 h-4 w-4" />
                    )}
                    重试这一张
                  </Button>
                )}
                {item.generated && (
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => {
                      void downloadMediaAsset(
                        item.generated!.ID,
                        item.generated!.originalFilename
                      ).catch((error) => {
                        console.warn('[detail-page-generator] download result failed:', error)
                        toast.error(error instanceof Error ? error.message : '素材下载失败')
                      })
                    }}
                  >
                    <Download className="mr-1.5 h-4 w-4" />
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
