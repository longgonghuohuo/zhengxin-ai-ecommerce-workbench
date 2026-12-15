import { useEffect, useState, type RefObject } from 'react'
import { createPortal } from 'react-dom'
import { Quote } from 'lucide-react'

/** 引用文本最大长度：防止全选整篇长文塞爆输入区与消息 */
const MAX_QUOTE_LEN = 2000

interface SelectionQuoteLayerProps {
  /** 选区必须落在该容器内才显示按钮（消息列表根节点） */
  containerRef: RefObject<HTMLElement | null>
  /** 点「引用」后回调选中文本（已 trim + 截断） */
  onQuote: (text: string) => void
}

/**
 * 选中即引用（Claude Reply 式）：在消息列表里选中一段文字，浮出「引用」按钮，
 * 点击后把选中文本作为引用块带进输入框上方，随下一条消息发出。
 *
 * 实现要点：
 * - 按钮用 portal + fixed 定位在选区上方，不参与消息流布局；
 * - onMouseDown preventDefault：点按钮时浏览器默认会先清空选区，必须拦住；
 * - 滚动/选区塌缩即隐藏，避免按钮悬浮在错位的位置。
 */
export function SelectionQuoteLayer({ containerRef, onQuote }: SelectionQuoteLayerProps) {
  const [anchor, setAnchor] = useState<{ x: number; y: number; text: string } | null>(null)

  useEffect(() => {
    const compute = () => {
      const sel = window.getSelection()
      if (!sel || sel.isCollapsed || sel.rangeCount === 0) return setAnchor(null)
      const text = sel.toString().trim()
      if (!text || text.length < 4) return setAnchor(null)
      const container = containerRef.current
      if (!container) return setAnchor(null)
      const node = sel.getRangeAt(0).commonAncestorContainer
      const el = node.nodeType === Node.ELEMENT_NODE ? (node as Element) : node.parentElement
      if (!el || !container.contains(el)) return setAnchor(null)
      // 输入类元素里的选区不触发（消息列表内一般没有，防御性排除）
      if (el.closest('textarea, input, [contenteditable="true"]')) return setAnchor(null)
      const rect = sel.getRangeAt(0).getBoundingClientRect()
      if (!rect || (rect.width === 0 && rect.height === 0)) return setAnchor(null)
      setAnchor({
        x: Math.min(Math.max(rect.left + rect.width / 2, 60), window.innerWidth - 60),
        y: Math.max(rect.top, 48),
        text: text.length > MAX_QUOTE_LEN ? text.slice(0, MAX_QUOTE_LEN) + '…' : text,
      })
    }
    // mouseup 时选区才最终确定；selectionchange 兜底处理键盘选择与选区塌缩
    const onMouseUp = () => setTimeout(compute, 0)
    const onSelectionChange = () => {
      const sel = window.getSelection()
      if (!sel || sel.isCollapsed) setAnchor(null)
    }
    const hide = () => setAnchor(null)
    document.addEventListener('mouseup', onMouseUp)
    document.addEventListener('selectionchange', onSelectionChange)
    document.addEventListener('scroll', hide, true)
    return () => {
      document.removeEventListener('mouseup', onMouseUp)
      document.removeEventListener('selectionchange', onSelectionChange)
      document.removeEventListener('scroll', hide, true)
    }
  }, [containerRef])

  if (!anchor) return null
  return createPortal(
    <button
      type="button"
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => {
        onQuote(anchor.text)
        window.getSelection()?.removeAllRanges()
        setAnchor(null)
      }}
      className="fixed z-50 flex -translate-x-1/2 -translate-y-full items-center gap-1.5 rounded-md border bg-foreground px-2.5 py-1.5 text-xs font-medium text-background shadow-md transition-opacity hover:opacity-90"
      style={{ left: anchor.x, top: anchor.y - 8 }}
    >
      <Quote className="size-3.5" />
      引用
    </button>,
    document.body
  )
}
