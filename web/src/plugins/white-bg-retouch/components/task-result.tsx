import { useState } from 'react'
import { Download, ImageIcon, LoaderCircle, RotateCcw, Star } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import { BeforeAfterCompare } from '@/components/common/before-after-compare'
import { assetURL } from '../api'
import {
  errorText,
  isActive,
  useDownloadWhiteBg,
  useIsSuperAdmin,
  usePublishShowcase,
  useWhiteBgTask,
} from '../hooks'
import type { WhiteBgTask } from '../types'
import { categoryLabel } from './requirements'
import { checkItemLabels, checkLabels, statusLabels } from './task-status'

const overallLabels: Record<string, string> = {
  passed: '自动核对通过',
  needs_review: '待人工核对',
  failed: '发现不一致',
}

function PublishDialog({
  task,
  open,
  onOpenChange,
}: {
  task: WhiteBgTask
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const publish = usePublishShowcase()
  const [title, setTitle] = useState('')
  const submit = async () => {
    try {
      await publish.mutateAsync({ id: task.ID, title: title.trim() })
      onOpenChange(false)
    } catch (error) {
      console.warn('[white-bg-retouch] publish showcase failed', error)
    }
  }
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>设为效果案例</DialogTitle>
          <DialogDescription>
            原图与成品会以前后对比的形式展示在本页面顶部，<strong>所有组织的用户都能看到</strong>
            。请确认图片不含不宜公开的信息。
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-2">
          <Label htmlFor="showcase-title">案例标题</Label>
          <Input
            id="showcase-title"
            maxLength={120}
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder={`留空默认：${categoryLabel(task.analysis.category || task.input.category)} · 日期`}
          />
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type="button" disabled={publish.isPending} onClick={() => void submit()}>
            {publish.isPending ? '正在登记…' : '确认设为案例'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

export function TaskResult({
  id,
  onReuse,
}: {
  id: number | null
  onReuse: (task: WhiteBgTask) => void
}) {
  const query = useWhiteBgTask(id)
  const download = useDownloadWhiteBg()
  const isSuperAdmin = useIsSuperAdmin()
  const [publishOpen, setPublishOpen] = useState(false)
  const task = query.data
  if (!id)
    return (
      <div className="flex min-h-96 flex-col items-center justify-center gap-4 rounded-xl border border-dashed bg-muted/20 px-6 text-center">
        <ImageIcon className="size-10 text-muted-foreground" />
        <h2 className="text-lg font-semibold">把实拍图变成可上架的白底精修图</h2>
        <p className="max-w-sm text-sm leading-relaxed text-muted-foreground">
          上传同一商品的实拍图，自动清除灰尘、指纹与褶皱，换成纯白背景，并核对产品是否被改动。
          生成后这里会显示原图与成品的对比。
        </p>
      </div>
    )
  if (query.isLoading) return <Skeleton className="min-h-96 w-full rounded-xl" />
  if (query.isError)
    return (
      <div role="alert" className="rounded-xl border p-6">
        <p>{errorText(query.error)}</p>
        <Button variant="outline" onClick={() => void query.refetch()} className="mt-4">
          重新加载
        </Button>
      </div>
    )
  if (!task) return null
  const primary = task.input.assetIds?.[0]
  const canPublish =
    isSuperAdmin &&
    task.status === 'succeeded' &&
    !!task.resultAssetId &&
    task.check.status !== 'failed' &&
    !task.showcaseId
  return (
    <section className="space-y-4 rounded-xl border bg-card p-4 sm:p-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-semibold">{task.analysis.product || `白底精修图 #${task.ID}`}</h2>
          <p className="mt-1 text-xs text-muted-foreground">
            {new Date(task.CreatedAt).toLocaleString()} · {task.input.aspectRatio} ·{' '}
            {categoryLabel(task.analysis.category || task.input.category)}
          </p>
        </div>
        <div className="flex items-center gap-2">
          {task.showcaseId ? <Badge>已设为效果案例</Badge> : null}
          <Badge variant="secondary">{statusLabels[task.status]}</Badge>
        </div>
      </div>
      {isActive(task.status) && (
        <div role="status" className="flex items-center gap-3 rounded-lg bg-muted p-4 text-sm">
          <LoaderCircle className="size-4 animate-spin" />
          {statusLabels[task.status]}，可离开页面后从历史记录查看。
        </div>
      )}
      {task.errorMessage && (
        <p
          role="alert"
          className="rounded-lg border border-destructive/30 p-3 text-sm text-destructive"
        >
          {task.errorMessage}
        </p>
      )}
      {task.resultAssetId && primary ? (
        <BeforeAfterCompare
          before={assetURL(primary)}
          after={assetURL(task.resultAssetId)}
          alt={task.analysis.product || '白底精修图'}
          className="[&_[data-testid=compare-frame]]:aspect-auto [&_[data-testid=compare-frame]]:max-h-[65dvh] [&_[data-testid=compare-frame]]:min-h-64"
        />
      ) : !isActive(task.status) ? (
        <div className="grid min-h-64 place-items-center rounded-lg bg-muted text-sm text-muted-foreground">
          暂未生成图片，可沿用要求重新提交。
        </div>
      ) : primary ? (
        <div className="grid gap-2 sm:grid-cols-2">
          <img
            src={assetURL(primary)}
            alt="原图主视角"
            className="max-h-64 w-full rounded-lg bg-muted object-contain"
          />
          <div className="grid min-h-40 place-items-center rounded-lg bg-muted/40 text-sm text-muted-foreground">
            成品将在这里显示
          </div>
        </div>
      ) : null}
      {(task.analysis.mustKeep?.length || task.analysis.defects?.length) ? (
        <div className="grid gap-2 text-xs leading-relaxed text-muted-foreground sm:grid-cols-2">
          {!!task.analysis.mustKeep?.length && (
            <p>
              <span className="font-medium text-foreground">保留细节：</span>
              {task.analysis.mustKeep.join('；')}
            </p>
          )}
          {!!task.analysis.defects?.length && (
            <p>
              <span className="font-medium text-foreground">清除瑕疵：</span>
              {task.analysis.defects.join('；')}
            </p>
          )}
        </div>
      ) : null}
      {task.resultAssetId && (
        <div className="space-y-2 rounded-lg bg-muted/40 p-3">
          <p className="text-sm font-medium">{overallLabels[task.check.status || 'needs_review']}</p>
          <p className="text-sm text-muted-foreground">
            {task.check.summary || '核对尚未完成，请对照原图确认产品与背景。'}
          </p>
          {task.check.items?.map((item) => (
            <div key={item.key} className="text-xs leading-relaxed">
              <span className="font-medium">
                {checkItemLabels[item.key] ?? item.key} · {checkLabels[item.status] || '待核对'}：
              </span>
              {item.detail}
            </div>
          ))}
          <p className="pt-1 text-xs text-muted-foreground">
            背景纯白由程序按边缘像素判定，产品贴边时可能误报；其余三项由模型辅助判断。上架前请人工确认。
          </p>
        </div>
      )}
      <div className="flex flex-wrap gap-2">
        {task.resultAssetId && (
          <Button
            variant="outline"
            disabled={download.isPending}
            onClick={() => download.mutate(task.resultAssetId!)}
          >
            <Download className="mr-2 size-4" />
            下载图片
          </Button>
        )}
        <Button variant="outline" disabled={isActive(task.status)} onClick={() => onReuse(task)}>
          <RotateCcw className="mr-2 size-4" />
          沿用要求重新生成
        </Button>
        {canPublish && (
          <Button variant="outline" onClick={() => setPublishOpen(true)}>
            <Star className="mr-2 size-4" />
            设为效果案例
          </Button>
        )}
      </div>
      {canPublish && <PublishDialog task={task} open={publishOpen} onOpenChange={setPublishOpen} />}
    </section>
  )
}
