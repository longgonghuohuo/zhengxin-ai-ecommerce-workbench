import React, { useState } from 'react'
import { Box, ChevronDown, Download, FileText } from 'lucide-react'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import { cn } from '@/lib/utils'

/**
 * 工具产出留痕：把一条 assistant 消息上的工具调用渲染成可折叠条目。
 *
 * 背景：多智能体编排时，专家(子 agent)有时不输出文本，而是用工具(如 sequentialthinking)
 * 算出结果后 transfer 交回组长。后端 agent_message.tool_calls(jsonb) 已持久化每个
 * 工具调用(name / arguments / output)，这里把「使用了 X」chip 升级为可点开看到工具实际产出。
 *
 * - 默认折叠，避免刷屏；点击标题展开查看 output。
 * - output 为空时退而展示 arguments 摘要。
 * - JSON output 尽量取可读字段(content/thought/...)，取不到则原样展示。
 * - transfer_to_agent 不在此渲染(交接已由「↔ 已交接给 X」胶囊体现)，在调用方过滤。
 */

/** 统一的工具调用形状(兼容历史 extra.tools 与流式 extra.tools) */
export interface ToolCallLike {
  id?: string | number
  name?: string
  /** 工具产出(优先展示) */
  output?: string
  /** 部分链路把产出写在 content 上 */
  content?: string
  /** 调用入参(output 为空时退而展示) */
  arguments?: string
  [key: string]: unknown
}

/** 不当作普通工具展示的工具名(交接机制，由交接胶囊体现) */
export const HIDDEN_TOOL_NAMES = new Set(['transfer_to_agent'])

const parseMaybeJSON = (value: unknown): unknown => {
  if (typeof value !== 'string') return value
  const trimmed = value.trim()
  if (!trimmed) return value
  // 去掉外层包裹的引号(后端有时双重序列化)
  let candidate = trimmed
  if (candidate.startsWith('"') && candidate.endsWith('"')) {
    try {
      candidate = JSON.parse(candidate)
    } catch {
      candidate = candidate.slice(1, -1)
    }
  }
  if (typeof candidate !== 'string') return candidate
  try {
    return JSON.parse(candidate)
  } catch {
    return value
  }
}

/** JSON output 里优先抽取的可读字段 */
const READABLE_KEYS = [
  'content',
  'thought',
  'text',
  'result',
  'message',
  'answer',
  'summary',
  'data',
]

/** 把一个 JSON 对象/数组提炼成可读文本，取不到就原样 JSON 美化 */
const extractReadable = (value: unknown): string => {
  if (value == null) return ''
  if (typeof value === 'string') return value
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)

  if (Array.isArray(value)) {
    const parts = value
      .map((item) => extractReadable(item))
      .map((s) => s.trim())
      .filter(Boolean)
    if (parts.length > 0) return parts.join('\n\n')
    return JSON.stringify(value, null, 2)
  }

  if (typeof value === 'object') {
    const obj = value as Record<string, unknown>
    for (const key of READABLE_KEYS) {
      if (key in obj && obj[key] != null) {
        const readable = extractReadable(obj[key])
        if (readable.trim()) return readable
      }
    }
    return JSON.stringify(value, null, 2)
  }

  return String(value)
}

/** 计算工具的可展示产出文本：output -> content -> arguments，JSON 则抽可读字段 */
export const resolveToolDetail = (
  tool: ToolCallLike
): { text: string; isFallbackArgs: boolean } => {
  const rawOutput = tool.output ?? tool.content ?? ''
  if (typeof rawOutput === 'string' ? rawOutput.trim() : rawOutput) {
    const text = extractReadable(parseMaybeJSON(rawOutput)).trim()
    if (text) return { text, isFallbackArgs: false }
  }

  const rawArgs = tool.arguments ?? ''
  if (typeof rawArgs === 'string' ? rawArgs.trim() : rawArgs) {
    const text = extractReadable(parseMaybeJSON(rawArgs)).trim()
    if (text) return { text, isFallbackArgs: true }
  }

  return { text: '', isFallbackArgs: false }
}

/** 从 save_file_for_download 的产出里解析出下载信息：[文件名](链接)（大小） */
const parseDownloadInfo = (
  text: string
): { filename: string; url: string; size?: string } | null => {
  if (!text) return null
  const m = text.match(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/)
  if (!m) return null
  const sizeM = text.match(/[（(]\s*([\d.]+\s*[KMG]?B)\s*[）)]/i)
  return { filename: m[1], url: m[2], size: sizeM?.[1] }
}

const fileExtLabel = (name: string): string => {
  const i = name.lastIndexOf('.')
  return i > 0 ? name.slice(i + 1).toUpperCase() : '文件'
}

/** 可下载文件卡片(类 Claude 的交付物下载)：明显的文件名 + 大小 + 下载按钮 */
const DownloadCard: React.FC<{ filename: string; url: string; size?: string }> = ({
  filename,
  url,
  size,
}) => (
  <a
    href={url}
    target="_blank"
    rel="noopener noreferrer"
    download={filename}
    className="group/dl mt-1 flex items-center gap-3 rounded-xl border border-border/70 bg-card p-3 no-underline transition-colors hover:border-border hover:bg-muted/40"
  >
    <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
      <FileText className="h-5 w-5" />
    </div>
    <div className="min-w-0 flex-1">
      <div className="truncate text-sm font-medium text-foreground">{filename}</div>
      <div className="text-xs text-muted-foreground">
        {fileExtLabel(filename)}
        {size ? ` · ${size}` : ''}
      </div>
    </div>
    <span className="inline-flex items-center gap-1 rounded-lg bg-primary px-3 py-1.5 text-xs font-medium text-primary-foreground transition-opacity group-hover/dl:opacity-90">
      <Download className="h-3.5 w-3.5" /> 下载
    </span>
  </a>
)

const displayToolName = (name?: string): string => {
  const n = (name || '未知工具').split('\n')[0].replace(/^[#\s]+/, '').trim()
  if (!n) return '未知工具'
  if (n.startsWith('knowledge')) return `知识库工具 检索到 ${n}`
  return n
}

const ToolCallItem: React.FC<{ tool: ToolCallLike }> = ({ tool }) => {
  const [open, setOpen] = useState(false)
  const { text, isFallbackArgs } = resolveToolDetail(tool)
  const hasDetail = text.length > 0

  // save_file_for_download：产出即下载链接 → 直接渲染醒目的下载卡片(不折叠、不埋在 pre 里)
  if (String(tool.name) === 'save_file_for_download') {
    const dl = parseDownloadInfo(text)
    if (dl) {
      return (
        <div className="w-full max-w-md">
          <div className="inline-flex items-center gap-1.5 px-1.5 text-sm text-muted-foreground">
            <Box className="h-4 w-4 flex-shrink-0" />
            <span>已生成交付文件</span>
          </div>
          <DownloadCard filename={dl.filename} url={dl.url} size={dl.size} />
        </div>
      )
    }
  }

  return (
    <Collapsible open={open} onOpenChange={setOpen}>
      <CollapsibleTrigger
        disabled={!hasDetail}
        className={cn(
          'group/tool inline-flex items-center gap-1.5 rounded-md px-1.5 py-0.5 text-sm text-muted-foreground transition-colors',
          hasDetail && 'cursor-pointer hover:bg-muted hover:text-foreground'
        )}
      >
        <Box className="h-4 w-4 flex-shrink-0" />
        <span>使用了 {displayToolName(tool.name)}</span>
        {hasDetail && (
          <ChevronDown
            className={cn(
              'h-3.5 w-3.5 flex-shrink-0 opacity-60 transition-transform duration-200',
              open && 'rotate-180'
            )}
          />
        )}
      </CollapsibleTrigger>
      {hasDetail && (
        <CollapsibleContent>
          <div className="mt-1 ml-1.5 rounded-md border bg-muted/40 p-2">
            {isFallbackArgs && (
              <div className="mb-1 text-[11px] font-medium text-muted-foreground/70">
                调用参数
              </div>
            )}
            <pre className="max-h-60 overflow-auto whitespace-pre-wrap break-words text-xs leading-relaxed text-foreground/80">
              {text}
            </pre>
          </div>
        </CollapsibleContent>
      )}
    </Collapsible>
  )
}

export const ToolCallOutputList: React.FC<{
  tools: ToolCallLike[]
  className?: string
}> = ({ tools, className }) => {
  // 过滤交接工具(transfer_to_agent)：它由「↔ 已交接给 X」胶囊体现，不当普通工具展示。
  const visibleTools = tools.filter(
    (tool) => !HIDDEN_TOOL_NAMES.has(String(tool?.name || ''))
  )

  if (visibleTools.length === 0) return null

  return (
    <div className={cn('flex flex-col items-start gap-1', className)}>
      {visibleTools.map((tool, index) => (
        <ToolCallItem key={tool.id ?? `${tool.name ?? 'tool'}-${index}`} tool={tool} />
      ))}
    </div>
  )
}
