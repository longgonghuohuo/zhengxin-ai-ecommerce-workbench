import type { ReactNode } from 'react'
import { useEffect } from 'react'
import { Skeleton } from '@/components/ui/skeleton'
import { BeforeAfterCompare } from '@/components/common/before-after-compare'
import { showcaseAssetURL } from '../api'
import { useShowcases } from '../hooks'

interface ShowcaseGalleryProps {
  pluginKey: string
  title?: string
  description?: string
  /** 没有案例时展示的说明（不要放假成图） */
  emptyHint?: ReactNode
  categoryLabel?: (value: string) => string
}

/**
 * 场景插件页面顶部的「效果案例」区。
 * 读取失败（多为角色未授权案例库 GET）时整块隐藏并 console.warn，不打断主流程。
 */
export function ShowcaseGallery({
  pluginKey,
  title = '效果案例',
  description = '真实任务的原图与成品对比，拖动分界线查看。',
  emptyHint,
  categoryLabel = (v) => v,
}: ShowcaseGalleryProps) {
  const query = useShowcases(pluginKey)
  useEffect(() => {
    if (query.isError) console.warn('[visual-showcase] gallery hidden:', pluginKey, query.error)
  }, [query.isError, query.error, pluginKey])
  if (query.isError) return null
  return (
    <section className="space-y-3" aria-label={title}>
      <div>
        <h2 className="font-semibold">{title}</h2>
        <p className="text-xs text-muted-foreground">{description}</p>
      </div>
      {query.isLoading ? (
        <Skeleton className="h-56 w-full rounded-xl" />
      ) : !query.data?.length ? (
        <div className="rounded-xl border border-dashed bg-muted/20 p-5 text-sm text-muted-foreground">
          {emptyHint ?? '还没有效果案例。生成满意的结果后，可由管理员设为案例展示在这里。'}
        </div>
      ) : (
        <div className="flex gap-4 overflow-x-auto pb-2">
          {query.data.map((item) => (
            <article
              key={item.ID}
              className="w-64 shrink-0 space-y-2 rounded-xl border bg-card p-3 sm:w-72"
            >
              <BeforeAfterCompare
                before={showcaseAssetURL(item.ID, 'before')}
                after={showcaseAssetURL(item.ID, 'after')}
                alt={item.title}
                showModes={false}
              />
              <div className="min-w-0">
                <p className="truncate text-sm font-medium">{item.title}</p>
                {item.category && (
                  <p className="text-xs text-muted-foreground">{categoryLabel(item.category)}</p>
                )}
              </div>
            </article>
          ))}
        </div>
      )}
    </section>
  )
}
