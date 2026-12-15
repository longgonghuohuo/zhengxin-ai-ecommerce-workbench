import { useMemo, useState } from 'react'
import ReactMarkdown from 'react-markdown'
import { ChevronDown, Code2, Eye, FileText, Folder } from 'lucide-react'
import { Light as SyntaxHighlighter } from 'react-syntax-highlighter'
import { atomOneDark } from 'react-syntax-highlighter/dist/esm/styles/hljs'
import hljsPython from 'react-syntax-highlighter/dist/esm/languages/hljs/python'
import hljsJavascript from 'react-syntax-highlighter/dist/esm/languages/hljs/javascript'
import hljsTypescript from 'react-syntax-highlighter/dist/esm/languages/hljs/typescript'
import hljsBash from 'react-syntax-highlighter/dist/esm/languages/hljs/bash'
import hljsJson from 'react-syntax-highlighter/dist/esm/languages/hljs/json'
import hljsYaml from 'react-syntax-highlighter/dist/esm/languages/hljs/yaml'
import hljsMarkdown from 'react-syntax-highlighter/dist/esm/languages/hljs/markdown'
import hljsXml from 'react-syntax-highlighter/dist/esm/languages/hljs/xml'
import hljsCss from 'react-syntax-highlighter/dist/esm/languages/hljs/css'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { SkillFile } from '../types/agent-skill'

// Light 构建按需注册语言(体积友好)
SyntaxHighlighter.registerLanguage('python', hljsPython)
SyntaxHighlighter.registerLanguage('javascript', hljsJavascript)
SyntaxHighlighter.registerLanguage('typescript', hljsTypescript)
SyntaxHighlighter.registerLanguage('bash', hljsBash)
SyntaxHighlighter.registerLanguage('json', hljsJson)
SyntaxHighlighter.registerLanguage('yaml', hljsYaml)
SyntaxHighlighter.registerLanguage('markdown', hljsMarkdown)
SyntaxHighlighter.registerLanguage('xml', hljsXml)
SyntaxHighlighter.registerLanguage('css', hljsCss)

const isMarkdown = (name: string) => /\.(md|markdown)$/i.test(name) || name === 'SKILL.md'
const isHTML = (name: string) => /\.(html?|svg)$/i.test(name)

// 扩展名 → 高亮语言(未识别的按纯文本,仍有行号)
const langOf = (name: string): string => {
  const ext = (name.split('.').pop() || '').toLowerCase()
  const map: Record<string, string> = {
    py: 'python',
    js: 'javascript',
    jsx: 'javascript',
    mjs: 'javascript',
    ts: 'typescript',
    tsx: 'typescript',
    sh: 'bash',
    bash: 'bash',
    json: 'json',
    yml: 'yaml',
    yaml: 'yaml',
    md: 'markdown',
    markdown: 'markdown',
    html: 'xml',
    htm: 'xml',
    xml: 'xml',
    svg: 'xml',
    css: 'css',
  }
  return map[ext] || 'plaintext'
}

/** Claude 式暗色代码视图：行号 + 按扩展名语法高亮 */
function CodeView({ code, fileName }: { code: string; fileName: string }) {
  return (
    <SyntaxHighlighter
      language={langOf(fileName)}
      style={atomOneDark}
      showLineNumbers
      wrapLongLines
      customStyle={{
        margin: 0,
        padding: '16px 12px',
        background: '#1c1d21',
        fontSize: 12,
        lineHeight: 1.6,
        borderRadius: 0,
      }}
      lineNumberStyle={{
        minWidth: '2.5em',
        paddingRight: '1.2em',
        color: '#5c6370',
        userSelect: 'none',
      }}
      codeTagProps={{ style: { fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace' } }}
    >
      {code}
    </SyntaxHighlighter>
  )
}

/**
 * Claude 式技能文件查看器(只读)：顶部文件下拉(SKILL.md 置顶 + 目录分组) + 预览(眼睛)/源码(</>)切换。
 * SKILL.md 即技能正文(content 字段)；files 是自带文件树。
 */
export function SkillFilesViewer({
  content,
  files,
  className,
}: {
  content: string
  files: SkillFile[]
  className?: string
}) {
  // -1 = SKILL.md；>=0 = files 下标
  const [selected, setSelected] = useState(-1)
  // 视图模式：md 默认预览，其它文件只有源码
  const [mode, setMode] = useState<'preview' | 'source'>('preview')

  const current = selected >= 0 && selected < files.length ? files[selected] : null
  const currentName = current
    ? (current.path || '').split('/').pop() || `文件${selected + 1}`
    : 'SKILL.md'
  const currentText = current ? current.content : content
  const canPreview = isMarkdown(current ? currentName : 'SKILL.md') || isHTML(currentName)
  const effectiveMode = canPreview ? mode : 'source'

  const grouped = useMemo(() => {
    const groups = new Map<string, { index: number; file: SkillFile }[]>()
    files.forEach((file, index) => {
      const p = (file.path || '').trim()
      const slash = p.indexOf('/')
      const dir = slash > 0 ? p.slice(0, slash) : ''
      if (!groups.has(dir)) groups.set(dir, [])
      groups.get(dir)!.push({ index, file })
    })
    return [...groups.entries()].sort(([a], [b]) => a.localeCompare(b))
  }, [files])

  const pick = (idx: number) => {
    setSelected(idx)
    // 切文件时按类型给个合理默认视图
    const name = idx < 0 ? 'SKILL.md' : (files[idx]?.path || '').split('/').pop() || ''
    // md 默认预览;html 可预览但默认看源码(点眼睛再渲染);其余源码
    setMode(isMarkdown(name) ? 'preview' : 'source')
  }

  return (
    <div className={cn('overflow-hidden rounded-xl border border-border/60 bg-muted/20', className)}>
      {/* 头部：文件选择 + 预览/源码切换(类 Claude 的 SKILL.md ▾ · N files · 👁 </> ) */}
      <div className="flex items-center gap-2 border-b border-border/60 bg-background/60 px-3 py-2">
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button type="button" variant="outline" size="sm" className="h-7 gap-1.5 font-mono text-xs">
              <FileText className="h-3.5 w-3.5" />
              {currentName}
              <ChevronDown className="h-3 w-3 text-muted-foreground" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" className="max-h-72 w-64 overflow-y-auto">
            <DropdownMenuItem
              className={cn('gap-2 font-mono text-xs', selected === -1 && 'bg-muted')}
              onSelect={() => pick(-1)}
            >
              <FileText className="h-3.5 w-3.5" /> SKILL.md
              <span className="ml-auto font-sans text-[10px] text-muted-foreground">技能正文</span>
            </DropdownMenuItem>
            {grouped.length > 0 && <DropdownMenuSeparator />}
            {grouped.map(([dir, items]) => (
              <div key={dir || '__root__'}>
                {dir && (
                  <DropdownMenuLabel className="flex items-center gap-1.5 py-1 text-[11px] font-normal text-muted-foreground">
                    <Folder className="h-3 w-3" /> {dir}
                  </DropdownMenuLabel>
                )}
                {items.map(({ index, file }) => (
                  <DropdownMenuItem
                    key={index}
                    className={cn('gap-2 font-mono text-xs', dir && 'pl-7', selected === index && 'bg-muted')}
                    onSelect={() => pick(index)}
                  >
                    <FileText className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                    <span className="truncate">{(file.path || '').split('/').pop() || `文件${index + 1}`}</span>
                  </DropdownMenuItem>
                ))}
              </div>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
        <span className="text-xs text-muted-foreground">{files.length + 1} 个文件</span>
        {canPreview && (
          <div className="ml-auto flex items-center rounded-md border border-border/60 p-0.5">
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className={cn('h-6 w-6', effectiveMode === 'preview' && 'bg-muted')}
              title="预览"
              onClick={() => setMode('preview')}
            >
              <Eye className="h-3.5 w-3.5" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className={cn('h-6 w-6', effectiveMode === 'source' && 'bg-muted')}
              title="源码"
              onClick={() => setMode('source')}
            >
              <Code2 className="h-3.5 w-3.5" />
            </Button>
          </div>
        )}
      </div>

      {/* 内容：预览=Markdown 渲染;源码=Claude 式暗色代码视图(行号+语法高亮) */}
      {!currentText?.trim() ? (
        <div className="p-5">
          <p className="text-sm text-muted-foreground">该文件暂无内容</p>
        </div>
      ) : effectiveMode === 'preview' && isHTML(currentName) ? (
        // HTML 沙箱预览(仅允许脚本,无同源权限,类 Claude artifacts)
        <iframe
          title={currentName}
          srcDoc={currentText}
          sandbox="allow-scripts"
          className="h-[520px] w-full border-0 bg-white"
        />
      ) : effectiveMode === 'preview' ? (
        <div className="max-h-[520px] overflow-y-auto p-5">
          <div className="prose prose-sm max-w-none dark:prose-invert">
            <ReactMarkdown
              components={{
                pre: ({ children }) => (
                  <pre className="overflow-x-auto rounded-lg bg-muted p-3 text-xs">{children}</pre>
                ),
                code: ({ children, className: cls }) =>
                  !cls ? (
                    <code className="rounded bg-muted px-1 py-0.5 text-xs">{children}</code>
                  ) : (
                    <code className={cls}>{children}</code>
                  ),
              }}
            >
              {currentText}
            </ReactMarkdown>
          </div>
        </div>
      ) : (
        <div className="max-h-[520px] overflow-y-auto">
          <CodeView code={currentText} fileName={currentName} />
        </div>
      )}
    </div>
  )
}
