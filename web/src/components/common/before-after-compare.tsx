import { useCallback, useId, useRef, useState } from 'react'
import type { KeyboardEvent, PointerEvent } from 'react'
import { cn } from '@/lib/utils'
import { clampPosition, positionFromPointer } from './compare-position'

export type CompareMode = 'compare' | 'before' | 'after'

interface BeforeAfterCompareProps {
  before: string
  after: string
  beforeLabel?: string
  afterLabel?: string
  alt?: string
  className?: string
  /** 初始分界线位置（0–100，表示「前图」可见的百分比） */
  defaultPosition?: number
  /** 是否显示「原图 / 对比 / 成品」切换按钮 */
  showModes?: boolean
}

/**
 * 前后对比：两图同框，前图用 clip-path 只露出分界线左侧。
 * 纯 CSS + 指针事件，不依赖第三方库；键盘左右键可移动分界线。
 */
export function BeforeAfterCompare({
  before,
  after,
  beforeLabel = '原图',
  afterLabel = '成品',
  alt = '前后对比',
  className,
  defaultPosition = 50,
  showModes = true,
}: BeforeAfterCompareProps) {
  const [position, setPosition] = useState(() => clampPosition(defaultPosition))
  const [mode, setMode] = useState<CompareMode>('compare')
  const [dragging, setDragging] = useState(false)
  const frame = useRef<HTMLDivElement>(null)
  const id = useId()

  const moveTo = useCallback((clientX: number) => {
    const rect = frame.current?.getBoundingClientRect()
    if (!rect) return
    setPosition(positionFromPointer(clientX, rect))
  }, [])
  const onPointerDown = (e: PointerEvent<HTMLDivElement>) => {
    if (mode !== 'compare') return
    setDragging(true)
    e.currentTarget.setPointerCapture?.(e.pointerId)
    moveTo(e.clientX)
  }
  const onPointerMove = (e: PointerEvent<HTMLDivElement>) => {
    if (dragging) moveTo(e.clientX)
  }
  const stop = () => setDragging(false)
  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === 'ArrowLeft') setPosition((p) => clampPosition(p - 2))
    else if (e.key === 'ArrowRight') setPosition((p) => clampPosition(p + 2))
    else if (e.key === 'Home') setPosition(0)
    else if (e.key === 'End') setPosition(100)
    else return
    e.preventDefault()
  }
  const visible = mode === 'before' ? 100 : mode === 'after' ? 0 : position
  const modes: { value: CompareMode; label: string }[] = [
    { value: 'before', label: beforeLabel },
    { value: 'compare', label: '对比' },
    { value: 'after', label: afterLabel },
  ]
  return (
    <div className={cn('space-y-2', className)}>
      <div
        ref={frame}
        data-testid="compare-frame"
        className={cn(
          'relative aspect-square w-full touch-none overflow-hidden rounded-lg bg-muted select-none',
          mode === 'compare' && 'cursor-col-resize'
        )}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={stop}
        onPointerCancel={stop}
        onPointerLeave={stop}
      >
        <img
          src={after}
          alt={`${alt} · ${afterLabel}`}
          draggable={false}
          className="absolute inset-0 size-full object-contain"
        />
        <img
          src={before}
          alt={`${alt} · ${beforeLabel}`}
          draggable={false}
          data-testid="compare-before"
          className="absolute inset-0 size-full object-contain"
          style={{ clipPath: `inset(0 ${100 - visible}% 0 0)` }}
        />
        {mode === 'compare' && (
          <div
            role="slider"
            tabIndex={0}
            aria-label="拖动分界线比较原图与成品"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={Math.round(position)}
            aria-controls={showModes ? id : undefined}
            onKeyDown={onKeyDown}
            className="absolute inset-y-0 z-10 w-0.5 -translate-x-1/2 bg-background shadow-[0_0_0_1px_rgba(0,0,0,0.25)] outline-none focus-visible:ring-2 focus-visible:ring-ring"
            style={{ left: `${position}%` }}
          >
            <span className="absolute top-1/2 left-1/2 grid size-8 -translate-x-1/2 -translate-y-1/2 place-items-center rounded-full border bg-background text-xs shadow">
              ⇔
            </span>
          </div>
        )}
        {mode !== 'after' && (
          <span className="absolute top-2 left-2 rounded bg-background/85 px-2 py-0.5 text-xs">
            {beforeLabel}
          </span>
        )}
        {mode !== 'before' && (
          <span className="absolute top-2 right-2 rounded bg-background/85 px-2 py-0.5 text-xs">
            {afterLabel}
          </span>
        )}
      </div>
      {showModes && (
        <div id={id} role="group" aria-label="显示模式" className="flex justify-center gap-1">
          {modes.map((m) => (
            <button
              key={m.value}
              type="button"
              aria-pressed={mode === m.value}
              onClick={() => setMode(m.value)}
              className={cn(
                'rounded-md border px-3 py-1 text-xs transition-colors',
                mode === m.value ? 'bg-primary text-primary-foreground' : 'bg-background hover:bg-muted'
              )}
            >
              {m.label}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
