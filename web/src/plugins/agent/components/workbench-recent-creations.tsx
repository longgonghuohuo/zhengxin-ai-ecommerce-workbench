import { useMemo } from 'react'
import { useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Play } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { getRecentAiImages, getRecentAiVideos, getRecentDhVideos } from '../api/workbench'
import type { ResolvedWorkbenchTool } from '../config/workbench-tools'
import type { RecentCreation } from '../types/workbench'

const STALE_TIME = 60 * 1000
/** 三来源合并后最多展示的条数 */
const MAX_ITEMS = 8

interface WorkbenchRecentCreationsProps {
  /** 已按「菜单权限 ∩ 组织未禁用」过滤后的工具集合：某来源对应工具卡不可见就不查该来源 */
  tools: ResolvedWorkbenchTool[]
}

/**
 * 工作台第四区块「最近生成」：AI 生成图 / AI 生成视频 / 数字人视频 三来源
 * 各自独立查询（失败静默忽略该来源），合并按创建时间倒序取前 8 个横排缩略图。
 * 三来源工具卡全不可见、或全部加载完为空 → 整个区块隐藏。
 */
export function WorkbenchRecentCreations({ tools }: WorkbenchRecentCreationsProps) {
  const navigate = useNavigate()
  const toolPathByKey = useMemo(
    () => new Map(tools.map((tool) => [tool.key, tool.resolvedPath])),
    [tools]
  )

  const imageEnabled = toolPathByKey.has('ai-image-gen')
  const videoEnabled = toolPathByKey.has('ai-video-gen')
  const dhEnabled = toolPathByKey.has('dh-video')

  const imageQuery = useQuery({
    queryKey: ['workbenchRecent', 'aiImages'],
    queryFn: () => getRecentAiImages(4),
    enabled: imageEnabled,
    staleTime: STALE_TIME,
    retry: false,
  })
  const videoQuery = useQuery({
    queryKey: ['workbenchRecent', 'aiVideos'],
    queryFn: () => getRecentAiVideos(4),
    enabled: videoEnabled,
    staleTime: STALE_TIME,
    retry: false,
  })
  const dhQuery = useQuery({
    queryKey: ['workbenchRecent', 'dhVideos'],
    queryFn: () => getRecentDhVideos(4),
    enabled: dhEnabled,
    staleTime: STALE_TIME,
    retry: false,
  })

  const items = useMemo<RecentCreation[]>(() => {
    const merged: RecentCreation[] = []
    for (const item of imageQuery.data?.list ?? []) {
      const url = item.resultImageList?.[0]
      if (!url) continue
      merged.push({
        key: `ai-image-${item.ID}`,
        kind: 'image',
        thumbUrl: url,
        createdAt: item.CreatedAt,
        toolKey: 'ai-image-gen',
      })
    }
    for (const item of videoQuery.data?.list ?? []) {
      const url = item.resultVideoList?.[0]
      if (!url) continue
      merged.push({
        key: `ai-video-${item.ID}`,
        kind: 'video',
        thumbUrl: item.firstFrameUrl || undefined,
        videoUrl: url,
        createdAt: item.CreatedAt,
        toolKey: 'ai-video-gen',
      })
    }
    for (const item of dhQuery.data?.list ?? []) {
      if (!item.videoUrl && !item.coverUrl) continue
      merged.push({
        key: `dh-video-${item.ID}`,
        kind: 'video',
        thumbUrl: item.coverUrl || undefined,
        videoUrl: item.videoUrl || undefined,
        createdAt: item.CreatedAt,
        toolKey: 'dh-video',
        title: item.title || undefined,
      })
    }
    return merged
      .sort((a, b) => Date.parse(b.createdAt) - Date.parse(a.createdAt))
      .slice(0, MAX_ITEMS)
  }, [imageQuery.data, videoQuery.data, dhQuery.data])

  // 三来源工具卡全不可见 → 整块不渲染
  if (!imageEnabled && !videoEnabled && !dhEnabled) return null

  const loading =
    (imageEnabled && imageQuery.isLoading) ||
    (videoEnabled && videoQuery.isLoading) ||
    (dhEnabled && dhQuery.isLoading)

  // 全部加载完且为空 → 区块隐藏（不放空插画）
  if (!loading && items.length === 0) return null

  return (
    <section>
      <div className="mb-3 flex items-baseline justify-between">
        <h2 className="text-sm font-medium text-foreground">最近生成</h2>
      </div>
      {items.length === 0 ? (
        <div className="flex gap-2">
          {[0, 1, 2, 3, 4, 5].map((i) => (
            <Skeleton key={i} className="size-20 shrink-0 rounded-lg" />
          ))}
        </div>
      ) : (
        <div className="flex gap-2 overflow-x-auto pb-1">
          {items.map((item) => (
            <button
              key={item.key}
              type="button"
              title={item.title}
              onClick={() => {
                const path = toolPathByKey.get(item.toolKey)
                if (path) navigate(path)
              }}
              className="relative size-20 shrink-0 overflow-hidden rounded-lg border bg-muted transition-opacity hover:opacity-80"
            >
              {item.thumbUrl ? (
                <img
                  src={item.thumbUrl}
                  alt={item.title ?? ''}
                  loading="lazy"
                  className="size-full object-cover"
                />
              ) : item.videoUrl ? (
                // 无封面的视频用 <video> 首帧兜底展示（不播放）
                <video
                  src={item.videoUrl}
                  muted
                  playsInline
                  preload="metadata"
                  className="pointer-events-none size-full object-cover"
                />
              ) : null}
              {item.kind === 'video' && (
                <span className="absolute right-1 bottom-1 flex size-5 items-center justify-center rounded-full bg-background/80">
                  <Play className="size-2.5 fill-current text-foreground" />
                </span>
              )}
            </button>
          ))}
        </div>
      )}
    </section>
  )
}
