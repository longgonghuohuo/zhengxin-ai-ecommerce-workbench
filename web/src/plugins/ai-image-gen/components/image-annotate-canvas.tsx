import { useRef, useState, useEffect, useCallback, type MutableRefObject } from 'react'
import { Stage, Layer, Image as KonvaImage, Line, Rect, Ellipse, Arrow, Text } from 'react-konva'
import type Konva from 'konva'
import {
  Pencil, Square, Circle, ArrowUpRight, Type, Eraser, Undo2, Trash2,
} from 'lucide-react'
import { Slider } from '@/components/ui/slider'
import { cn } from '@/lib/utils'

/**
 * 顶级标注画布（Konva）：在参考图上做多工具标注——自由笔 / 矩形 / 圆形 / 箭头 / 文字 / 橡皮，
 * 工具栏置顶。生成时把「图 + 标注」合成成一张 PNG(原图分辨率)交给编辑管线，模型按标注修改。
 */

type AnnTool = 'pen' | 'rect' | 'ellipse' | 'arrow' | 'text' | 'eraser'

interface Annotation {
  id: string
  type: 'pen' | 'rect' | 'ellipse' | 'arrow' | 'text'
  color: string
  strokeWidth: number
  points?: number[] // pen / arrow
  x?: number
  y?: number
  width?: number
  height?: number
  text?: string
  fontSize?: number
}

const COLORS = ['#ef4444', '#2563eb', '#16a34a', '#eab308', '#111827', '#ffffff']
const TOOLBAR_H = 48
const makeId = () => `${Date.now()}_${Math.random().toString(36).slice(2, 7)}`

// 点到线段的距离
function distToSegment(px: number, py: number, x1: number, y1: number, x2: number, y2: number): number {
  const dx = x2 - x1
  const dy = y2 - y1
  const len2 = dx * dx + dy * dy
  if (len2 === 0) return Math.hypot(px - x1, py - y1)
  let t = ((px - x1) * dx + (py - y1) * dy) / len2
  t = Math.max(0, Math.min(1, t))
  return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy))
}

// 几何命中检测（橡皮：点/圈/箭头/文字内部或附近都算命中，容差大）
function hitTest(a: Annotation, x: number, y: number): boolean {
  const tol = Math.max(12, a.strokeWidth + 8)
  if (a.type === 'rect' || a.type === 'ellipse') {
    const ax = a.x ?? 0
    const ay = a.y ?? 0
    const aw = a.width ?? 0
    const ah = a.height ?? 0
    return (
      x >= Math.min(ax, ax + aw) - tol &&
      x <= Math.max(ax, ax + aw) + tol &&
      y >= Math.min(ay, ay + ah) - tol &&
      y <= Math.max(ay, ay + ah) + tol
    )
  }
  if (a.type === 'pen' || a.type === 'arrow') {
    const p = a.points ?? []
    for (let j = 0; j + 3 < p.length; j += 2) {
      if (distToSegment(x, y, p[j], p[j + 1], p[j + 2], p[j + 3]) <= tol) return true
    }
    return p.length >= 2 && Math.hypot(x - p[p.length - 2], y - p[p.length - 1]) <= tol
  }
  // text
  const ax = a.x ?? 0
  const ay = a.y ?? 0
  const fs = a.fontSize ?? 16
  const w = (a.text?.length ?? 1) * fs * 0.62
  return x >= ax - tol && x <= ax + w + tol && y >= ay - tol && y <= ay + fs + tol
}

const TOOLS: { key: AnnTool; label: string; icon: typeof Pencil }[] = [
  { key: 'pen', label: '画笔', icon: Pencil },
  { key: 'rect', label: '矩形', icon: Square },
  { key: 'ellipse', label: '圆形', icon: Circle },
  { key: 'arrow', label: '箭头', icon: ArrowUpRight },
  { key: 'text', label: '文字', icon: Type },
  { key: 'eraser', label: '点击删除', icon: Eraser },
]

interface ImageAnnotateCanvasProps {
  imageUrl: string
  /** 父级(hook)持有；本组件挂载时把「导出合成图」函数塞进来，生成时调用 */
  exportRef: MutableRefObject<(() => Promise<File | null>) | null>
}

export const ImageAnnotateCanvas = ({ imageUrl, exportRef }: ImageAnnotateCanvasProps) => {
  const containerRef = useRef<HTMLDivElement>(null)
  const stageRef = useRef<Konva.Stage>(null)
  const contentLayerRef = useRef<Konva.Layer>(null)

  const [img, setImg] = useState<HTMLImageElement | null>(null)
  const [box, setBox] = useState({ w: 0, h: 0 })
  const [tool, setTool] = useState<AnnTool>('pen')
  const [color, setColor] = useState(COLORS[0])
  const [strokeWidth, setStrokeWidth] = useState(4)
  const [anns, setAnns] = useState<Annotation[]>([])
  const [draft, setDraft] = useState<Annotation | null>(null)
  const drawingRef = useRef(false)
  const erasingRef = useRef(false)
  const [textDraft, setTextDraft] = useState<{ x: number; y: number; value: string } | null>(null)

  // 加载图片
  useEffect(() => {
    if (!imageUrl) {
      setImg(null)
      return
    }
    const image = new window.Image()
    image.crossOrigin = 'anonymous'
    image.onload = () => setImg(image)
    image.src = imageUrl
  }, [imageUrl])

  // 切图重置标注
  useEffect(() => {
    setAnns([])
    setDraft(null)
    setTextDraft(null)
  }, [imageUrl])

  // 容器尺寸
  useEffect(() => {
    const el = containerRef.current
    if (!el) return
    const measure = () => setBox({ w: el.clientWidth, h: el.clientHeight })
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  // 显示尺寸（contain 适配，留出顶部工具栏）
  const availW = box.w
  const availH = Math.max(0, box.h - TOOLBAR_H - 12)
  let dispW = 0
  let dispH = 0
  if (img && availW > 0 && availH > 0) {
    const r = img.naturalWidth / img.naturalHeight
    if (availW / availH > r) {
      dispH = availH
      dispW = dispH * r
    } else {
      dispW = availW
      dispH = dispW / r
    }
  }
  const scale = dispW > 0 && img ? img.naturalWidth / dispW : 1

  // 导出合成图（原图分辨率）
  const exportComposite = useCallback(async (): Promise<File | null> => {
    const layer = contentLayerRef.current
    if (!layer || !img || dispW === 0) return null
    const dataUrl = layer.toDataURL({ pixelRatio: scale, mimeType: 'image/png' })
    const res = await fetch(dataUrl)
    const blob = await res.blob()
    return new File([blob], 'annotated.png', { type: 'image/png' })
  }, [img, dispW, scale])

  useEffect(() => {
    exportRef.current = exportComposite
    return () => {
      exportRef.current = null
    }
  }, [exportRef, exportComposite])

  const pointer = (): { x: number; y: number } | null => {
    const stage = stageRef.current
    if (!stage) return null
    const p = stage.getPointerPosition()
    return p ? { x: p.x, y: p.y } : null
  }

  // 几何橡皮：删掉命中点的最上层标注
  const eraseAt = (x: number, y: number) => {
    setAnns((prev) => {
      for (let i = prev.length - 1; i >= 0; i--) {
        if (hitTest(prev[i], x, y)) return prev.filter((_, idx) => idx !== i)
      }
      return prev
    })
  }

  const handleDown = () => {
    const p = pointer()
    if (!p) return
    if (tool === 'eraser') {
      erasingRef.current = true
      eraseAt(p.x, p.y)
      return
    }
    if (tool === 'text') {
      setTextDraft({ x: p.x, y: p.y, value: '' })
      return
    }
    drawingRef.current = true
    if (tool === 'pen') {
      setDraft({ id: makeId(), type: 'pen', color, strokeWidth, points: [p.x, p.y] })
    } else if (tool === 'arrow') {
      setDraft({ id: makeId(), type: 'arrow', color, strokeWidth, points: [p.x, p.y, p.x, p.y] })
    } else {
      setDraft({ id: makeId(), type: tool, color, strokeWidth, x: p.x, y: p.y, width: 0, height: 0 })
    }
  }

  const handleMove = () => {
    const p = pointer()
    if (!p) return
    if (erasingRef.current && tool === 'eraser') {
      eraseAt(p.x, p.y)
      return
    }
    if (!drawingRef.current || !draft) return
    if (draft.type === 'pen') {
      setDraft({ ...draft, points: [...(draft.points || []), p.x, p.y] })
    } else if (draft.type === 'arrow') {
      const [x1, y1] = draft.points || [0, 0]
      setDraft({ ...draft, points: [x1, y1, p.x, p.y] })
    } else {
      setDraft({ ...draft, width: p.x - (draft.x || 0), height: p.y - (draft.y || 0) })
    }
  }

  const handleUp = () => {
    erasingRef.current = false
    if (!drawingRef.current || !draft) {
      drawingRef.current = false
      return
    }
    drawingRef.current = false
    const valid =
      draft.type === 'pen'
        ? (draft.points?.length || 0) >= 4
        : draft.type === 'arrow'
          ? true
          : Math.abs(draft.width || 0) > 4 && Math.abs(draft.height || 0) > 4
    if (valid) setAnns((prev) => [...prev, draft])
    setDraft(null)
  }

  const commitText = () => {
    if (textDraft && textDraft.value.trim()) {
      setAnns((prev) => [
        ...prev,
        { id: makeId(), type: 'text', color, strokeWidth, x: textDraft.x, y: textDraft.y, text: textDraft.value.trim(), fontSize: Math.max(14, strokeWidth * 5) },
      ])
    }
    setTextDraft(null)
  }

  const undo = () => setAnns((prev) => prev.slice(0, -1))
  const clearAll = () => {
    setAnns([])
    setDraft(null)
  }

  const renderAnn = (a: Annotation) => {
    const common = { key: a.id, listening: false }
    if (a.type === 'pen') {
      return <Line {...common} points={a.points ?? []} stroke={a.color} strokeWidth={a.strokeWidth} lineCap="round" lineJoin="round" tension={0.4} hitStrokeWidth={Math.max(12, a.strokeWidth)} />
    }
    if (a.type === 'arrow') {
      return <Arrow {...common} points={a.points ?? []} stroke={a.color} fill={a.color} strokeWidth={a.strokeWidth} pointerLength={Math.max(8, a.strokeWidth * 2.5)} pointerWidth={Math.max(8, a.strokeWidth * 2.5)} />
    }
    if (a.type === 'rect') {
      return <Rect {...common} x={a.x} y={a.y} width={a.width} height={a.height} stroke={a.color} strokeWidth={a.strokeWidth} cornerRadius={4} />
    }
    if (a.type === 'ellipse') {
      const w = a.width || 0
      const h = a.height || 0
      return <Ellipse {...common} x={(a.x || 0) + w / 2} y={(a.y || 0) + h / 2} radiusX={Math.abs(w) / 2} radiusY={Math.abs(h) / 2} stroke={a.color} strokeWidth={a.strokeWidth} />
    }
    // text
    return <Text {...common} x={a.x} y={a.y} text={a.text} fill={a.color} fontSize={a.fontSize} fontStyle="bold" />
  }

  return (
    <div ref={containerRef} className="relative flex h-full w-full flex-col items-center">
      {/* 顶部工具栏 */}
      <div className="z-10 mb-2 flex max-w-full flex-wrap items-center justify-center gap-1 rounded-lg border bg-background/95 px-2 py-1.5 shadow-sm backdrop-blur">
        {TOOLS.map((t) => (
          <button
            key={t.key}
            type="button"
            title={t.label}
            onClick={() => setTool(t.key)}
            className={cn(
              'flex h-8 w-8 items-center justify-center rounded-md transition',
              tool === t.key ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-muted',
            )}
          >
            <t.icon className="h-4 w-4" />
          </button>
        ))}
        <span className="mx-1 h-5 w-px bg-border" />
        {COLORS.map((c) => (
          <button
            key={c}
            type="button"
            title="颜色"
            onClick={() => setColor(c)}
            className={cn('h-5 w-5 rounded-full border transition', color === c ? 'ring-2 ring-primary ring-offset-1' : 'hover:scale-110')}
            style={{ background: c }}
          />
        ))}
        <span className="mx-1 h-5 w-px bg-border" />
        <div className="flex w-24 items-center gap-1.5 px-1" title="粗细">
          <span className="inline-block rounded-full bg-foreground" style={{ width: 4 + strokeWidth, height: 4 + strokeWidth }} />
          <Slider value={[strokeWidth]} onValueChange={([v]) => setStrokeWidth(v)} min={1} max={16} step={1} className="flex-1" />
        </div>
        <span className="mx-1 h-5 w-px bg-border" />
        <button type="button" title="撤销" onClick={undo} disabled={anns.length === 0} className="flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground transition hover:bg-muted disabled:opacity-40">
          <Undo2 className="h-4 w-4" />
        </button>
        <button type="button" title="清空标注" onClick={clearAll} disabled={anns.length === 0} className="flex h-8 w-8 items-center justify-center rounded-md text-destructive transition hover:bg-destructive/10 disabled:opacity-40">
          <Trash2 className="h-4 w-4" />
        </button>
      </div>

      {/* 画布 */}
      <div className="relative" style={{ width: dispW, height: dispH }}>
        {dispW > 0 && img && (
          <Stage
            ref={stageRef}
            width={dispW}
            height={dispH}
            onMouseDown={handleDown}
            onMouseMove={handleMove}
            onMouseUp={handleUp}
            onMouseLeave={handleUp}
            onTouchStart={handleDown}
            onTouchMove={handleMove}
            onTouchEnd={handleUp}
            style={{ cursor: tool === 'eraser' ? 'pointer' : 'crosshair' }}
            className="rounded-lg border bg-muted/30"
          >
            <Layer ref={contentLayerRef}>
              <KonvaImage image={img} width={dispW} height={dispH} listening={false} />
              {anns.map((a) => renderAnn(a))}
              {draft && renderAnn(draft)}
            </Layer>
          </Stage>
        )}

        {/* 文字输入浮层 */}
        {textDraft && (
          <input
            autoFocus
            value={textDraft.value}
            onChange={(e) => setTextDraft({ ...textDraft, value: e.target.value })}
            onBlur={commitText}
            onKeyDown={(e) => {
              if (e.key === 'Enter') commitText()
              if (e.key === 'Escape') setTextDraft(null)
            }}
            placeholder="输入文字，回车确认"
            className="absolute rounded border border-primary bg-white px-1 text-sm shadow outline-none"
            style={{ left: textDraft.x, top: textDraft.y, color, minWidth: 120 }}
          />
        )}
      </div>
    </div>
  )
}
