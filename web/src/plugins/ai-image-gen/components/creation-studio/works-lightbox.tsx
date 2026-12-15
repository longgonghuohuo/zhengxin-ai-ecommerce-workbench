import { useCallback, useEffect } from 'react'
import { ChevronLeft, ChevronRight, Download, X } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

export interface WorksLightboxItem {
  id: number
  type: 'image' | 'video'
  url: string
  prompt?: string
  model?: string
  aspectRatio?: string
  createdAt?: string
  durationSec?: number
}

interface WorksLightboxProps {
  items: WorksLightboxItem[]
  index: number
  onIndexChange: (i: number) => void
  onClose: () => void
  onDownload: (url: string) => void
}

const formatTime = (value?: string) => {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

/**
 * 资产大图预览灯箱：图片 / 视频统一预览，右侧展示提示词、模型、比例、时间等元信息，
 * 支持左右切换（按钮 / 方向键）、下载、Esc 关闭。对标即梦资产库大图预览。
 */
export const WorksLightbox = ({ items, index, onIndexChange, onClose, onDownload }: WorksLightboxProps) => {
  const current = items[index]

  const prev = useCallback(
    () => onIndexChange((index - 1 + items.length) % items.length),
    [index, items.length, onIndexChange],
  )
  const next = useCallback(() => onIndexChange((index + 1) % items.length), [index, items.length, onIndexChange])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
      else if (e.key === 'ArrowLeft') prev()
      else if (e.key === 'ArrowRight') next()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose, prev, next])

  if (!current) return null

  return (
    <div className="fixed inset-0 z-50 flex flex-col bg-black/95 md:flex-row" onClick={onClose}>
      {/* 顶部工具条 */}
      <div className="absolute right-3 top-3 z-20 flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
        {items.length > 1 && (
          <span className="mr-2 text-xs text-white/60 tabular-nums">
            {index + 1} / {items.length}
          </span>
        )}
        <Button variant="secondary" size="icon" className="h-8 w-8" title="下载" onClick={() => onDownload(current.url)}>
          <Download className="h-4 w-4" />
        </Button>
        <Button variant="secondary" size="icon" className="h-8 w-8" title="关闭" onClick={onClose}>
          <X className="h-4 w-4" />
        </Button>
      </div>

      {/* 媒体区域 */}
      <div className="relative flex min-h-0 flex-1 items-center justify-center p-4 md:p-10">
        {items.length > 1 && (
          <>
            <Button
              variant="secondary"
              size="icon"
              className="absolute left-3 top-1/2 z-10 h-10 w-10 -translate-y-1/2 rounded-full"
              onClick={(e) => {
                e.stopPropagation()
                prev()
              }}
            >
              <ChevronLeft className="h-5 w-5" />
            </Button>
            <Button
              variant="secondary"
              size="icon"
              className="absolute right-3 top-1/2 z-10 h-10 w-10 -translate-y-1/2 rounded-full md:right-3"
              onClick={(e) => {
                e.stopPropagation()
                next()
              }}
            >
              <ChevronRight className="h-5 w-5" />
            </Button>
          </>
        )}

        {current.type === 'image' ? (
          <img
            key={current.id}
            src={current.url}
            alt={current.prompt || '预览'}
            draggable={false}
            referrerPolicy="no-referrer"
            onClick={(e) => e.stopPropagation()}
            className="max-h-full max-w-full select-none rounded-lg object-contain shadow-2xl"
          />
        ) : (
          <video
            key={current.id}
            src={current.url}
            controls
            autoPlay
            onClick={(e) => e.stopPropagation()}
            className="max-h-full max-w-full rounded-lg object-contain shadow-2xl"
          />
        )}
      </div>

      {/* 元信息面板 */}
      <div
        className="shrink-0 space-y-4 overflow-y-auto border-t border-white/10 bg-neutral-950/80 p-4 text-sm text-white/80 md:w-80 md:border-l md:border-t-0 md:p-5"
        onClick={(e) => e.stopPropagation()}
      >
        <div>
          <p className="mb-1.5 text-xs font-medium text-white/40">提示词</p>
          <p className="whitespace-pre-wrap break-words leading-relaxed text-white/90">
            {current.prompt || '无提示词'}
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
          {current.model && (
            <Badge variant="secondary" className="bg-white/10 text-white/80 hover:bg-white/10">
              {current.model}
            </Badge>
          )}
          {current.aspectRatio && (
            <Badge variant="secondary" className="bg-white/10 text-white/80 hover:bg-white/10">
              {current.aspectRatio}
            </Badge>
          )}
          {current.type === 'video' && current.durationSec ? (
            <Badge variant="secondary" className="bg-white/10 text-white/80 hover:bg-white/10">
              {current.durationSec}s
            </Badge>
          ) : null}
        </div>

        {current.createdAt && (
          <div>
            <p className="mb-1 text-xs font-medium text-white/40">创建时间</p>
            <p className="text-white/70 tabular-nums">{formatTime(current.createdAt)}</p>
          </div>
        )}

        <Button variant="secondary" className="w-full gap-2" onClick={() => onDownload(current.url)}>
          <Download className="h-4 w-4" />
          下载
        </Button>
      </div>
    </div>
  )
}
