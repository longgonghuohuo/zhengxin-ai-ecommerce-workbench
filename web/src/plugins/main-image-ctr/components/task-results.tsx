import { Copy, ImageIcon, LoaderCircle, RefreshCw, Sparkles, TriangleAlert } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Progress } from '@/components/ui/progress'
import { copyText } from '@/lib/clipboard'
import { AuthImage } from '@/plugins/media-library/components'
import { useRetryMainImageCTRGeneration, useRetryMainImageCTRTask } from '../hooks'
import type {
  MainImageCTRGeneration,
  MainImageCTRTaskDetail,
  MainImageCTRTaskImage,
} from '../types'

interface TaskResultsProps {
  detail?: MainImageCTRTaskDetail
  loading: boolean
  generationAvailable: boolean
  generationUnavailableReason?: string
  onGenerate: (image: MainImageCTRTaskImage) => void
}

const confidenceLabel = { high: '高', medium: '中', low: '低', '': '待定' } as const
const statusLabel = {
  queued: '等待执行',
  processing: '正在诊断',
  succeeded: '已完成',
  failed: '诊断失败',
  billing_failed: '计费待处理',
} as const

const latestGeneration = (
  generations: MainImageCTRGeneration[],
  taskImageId: number
): MainImageCTRGeneration | undefined =>
  generations.find((item) => item.taskImageId === taskImageId)

const Metric = ({ label, value }: { label: string; value: number }) => (
  <div className="rounded-xl border border-black/5 bg-[#f0ede7] p-3 dark:border-white/5 dark:bg-white/5">
    <div className="text-muted-foreground text-xs font-medium">{label}</div>
    <div className="mt-2 flex items-end gap-2">
      <strong className="text-2xl leading-none tabular-nums">{value}</strong>
      <Progress value={value} className="mb-0.5 h-1.5 flex-1" />
    </div>
  </div>
)

const ImagePreview = ({ assetId, label }: { assetId: number | null; label: string }) => (
  <div className="relative overflow-hidden rounded-xl border bg-[#eee9e1] dark:bg-white/5">
    <Badge variant="secondary" className="absolute top-2 left-2 z-10 shadow-sm">
      {label}
    </Badge>
    {assetId ? (
      <AuthImage assetId={assetId} alt={label} className="aspect-square w-full object-cover" />
    ) : (
      <div className="text-muted-foreground grid aspect-square place-items-center text-center text-xs">
        <span className="flex flex-col items-center gap-2">
          <ImageIcon className="h-6 w-6" />
          采纳建议后在这里生成
        </span>
      </div>
    )}
  </div>
)

export const TaskResults = ({
  detail,
  loading,
  generationAvailable,
  generationUnavailableReason,
  onGenerate,
}: TaskResultsProps) => {
  const retryTask = useRetryMainImageCTRTask()
  const retryGeneration = useRetryMainImageCTRGeneration()

  if (loading) {
    return (
      <div className="grid min-h-[560px] place-items-center rounded-3xl border border-dashed bg-white/40 dark:bg-white/[0.02]">
        <div className="text-muted-foreground flex flex-col items-center gap-3 text-sm">
          <LoaderCircle className="h-8 w-8 animate-spin text-[#ed563b]" />
          正在恢复诊断任务…
        </div>
      </div>
    )
  }

  if (!detail) {
    return (
      <div className="relative grid min-h-[560px] overflow-hidden rounded-3xl border border-dashed bg-white/45 p-8 dark:bg-white/[0.02]">
        <div className="absolute -top-24 -right-20 h-64 w-64 rounded-full bg-amber-200/30 blur-3xl" />
        <div className="m-auto max-w-lg text-center">
          <div className="mx-auto mb-5 grid h-16 w-16 place-items-center rounded-2xl bg-[#ed563b] text-white shadow-lg shadow-orange-500/20">
            <ImageIcon className="h-7 w-7" />
          </div>
          <h2 className="font-serif text-3xl font-semibold tracking-tight">先看懂，再改图</h2>
          <p className="text-muted-foreground mt-3 leading-7">
            上传 1-10 张商品主图，系统会按货架第一眼、平台心智和改图可执行性进行相对排序。
          </p>
        </div>
      </div>
    )
  }

  const { task, images, generations } = detail
  if (task.status === 'queued' || task.status === 'processing') {
    return (
      <Card className="min-h-[560px] border-0 bg-white/70 shadow-sm dark:bg-white/[0.03]">
        <CardContent className="grid min-h-[520px] place-items-center">
          <div className="max-w-sm text-center">
            <div className="mx-auto grid h-16 w-16 place-items-center rounded-full bg-amber-100 text-amber-700 dark:bg-amber-500/10 dark:text-amber-300">
              <LoaderCircle className="h-7 w-7 animate-spin" />
            </div>
            <h2 className="mt-5 text-xl font-semibold">{statusLabel[task.status]}</h2>
            <p className="text-muted-foreground mt-2 text-sm leading-6">
              正在逐张识别商品主体、构图、卖点和平台适配，页面会自动更新。
            </p>
          </div>
        </CardContent>
      </Card>
    )
  }

  if (task.status === 'failed' || task.status === 'billing_failed') {
    return (
      <Alert variant="destructive" className="bg-card">
        <TriangleAlert className="h-4 w-4" />
        <AlertTitle>{statusLabel[task.status]}</AlertTitle>
        <AlertDescription className="mt-2 space-y-4">
          <p>{task.errorMessage || '任务未能完成，请重试。'}</p>
          <Button
            variant="outline"
            size="sm"
            onClick={() => retryTask.mutate(task.ID)}
            disabled={retryTask.isPending}
          >
            <RefreshCw className="mr-2 h-4 w-4" />
            {task.status === 'billing_failed' ? '重试计费' : '重新诊断'}
          </Button>
        </AlertDescription>
      </Alert>
    )
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 lg:flex-row lg:items-end lg:justify-between">
        <div>
          <p className="text-sm font-semibold tracking-[0.18em] text-[#d04b34]">CLICK POTENTIAL</p>
          <h2 className="mt-1 font-serif text-3xl font-semibold tracking-tight">点击潜力结果</h2>
          <p className="text-muted-foreground mt-1 text-sm">
            按货架第一眼、平台心智和改图可执行性排序。
          </p>
        </div>
        <Badge className="w-fit bg-amber-100 text-amber-900 hover:bg-amber-100 dark:bg-amber-500/15 dark:text-amber-200">
          置信度：{confidenceLabel[task.confidence]}
        </Badge>
      </div>

      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        {[
          ['最推荐', `图 ${task.recommendedPosition}`],
          ['最高分', String(task.highestScore)],
          ['图片数量', String(task.imageCount)],
          ['流量位', `${task.platform} / ${task.placement}`],
        ].map(([label, value]) => (
          <Card key={label} className="border-0 bg-white/80 py-4 shadow-sm dark:bg-white/[0.04]">
            <CardContent>
              <p className="text-muted-foreground text-xs font-medium">{label}</p>
              <p className="mt-1 text-2xl font-bold tracking-tight">{value}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      {!generationAvailable && (
        <Alert className="border-amber-300 bg-amber-50 text-amber-950 dark:border-amber-900 dark:bg-amber-950/20 dark:text-amber-100">
          <TriangleAlert className="h-4 w-4" />
          <AlertTitle>优化生图暂不可用</AlertTitle>
          <AlertDescription>
            {generationUnavailableReason || '请先在模型管理中配置支持参考图编辑的默认图片模型。'}
          </AlertDescription>
        </Alert>
      )}

      <div className="grid items-start gap-4 xl:grid-cols-2 2xl:grid-cols-3">
        {images.map((image) => {
          const generation = latestGeneration(generations, image.ID)
          const generationRunning =
            generation?.status === 'queued' || generation?.status === 'processing'
          return (
            <Card
              key={image.ID}
              className={`overflow-hidden bg-white/90 py-0 shadow-sm dark:bg-white/[0.035] ${
                image.role === 'primary' ? 'border-[#ed563b] ring-1 ring-[#ed563b]/30' : ''
              }`}
            >
              <CardContent className="space-y-4 p-4">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <h3 className="text-lg font-bold">
                      图 {image.position} · {image.grade} 级
                    </h3>
                    <p className="text-muted-foreground text-sm">
                      {image.role === 'primary' ? '主推首图' : '备用 A/B 图'} · {image.confidence}
                    </p>
                  </div>
                  <div className="text-right">
                    <div className="text-3xl font-black tabular-nums">{image.score}</div>
                    <Badge className="bg-amber-400 text-black hover:bg-amber-400">
                      {image.grade}
                    </Badge>
                  </div>
                </div>

                <p className="text-muted-foreground min-h-10 text-sm leading-6">
                  {image.primaryAdvice}
                </p>

                <div className="grid grid-cols-2 gap-2">
                  <ImagePreview assetId={image.assetId} label="原图" />
                  <ImagePreview assetId={generation?.generatedAssetId ?? null} label="生成图" />
                </div>

                {generationRunning && (
                  <div className="text-muted-foreground flex items-center gap-2 rounded-xl border border-dashed p-3 text-xs">
                    <LoaderCircle className="h-4 w-4 animate-spin" />
                    优化图片生成中，完成后自动回填
                  </div>
                )}
                {generation &&
                  (generation.status === 'failed' || generation.status === 'billing_failed') && (
                    <div className="rounded-xl border border-red-200 bg-red-50 p-3 text-xs text-red-700 dark:border-red-900 dark:bg-red-950/20 dark:text-red-300">
                      <p>{generation.errorMessage || '生图任务失败'}</p>
                      <Button
                        size="sm"
                        variant="outline"
                        className="mt-2"
                        onClick={() => retryGeneration.mutate(generation.ID)}
                        disabled={!generationAvailable || retryGeneration.isPending}
                        title={!generationAvailable ? generationUnavailableReason : undefined}
                      >
                        <RefreshCw className="mr-2 h-3.5 w-3.5" />
                        重试
                      </Button>
                    </div>
                  )}

                <div className="grid grid-cols-2 gap-2">
                  <Metric label="产品识别效率" value={image.recognitionScore} />
                  <Metric label="卖点表达清晰度" value={image.sellingPointScore} />
                  <Metric label="平台适配" value={image.platformFitScore} />
                  <Metric label="构图与可信专业感" value={image.professionalScore} />
                  <Metric label="点击动机强度" value={image.clickMotivationScore} />
                  <Metric label="视觉抓眼度" value={image.visualAppealScore} />
                </div>

                <div className="rounded-xl bg-emerald-100/80 p-3 text-sm leading-6 text-emerald-950 dark:bg-emerald-500/10 dark:text-emerald-100">
                  {image.strengths.join(' / ')}
                </div>

                <div className="space-y-2">
                  {image.suggestions.map((suggestion, index) => (
                    <div
                      key={index}
                      className="rounded-xl bg-[#f0ede7] p-3 text-sm leading-6 dark:bg-white/5"
                    >
                      {suggestion}
                    </div>
                  ))}
                </div>

                <div className="flex flex-wrap gap-2 pt-1">
                  <Button
                    onClick={() => onGenerate(image)}
                    disabled={generationRunning || !generationAvailable}
                    title={!generationAvailable ? generationUnavailableReason : undefined}
                  >
                    <Sparkles className="mr-2 h-4 w-4" />
                    采纳并生成
                  </Button>
                  <Button
                    variant="outline"
                    onClick={async () => {
                      const copied = await copyText(image.generationPrompt)
                      if (copied) toast.success('Prompt 已复制')
                      else toast.error('复制失败')
                    }}
                  >
                    <Copy className="mr-2 h-4 w-4" />
                    复制 Prompt
                  </Button>
                </div>
              </CardContent>
            </Card>
          )
        })}
      </div>
    </div>
  )
}
