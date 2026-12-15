/**
 * ChatUIView - 生成式 UI(A2UI) 渲染器
 *
 * 输入一棵 UI-JSON 组件树（由后端 render_ui 工具下发），用 shadcn 原生组件递归渲染。
 * 支持节点：card / column / row / text{variant} / badge{variant} / table / keyValue
 *          / button / divider / image。未知 type 安全跳过（返回 null）。
 *
 * button 点击 → 调用 onAction(action)，由聊天页把 action 文本作为一条新用户消息发送，
 * 从而让生成式 UI 可交互。
 */
import { memo } from 'react'
import { CircleHelp } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { ChatUINode } from '../types'

type BadgeVariant = 'default' | 'secondary' | 'destructive' | 'outline'

const BADGE_VARIANTS: BadgeVariant[] = ['default', 'secondary', 'destructive', 'outline']

const normalizeBadgeVariant = (variant?: string): BadgeVariant =>
  variant && (BADGE_VARIANTS as string[]).includes(variant) ? (variant as BadgeVariant) : 'default'

// text variant → tailwind 文本样式
const TEXT_VARIANT_CLASS: Record<string, string> = {
  title: 'text-lg font-semibold text-foreground',
  heading: 'text-base font-semibold text-foreground',
  subtitle: 'text-sm font-medium text-foreground',
  body: 'text-sm text-foreground',
  caption: 'text-xs text-muted-foreground',
  muted: 'text-sm text-muted-foreground',
}

// 已知组件类型（用于从「键名即类型」的松散形状推断 type）
const KNOWN_TYPES = [
  'card', 'column', 'row', 'text', 'badge', 'table', 'keyValue', 'button', 'divider', 'image',
  'question',
]

/**
 * normalizeNode - 把 LLM 产出的松散 UI-JSON 归一化成规范的 ChatUINode。
 * LLM 经常不带 type 字段、用组件名当 key、键值名也不统一，这里做最大努力的兼容：
 *  - 有 type 直接用；否则从已知键名推断（如 {keyValue:{items}} → type=keyValue）
 *  - 无 type 但有 children/title → 视作 card
 *  - keyValue items 接受 {k,v} 或 {key,value}；image 接受 src 或 url
 *  - 递归归一化 children；裸字符串 → text
 */
const normalizeNode = (raw: unknown): ChatUINode | null => {
  if (typeof raw === 'string') return { type: 'text', text: raw } as ChatUINode
  if (!raw || typeof raw !== 'object') return null
  const r = raw as Record<string, unknown>

  // render_ui 工具的原始入参形态 {ui: <组件树|字符串>}（桥/历史都原样透传）：解包后再归一化，
  // 否则根对象只有 ui 键、推断不出类型，整棵树渲染为空。
  if (r.type === undefined && r.ui !== undefined) {
    let inner: unknown = r.ui
    if (typeof inner === 'string') {
      try {
        inner = JSON.parse(inner)
      } catch {
        // 保持原字符串，走裸字符串→text 的兜底
      }
    }
    return normalizeNode(inner)
  }

  let type = typeof r.type === 'string' ? r.type : ''
  let body: Record<string, unknown> = r
  if (!type) {
    const key = KNOWN_TYPES.find((k) => r[k] !== undefined)
    if (key) {
      type = key
      const v = r[key]
      if (Array.isArray(v)) body = { ...r, children: v }
      else if (v && typeof v === 'object') body = { ...r, ...(v as Record<string, unknown>) }
    } else if (r.children !== undefined || r.title !== undefined) {
      type = 'card'
    } else if (r.text !== undefined || r.value !== undefined) {
      type = 'text'
    } else {
      return null
    }
  }

  const node: Record<string, unknown> = { type }
  if (body.title !== undefined) node.title = body.title
  if (body.text !== undefined) node.text = body.text
  else if (type === 'text' && body.value !== undefined) node.text = body.value
  if (body.variant !== undefined) node.variant = body.variant
  if (body.label !== undefined) node.label = body.label
  if (body.action !== undefined) node.action = body.action
  if (body.src !== undefined) node.src = body.src
  else if (body.url !== undefined) node.src = body.url
  if (body.alt !== undefined) node.alt = body.alt
  if (body.columns !== undefined) node.columns = body.columns
  if (body.rows !== undefined) node.rows = body.rows
  if (body.question !== undefined) node.question = body.question
  if (body.options !== undefined) node.options = body.options
  if (body.multiple !== undefined) node.multiple = body.multiple

  const rawItems = body.items
  if (Array.isArray(rawItems)) {
    node.items = rawItems.map((it) => {
      const o = (it || {}) as Record<string, unknown>
      return { key: o.key ?? o.k ?? '', value: o.value ?? o.v ?? '' }
    })
  }

  const rawChildren = Array.isArray(body.children) ? body.children : undefined
  if (rawChildren) {
    node.children = rawChildren.map(normalizeNode).filter(Boolean)
  }
  return node as ChatUINode
}

// question 选项归一化：接受 string 或 {label/value/text/action} 松散形状
const normalizeQuestionOptions = (
  rawOptions: unknown
): Array<{ label: string; value: string }> =>
  (Array.isArray(rawOptions) ? rawOptions : [])
    .map((opt) => {
      if (typeof opt === 'string') return opt ? { label: opt, value: opt } : null
      const o = (opt || {}) as Record<string, unknown>
      const label = String(o.label ?? o.text ?? o.value ?? '')
      const value = String(o.value ?? o.action ?? label)
      return label ? { label, value } : null
    })
    .filter((o): o is { label: string; value: string } => !!o)

/** 从 UI-JSON 中提取的提问结构（供输入框上方的 AgentQuestionPanel 渲染） */
export interface ExtractedQuestion {
  question: string
  options: Array<{ label: string; value: string }>
  multiple: boolean
}

/**
 * extractQuestionFromUI - 判断一条 ui 消息是否是 question 提问并提取结构。
 * 兼容 render_ui 原始入参包装 {ui: <树|字符串>} 与直接组件树两种形态；
 * 非 question 返回 null（照常走 ChatUIView 消息流渲染）。
 */
export function extractQuestionFromUI(ui: unknown): ExtractedQuestion | null {
  let raw: unknown = ui
  if (typeof raw === 'string') {
    try {
      raw = JSON.parse(raw)
    } catch {
      return null
    }
  }
  if (!raw || typeof raw !== 'object') return null
  let r = raw as Record<string, unknown>
  if (r.type === undefined && r.ui !== undefined) {
    let inner: unknown = r.ui
    if (typeof inner === 'string') {
      try {
        inner = JSON.parse(inner)
      } catch {
        return null
      }
    }
    if (!inner || typeof inner !== 'object') return null
    r = inner as Record<string, unknown>
  }
  if (r.type !== 'question') return null
  const question =
    typeof r.question === 'string' ? r.question : typeof r.text === 'string' ? r.text : ''
  const options = normalizeQuestionOptions(r.options)
  if (!question && options.length === 0) return null
  return { question, options, multiple: r.multiple === true }
}

interface ChatUINodeViewProps {
  node?: ChatUINode | null
  onAction?: (action: string) => void
}

const renderChildren = (children: ChatUINode[] | undefined, onAction?: (a: string) => void) =>
  (children || []).map((child, idx) => (
    <ChatUINodeView key={idx} node={child} onAction={onAction} />
  ))

const ChatUINodeView = ({ node, onAction }: ChatUINodeViewProps) => {
  if (!node || typeof node !== 'object' || !node.type) return null

  switch (node.type) {
    case 'card':
      return (
        <Card className="w-full max-w-full overflow-hidden">
          {(node.title || node.text) && (
            <CardHeader className="py-3">
              <CardTitle className="text-base">{node.title || node.text}</CardTitle>
            </CardHeader>
          )}
          {/* 子项 min-w-0：宽内容(表格等)才能收缩并走自身横向滚动，而不是撑破卡片 */}
          <CardContent className="flex min-w-0 flex-col gap-2 py-3 [&>*]:min-w-0">
            {renderChildren(node.children, onAction)}
          </CardContent>
        </Card>
      )

    case 'column':
      return (
        <div className="flex min-w-0 flex-col gap-2 [&>*]:min-w-0">
          {renderChildren(node.children, onAction)}
        </div>
      )

    case 'row':
      return (
        <div className="flex flex-row flex-wrap items-center gap-2">
          {renderChildren(node.children, onAction)}
        </div>
      )

    case 'text':
      return (
        <span className={cn(TEXT_VARIANT_CLASS[node.variant || 'body'] || TEXT_VARIANT_CLASS.body)}>
          {node.text}
        </span>
      )

    case 'badge':
      return <Badge variant={normalizeBadgeVariant(node.variant)}>{node.text || node.label}</Badge>

    case 'divider':
      return <Separator className="my-1" />

    case 'image':
      return node.src ? (
        <img
          src={node.src}
          alt={node.alt || ''}
          className="max-w-full rounded-lg border border-border object-contain"
        />
      ) : null

    case 'button':
      return (
        <Button
          type="button"
          size="sm"
          variant="secondary"
          onClick={() => {
            const action = node.action ?? node.text ?? node.label
            if (action && onAction) onAction(String(action))
          }}
        >
          {node.label || node.text || '操作'}
        </Button>
      )

    case 'keyValue': {
      const items = node.items || []
      if (items.length === 0) return null
      return (
        <div className="flex flex-col gap-1">
          {items.map((item, idx) => (
            <div key={idx} className="flex items-baseline gap-2 text-sm">
              <span className="min-w-[80px] shrink-0 text-muted-foreground">{item.key}</span>
              <span className="text-foreground">{String(item.value)}</span>
            </div>
          ))}
        </div>
      )
    }

    case 'table': {
      const columns = node.columns || []
      const rows = node.rows || []
      return (
        <div className="w-full min-w-0 max-w-full overflow-x-auto rounded-md border">
          <Table>
            {columns.length > 0 && (
              <TableHeader>
                <TableRow>
                  {columns.map((col, idx) => (
                    <TableHead key={idx}>{col}</TableHead>
                  ))}
                </TableRow>
              </TableHeader>
            )}
            <TableBody>
              {rows.map((row, rIdx) => (
                <TableRow key={rIdx}>
                  {row.map((cell, cIdx) => (
                    <TableCell key={cIdx}>{String(cell)}</TableCell>
                  ))}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )
    }

    // AI 向用户提问的单选卡片（Claude 式）：编号选项 + 点选即回复 + 可跳过。
    // 配合「会话变量协议」：模型确定不了变量值时用它出选项让用户选。
    // 无 onAction 的场景(造物面板等)点了也发不出去——直接不渲染（新数据后端已把嵌套 question 摘出）。
    case 'question': {
      if (!onAction) return null
      const question = node.question || node.text || node.title || ''
      const options = normalizeQuestionOptions(node.options)
      if (!question && options.length === 0) return null
      return (
        <div className="w-full overflow-hidden rounded-xl border bg-background shadow-sm">
          {question && (
            <div className="flex items-center gap-2 border-b px-4 py-3">
              <CircleHelp className="h-4 w-4 shrink-0 text-muted-foreground" />
              <span className="text-sm font-medium text-foreground">{question}</span>
            </div>
          )}
          <div className="divide-y divide-border/60">
            {options.map((opt, idx) => (
              <button
                key={idx}
                type="button"
                onClick={() => onAction?.(opt.value)}
                className="flex w-full items-center gap-3 px-4 py-2.5 text-left text-sm transition-colors hover:bg-muted/60"
              >
                <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-muted text-xs text-muted-foreground">
                  {idx + 1}
                </span>
                <span className="flex-1 text-foreground">{opt.label}</span>
              </button>
            ))}
          </div>
          <div className="flex items-center justify-between border-t px-4 py-2">
            <span className="text-xs text-muted-foreground">也可以直接在输入框回复</span>
            <button
              type="button"
              onClick={() => onAction?.('跳过这个问题，按你的判断继续')}
              className="rounded-md px-2 py-1 text-xs text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
            >
              跳过
            </button>
          </div>
        </div>
      )
    }

    default:
      // 未知类型安全跳过
      return null
  }
}

export interface ChatUIViewProps {
  /** UI-JSON 组件树（对象）；若传入字符串会尝试 JSON.parse */
  ui: unknown
  /** button 点击回传：聊天页据此发送一条新用户消息 */
  onAction?: (action: string) => void
  className?: string
}

/**
 * ChatUIView - A2UI 顶层渲染入口。
 * ui 可以是对象（组件树）或字符串（兜底，尝试解析）。解析失败时安全返回 null。
 */
export const ChatUIView = memo(({ ui, onAction, className }: ChatUIViewProps) => {
  let raw: unknown = ui
  if (typeof ui === 'string') {
    try {
      raw = JSON.parse(ui)
    } catch {
      return null
    }
  }

  // 归一化 LLM 的松散形状为规范组件树（递归），再渲染
  const node = normalizeNode(raw)
  if (!node) return null

  return (
    <div className={cn('w-full max-w-[600px]', className)}>
      <ChatUINodeView node={node} onAction={onAction} />
    </div>
  )
})

ChatUIView.displayName = 'ChatUIView'
