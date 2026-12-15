import { useState } from 'react'
import { Check, Clipboard } from 'lucide-react'
import { copyText } from '@/lib/clipboard'
import { cn } from '@/lib/utils'

/**
 * 对话正文里的围栏代码块：带语言标签 + 复制按钮。
 *
 * 为什么不直接用 markdown 默认的 <pre><code>：默认渲染没有复制入口，用户只能手选文本，
 * 长代码/横向滚动时几乎选不全。这里统一成「头部条(语言 + 复制) + 代码体」。
 *
 * 用法：作为 ReactMarkdown 的 components 传入 —— `components={markdownCodeComponents}`。
 */
export const MarkdownCodeBlock = ({
  code,
  language,
  className,
  children,
}: {
  code: string
  language?: string
  className?: string
  children: React.ReactNode
}) => {
  const [copied, setCopied] = useState(false)

  const handleCopy = async () => {
    if (await copyText(code)) {
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    }
  }

  return (
    <div className="not-prose relative my-3 overflow-hidden rounded-md border border-border">
      <div className="flex items-center justify-between bg-muted/50 px-3 py-1.5">
        <span className="font-mono text-xs text-muted-foreground">{language || 'code'}</span>
        <button
          type="button"
          onClick={handleCopy}
          aria-label="复制代码"
          title="复制代码"
          className="flex items-center gap-1 rounded border border-border px-2 py-1 text-xs text-muted-foreground hover:bg-accent hover:text-foreground"
        >
          {copied ? (
            <>
              <Check size={14} />
              <span>已复制</span>
            </>
          ) : (
            <>
              <Clipboard size={14} />
              <span>复制</span>
            </>
          )}
        </button>
      </div>
      <pre className="overflow-x-auto border-t border-border bg-transparent p-4 text-sm">
        <code className={cn('font-mono', className)}>{children}</code>
      </pre>
    </div>
  )
}

/**
 * 从 react-markdown 的 code 节点还原纯文本（用于复制）。
 */
const extractText = (node: any, children: React.ReactNode): string => {
  const fromNode = (n: any): string => {
    if (!n) return ''
    if (typeof n.value === 'string') return n.value
    if (Array.isArray(n.children)) return n.children.map(fromNode).join('')
    return ''
  }
  const viaNode = fromNode(node)
  if (viaNode) return viaNode
  if (typeof children === 'string') return children
  if (Array.isArray(children)) return children.map((c) => (typeof c === 'string' ? c : '')).join('')
  return ''
}

/**
 * 传给 ReactMarkdown 的 components：把围栏代码块换成带复制按钮的版本，行内代码保持轻量样式。
 *
 * 行内 vs 围栏的判定：react-markdown v9 不再下发 `inline`，且「没写语言的 ```」也没有
 * language-* class —— 只看 class 会把它误判成行内代码。这里补一条「节点跨多行即围栏」的判定。
 */
export const markdownCodeComponents = {
  // 代码块自带 <pre>，透传掉 markdown 默认的 pre，避免 pre 套 pre
  pre: ({ children }: any) => <>{children}</>,
  code: ({ node, inline, className, children, ...props }: any) => {
    const language = /language-(\w+)/.exec(className || '')?.[1]
    const start = node?.position?.start?.line
    const end = node?.position?.end?.line
    const isFenced =
      !!language || (typeof start === 'number' && typeof end === 'number' && end > start)

    if (inline || !isFenced) {
      return (
        <code className="rounded bg-muted px-1 py-0.5 font-mono text-sm" {...props}>
          {children}
        </code>
      )
    }

    return (
      <MarkdownCodeBlock
        code={extractText(node, children).replace(/\n$/, '')}
        language={language}
        className={className}
      >
        {children}
      </MarkdownCodeBlock>
    )
  },
}
