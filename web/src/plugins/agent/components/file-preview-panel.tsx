import { useEffect, useRef } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Clipboard, Download, FileText, Loader2, X } from 'lucide-react'
import useArtifactStore from '../store/use-artifact-store'

/** 粘贴文本附件的固定命名模式(输入框大段粘贴收成的 .txt)，据此走 PASTED 专属展示 */
export const isPastedTextFile = (name: string) => /^粘贴文本-\d{6}\.txt$/.test(name)

/** 拉取文本附件内容(共享缓存)：PASTED 卡预览与右侧面板复用同一份 */
function usePastedText(url: string, enabled = true) {
  return useQuery({
    queryKey: ['filePreviewText', url],
    queryFn: async () => {
      const resp = await fetch(url)
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
      const raw = await resp.text()
      return raw.length > 500_000 ? raw.slice(0, 500_000) + '\n\n…(内容过长已截断)' : raw
    },
    enabled: enabled && !!url,
    retry: false,
    staleTime: 5 * 60 * 1000,
  })
}

/**
 * PastedTextCard 消息里的粘贴内容卡(类 Claude PASTED)：
 * 文本预览片段 + PASTED 徽标，点击在右侧面板打开「粘贴内容」全文。
 */
export function PastedTextCard({ url, name }: { url: string; name: string }) {
  const openFilePreview = useArtifactStore((s) => s.openFilePreview)
  const { data: text } = usePastedText(url)
  return (
    <button
      type="button"
      onClick={() => openFilePreview({ url, name, pasted: true })}
      className="w-48 rounded-xl border bg-background p-2.5 text-left shadow-sm transition-colors hover:bg-muted/50"
    >
      <p className="line-clamp-4 whitespace-pre-wrap break-all text-[11px] leading-snug text-muted-foreground">
        {text ? text.slice(0, 240) : '…'}
      </p>
      <span className="mt-1.5 inline-block rounded border bg-background px-1.5 py-0.5 text-[10px] font-semibold tracking-wide text-foreground/70">
        PASTED
      </span>
    </button>
  )
}

/** 按 mime/文件名/URL 后缀归类预览方式 */
type PreviewKind = 'pdf' | 'image' | 'text' | 'docx' | 'audio' | 'video' | 'other'

/** 从 URL 提取扩展名(小写，不含点)；无法解析返回空串 */
function extFromUrl(url: string): string {
  try {
    const path = new URL(url).pathname
    const base = path.split('/').pop() || ''
    if (!base.includes('.')) return ''
    return (base.split('.').pop() || '').toLowerCase()
  } catch {
    return ''
  }
}

/**
 * deriveFileMeta 附件展示元信息：存量消息的 file_url 分片可能没有 name 字段，
 * 从 URL 路径兜底解析(解码中文 + 去掉上传时拼的时间戳前缀)。
 */
export function deriveFileMeta(url: string, name?: string): { name: string; ext: string } {
  let display = (name || '').trim()
  if (!display || display === '文件') {
    try {
      const base = decodeURIComponent(new URL(url).pathname.split('/').pop() || '')
      display = base.replace(/^\d{10,}-/, '') || '文件'
    } catch {
      display = '文件'
    }
  }
  const dotExt = display.includes('.') ? (display.split('.').pop() || '').toLowerCase() : ''
  const ext = /^[a-z0-9]{1,5}$/.test(dotExt) ? dotExt : extFromUrl(url)
  return { name: display, ext }
}

function detectKind(url: string, name: string, mime?: string): PreviewKind {
  const m = (mime || '').toLowerCase()
  const { ext } = deriveFileMeta(url, name)
  if (m.includes('pdf') || ext === 'pdf') return 'pdf'
  if (m.startsWith('image/') || ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg'].includes(ext)) return 'image'
  if (ext === 'docx') return 'docx'
  if (m.startsWith('audio/') || ['mp3', 'wav', 'm4a', 'ogg'].includes(ext)) return 'audio'
  if (m.startsWith('video/') || ['mp4', 'webm', 'mov'].includes(ext)) return 'video'
  if (
    m.startsWith('text/') ||
    m.includes('json') ||
    ['txt', 'md', 'markdown', 'log', 'json', 'csv', 'xml', 'yaml', 'yml', 'go', 'ts', 'tsx', 'js', 'py', 'sql', 'sh'].includes(ext)
  )
    return 'text'
  return 'other'
}

/**
 * docx 客户端渲染(docx-preview)：浏览器里直接画出文档原貌，零后端依赖。
 * 按真实页宽渲染后整页等比缩放适配面板宽度(类 Claude)，面板拖宽时自动重算。
 */
function DocxView({ url }: { url: string }) {
  const outerRef = useRef<HTMLDivElement>(null)
  const innerRef = useRef<HTMLDivElement>(null)
  const { data: blob, isPending, isError } = useQuery({
    queryKey: ['filePreviewBlob', url],
    queryFn: async () => {
      const resp = await fetch(url)
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
      return resp.blob()
    },
    retry: false,
    staleTime: 5 * 60 * 1000,
  })

  useEffect(() => {
    if (!blob || !innerRef.current || !outerRef.current) return
    let cancelled = false
    const inner = innerRef.current
    const outer = outerRef.current

    // 整页等比缩放：transform 不改变布局盒尺寸，用负 margin 收回缩放腾出的空白
    const applyScale = () => {
      inner.style.transform = ''
      inner.style.width = ''
      inner.style.marginBottom = ''
      inner.style.marginRight = ''
      const natural = inner.scrollWidth
      const avail = outer.clientWidth
      if (natural > avail && natural > 0 && avail > 0) {
        const scale = avail / natural
        inner.style.width = `${natural}px`
        inner.style.transformOrigin = 'top left'
        inner.style.transform = `scale(${scale})`
        inner.style.marginBottom = `${-inner.scrollHeight * (1 - scale)}px`
        inner.style.marginRight = `${-natural * (1 - scale)}px`
      }
    }

    import('docx-preview').then(({ renderAsync }) => {
      if (cancelled) return
      inner.innerHTML = ''
      renderAsync(blob, inner, undefined, {
        inWrapper: true,
        ignoreWidth: false,
        ignoreHeight: true,
        experimental: true,
      })
        .then(() => !cancelled && applyScale())
        .catch(() => {
          inner.innerHTML = '<p style="padding:24px;color:var(--muted-foreground)">文档渲染失败，请下载查看</p>'
        })
    })

    const ro = new ResizeObserver(() => applyScale())
    ro.observe(outer)
    return () => {
      cancelled = true
      ro.disconnect()
    }
  }, [blob])

  if (isPending)
    return (
      <div className="flex h-full items-center justify-center">
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
      </div>
    )
  if (isError)
    return <p className="p-6 text-sm text-muted-foreground">文件读取失败，请下载查看</p>
  // docx-preview 输出自带纸张样式，外层浅灰底衬出页面；overflow-hidden 防缩放余量露出横向滚动
  return (
    <div ref={outerRef} className="min-h-full overflow-hidden bg-muted/30">
      <div
        ref={innerRef}
        // docx-wrapper 默认 flex 居中摆放页面，与左上角锚点的等比缩放冲突(左缘被裁)：改块级左对齐
        className="[&_.docx-wrapper]:!block [&_.docx-wrapper]:!bg-transparent [&_.docx-wrapper]:!p-3 [&_.docx-wrapper>section.docx]:!mx-0"
      />
    </div>
  )
}

/**
 * FilePreviewPanel 右侧面板的文件预览(类 Claude 文件即开即览)：
 * 消息里的文件卡片/「对话内容」目录文件项点击后打开。
 * PDF 浏览器原生渲染(隐藏工具栏取干净排版)、docx 客户端渲染、图片直渲、
 * 文本类拉取内容渲染、音视频原生控件，其余给下载入口。
 */
export function FilePreviewPanel() {
  const { previewFile, setArtifactsVisible, setPanelView } = useArtifactStore()

  const meta = previewFile ? deriveFileMeta(previewFile.url, previewFile.name) : { name: '', ext: '' }
  const isPasted = !!previewFile?.pasted || (previewFile ? isPastedTextFile(meta.name) : false)
  const kind = previewFile ? (isPasted ? 'text' : detectKind(previewFile.url, previewFile.name, previewFile.mime)) : 'other'

  // 文本类内容按需拉取(500KB 截断防大文件卡死)；与消息里的 PASTED 卡共享缓存
  const { data: textContent, isPending } = usePastedText(previewFile?.url || '', !!previewFile && kind === 'text')

  if (!previewFile) return null

  // 粘贴内容元信息(类 Claude：大小 · 行数 · 来源格式提示)
  const pastedMeta =
    isPasted && textContent
      ? `${(new Blob([textContent]).size / 1024).toFixed(1)} KB · ${textContent.split('\n').length} 行`
      : ''

  const close = () => {
    setArtifactsVisible(false)
    setPanelView('artifact')
  }

  return (
    <div className="flex h-full flex-col bg-background">
      {/* 头部：文件名/粘贴内容 + 元信息 + 下载 + 关闭 */}
      <div className="flex items-center gap-2 border-b px-4 py-3">
        {isPasted ? (
          <Clipboard className="size-4 shrink-0 text-muted-foreground" />
        ) : (
          <FileText className="size-4 shrink-0 text-muted-foreground" />
        )}
        <span className="min-w-0 flex-1 truncate text-sm font-medium">
          {isPasted ? '粘贴内容' : meta.name}
          {isPasted
            ? pastedMeta && (
                <span className="ml-1.5 text-xs font-normal text-muted-foreground">{pastedMeta}</span>
              )
            : meta.ext && (
                <span className="ml-1.5 text-xs font-normal text-muted-foreground">· {meta.ext.toUpperCase()}</span>
              )}
        </span>
        <Button variant="ghost" size="icon" className="size-8" title="下载" asChild>
          <a href={previewFile.url} target="_blank" rel="noopener noreferrer" download={meta.name}>
            <Download className="size-4" />
          </a>
        </Button>
        <Button variant="ghost" size="icon" className="size-8" title="关闭" onClick={close}>
          <X className="size-4" />
        </Button>
      </div>

      {/* 内容区 */}
      <div className="min-h-0 flex-1 overflow-auto">
        {kind === 'pdf' && (
          // 浏览器原生 PDF 渲染；#toolbar=0 隐藏内置工具栏，取 Claude 式干净排版
          <iframe
            src={`${previewFile.url}#toolbar=0&navpanes=0`}
            title={meta.name}
            className="h-full w-full border-0"
          />
        )}
        {kind === 'docx' && <DocxView url={previewFile.url} />}
        {kind === 'image' && (
          <div className="flex h-full items-center justify-center p-4">
            <img src={previewFile.url} alt={meta.name} className="max-h-full max-w-full object-contain" />
          </div>
        )}
        {kind === 'audio' && (
          <div className="flex h-full items-center justify-center p-6">
            <audio src={previewFile.url} controls className="w-full max-w-md" />
          </div>
        )}
        {kind === 'video' && (
          <div className="flex h-full items-center justify-center bg-black/90 p-2">
            <video src={previewFile.url} controls className="max-h-full max-w-full" />
          </div>
        )}
        {kind === 'text' &&
          (isPending ? (
            <div className="flex h-full items-center justify-center">
              <Loader2 className="size-6 animate-spin text-muted-foreground" />
            </div>
          ) : (
            <pre className="whitespace-pre-wrap break-words px-6 py-4 font-mono text-xs leading-relaxed text-foreground/90">
              {textContent ?? '(内容读取失败)'}
            </pre>
          ))}
        {kind === 'other' && (
          <div className="flex h-full flex-col items-center justify-center gap-3 text-muted-foreground">
            <FileText className="size-10" />
            <p className="text-sm">该文件类型暂不支持在线预览</p>
            <Button variant="outline" size="sm" asChild>
              <a href={previewFile.url} target="_blank" rel="noopener noreferrer" download={meta.name}>
                <Download className="mr-1.5 size-4" />
                下载文件
              </a>
            </Button>
          </div>
        )}
      </div>
    </div>
  )
}
