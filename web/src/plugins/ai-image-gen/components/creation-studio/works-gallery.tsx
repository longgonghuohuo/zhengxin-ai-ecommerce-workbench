import { useEffect, useMemo, useState } from 'react'
import {
  AlertTriangle,
  Check,
  ChevronDown,
  Download,
  Film,
  ImageOff,
  ListChecks,
  Loader2,
  Search,
  Trash2,
  X,
} from 'lucide-react'

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { cn } from '@/lib/utils'

import { useAiImages, useDeleteAiImage } from '../../hooks/use-ai-image'
import { useAiVideos, useDeleteAiVideo } from '../../hooks/use-ai-video'
import { canDeleteAiImage, getAiImageDeleteBlockedMessage } from '../../lib/ai-image-billing'
import type { AiImageResponse, AiVideoResponse } from '../../types'
import { SubjectLibraryPanel } from '../subject-library-panel'
import { WorksLightbox, type WorksLightboxItem } from './works-lightbox'

type TopTab = 'history' | 'subject'
type MediaTab = 'image' | 'video'
type StatusFilter = 'all' | 'completed' | 'processing' | 'failed'
type TimeRange = 'all' | 'today' | '7d' | '30d'
type SortOrder = 'newest' | 'oldest'
type DeleteTarget = { type: 'image' | 'video'; id: number } | null

const TOP_TABS: { value: TopTab; label: string }[] = [
  { value: 'history', label: '生成历史' },
  { value: 'subject', label: '主体' },
]

const TABS: { value: MediaTab; label: string }[] = [
  { value: 'image', label: '图片' },
  { value: 'video', label: '视频' },
]

const STATUS_FILTERS: { value: StatusFilter; label: string }[] = [
  { value: 'all', label: '全部' },
  { value: 'completed', label: '已完成' },
  { value: 'processing', label: '生成中' },
  { value: 'failed', label: '失败' },
]

const TIME_RANGES: { value: TimeRange; label: string }[] = [
  { value: 'all', label: '全部时间' },
  { value: 'today', label: '今天' },
  { value: '7d', label: '近 7 天' },
  { value: '30d', label: '近 30 天' },
]

const SORT_ORDERS: { value: SortOrder; label: string }[] = [
  { value: 'newest', label: '最新优先' },
  { value: 'oldest', label: '最早优先' },
]

const matchStatus = (status: string, filter: StatusFilter) => {
  if (filter === 'all') return true
  if (filter === 'completed') return status === 'completed'
  if (filter === 'failed') return status === 'failed'
  return status === 'pending' || status === 'processing'
}

// 时间范围过滤：按 CreatedAt 判断是否落在选定区间内
const withinRange = (iso: string | undefined, range: TimeRange) => {
  if (range === 'all') return true
  if (!iso) return false
  const t = new Date(iso).getTime()
  if (Number.isNaN(t)) return false
  const now = Date.now()
  const DAY = 86400000
  if (range === 'today') {
    const d = new Date()
    d.setHours(0, 0, 0, 0)
    return t >= d.getTime()
  }
  if (range === '7d') return t >= now - 7 * DAY
  return t >= now - 30 * DAY
}

const downloadFile = (url: string, ext: 'image' | 'video') => {
  const link = document.createElement('a')
  link.href = url
  const suffix = ext === 'video' ? 'mp4' : 'png'
  link.download = `ai-${ext}-${Date.now()}.${suffix}`
  link.target = '_blank'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

// 日期标题：同年只显示「M月D日」，跨年补「YYYY年」(对齐即梦生成历史按日期分组)
const formatDateLabel = (iso?: string) => {
  if (!iso) return '未知日期'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '未知日期'
  const label = `${d.getMonth() + 1}月${d.getDate()}日`
  return d.getFullYear() === new Date().getFullYear() ? label : `${d.getFullYear()}年${label}`
}

// 按「自然日」把作品分组；组按日期排序(newest/oldest)，组内保持传入顺序。
const groupByDate = <T extends { CreatedAt?: string }>(
  items: T[],
  order: SortOrder,
): { key: string; label: string; items: T[] }[] => {
  const map = new Map<string, { label: string; ts: number; items: T[] }>()
  for (const it of items) {
    const d = it.CreatedAt ? new Date(it.CreatedAt) : null
    const valid = d && !Number.isNaN(d.getTime())
    const day = valid ? new Date(d.getFullYear(), d.getMonth(), d.getDate()) : null
    const key = day ? String(day.getTime()) : 'unknown'
    if (!map.has(key)) {
      map.set(key, { label: formatDateLabel(it.CreatedAt), ts: day ? day.getTime() : 0, items: [] })
    }
    map.get(key)!.items.push(it)
  }
  return [...map.entries()]
    .sort((a, b) => (order === 'newest' ? b[1].ts - a[1].ts : a[1].ts - b[1].ts))
    .map(([key, g]) => ({ key, label: g.label, items: g.items }))
}

/** 顶部工具条的下拉筛选（筛选/时间/排序）——触发器固定显示分类名(严格对齐即梦)，选中项在菜单里高亮 */
const FilterDropdown = <T extends string>({
  label,
  value,
  options,
  onChange,
}: {
  label: string
  value: T
  options: { value: T; label: string }[]
  onChange: (v: T) => void
}) => {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <button
          type="button"
          className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-sm text-muted-foreground transition-colors hover:text-foreground"
        >
          {label}
          <ChevronDown className="h-3.5 w-3.5 opacity-60" />
        </button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="min-w-[8rem]">
        {options.map((o) => (
          <DropdownMenuItem
            key={o.value}
            onSelect={() => onChange(o.value)}
            className={cn(o.value === value && 'font-medium text-primary')}
          >
            {o.label}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

/**
 * 资产（作品库）：一比一对标即梦「生成历史」。
 * 顶部两行：① 生成历史 / 主体 tab + 搜索图标 + 批量操作；② 图片/视频 | 筛选/时间/排序。
 * 内容按日期分组，缩略图固定方形流式排列；批量操作可多选下载/删除。
 */
export const WorksGallery = () => {
  const [topTab, setTopTab] = useState<TopTab>('history')
  const [tab, setTab] = useState<MediaTab>('image')
  const [status, setStatus] = useState<StatusFilter>('all')
  const [timeRange, setTimeRange] = useState<TimeRange>('all')
  const [sortOrder, setSortOrder] = useState<SortOrder>('newest')
  const [searchOpen, setSearchOpen] = useState(false)
  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [lightboxIndex, setLightboxIndex] = useState<number | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<DeleteTarget>(null)
  // 批量操作：选择模式 + 已选 ID 集合（按当前媒体 tab 生效）
  const [selectMode, setSelectMode] = useState(false)
  const [selected, setSelected] = useState<Set<number>>(new Set())
  const [batchDeleteOpen, setBatchDeleteOpen] = useState(false)

  // 搜索防抖：输入停顿 350ms 才真正查询
  useEffect(() => {
    const t = setTimeout(() => setKeyword(keywordInput.trim()), 350)
    return () => clearTimeout(t)
  }, [keywordInput])

  const { data: imageData, isLoading: imageLoading } = useAiImages({ page: 1, pageSize: 60, keyword: keyword || undefined })
  const { data: videoData, isLoading: videoLoading } = useAiVideos({ page: 1, pageSize: 60, keyword: keyword || undefined })

  const deleteImage = useDeleteAiImage()
  const deleteVideo = useDeleteAiVideo()

  const images = useMemo(
    () =>
      (imageData?.list ?? []).filter(
        (i) => matchStatus(i.status, status) && withinRange(i.CreatedAt, timeRange),
      ),
    [imageData, status, timeRange],
  )
  const videos = useMemo(
    () =>
      (videoData?.list ?? []).filter(
        (v) => matchStatus(v.status, status) && withinRange(v.CreatedAt, timeRange),
      ),
    [videoData, status, timeRange],
  )

  const isLoading = tab === 'image' ? imageLoading : videoLoading
  const isEmpty = tab === 'image' ? images.length === 0 : videos.length === 0

  // 灯箱条目：仅图片/视频，已完成、有 URL 的作品可进大图预览
  const lightboxItems = useMemo<WorksLightboxItem[]>(() => {
    if (tab === 'image') {
      return images
        .filter((i) => i.status === 'completed' && i.resultImageList?.[0])
        .map((i) => ({
          id: i.ID,
          type: 'image' as const,
          url: i.resultImageList![0],
          prompt: i.prompt,
          model: i.model,
          aspectRatio: i.aspectRatio,
          createdAt: i.CreatedAt,
        }))
    }
    if (tab === 'video') {
      return videos
        .filter((v) => v.status === 'completed' && v.resultVideoList?.[0])
        .map((v) => ({
          id: v.ID,
          type: 'video' as const,
          url: v.resultVideoList[0],
          prompt: v.prompt,
          model: v.model,
          aspectRatio: v.aspectRatio,
          createdAt: v.CreatedAt,
          durationSec: v.durationSec,
        }))
    }
    return []
  }, [tab, images, videos])

  // 切 tab / 筛选 / 搜索时关掉未匹配的灯箱、退出选择态
  useEffect(() => {
    setLightboxIndex(null)
    setSelected(new Set())
  }, [tab, topTab, status, timeRange, keyword])

  const openLightbox = (id: number) => {
    const idx = lightboxItems.findIndex((it) => it.id === id)
    if (idx >= 0) setLightboxIndex(idx)
  }

  const toggleSelect = (id: number) =>
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })

  const handleConfirmDelete = () => {
    if (!deleteTarget) return
    if (deleteTarget.type === 'image') {
      const image = images.find((item) => item.ID === deleteTarget.id)
      if (!image || !canDeleteAiImage(image)) {
        setDeleteTarget(null)
        return
      }
      deleteImage.mutate(deleteTarget.id)
    } else {
      deleteVideo.mutate(deleteTarget.id)
    }
    setDeleteTarget(null)
  }

  // 批量：当前 tab 下所有可选（已完成）项的 ID
  const selectableIds = useMemo(() => {
    if (tab === 'image') return images.filter((i) => i.status === 'completed').map((i) => i.ID)
    if (tab === 'video') return videos.filter((v) => v.status === 'completed').map((v) => v.ID)
    return []
  }, [tab, images, videos])

  const allSelected = selectableIds.length > 0 && selectableIds.every((id) => selected.has(id))
  const selectedBlockedImage = tab === 'image'
    ? images.find((image) => selected.has(image.ID) && !canDeleteAiImage(image))
    : undefined

  const handleBatchDownload = () => {
    const urlOf = (id: number) =>
      tab === 'image'
        ? images.find((i) => i.ID === id)?.resultImageList?.[0]
        : videos.find((v) => v.ID === id)?.resultVideoList?.[0]
    ;[...selected].forEach((id, idx) => {
      const url = urlOf(id)
      if (url) setTimeout(() => downloadFile(url, tab === 'image' ? 'image' : 'video'), idx * 300)
    })
  }

  const handleBatchDelete = () => {
    if (selectedBlockedImage) return
    ;[...selected].forEach((id) => {
      if (tab === 'image') deleteImage.mutate(id)
      else deleteVideo.mutate(id)
    })
    setSelected(new Set())
    setBatchDeleteOpen(false)
    setSelectMode(false)
  }

  const imageGroups = useMemo(() => groupByDate(images, sortOrder), [images, sortOrder])
  const videoGroups = useMemo(() => groupByDate(videos, sortOrder), [videos, sortOrder])

  return (
    <div className="flex h-full min-h-0 w-full flex-col">
      {/* Row 1：生成历史 / 主体 tab（左） + 搜索图标 + 批量操作（右） —— 对齐即梦 */}
      <div className="flex shrink-0 items-center gap-4 px-4 pt-3">
        <div className="flex items-center gap-5">
          {TOP_TABS.map((t) => (
            <button
              key={t.value}
              type="button"
              onClick={() => setTopTab(t.value)}
              className={cn(
                'text-lg transition-colors',
                topTab === t.value
                  ? 'font-bold text-foreground'
                  : 'font-medium text-muted-foreground hover:text-foreground',
              )}
            >
              {t.label}
            </button>
          ))}
        </div>

        {topTab === 'history' && (
          <div className="ml-auto flex items-center gap-2">
            {searchOpen ? (
              <div className="relative w-44 sm:w-56">
                <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
                <Input
                  autoFocus
                  value={keywordInput}
                  onChange={(e) => setKeywordInput(e.target.value)}
                  onBlur={() => !keywordInput && setSearchOpen(false)}
                  placeholder="搜索提示词"
                  className="h-8 pl-8 pr-7 text-sm"
                />
                {keywordInput && (
                  <button
                    type="button"
                    onClick={() => {
                      setKeywordInput('')
                      setSearchOpen(false)
                    }}
                    className="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                  >
                    <X className="h-3.5 w-3.5" />
                  </button>
                )}
              </div>
            ) : (
              <button
                type="button"
                title="搜索"
                onClick={() => setSearchOpen(true)}
                className="rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
              >
                <Search className="h-4 w-4" />
              </button>
            )}

            {selectMode ? (
              <div className="flex items-center gap-2 text-sm">
                <span className="text-muted-foreground">已选 {selected.size}</span>
                <button
                  type="button"
                  onClick={() =>
                    setSelected(allSelected ? new Set() : new Set(selectableIds))
                  }
                  className="rounded-md px-2 py-1 text-foreground transition-colors hover:bg-muted"
                >
                  {allSelected ? '取消全选' : '全选'}
                </button>
                <button
                  type="button"
                  disabled={selected.size === 0}
                  onClick={handleBatchDownload}
                  className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-foreground transition-colors hover:bg-muted disabled:opacity-40"
                >
                  <Download className="h-3.5 w-3.5" />
                  下载
                </button>
                <button
                  type="button"
                  disabled={selected.size === 0 || !!selectedBlockedImage}
                  onClick={() => setBatchDeleteOpen(true)}
                  className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-destructive transition-colors hover:bg-destructive/10 disabled:opacity-40"
                  title={selectedBlockedImage ? getAiImageDeleteBlockedMessage(selectedBlockedImage) : '删除选中作品'}
                >
                  <Trash2 className="h-3.5 w-3.5" />
                  删除
                </button>
                <button
                  type="button"
                  onClick={() => {
                    setSelectMode(false)
                    setSelected(new Set())
                  }}
                  className="rounded-md px-2 py-1 text-muted-foreground transition-colors hover:bg-muted"
                >
                  取消
                </button>
              </div>
            ) : (
              <button
                type="button"
                onClick={() => setSelectMode(true)}
                className="inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="批量操作"
              >
                <ListChecks className="h-4 w-4" />
                批量操作
              </button>
            )}
          </div>
        )}
      </div>

      {topTab === 'subject' ? (
        <div className="mt-2 min-h-0 flex-1 overflow-y-auto border-t">
          <SubjectLibraryPanel />
        </div>
      ) : (
        <>
          {/* Row 2：图片/视频 | 筛选/时间/排序 —— 对齐即梦 */}
          <div className="mt-2 flex shrink-0 flex-wrap items-center gap-3 border-b px-4 pb-2.5">
            <div className="flex items-center gap-1">
              {TABS.map((t) => (
                <button
                  key={t.value}
                  type="button"
                  onClick={() => setTab(t.value)}
                  className={cn(
                    'rounded-md px-3 py-1.5 text-sm transition-colors',
                    tab === t.value
                      ? 'bg-primary/10 font-medium text-primary'
                      : 'text-muted-foreground hover:bg-muted',
                  )}
                >
                  {t.label}
                </button>
              ))}
            </div>
            <div className="h-4 w-px bg-border" />
            <FilterDropdown label="筛选" value={status} options={STATUS_FILTERS} onChange={setStatus} />
            <FilterDropdown label="时间" value={timeRange} options={TIME_RANGES} onChange={setTimeRange} />
            <FilterDropdown label="排序" value={sortOrder} options={SORT_ORDERS} onChange={setSortOrder} />
          </div>

          {/* 内容区（按日期分组，固定方形缩略图流式排列） */}
          <div className="min-h-0 flex-1 overflow-y-auto p-4 md:p-6">
            {isLoading ? (
              <div className="flex flex-wrap gap-2.5">
                {Array.from({ length: 12 }).map((_, i) => (
                  <Skeleton key={i} className={cn('rounded-lg', tab === 'video' ? 'h-[124px] w-[220px]' : 'h-[150px] w-[150px]')} />
                ))}
              </div>
            ) : isEmpty ? (
              <EmptyState
                icon={tab}
                text={
                  keyword
                    ? `未找到与「${keyword}」相关的内容`
                    : `暂无${tab === 'image' ? '图片' : '视频'}作品，去「生成」创作你的第一件作品`
                }
              />
            ) : tab === 'image' ? (
              <div className="space-y-8">
                {imageGroups.map((g) => (
                  <section key={g.key}>
                    <h3 className="mb-3 text-2xl font-bold text-foreground">{g.label}</h3>
                    <div className="flex flex-wrap gap-2.5">
                      {g.items.map((img) => (
                        <ImageCard
                          key={img.ID}
                          img={img}
                          selectMode={selectMode}
                          selected={selected.has(img.ID)}
                          onToggleSelect={toggleSelect}
                          onOpen={openLightbox}
                          onDelete={(id) => setDeleteTarget({ type: 'image', id })}
                        />
                      ))}
                    </div>
                  </section>
                ))}
              </div>
            ) : (
              <div className="space-y-8">
                {videoGroups.map((g) => (
                  <section key={g.key}>
                    <h3 className="mb-3 text-2xl font-bold text-foreground">{g.label}</h3>
                    <div className="flex flex-wrap gap-2.5">
                      {g.items.map((v) => (
                        <VideoCard
                          key={v.ID}
                          video={v}
                          selectMode={selectMode}
                          selected={selected.has(v.ID)}
                          onToggleSelect={toggleSelect}
                          onOpen={openLightbox}
                          onDelete={(id) => setDeleteTarget({ type: 'video', id })}
                        />
                      ))}
                    </div>
                  </section>
                ))}
              </div>
            )}
          </div>
        </>
      )}

      {/* 大图灯箱 */}
      {lightboxIndex !== null && lightboxItems[lightboxIndex] && (
        <WorksLightbox
          items={lightboxItems}
          index={lightboxIndex}
          onIndexChange={setLightboxIndex}
          onClose={() => setLightboxIndex(null)}
          onDownload={(url) => downloadFile(url, tab === 'image' ? 'image' : 'video')}
        />
      )}

      {/* 单个删除确认 */}
      <AlertDialog open={!!deleteTarget} onOpenChange={(open) => !open && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除该{deleteTarget?.type === 'video' ? '视频' : '图片'}？</AlertDialogTitle>
            <AlertDialogDescription>删除后无法恢复，确认从作品库移除这件作品。</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={handleConfirmDelete}>删除</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* 批量删除确认 */}
      <AlertDialog open={batchDeleteOpen} onOpenChange={setBatchDeleteOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除选中的 {selected.size} 件作品？</AlertDialogTitle>
            <AlertDialogDescription>删除后无法恢复，确认批量从作品库移除。</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={handleBatchDelete}>删除</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

/** 空态 */
const EmptyState = ({ icon, text }: { icon: MediaTab; text: string }) => {
  const Icon = icon === 'image' ? ImageOff : Film
  return (
    <div className="flex h-full min-h-[50vh] flex-col items-center justify-center gap-3 text-center text-muted-foreground">
      <Icon className="h-10 w-10 text-muted-foreground/50" />
      <p className="text-sm">{text}</p>
    </div>
  )
}

/** 选择态勾选框（左上角） */
const SelectBox = ({ checked }: { checked: boolean }) => (
  <div
    className={cn(
      'absolute left-2 top-2 z-20 flex h-5 w-5 items-center justify-center rounded-md border-2 transition-colors',
      checked ? 'border-primary bg-primary text-primary-foreground' : 'border-white/80 bg-black/30',
    )}
  >
    {checked && <Check className="h-3.5 w-3.5" />}
  </div>
)

/** 悬浮操作层：下载 + 删除 */
const HoverActions = ({
  url,
  ext,
  onDelete,
  deleteDisabled = false,
  deleteTitle = '删除',
}: {
  url?: string
  ext: 'image' | 'video'
  onDelete: () => void
  deleteDisabled?: boolean
  deleteTitle?: string
}) => (
  <div className="absolute right-2 top-2 z-10 flex gap-1 opacity-0 transition-opacity group-hover:opacity-100">
    {url && (
      <button
        type="button"
        title="下载"
        onClick={(e) => {
          e.stopPropagation()
          downloadFile(url, ext)
        }}
        className="rounded-md bg-background/80 p-1.5 text-foreground shadow-sm backdrop-blur transition-colors hover:bg-background"
      >
        <Download className="h-3.5 w-3.5" />
      </button>
    )}
    <button
      type="button"
      title={deleteTitle}
      disabled={deleteDisabled}
      onClick={(e) => {
        e.stopPropagation()
        if (deleteDisabled) return
        onDelete()
      }}
      className="rounded-md bg-background/80 p-1.5 text-destructive shadow-sm backdrop-blur transition-colors hover:bg-destructive hover:text-destructive-foreground disabled:cursor-not-allowed disabled:text-muted-foreground disabled:hover:bg-background/80"
    >
      <Trash2 className="h-3.5 w-3.5" />
    </button>
  </div>
)

/** 提示词 + 模型 元信息小字条 */
const MetaLine = ({ prompt, model }: { prompt?: string; model?: string }) => (
  <div className="absolute inset-x-0 bottom-0 z-[5] bg-gradient-to-t from-black/70 via-black/30 to-transparent p-2 opacity-0 transition-opacity group-hover:opacity-100">
    <p className="line-clamp-1 text-xs text-white/95">{prompt || '无提示词'}</p>
    {model && <p className="mt-0.5 line-clamp-1 text-[10px] text-white/60">{model}</p>}
  </div>
)

const ImageCard = ({
  img,
  selectMode,
  selected,
  onToggleSelect,
  onOpen,
  onDelete,
}: {
  img: AiImageResponse
  selectMode: boolean
  selected: boolean
  onToggleSelect: (id: number) => void
  onOpen: (id: number) => void
  onDelete: (id: number) => void
}) => {
  const url = img.resultImageList?.[0]
  const done = img.status === 'completed' && !!url
  const failed = img.status === 'failed'
  const unknown = img.status === 'unknown'
  const deletable = canDeleteAiImage(img)
  const deleteTitle = deletable ? '删除' : getAiImageDeleteBlockedMessage(img)
  const handleClick = () => {
    if (selectMode) {
      if (done) onToggleSelect(img.ID)
    } else if (done) onOpen(img.ID)
  }
  return (
    <div
      className={cn(
        'group relative h-[150px] w-[150px] overflow-hidden rounded-lg border bg-muted/40',
        (done || selectMode) && 'cursor-pointer',
        selected && 'ring-2 ring-primary ring-offset-1',
      )}
      onClick={handleClick}
    >
      {done ? (
        <>
          <img src={url} alt={img.prompt} className="h-full w-full object-cover transition-transform group-hover:scale-[1.02]" loading="lazy" />
          {selectMode ? <SelectBox checked={selected} /> : (
            <>
              <MetaLine prompt={img.prompt} model={img.model} />
              <HoverActions
                url={url}
                ext="image"
                onDelete={() => onDelete(img.ID)}
                deleteDisabled={!deletable}
                deleteTitle={deleteTitle}
              />
            </>
          )}
        </>
      ) : unknown ? (
        <>
          <div className="flex h-full flex-col items-center justify-center gap-1 text-amber-700">
            <AlertTriangle className="h-5 w-5" />
            <span className="text-[10px]">结果未知，请勿重试</span>
          </div>
          {!selectMode && (
            <HoverActions
              ext="image"
              onDelete={() => onDelete(img.ID)}
              deleteDisabled={!deletable}
              deleteTitle={deleteTitle}
            />
          )}
        </>
      ) : failed ? (
        <>
          <div className="flex h-full flex-col items-center justify-center gap-1 text-destructive">
            <ImageOff className="h-5 w-5" />
            <span className="text-[10px]">生成失败</span>
          </div>
          {!selectMode && (
            <HoverActions
              ext="image"
              onDelete={() => onDelete(img.ID)}
              deleteDisabled={!deletable}
              deleteTitle={deleteTitle}
            />
          )}
        </>
      ) : (
        <div className="flex h-full flex-col items-center justify-center gap-1 text-muted-foreground">
          <Loader2 className="h-5 w-5 animate-spin" />
          <span className="text-[10px]">生成中…</span>
        </div>
      )}
    </div>
  )
}

const VideoCard = ({
  video,
  selectMode,
  selected,
  onToggleSelect,
  onOpen,
  onDelete,
}: {
  video: AiVideoResponse
  selectMode: boolean
  selected: boolean
  onToggleSelect: (id: number) => void
  onOpen: (id: number) => void
  onDelete: (id: number) => void
}) => {
  const url = video.resultVideoList?.[0]
  const done = video.status === 'completed' && !!url
  const failed = video.status === 'failed'
  const handleClick = () => {
    if (selectMode) {
      if (done) onToggleSelect(video.ID)
    } else if (done) onOpen(video.ID)
  }
  return (
    <div
      className={cn(
        'group relative flex h-[124px] w-[220px] items-center justify-center overflow-hidden rounded-lg border bg-black',
        (done || selectMode) && 'cursor-pointer',
        selected && 'ring-2 ring-primary ring-offset-1',
      )}
      onClick={handleClick}
    >
      {done ? (
        <>
          <video src={url} preload="metadata" muted className="pointer-events-none h-full w-full object-contain" />
          {selectMode ? <SelectBox checked={selected} /> : (
            <>
              <MetaLine prompt={video.prompt} model={video.model} />
              <HoverActions url={url} ext="video" onDelete={() => onDelete(video.ID)} />
            </>
          )}
        </>
      ) : failed ? (
        <>
          <div className="flex flex-col items-center gap-1 text-destructive">
            <Film className="h-5 w-5" />
            <span className="px-2 text-center text-[10px]">{video.errorMessage || '生成失败'}</span>
          </div>
          {!selectMode && <HoverActions ext="video" onDelete={() => onDelete(video.ID)} />}
        </>
      ) : (
        <div className="flex flex-col items-center gap-1 text-muted-foreground">
          <Loader2 className="h-5 w-5 animate-spin" />
          <span className="text-[10px]">生成中…</span>
        </div>
      )}
    </div>
  )
}
