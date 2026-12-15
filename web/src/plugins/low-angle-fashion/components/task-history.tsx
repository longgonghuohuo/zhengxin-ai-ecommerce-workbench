import { AuthImage } from './auth-image'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { errorText, useLowAngleTasks } from '../hooks'
import { statusLabels } from './task-status'

export function TaskHistory({
  page,
  onPage,
  selected,
  onSelect,
}: {
  page: number
  onPage: (page: number) => void
  selected: number | null
  onSelect: (id: number) => void
}) {
  const q = useLowAngleTasks(page)
  return (
    <section className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="font-semibold">生成记录</h2>
        <span className="text-xs text-muted-foreground">仅显示当前账号的记录 · 左原图右成品</span>
      </div>
      {q.isLoading ? (
        <Skeleton className="h-28 w-full" />
      ) : q.isError ? (
        <div role="alert" className="text-sm">
          {errorText(q.error)}
          <Button variant="ghost" onClick={() => void q.refetch()}>
            重试
          </Button>
        </div>
      ) : !q.data?.list.length ? (
        <p className="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
          还没有生成记录，上传商品图开始制作。
        </p>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {q.data.list.map((t) => {
            const primary = t.input.assetIds?.[0]
            return (
              <button
                type="button"
                key={t.ID}
                onClick={() => onSelect(t.ID)}
                className={`flex items-center gap-3 rounded-xl border p-3 text-left transition-colors hover:bg-muted/60 ${selected === t.ID ? 'bg-muted' : 'bg-card'}`}
              >
                <div className="flex shrink-0 gap-1">
                  <div className="grid size-14 place-items-center overflow-hidden rounded-md bg-muted">
                    {primary ? (
                      <AuthImage
                        assetId={primary}
                        alt="原图"
                        className="size-full object-contain"
                      />
                    ) : (
                      <span className="text-xs text-muted-foreground">#{t.ID}</span>
                    )}
                  </div>
                  <div className="grid size-14 place-items-center overflow-hidden rounded-md border bg-white">
                    {t.resultAssetId ? (
                      <AuthImage
                        assetId={t.resultAssetId}
                        alt="成品"
                        className="size-full object-contain"
                      />
                    ) : (
                      <span className="text-[10px] text-muted-foreground">待生成</span>
                    )}
                  </div>
                </div>
                <span className="min-w-0">
                  <span className="block truncate text-sm font-medium">
                    {t.analysis.product || `低角度广告图 #${t.ID}`}
                  </span>
                  <span className="mt-1 block text-xs text-muted-foreground">
                    {statusLabels[t.status]}
                    {t.showcaseId ? ' · 效果案例' : ''}
                  </span>
                  <span className="mt-1 block text-xs text-muted-foreground">
                    {new Date(t.CreatedAt).toLocaleDateString()}
                  </span>
                </span>
              </button>
            )
          })}
        </div>
      )}
      {!!q.data?.total && q.data.total > 12 && (
        <div className="flex items-center justify-end gap-3">
          <Button size="sm" variant="outline" disabled={page <= 1} onClick={() => onPage(page - 1)}>
            上一页
          </Button>
          <span className="text-sm">
            {page} / {Math.ceil(q.data.total / 12)}
          </span>
          <Button
            size="sm"
            variant="outline"
            disabled={page * 12 >= q.data.total}
            onClick={() => onPage(page + 1)}
          >
            下一页
          </Button>
        </div>
      )}
    </section>
  )
}
