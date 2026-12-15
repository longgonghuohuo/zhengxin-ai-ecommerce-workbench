import React, { useEffect, useRef, useState } from 'react'
import {
  CheckCircle2,
  ChevronRight,
  Clapperboard,
  Clock,
  Download,
  Globe,
  Loader2,
  FileCode2,
  ImageIcon,
  Music,
  AudioLines,
  Quote,
  RotateCcw,
  Sparkle,
  Wrench,
} from 'lucide-react'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import ReactMarkdown from 'react-markdown'
import { markdownCodeComponents } from './markdown-code-block'
import remarkGfm from 'remark-gfm'
import { cn } from '@/lib/utils'
import { Marker, MarkerContent, MarkerIcon } from '@/components/ui/marker'
import type { MessageStep } from '../types'
import { getToolVisualMeta } from './chat-thought-chain'
import { resolveToolDetail, HIDDEN_TOOL_NAMES } from './tool-call-output'
import { ArtifactCard } from './artifact-card'

/**
 * ThoughtTimeline —— 类 Claude 的「执行/推理时间线」。
 *
 * 每一步渲染成「灰色动作名标签 + 内容」：
 *   - reasoning：标签「思考过程 / 思考中」+ 推理文本(过长折叠，避免一面墙)；运行中带跳动小动画。
 *   - tool：标签=工具动作名(+query)，下挂可折叠的输出详情；运行中带转圈小动画。
 *   - artifact：标签「创建造物」+ 内联卡片。
 * 不再用一个大折叠把整段藏起来——动作始终可见，只有冗长的思考文本会折叠。
 */

interface ThoughtTimelineProps {
  steps: MessageStep[]
  isStreaming?: boolean
  /** 答复正文是否已开始(开始即视为思考结束 → 推理折叠) */
  contentStarted?: boolean
  className?: string
  /** 生图工具「重新生成」：以该步的 prompt 重新发一条消息(拿不到则不渲染按钮) */
  onRegenerate?: (prompt: string) => void
  /** 生图图卡「引用」：把该图 URL 带进输入框上方作引用图，下一条消息据此改图 */
  onQuote?: (url: string, label?: string) => void
  /** 生图工具运行中进度：来自 message.extra.currentToolCall.{progress,progressMessage} */
  toolProgress?: { progress?: number; progressMessage?: string }
}

const parseMaybeJSON = (value: unknown): unknown => {
  if (typeof value !== 'string') return value
  const trimmed = value.trim()
  if (!trimmed) return value
  let candidate: string = trimmed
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

const extractQuery = (argumentsText?: string): string | undefined => {
  const parsed = parseMaybeJSON(argumentsText)
  if (parsed && typeof parsed === 'object') {
    const obj = parsed as Record<string, unknown>
    for (const key of ['query', 'q', 'keyword', 'question', 'search', 'url']) {
      const v = obj[key]
      if (typeof v === 'string' && v.trim()) return v.trim()
    }
  }
  return undefined
}

interface SearchHit {
  title?: string
  url?: string
}

const tryParseSearchHits = (output?: string): SearchHit[] | null => {
  const parsed = parseMaybeJSON(output)
  const arr = Array.isArray(parsed)
    ? parsed
    : parsed && typeof parsed === 'object'
      ? ((parsed as Record<string, unknown>).results ??
        (parsed as Record<string, unknown>).data ??
        (parsed as Record<string, unknown>).items)
      : null
  if (!Array.isArray(arr) || arr.length === 0) return null

  const hits: SearchHit[] = []
  for (const item of arr) {
    if (!item || typeof item !== 'object') return null
    const obj = item as Record<string, unknown>
    const title =
      (typeof obj.title === 'string' && obj.title) ||
      (typeof obj.name === 'string' && obj.name) ||
      undefined
    const url =
      (typeof obj.url === 'string' && obj.url) ||
      (typeof obj.link === 'string' && obj.link) ||
      (typeof obj.href === 'string' && obj.href) ||
      undefined
    if (!title && !url) return null
    hits.push({ title, url })
  }
  return hits.length > 0 ? hits : null
}

const getDomain = (url?: string): string => {
  if (!url) return ''
  try {
    return new URL(url).hostname.replace(/^www\./, '')
  } catch {
    return ''
  }
}

const faviconFor = (url?: string): string | undefined => {
  const domain = getDomain(url)
  if (!domain) return undefined
  return `https://www.google.com/s2/favicons?domain=${domain}&sz=32`
}

const SearchHitsList: React.FC<{ hits: SearchHit[] }> = ({ hits }) => (
  <ul className="flex flex-col gap-1.5">
    {hits.map((hit, idx) => {
      const domain = getDomain(hit.url)
      const favicon = faviconFor(hit.url)
      const inner = (
        <span className="flex min-w-0 items-center gap-2">
          {favicon ? (
            <img src={favicon} alt="" className="h-4 w-4 flex-shrink-0 rounded-sm" loading="lazy" />
          ) : (
            <Globe className="h-4 w-4 flex-shrink-0 text-muted-foreground" />
          )}
          <span className="truncate text-foreground/80">{hit.title || hit.url}</span>
          {domain && (
            <span className="ml-auto flex-shrink-0 text-[11px] text-muted-foreground/70">{domain}</span>
          )}
        </span>
      )
      return (
        <li key={idx} className="text-xs">
          {hit.url ? (
            <a
              href={hit.url}
              target="_blank"
              rel="noopener noreferrer"
              className="flex rounded-md px-1.5 py-1 transition-colors hover:bg-muted"
            >
              {inner}
            </a>
          ) : (
            <div className="px-1.5 py-1">{inner}</div>
          )}
        </li>
      )
    })}
  </ul>
)

// 思考摘要(类 Claude thinking summary 的零成本近似)：取推理里第一个有信息量的句子当「动作名」。
// Claude 的摘要由专门小模型实时生成（因为它不展示思考原文，摘要承担全部信息职责）；
// 我们能展开看原文，摘要只是折叠态标签，用启发式即可：跳过口癖/短语气句，取首个实义句。
const REASONING_FILLER = /^(好的|好|嗯+|哦+|对吧|对的|对|不对|等下|等等|先想想|我想想|OK|okay)$/i
// 疑似代码/JSON 草稿的句子不能当标题(思考里常见 {"type":"card"... 这种)
const REASONING_CODEISH = /^[{["'`<]|"[a-zA-Z_]+"\s*:/
const reasoningSummary = (t: string): string => {
  const cleaned = t.trim().replace(/^[#>*\-\s]+/, '')
  if (!cleaned) return ''
  const parts = cleaned
    .split(/[。！？!?\n]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  const pick =
    parts.find(
      (p) => p.length >= 6 && !REASONING_FILLER.test(p) && !REASONING_CODEISH.test(p)
    ) || ''
  return pick.length > 64 ? `${pick.slice(0, 64)}…` : pick
}

/** 推理块(类 Claude)：
 *  思考中 → 头部灰字「思考中/快速模型摘要」+ 正文实时滚底(滚动条隐藏，跳动✳在消息底部收尾处)；
 *  思考结束 → 自动折叠回摘要行；点开=正文固定高度渐隐截断(「展开更多」看全)+ 底部 ✓ 完成节点。 */
const ReasoningCollapsible: React.FC<{ text: string; active?: boolean; summary?: string }> = ({
  text,
  active,
  summary: modelSummary,
}) => {
  const [open, setOpen] = useState(!!active)
  const [expanded, setExpanded] = useState(false) // 思考完毕后是否展开全文(去截断)
  const [overflowing, setOverflowing] = useState(false)
  const [, setTick] = useState(0)
  const startRef = useRef<number | null>(null)
  const elapsedRef = useRef<number>(0)
  const wasActiveRef = useRef(false)
  const boxRef = useRef<HTMLDivElement>(null)

  // 计时 + 思考结束自动折叠回摘要行
  useEffect(() => {
    if (active) {
      if (startRef.current == null) startRef.current = Date.now()
      wasActiveRef.current = true
      setOpen(true)
      const id = setInterval(() => setTick((t) => t + 1), 1000)
      return () => clearInterval(id)
    }
    if (startRef.current != null) {
      elapsedRef.current = Date.now() - startRef.current
      startRef.current = null
    }
    if (wasActiveRef.current) {
      wasActiveRef.current = false
      setOpen(false) // 思考结束 → 自动折叠
    }
    return undefined
  }, [active])

  // 流式时实时滚到底部(渲染后再滚，markdown 重排也跟得上)，保持最新思考可见
  useEffect(() => {
    if (active && open && boxRef.current) {
      const el = boxRef.current
      el.scrollTop = el.scrollHeight
      const raf = requestAnimationFrame(() => {
        el.scrollTop = el.scrollHeight
      })
      return () => cancelAnimationFrame(raf)
    }
    return undefined
  }, [text, active, open])

  // 思考完毕：检测内容是否超过截断高度，决定是否显示渐隐+「展开更多」
  useEffect(() => {
    if (!active && open && !expanded && boxRef.current) {
      setOverflowing(boxRef.current.scrollHeight > boxRef.current.clientHeight + 4)
    }
  }, [active, open, expanded, text])

  const liveMs = startRef.current ? Date.now() - startRef.current : elapsedRef.current
  const sec = Math.max(1, Math.round(liveMs / 1000))
  // 快速模型摘要优先(reasoning_summary 事件/落库 steps.summary)，缺省回退首句启发式
  const summary = modelSummary || reasoningSummary(text)

  return (
    <Collapsible open={open} onOpenChange={setOpen}>
      {/* 头部：思考中=「✳(跳动) 思考中/摘要」；完毕=摘要行(hover 出折叠箭头) */}
      <CollapsibleTrigger className="group w-full text-left">
        <div className="flex items-center gap-1.5 py-0.5">
          {active && (
            <Sparkle className="h-3.5 w-3.5 shrink-0 animate-claude-spark text-primary fill-primary/15" />
          )}
          <span
            className={cn(
              'min-w-0 truncate text-xs leading-5 text-muted-foreground/80 transition-colors group-hover:text-foreground',
              active && 'text-foreground/70'
            )}
          >
            {/* 思考中固定显示「思考中」；结束后用快速模型摘要，缺省回退启发式(已过滤代码/JSON 草稿句) */}
            {active ? '思考中' : summary || '已思考'}
          </span>
          {!active && (
            <ChevronRight
              className={cn(
                'h-3 w-3 flex-shrink-0 text-muted-foreground/50 opacity-0 transition-all duration-200 group-hover:opacity-100',
                open && 'rotate-90 opacity-100'
              )}
            />
          )}
        </div>
      </CollapsibleTrigger>
      <CollapsibleContent>
        {/* 时间线主体：左列时钟节点+竖线，右侧灰色小字正文(类 Claude) */}
        <div className="mt-1 flex gap-2.5">
          <div className="flex flex-col items-center pt-0.5">
            <Clock className="h-3.5 w-3.5 shrink-0 text-muted-foreground/50" />
            <div className="mt-1 w-px flex-1 bg-border/70" />
          </div>
          <div className="relative min-w-0 flex-1">
            <div
              ref={boxRef}
              className={cn(
                'min-w-0 pb-1.5',
                active
                  ? 'max-h-72 overflow-y-auto scrollbar-hide' // 思考中：实时滚底，滚动条隐藏
                  : expanded
                    ? '' // 展开全部
                    : 'max-h-60 overflow-hidden' // 完毕默认：固定高度截断+渐隐
              )}
            >
              {/* 思考正文比正文小一档(类 Claude 比例：~13px vs 16px)，灰度更弱 */}
              <div className="prose prose-sm dark:prose-invert max-w-none break-words text-[13px] leading-relaxed text-muted-foreground/80 [&_li]:my-0.5 [&_li]:text-[13px] [&_ol]:my-1 [&_p]:my-1 [&_p]:text-[13px] [&_ul]:my-1">
                <ReactMarkdown remarkPlugins={[remarkGfm]} components={markdownCodeComponents}>
                  {text.trim()}
                </ReactMarkdown>
              </div>
            </div>
            {/* 渐隐遮罩 + 展开更多(类 Claude 的 Show more)，仅完毕且溢出时 */}
            {!active && !expanded && overflowing && (
              <>
                <div className="pointer-events-none absolute inset-x-0 bottom-0 h-12 bg-gradient-to-t from-background to-transparent" />
                <button
                  type="button"
                  onClick={() => setExpanded(true)}
                  className="absolute bottom-0 left-0 text-xs text-muted-foreground/60 transition-colors hover:text-foreground"
                >
                  展开更多
                </button>
              </>
            )}
            {!active && expanded && overflowing && (
              <button
                type="button"
                onClick={() => setExpanded(false)}
                className="text-xs text-muted-foreground/60 transition-colors hover:text-foreground"
              >
                收起
              </button>
            )}
          </div>
        </div>
        {/* 底部完成节点(类 Claude 的 ✓ Done)，仅思考完毕显示 */}
        {!active && (
          <div className="flex items-center gap-2.5 py-0.5">
            <CheckCircle2 className="h-3.5 w-3.5 shrink-0 text-muted-foreground/50" />
            <span className="text-xs text-muted-foreground/70">
              {`完成${liveMs > 0 ? `（用时 ${sec} 秒）` : ''}`}
            </span>
          </div>
        )}
      </CollapsibleContent>
    </Collapsible>
  )
}

// ---- image_generator 工具步 → 内联图卡(对标即梦：进度 → 图 → AI 生成页脚 → 重新生成) ----

interface ImageGenResult {
  success?: boolean
  image_urls?: string[]
  image_url?: string
  prompt?: string
  model?: string
  aspect_ratio?: string
  points?: number
}

const parseImageGenResult = (output?: string): ImageGenResult | null => {
  const parsed = parseMaybeJSON(output)
  if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
    return parsed as ImageGenResult
  }
  return null
}

const collectImageUrls = (r: ImageGenResult | null): string[] => {
  if (!r) return []
  const urls = Array.isArray(r.image_urls)
    ? r.image_urls.filter((u): u is string => typeof u === 'string' && u.length > 0)
    : []
  if (urls.length === 0 && typeof r.image_url === 'string' && r.image_url) urls.push(r.image_url)
  return urls
}

// ---- video_generator 结果解析(形状：{success, video_urls[], video_url, prompt, model, aspect_ratio, task_id}) ----

interface VideoGenResult {
  success?: boolean
  video_urls?: string[]
  video_url?: string
  prompt?: string
  model?: string
  aspect_ratio?: string
  task_id?: string
}

const parseVideoGenResult = (output?: string): VideoGenResult | null => {
  const parsed = parseMaybeJSON(output)
  if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
    return parsed as VideoGenResult
  }
  return null
}

const collectVideoUrls = (r: VideoGenResult | null): string[] => {
  if (!r) return []
  const urls = Array.isArray(r.video_urls)
    ? r.video_urls.filter((u): u is string => typeof u === 'string' && u.length > 0)
    : []
  if (urls.length === 0 && typeof r.video_url === 'string' && r.video_url) urls.push(r.video_url)
  return urls
}

const readArgString = (argsText: string | undefined, key: string): string | undefined => {
  const parsed = parseMaybeJSON(argsText)
  if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
    const v = (parsed as Record<string, unknown>)[key]
    if (typeof v === 'string' && v.trim()) return v.trim()
  }
  return undefined
}

// 尽力真下载(fetch→blob)；跨域取流失败退回新窗口打开。
const downloadImageUrl = async (url: string, index: number) => {
  try {
    const resp = await fetch(url)
    if (!resp.ok) throw new Error(String(resp.status))
    const blob = await resp.blob()
    const objectUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objectUrl
    a.download = `ai-image-${index + 1}.png`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(objectUrl)
  } catch {
    window.open(url, '_blank', 'noopener')
  }
}

// 尽力真下载视频(fetch→blob)；跨域取流失败退回新窗口打开。
const downloadVideoUrl = async (url: string, index: number) => {
  try {
    const resp = await fetch(url)
    if (!resp.ok) throw new Error(String(resp.status))
    const blob = await resp.blob()
    const objectUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objectUrl
    a.download = `ai-video-${index + 1}.mp4`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(objectUrl)
  } catch {
    window.open(url, '_blank', 'noopener')
  }
}

const ImageGenStepCard: React.FC<{
  step: Extract<MessageStep, { type: 'tool' }>
  title: string
  active?: boolean
  done: boolean
  images: string[]
  result: ImageGenResult | null
  toolProgress?: { progress?: number; progressMessage?: string }
  onRegenerate?: (prompt: string) => void
  onQuote?: (url: string, label?: string) => void
}> = ({ step, title, active, done, images, result, toolProgress, onRegenerate, onQuote }) => {
  const argPrompt = readArgString(step.arguments, 'prompt')
  const prompt = result?.prompt || argPrompt || ''
  const model = result?.model || readArgString(step.arguments, 'model')

  const header = (
    <Marker>
      <MarkerIcon>
        <ImageIcon />
      </MarkerIcon>
      <MarkerContent className={cn('font-medium', active && !done && 'text-foreground/80')}>
        {title}
      </MarkerContent>
      {active && !done && <Loader2 className="h-3 w-3 shrink-0 animate-spin text-primary" />}
    </Marker>
  )

  if (done) {
    const points = typeof result?.points === 'number' ? result.points : 0
    const single = images.length === 1
    return (
      <div className="min-w-0">
        {header}
        <div className="mt-1.5 space-y-2">
          <div className={single ? 'w-full max-w-[420px]' : 'grid grid-cols-2 gap-2'}>
            {images.map((url, i) => (
              <div
                key={url}
                className="group relative overflow-hidden rounded-lg border bg-muted/30"
              >
                <img
                  src={url}
                  alt={prompt ? `${prompt}（第 ${i + 1} 张）` : `生成图片 ${i + 1}`}
                  className="w-full cursor-zoom-in object-contain"
                  loading="lazy"
                  onClick={() => window.open(url, '_blank', 'noopener')}
                />
                <button
                  type="button"
                  onClick={() => void downloadImageUrl(url, i)}
                  className="absolute right-2 top-2 inline-flex items-center gap-1 rounded-md bg-background/80 px-2 py-1 text-xs text-foreground opacity-0 shadow-sm backdrop-blur transition-opacity group-hover:opacity-100"
                >
                  <Download className="h-3 w-3" />
                  下载
                </button>
              </div>
            ))}
          </div>
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs text-muted-foreground/70">
              以上内容由 AI 生成{points > 0 ? ` · 消耗 ${points} 积分` : ''}
            </span>
            <div className="flex shrink-0 items-center gap-1">
              {onQuote && images.length > 0 && (
                <button
                  type="button"
                  onClick={() => onQuote(images[0], prompt || '引用图片')}
                  className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-muted-foreground/70 transition-colors hover:bg-muted hover:text-foreground"
                >
                  <Quote className="h-3 w-3" />
                  引用
                </button>
              )}
              {onRegenerate && prompt && (
                <button
                  type="button"
                  onClick={() => onRegenerate(prompt)}
                  className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-muted-foreground/70 transition-colors hover:bg-muted hover:text-foreground"
                >
                  <RotateCcw className="h-3 w-3" />
                  重新生成
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    )
  }

  // 运行中占位：prompt 预览 + 模型 + 进度条/百分比 + progressMessage(缺省退化为脉冲动画)
  const rawPct = toolProgress?.progress
  const pct =
    typeof rawPct === 'number' && !Number.isNaN(rawPct)
      ? Math.max(0, Math.min(100, Math.round(rawPct)))
      : undefined
  const progressMessage = toolProgress?.progressMessage
  return (
    <div className="min-w-0">
      {header}
      <div className="mt-1.5 space-y-3 rounded-lg border bg-muted/30 p-3">
        {argPrompt ? (
          <p className="line-clamp-3 text-sm leading-6 text-foreground/80">{argPrompt}</p>
        ) : null}
        <div className="aspect-square w-full max-w-[420px] animate-pulse rounded-md bg-muted" />
        {pct !== undefined ? (
          <div className="space-y-1">
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
              <div
                className="h-full rounded-full bg-primary transition-all"
                style={{ width: `${pct}%` }}
              />
            </div>
            <div className="flex items-center justify-between text-xs text-muted-foreground/70">
              <span>{progressMessage || '正在生成图片…'}</span>
              <span>{pct}%</span>
            </div>
          </div>
        ) : (
          <div className="flex items-center gap-2 text-xs text-muted-foreground/70">
            <span className="inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-primary border-t-transparent" />
            {progressMessage || '正在生成图片…'}
          </div>
        )}
        {model ? <p className="text-xs text-muted-foreground/60">模型：{model}</p> : null}
      </div>
    </div>
  )
}

// ---- video_generator 工具步 → 内联视频卡(对标图卡：进度 → 视频 → AI 生成页脚 → 重新生成) ----

const VideoGenStepCard: React.FC<{
  step: Extract<MessageStep, { type: 'tool' }>
  title: string
  active?: boolean
  done: boolean
  videos: string[]
  result: VideoGenResult | null
  toolProgress?: { progress?: number; progressMessage?: string }
  onRegenerate?: (prompt: string) => void
}> = ({ step, title, active, done, videos, result, toolProgress, onRegenerate }) => {
  const argPrompt = readArgString(step.arguments, 'prompt')
  const prompt = result?.prompt || argPrompt || ''
  const model = result?.model || readArgString(step.arguments, 'model')

  const header = (
    <Marker>
      <MarkerIcon>
        <Clapperboard />
      </MarkerIcon>
      <MarkerContent className={cn('font-medium', active && !done && 'text-foreground/80')}>
        {title}
      </MarkerContent>
      {active && !done && <Loader2 className="h-3 w-3 shrink-0 animate-spin text-primary" />}
    </Marker>
  )

  if (done) {
    const src = videos[0]
    // 视频结果 JSON 无 points 字段 → 页脚不显示积分。
    return (
      <div className="min-w-0">
        {header}
        <div className="mt-1.5 space-y-2">
          <video
            src={src}
            controls
            className="w-full max-w-[480px] rounded-lg border bg-black"
          />
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs text-muted-foreground/70">以上内容由 AI 生成</span>
            <div className="flex shrink-0 items-center gap-1">
              <button
                type="button"
                onClick={() => void downloadVideoUrl(src, 0)}
                className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-muted-foreground/70 transition-colors hover:bg-muted hover:text-foreground"
              >
                <Download className="h-3 w-3" />
                下载
              </button>
              {onRegenerate && prompt && (
                <button
                  type="button"
                  onClick={() => onRegenerate(prompt)}
                  className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-muted-foreground/70 transition-colors hover:bg-muted hover:text-foreground"
                >
                  <RotateCcw className="h-3 w-3" />
                  重新生成
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    )
  }

  // 运行中占位：prompt 预览 + 模型 + 进度条/百分比 + progressMessage(缺省退化为脉冲动画)
  const rawPct = toolProgress?.progress
  const pct =
    typeof rawPct === 'number' && !Number.isNaN(rawPct)
      ? Math.max(0, Math.min(100, Math.round(rawPct)))
      : undefined
  const progressMessage = toolProgress?.progressMessage
  return (
    <div className="min-w-0">
      {header}
      <div className="mt-1.5 space-y-3 rounded-lg border bg-muted/30 p-3">
        {argPrompt ? (
          <p className="line-clamp-3 text-sm leading-6 text-foreground/80">{argPrompt}</p>
        ) : null}
        <div className="aspect-video w-full max-w-[480px] animate-pulse rounded-md bg-muted" />
        {pct !== undefined ? (
          <div className="space-y-1">
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
              <div
                className="h-full rounded-full bg-primary transition-all"
                style={{ width: `${pct}%` }}
              />
            </div>
            <div className="flex items-center justify-between text-xs text-muted-foreground/70">
              <span>{progressMessage || '正在生成视频…'}</span>
              <span>{pct}%</span>
            </div>
          </div>
        ) : (
          <div className="flex items-center gap-2 text-xs text-muted-foreground/70">
            <span className="inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-primary border-t-transparent" />
            {progressMessage || '正在生成视频…'}
          </div>
        )}
        {model ? <p className="text-xs text-muted-foreground/60">模型：{model}</p> : null}
      </div>
    </div>
  )
}

// ---- music_generator / voice_generator 结果解析(音频) ----
// music: {success, audio_urls[], audio_url, title, cover_url, prompt, model}
// voice: {success, audio_url, text, model}
interface AudioGenResult {
  success?: boolean
  audio_urls?: string[]
  audio_url?: string
  title?: string
  cover_url?: string
  prompt?: string
  text?: string
  model?: string
}

const parseAudioGenResult = (output?: string): AudioGenResult | null => {
  const parsed = parseMaybeJSON(output)
  if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
    return parsed as AudioGenResult
  }
  return null
}

const collectAudioUrls = (r: AudioGenResult | null): string[] => {
  if (!r) return []
  const urls = Array.isArray(r.audio_urls)
    ? r.audio_urls.filter((u): u is string => typeof u === 'string' && u.length > 0)
    : []
  if (urls.length === 0 && typeof r.audio_url === 'string' && r.audio_url) urls.push(r.audio_url)
  return urls
}

const downloadAudioUrl = async (url: string, index: number) => {
  try {
    const resp = await fetch(url)
    if (!resp.ok) throw new Error(String(resp.status))
    const blob = await resp.blob()
    const objectUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objectUrl
    a.download = `ai-audio-${index + 1}.mp3`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(objectUrl)
  } catch {
    window.open(url, '_blank', 'noopener')
  }
}

// ---- music/voice 工具步 → 内联音频卡(进度 → 音频播放器 → AI 生成页脚 → 重新生成) ----
const AudioGenStepCard: React.FC<{
  step: Extract<MessageStep, { type: 'tool' }>
  title: string
  kind: 'music' | 'voice'
  active?: boolean
  done: boolean
  audios: string[]
  result: AudioGenResult | null
  toolProgress?: { progress?: number; progressMessage?: string }
  onRegenerate?: (prompt: string) => void
}> = ({ step, title, kind, active, done, audios, result, toolProgress, onRegenerate }) => {
  const argPrompt =
    readArgString(step.arguments, 'prompt') || readArgString(step.arguments, 'text')
  const prompt = result?.prompt || result?.text || argPrompt || ''
  const Icon = kind === 'music' ? Music : AudioLines

  const header = (
    <Marker>
      <MarkerIcon>
        <Icon />
      </MarkerIcon>
      <MarkerContent className={cn('font-medium', active && !done && 'text-foreground/80')}>
        {title}
      </MarkerContent>
      {active && !done && <Loader2 className="h-3 w-3 shrink-0 animate-spin text-primary" />}
    </Marker>
  )

  if (done) {
    return (
      <div className="min-w-0">
        {header}
        <div className="mt-1.5 space-y-2">
          {result?.title && kind === 'music' ? (
            <div className="flex items-center gap-2">
              {result.cover_url ? (
                <img
                  src={result.cover_url}
                  alt={result.title}
                  className="h-11 w-11 shrink-0 rounded-md border object-cover"
                />
              ) : null}
              <span className="truncate text-sm font-medium text-foreground/90">
                {result.title}
              </span>
            </div>
          ) : null}
          {audios.map((src, i) => (
            <audio key={i} src={src} controls className="w-full max-w-[420px]" />
          ))}
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs text-muted-foreground/70">以上内容由 AI 生成</span>
            <div className="flex shrink-0 items-center gap-1">
              <button
                type="button"
                onClick={() => void downloadAudioUrl(audios[0], 0)}
                className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-muted-foreground/70 transition-colors hover:bg-muted hover:text-foreground"
              >
                <Download className="h-3 w-3" />
                下载
              </button>
              {onRegenerate && prompt && (
                <button
                  type="button"
                  onClick={() => onRegenerate(prompt)}
                  className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-muted-foreground/70 transition-colors hover:bg-muted hover:text-foreground"
                >
                  <RotateCcw className="h-3 w-3" />
                  重新生成
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    )
  }

  const rawPct = toolProgress?.progress
  const pct =
    typeof rawPct === 'number' && !Number.isNaN(rawPct)
      ? Math.max(0, Math.min(100, Math.round(rawPct)))
      : undefined
  const progressMessage = toolProgress?.progressMessage
  const runningHint = kind === 'music' ? '正在生成音乐…' : '正在合成配音…'
  return (
    <div className="min-w-0">
      {header}
      <div className="mt-1.5 space-y-3 rounded-lg border bg-muted/30 p-3">
        {argPrompt ? (
          <p className="line-clamp-3 text-sm leading-6 text-foreground/80">{argPrompt}</p>
        ) : null}
        {pct !== undefined ? (
          <div className="space-y-1">
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
              <div
                className="h-full rounded-full bg-primary transition-all"
                style={{ width: `${pct}%` }}
              />
            </div>
            <div className="flex items-center justify-between text-xs text-muted-foreground/70">
              <span>{progressMessage || runningHint}</span>
              <span>{pct}%</span>
            </div>
          </div>
        ) : (
          <div className="flex items-center gap-2 text-xs text-muted-foreground/70">
            <span className="inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-primary border-t-transparent" />
            {progressMessage || runningHint}
          </div>
        )}
      </div>
    </div>
  )
}

/** tool 步：动作名标签 + 可折叠输出详情。 */
// 从 code_interpreter 输出文本里抽取 Markdown 图片 URL(![...](url))，内联渲染图表。
const extractMarkdownImageUrls = (output?: string): string[] => {
  if (!output) return []
  const urls: string[] = []
  const re = /!\[[^\]]*\]\((https?:\/\/[^)\s]+)\)/g
  let m: RegExpExecArray | null
  while ((m = re.exec(output)) !== null) urls.push(m[1])
  return urls
}

// ---- code_interpreter 工具步 → 内联图表(always visible) + 折叠代码输出文本 ----
const CodeInterpreterStepCard: React.FC<{
  step: Extract<MessageStep, { type: 'tool' }>
  title: string
  images: string[]
  active?: boolean
}> = ({ step, title, images, active }) => {
  const [open, setOpen] = useState(false)
  const textOnly = (step.output || '').replace(/!\[[^\]]*\]\([^)]*\)/g, '').trim()
  return (
    <div>
      <Marker>
        <MarkerIcon>
          <Wrench />
        </MarkerIcon>
        <MarkerContent className={cn('font-medium', active && 'text-foreground/80')}>{title}</MarkerContent>
        {active && <Loader2 className="h-3 w-3 shrink-0 animate-spin text-primary" />}
      </Marker>
      <div className="mt-1.5 space-y-2">
        {images.map((u, i) => (
          // eslint-disable-next-line @next/next/no-img-element
          <img key={i} src={u} alt="chart" loading="lazy" className="max-w-full rounded-md border bg-white" />
        ))}
        {textOnly && (
          <Collapsible open={open} onOpenChange={setOpen}>
            <CollapsibleTrigger className="cursor-pointer text-[11px] text-muted-foreground/70 hover:text-foreground">
              {open ? '收起代码输出' : '查看代码输出'}
            </CollapsibleTrigger>
            <CollapsibleContent>
              <pre className="mt-1 max-h-60 overflow-auto whitespace-pre-wrap break-words rounded-md border bg-muted/40 p-2 text-xs leading-relaxed text-foreground/80">
                {textOnly}
              </pre>
            </CollapsibleContent>
          </Collapsible>
        )}
      </div>
    </div>
  )
}

const ToolStepBlock: React.FC<{
  step: Extract<MessageStep, { type: 'tool' }>
  active?: boolean
  toolProgress?: { progress?: number; progressMessage?: string }
  onRegenerate?: (prompt: string) => void
  onQuote?: (url: string, label?: string) => void
}> = ({ step, active, toolProgress, onRegenerate, onQuote }) => {
  const [open, setOpen] = useState(false)
  const meta = getToolVisualMeta({ name: step.name, arguments: step.arguments })

  // image_generator：不走默认折叠 JSON，改渲染内联图卡。
  // 完成态(可解析 + success + 有图) 或 运行中 → 图卡；失败/无图 → 落回默认折叠(错误可见)。
  if (meta.type === 'image_generator') {
    const imgResult = parseImageGenResult(step.output)
    const imgUrls = collectImageUrls(imgResult)
    const imgDone = !!(imgResult && imgResult.success && imgUrls.length > 0)
    if (imgDone || active) {
      return (
        <ImageGenStepCard
          step={step}
          title={meta.title}
          active={active}
          done={imgDone}
          images={imgUrls}
          result={imgResult}
          toolProgress={toolProgress}
          onRegenerate={onRegenerate}
          onQuote={onQuote}
        />
      )
    }
  }

  // video_generator：完成态(可解析 + success + 有视频) 或 运行中 → 视频卡；失败/无视频 → 落回默认折叠。
  if (meta.type === 'video_generator') {
    const vidResult = parseVideoGenResult(step.output)
    const vidUrls = collectVideoUrls(vidResult)
    const vidDone = !!(vidResult && vidResult.success && vidUrls.length > 0)
    if (vidDone || active) {
      return (
        <VideoGenStepCard
          step={step}
          title={meta.title}
          active={active}
          done={vidDone}
          videos={vidUrls}
          result={vidResult}
          toolProgress={toolProgress}
          onRegenerate={onRegenerate}
        />
      )
    }
  }

  // music_generator / voice_generator：完成态(可解析 + success + 有音频) 或 运行中 → 音频卡；否则落回默认折叠。
  if (meta.type === 'music_generator' || meta.type === 'voice_generator') {
    const audioResult = parseAudioGenResult(step.output)
    const audioUrls = collectAudioUrls(audioResult)
    const audioDone = !!(audioResult && audioResult.success && audioUrls.length > 0)
    if (audioDone || active) {
      return (
        <AudioGenStepCard
          step={step}
          title={meta.title}
          kind={meta.type === 'music_generator' ? 'music' : 'voice'}
          active={active}
          done={audioDone}
          audios={audioUrls}
          result={audioResult}
          toolProgress={toolProgress}
          onRegenerate={onRegenerate}
        />
      )
    }
  }

  // code_interpreter 图表 / browser_screenshot 截图：输出含 ![](url) 时内联展示图 + 折叠文本。
  // 注意只匹配这两个工具名——browser_view/navigate 的正文里也有网页自带的 ![](...) 图，不该当大图卡渲染。
  if (step.name === 'code_interpreter' || step.name === 'browser_screenshot') {
    const imgUrls = extractMarkdownImageUrls(step.output)
    if (imgUrls.length > 0) {
      return <CodeInterpreterStepCard step={step} title={meta.title} images={imgUrls} active={active} />
    }
  }

  const query = extractQuery(step.arguments)
  const searchHits =
    meta.type === 'knowledge_base' ||
    String(step.name || '')
      .toLowerCase()
      .match(/search|web|knowledge/)
      ? tryParseSearchHits(step.output)
      : null
  const { text, isFallbackArgs } = resolveToolDetail({
    name: step.name,
    arguments: step.arguments,
    output: step.output,
  })
  const hasDetail = (searchHits && searchHits.length > 0) || text.length > 0

  return (
    <Collapsible open={open} onOpenChange={setOpen}>
      <CollapsibleTrigger
        disabled={!hasDetail}
        className={cn('w-full text-left', hasDetail && 'cursor-pointer')}
      >
        <Marker className={cn(hasDetail && 'transition-colors hover:text-foreground')}>
          <MarkerIcon>
            <Wrench />
          </MarkerIcon>
          <MarkerContent className={cn('font-medium', active && 'text-foreground/80')}>
            {meta.title}
          </MarkerContent>
          {query && (
            <span className="truncate font-normal text-muted-foreground/70">「{query}」</span>
          )}
          {active && <Loader2 className="h-3 w-3 shrink-0 animate-spin text-primary" />}
          {hasDetail && (
            <ChevronRight
              className={cn(
                'h-3.5 w-3.5 flex-shrink-0 text-muted-foreground/60 transition-transform duration-200',
                open && 'rotate-90'
              )}
            />
          )}
        </Marker>
      </CollapsibleTrigger>
      {hasDetail && (
        <CollapsibleContent>
          <div className="mt-1.5 rounded-md border bg-muted/40 p-2">
            {searchHits && searchHits.length > 0 ? (
              <SearchHitsList hits={searchHits} />
            ) : (
              <>
                {isFallbackArgs && (
                  <div className="mb-1 text-[11px] font-medium text-muted-foreground/70">调用参数</div>
                )}
                <pre className="max-h-60 overflow-auto whitespace-pre-wrap break-words text-xs leading-relaxed text-foreground/80">
                  {text}
                </pre>
              </>
            )}
          </div>
        </CollapsibleContent>
      )}
    </Collapsible>
  )
}

export const ThoughtTimeline: React.FC<ThoughtTimelineProps> = ({
  steps,
  isStreaming,
  contentStarted,
  className,
  onRegenerate,
  onQuote,
  toolProgress,
}) => {
  const visibleSteps = steps.filter((s) => {
    if (s.type === 'tool') return !HIDDEN_TOOL_NAMES.has(String(s.name || ''))
    if (s.type === 'artifact') return true
    return typeof s.text === 'string' && s.text.trim().length > 0
  })

  if (visibleSteps.length === 0) return null

  // 严格按真实发生顺序渲染(类 Claude 交错流)：正文/工具/造物各自成块按序，
  // 相邻的推理步合并为同一个思考块（工具打断后的新推理是新块）。
  type TimelineBlock =
    | { kind: 'reasoning'; text: string; summary?: string }
    | { kind: 'step'; step: MessageStep }
  const blocks: TimelineBlock[] = []
  for (const s of visibleSteps) {
    if (s.type === 'reasoning') {
      const last = blocks[blocks.length - 1]
      if (last && last.kind === 'reasoning') {
        last.text += `\n\n${s.text.trim()}`
        if (s.summary) last.summary = s.summary
      } else {
        blocks.push({ kind: 'reasoning', text: s.text.trim(), summary: s.summary })
      }
      continue
    }
    blocks.push({ kind: 'step', step: s })
  }

  const lastBlock = blocks[blocks.length - 1]

  return (
    <div className={cn('mb-3 flex w-full flex-col gap-3', className)}>
      {blocks.map((block, index) => {
        const isLast = block === lastBlock

        if (block.kind === 'reasoning') {
          // 该思考块还在进行：流式中、是最后一个块、且正文还没接管
          const active = !!isStreaming && isLast && !contentStarted
          return (
            <div key={index} className="min-w-0">
              <ReasoningCollapsible text={block.text} active={active} summary={block.summary} />
            </div>
          )
        }

        const step = block.step

        if (step.type === 'text') {
          // 正文片段：全尺寸正文样式(prose)；压紧 hr/标题/列表的默认大间距
          // (typography 默认 hr my-[3em]、h2 mt-[2em]，模型正文爱用 --- 和 ## 会撑出大片空白)
          return (
            <div
              key={index}
              className="prose dark:prose-invert min-w-0 max-w-none break-words leading-relaxed prose-p:my-2 prose-hr:my-4 prose-headings:mb-2 prose-headings:mt-4 prose-ul:my-2 prose-ol:my-2 prose-li:my-0.5 prose-table:my-3"
            >
              <ReactMarkdown remarkPlugins={[remarkGfm]} components={markdownCodeComponents}>
                {step.text.trim()}
              </ReactMarkdown>
            </div>
          )
        }

        if (step.type === 'artifact') {
          return (
            <div key={index} className="min-w-0">
              <Marker>
                <MarkerIcon>
                  <FileCode2 />
                </MarkerIcon>
                <MarkerContent className="font-medium">创建造物</MarkerContent>
              </Marker>
              <div className="mt-1.5">
                <ArtifactCard
                  artifact={{
                    artifactId: step.artifactId,
                    version: step.artifactVersion,
                    title: step.artifactTitle,
                    type: step.artifactType,
                  }}
                />
              </div>
            </div>
          )
        }

        if (step.type === 'tool') {
          const active = !!isStreaming && isLast
          return (
            <div key={index} className="min-w-0">
              <ToolStepBlock
                step={step}
                active={active}
                toolProgress={toolProgress}
                onRegenerate={onRegenerate}
                onQuote={onQuote}
              />
            </div>
          )
        }

        return null
      })}
    </div>
  )
}
