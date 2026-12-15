import { useState } from 'react'
import {
  AlertTriangle,
  ChevronDown,
  Download,
  LoaderCircle,
  Maximize2,
  RefreshCw,
  ShieldX,
  SlidersHorizontal,
  WandSparkles,
} from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { AuthImage } from '@/plugins/media-library/components'
import type { FissionPlanItem, UpdateFissionPlanBriefRequest } from '../types'
import { downloadFissionAsset, getValidationSummary, PLAN_STATUS_LABELS } from '../utils'
import { PlanBriefEditor } from './plan-brief-editor'

interface PlanCardProps {
  item: FissionPlanItem
  generationAvailable: boolean
  busy: boolean
  onSaveBrief: (input: UpdateFissionPlanBriefRequest) => Promise<unknown>
  onGenerate: (planId: number) => Promise<unknown>
  onRetry: (planId: number) => Promise<unknown>
}

export const PlanCard = ({
  item,
  generationAvailable,
  busy,
  onSaveBrief,
  onGenerate,
  onRetry,
}: PlanCardProps) => {
  const { plan, generated } = item
  const [previewOpen, setPreviewOpen] = useState(false)
  const [editorOpen, setEditorOpen] = useState(false)
  const [downloading, setDownloading] = useState(false)
  const active = plan.status === 'queued' || plan.status === 'processing'
  const summary = getValidationSummary(plan.validation ?? [])
  const blocked = plan.status === 'blocked' || summary.blocked
  const legacyGenerated = Boolean(generated && plan.layoutReview?.pipeline !== 'direct-v2')
  const errors = (plan.validation ?? []).filter((issue) => issue.level === 'error')
  const warnings = (plan.validation ?? []).filter((issue) => issue.level === 'warn')
  const overlap = plan.layoutReview?.placement?.overlap ?? []
  const extraPersonBlocked = Boolean(plan.layoutReview?.extraPerson?.regenerated)
  const overlapLabels: Record<string, string> = { text: '文字', product: '商品', logo: 'Logo' }
  const overlapLabel = overlap.map((kind) => overlapLabels[kind] ?? kind).join('、')

  const generate = async () => {
    try {
      await onGenerate(plan.ID)
    } catch (error) {
      console.warn('[main-image-fission] generate plan rejected:', plan.ID, error)
    }
  }

  const retry = async () => {
    try {
      await onRetry(plan.ID)
    } catch (error) {
      console.warn('[main-image-fission] retry plan rejected:', plan.ID, error)
    }
  }

  const download = async () => {
    if (!generated || downloading) return
    setDownloading(true)
    try {
      await downloadFissionAsset(
        generated.ID,
        generated.originalFilename || `${plan.title}.png`
      )
      toast.success('图片已提交下载')
    } catch (error) {
      console.warn('[main-image-fission] download rejected:', generated.ID, error)
      toast.error(error instanceof Error ? error.message : '图片保存失败，请重试')
    } finally {
      setDownloading(false)
    }
  }

  const saveButton = (
    <Button disabled={downloading} variant="outline" onClick={() => void download()}>
      {downloading ? (
        <LoaderCircle className="mr-2 size-4 animate-spin" />
      ) : (
        <Download className="mr-2 size-4" />
      )}
      {downloading ? '正在保存…' : '保存图片'}
    </Button>
  )

  return (
    <article className="bg-card flex min-w-0 flex-col overflow-hidden rounded-2xl border shadow-sm">
      <div className="flex items-start justify-between gap-3 p-4">
        <div className="min-w-0">
          <p className="text-muted-foreground text-xs">方案 {String(plan.position).padStart(2, '0')}</p>
          <h3 className="mt-1 truncate font-semibold" title={plan.title}>{plan.title}</h3>
        </div>
        <div className="flex shrink-0 flex-wrap justify-end gap-2">
          {legacyGenerated && <Badge variant="outline">旧版流程</Badge>}
          <Badge variant={plan.status === 'failed' || blocked ? 'destructive' : 'secondary'}>
            {blocked ? '需调整' : PLAN_STATUS_LABELS[plan.status]}
          </Badge>
        </div>
      </div>

      {generated ? (
        <button
          type="button"
          aria-label={`查看大图：${plan.title}`}
          onClick={() => setPreviewOpen(true)}
          className="bg-muted/40 group relative mx-4 flex h-64 items-center justify-center overflow-hidden rounded-xl focus-visible:outline-2 focus-visible:outline-ring xl:h-80"
        >
          <AuthImage assetId={generated.ID} alt={plan.title} className="h-full w-full object-contain" />
          <span className="bg-background/90 absolute right-2 bottom-2 flex items-center gap-1 rounded-md px-2 py-1 text-xs">
            <Maximize2 className="size-3" />查看大图
          </span>
          {plan.promptDirty && <Badge className="absolute top-2 left-2" variant="secondary">待重新生成</Badge>}
        </button>
      ) : (
        <div className="bg-muted/40 mx-4 flex h-64 items-center justify-center rounded-xl xl:h-80">
          <div className="text-muted-foreground flex flex-col items-center gap-3 text-sm">
            {active ? (
              <LoaderCircle className="size-7 animate-spin" />
            ) : blocked ? (
              <ShieldX className="text-destructive size-7" />
            ) : (
              <WandSparkles className="size-7" />
            )}
            <span>
              {plan.status === 'queued'
                ? '正在排队'
                : plan.status === 'processing'
                  ? '正在生成主图'
                  : blocked
                    ? '调整方案后即可生成'
                    : plan.status === 'failed'
                      ? '生成失败，可重新提交'
                      : '方案已就绪，等待生成'}
            </span>
          </div>
        </div>
      )}

      <div className="flex flex-1 flex-col gap-3 p-4">
        {generated && (
          <div className="flex flex-wrap items-center justify-between gap-2">
            {saveButton}
            <span className="text-muted-foreground text-xs">
              {generated.width > 0 && generated.height > 0
                ? `${generated.width} × ${generated.height}`
                : '原尺寸图片'}
            </span>
          </div>
        )}
        {generated && plan.assetLockVersion === 'original-reviewed-v1' && (
          overlap.length > 0 ? (
            <p className="text-xs text-amber-700 dark:text-amber-400">
              人物可能遮住{overlapLabel}，建议调整方案后重新生成
            </p>
          ) : (
            <p className="text-xs text-emerald-700 dark:text-emerald-400">肖像与签名已锁定 · 原图合成</p>
          )
        )}
        {generated && plan.assetLockVersion === 'reference-group-v1' && (
          <p className="text-xs text-emerald-700 dark:text-emerald-400">沿用参考图原始代言组合</p>
        )}
        {generated && extraPersonBlocked && (
          <p className="text-muted-foreground text-xs">已拦截图片模型多画的人物并自动重出 1 次，成图只含上传的代言人</p>
        )}
        <p className="text-muted-foreground line-clamp-2 text-xs leading-5">
          {plan.targetsWeakness || plan.changed || plan.newFormula}
        </p>
        {errors.length > 0 && (
          <div aria-label="服务端约束校验" className="space-y-2">
            {errors.map((issue, index) => (
              <p key={index} className="bg-destructive/10 text-destructive rounded-lg p-3 text-xs leading-5">
                <strong>阻断 · {issue.rule}</strong><span className="block">{issue.detail}</span>
              </p>
            ))}
          </div>
        )}
        {warnings.length > 0 && (
          <details className="group">
            <summary className="text-muted-foreground flex cursor-pointer list-none items-center gap-2 text-xs [&::-webkit-details-marker]:hidden">
              <AlertTriangle className="size-3.5" />{warnings.length} 项提示
              <ChevronDown className="size-3.5 group-open:rotate-180" />
            </summary>
            <div className="mt-2 space-y-2">
              {warnings.map((issue, index) => (
                <p key={index} className="bg-muted rounded-lg p-3 text-xs leading-5">
                  <strong>警告 · {issue.rule}</strong><span className="block">{issue.detail}</span>
                </p>
              ))}
            </div>
          </details>
        )}
        {!active && plan.errorMessage && (
          <p role="alert" className="text-destructive text-xs leading-5">{plan.errorMessage}</p>
        )}
        <div className="mt-auto flex flex-wrap items-center gap-2 border-t pt-3">
          <Button variant="ghost" size="sm" onClick={() => setEditorOpen(true)}>
            <SlidersHorizontal className="mr-2 size-4" />调整方案
          </Button>
          {plan.status === 'failed' ? (
            <Button
              variant="outline"
              size="sm"
              disabled={busy || blocked || !generationAvailable}
              onClick={() => void retry()}
            >
              <RefreshCw className="mr-2 size-4" />重新生成
            </Button>
          ) : (
            <Button
              variant="outline"
              size="sm"
              disabled={active || busy || blocked || !generationAvailable}
              onClick={() => void generate()}
            >
              {active ? (
                <LoaderCircle className="mr-2 size-4 animate-spin" />
              ) : (
                <WandSparkles className="mr-2 size-4" />
              )}
              {generated ? '重新生成' : '生成主图'}
            </Button>
          )}
        </div>
      </div>

      <Dialog open={previewOpen} onOpenChange={setPreviewOpen}>
        <DialogContent className="max-h-[94dvh] overflow-y-auto sm:max-w-4xl">
          <DialogHeader>
            <DialogTitle>{plan.title}</DialogTitle>
            <DialogDescription>查看完整图片，保存时保留原尺寸。</DialogDescription>
          </DialogHeader>
          {generated && (
            <AuthImage assetId={generated.ID} alt={`${plan.title} · 大图`} className="max-h-[70dvh] w-full object-contain" />
          )}
          {generated && <div className="flex justify-end">{saveButton}</div>}
        </DialogContent>
      </Dialog>

      <Sheet open={editorOpen} onOpenChange={setEditorOpen}>
        <SheetContent className="w-full overflow-hidden sm:w-[680px] sm:max-w-[680px]">
          <SheetHeader>
            <SheetTitle>调整方案 · {plan.title}</SheetTitle>
            <SheetDescription>修改文字块与画面简报，保存后服务端会重新校验并拼装提示词。</SheetDescription>
          </SheetHeader>
          <PlanBriefEditor
            plan={plan}
            disabled={active || busy}
            onSaveBrief={onSaveBrief}
            onSaved={() => setEditorOpen(false)}
          />
        </SheetContent>
      </Sheet>
    </article>
  )
}
