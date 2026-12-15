import { statusLabels } from './task-status'
import { Download, ImageIcon, LoaderCircle, RotateCcw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { assetURL } from '../api'
import { errorText, isActive, useDownloadSKU, useSKUTask } from '../hooks'
import type { SKUTask } from '../types'
const checkLabels: Record<string, string> = {
  passed: '自动核对通过',
  needs_review: '待人工核对',
  failed: '发现不一致',
}
const itemLabels: Record<string, string> = {
  composition: '数量与组成',
  appearance: '外观与包装',
  text: '画面文字',
  specification: '规格依据',
}
export function TaskResult({
  id,
  onReuse,
}: {
  id: number | null
  onReuse: (task: SKUTask) => void
}) {
  const query = useSKUTask(id)
  const download = useDownloadSKU()
  const task = query.data
  if (!id)
    return (
      <div className="flex min-h-96 flex-col items-center justify-center gap-4 rounded-xl border border-dashed bg-muted/20 px-6 text-center">
        <ImageIcon className="size-10 text-muted-foreground" />
        <h2 className="text-lg font-semibold">让每一个规格，一眼看清</h2>
        <p className="max-w-sm text-sm leading-relaxed text-muted-foreground">
          上传产品图，补充可选要求。自动规划构图、生成一张 SKU 图，并核对商品组成。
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
  return (
    <section className="space-y-4 rounded-xl border bg-card p-4 sm:p-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-semibold">
            {task.input.name || task.plan.title || `SKU 图 #${task.ID}`}
          </h2>
          <p className="mt-1 text-xs text-muted-foreground">
            {new Date(task.CreatedAt).toLocaleString()} · {task.input.aspectRatio}
          </p>
        </div>
        <Badge variant="secondary">{statusLabels[task.status]}</Badge>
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
      {task.resultAssetId ? (
        <a
          href={assetURL(task.resultAssetId)}
          target="_blank"
          rel="noreferrer"
          aria-label="打开 SKU 原图"
        >
          <img
            src={assetURL(task.resultAssetId)}
            alt={task.input.name || '生成的 SKU 图'}
            className="max-h-[65dvh] w-full rounded-lg bg-muted object-contain"
          />
        </a>
      ) : !isActive(task.status) ? (
        <div className="grid min-h-64 place-items-center rounded-lg bg-muted text-sm text-muted-foreground">
          暂未生成图片，可沿用要求重新提交。
        </div>
      ) : (
        <div className="grid min-h-64 place-items-center rounded-lg bg-muted/40 text-sm text-muted-foreground">
          结果将在这里显示
        </div>
      )}
      {task.plan.summary && (
        <p className="text-sm leading-relaxed text-muted-foreground">{task.plan.summary}</p>
      )}
      {task.resultAssetId && (
        <div className="space-y-2 rounded-lg bg-muted/40 p-3">
          <p className="text-sm font-medium">{checkLabels[task.check.status || 'needs_review']}</p>
          <p className="text-sm text-muted-foreground">
            {task.check.summary || '核对尚未完成，请对照原图确认商品与规格。'}
          </p>
          {task.check.items?.map((item) => (
            <div key={item.key} className="text-xs leading-relaxed">
              <span className="font-medium">
                {itemLabels[item.key]} · {checkLabels[item.status] || '待核对'}：
              </span>
              {item.detail}
            </div>
          ))}
          <p className="pt-1 text-xs text-muted-foreground">
            自动核对仅供辅助，上架前请确认数量、规格、Logo 与原品一致。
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
      </div>
    </section>
  )
}
