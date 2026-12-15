import { useState, useEffect, useCallback, useRef } from 'react'
import { Button } from '@/components/ui/button'
import { X, ChevronLeft, ChevronRight, ZoomIn, ZoomOut, RotateCcw, Download } from 'lucide-react'

interface ImageLightboxProps {
  images: string[]
  index: number
  onIndexChange: (i: number) => void
  onClose: () => void
  onDownload?: (url: string) => void
}

/** 全屏看图：左右切换(按钮/方向键)、滚轮缩放、拖动平移、计数、下载。 */
export const ImageLightbox = ({ images, index, onIndexChange, onClose, onDownload }: ImageLightboxProps) => {
  const overlayRef = useRef<HTMLDivElement>(null)
  const dragRef = useRef<{ x: number; y: number; px: number; py: number } | null>(null)
  const [scale, setScale] = useState(1)
  const [pos, setPos] = useState({ x: 0, y: 0 })
  const url = images[index]

  const reset = useCallback(() => {
    setScale(1)
    setPos({ x: 0, y: 0 })
  }, [])

  // 切图时复位缩放/平移
  useEffect(() => {
    reset()
  }, [index, reset])

  const prev = useCallback(
    () => onIndexChange((index - 1 + images.length) % images.length),
    [index, images.length, onIndexChange],
  )
  const next = useCallback(() => onIndexChange((index + 1) % images.length), [index, images.length, onIndexChange])

  // 键盘：Esc 关闭，←/→ 切换
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
      else if (e.key === 'ArrowLeft') prev()
      else if (e.key === 'ArrowRight') next()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose, prev, next])

  // 滚轮缩放（非 passive 才能 preventDefault 阻止页面滚动）
  useEffect(() => {
    const el = overlayRef.current
    if (!el) return
    const handler = (e: WheelEvent) => {
      e.preventDefault()
      const factor = e.deltaY < 0 ? 1.15 : 1 / 1.15
      setScale((s) => Math.min(8, Math.max(1, s * factor)))
    }
    el.addEventListener('wheel', handler, { passive: false })
    return () => el.removeEventListener('wheel', handler)
  }, [])

  const onPointerDown = (e: React.PointerEvent) => {
    if (scale <= 1) return
    dragRef.current = { x: e.clientX, y: e.clientY, px: pos.x, py: pos.y }
    e.currentTarget.setPointerCapture(e.pointerId)
  }
  const onPointerMove = (e: React.PointerEvent) => {
    if (!dragRef.current) return
    setPos({ x: dragRef.current.px + (e.clientX - dragRef.current.x), y: dragRef.current.py + (e.clientY - dragRef.current.y) })
  }
  const onPointerUp = () => {
    dragRef.current = null
  }

  if (!url) return null
  return (
    <div ref={overlayRef} className="fixed inset-0 z-50 flex items-center justify-center bg-black/90" onClick={onClose}>
      <div className="absolute right-4 top-4 z-10 flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
        {images.length > 1 && <span className="mr-2 text-xs text-white/70 tabular-nums">{index + 1} / {images.length}</span>}
        <Button variant="secondary" size="icon" className="h-8 w-8" title="放大" onClick={() => setScale((s) => Math.min(8, s * 1.3))}>
          <ZoomIn className="h-4 w-4" />
        </Button>
        <Button variant="secondary" size="icon" className="h-8 w-8" title="缩小" onClick={() => setScale((s) => Math.max(1, s / 1.3))}>
          <ZoomOut className="h-4 w-4" />
        </Button>
        <Button variant="secondary" size="icon" className="h-8 w-8" title="复位" onClick={reset}>
          <RotateCcw className="h-4 w-4" />
        </Button>
        {onDownload && (
          <Button variant="secondary" size="icon" className="h-8 w-8" title="下载" onClick={() => onDownload(url)}>
            <Download className="h-4 w-4" />
          </Button>
        )}
        <Button variant="secondary" size="icon" className="h-8 w-8" title="关闭" onClick={onClose}>
          <X className="h-4 w-4" />
        </Button>
      </div>

      {images.length > 1 && (
        <>
          <Button
            variant="secondary"
            size="icon"
            className="absolute left-4 top-1/2 z-10 h-10 w-10 -translate-y-1/2 rounded-full"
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
            className="absolute right-4 top-1/2 z-10 h-10 w-10 -translate-y-1/2 rounded-full"
            onClick={(e) => {
              e.stopPropagation()
              next()
            }}
          >
            <ChevronRight className="h-5 w-5" />
          </Button>
        </>
      )}

      <img
        src={url}
        alt="预览"
        draggable={false}
        crossOrigin="anonymous"
        referrerPolicy="no-referrer"
        onClick={(e) => e.stopPropagation()}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        className="max-h-[92vh] max-w-[92vw] select-none object-contain"
        style={{
          transform: `translate(${pos.x}px, ${pos.y}px) scale(${scale})`,
          cursor: scale > 1 ? 'grab' : 'default',
          transition: dragRef.current ? 'none' : 'transform 0.12s ease-out',
        }}
      />
    </div>
  )
}
