import { useMemo, useState } from 'react'
import ReactMarkdown from 'react-markdown'
import { ChevronDown, Eye, FileText, Folder, Pencil, Plus, Trash2 } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { SkillFile } from '../types/agent-skill'

const isMarkdownName = (name: string) => /\.(md|markdown)$/i.test(name) || name === 'SKILL.md'

/** 只读 Markdown 预览(与 skill-files-viewer 同一套排版) */
function MarkdownPreview({ text, className }: { text: string; className?: string }) {
  if (!text.trim()) {
    return (
      <div className={cn('p-5 text-sm text-muted-foreground', className)}>
        还没有内容，切回「编辑」开始写 SKILL.md
      </div>
    )
  }
  return (
    <div className={cn('rounded-lg border border-border/60 bg-muted/10 p-5', className)}>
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
          {text}
        </ReactMarkdown>
      </div>
    </div>
  )
}

/**
 * Claude 式技能文件编辑器：SKILL.md(技能正文) + 自带文件树。
 * 顶部是文件选择下拉(SKILL.md 置顶、其余按目录分组)，下方编辑当前文件。
 * SKILL.md 映射到技能的 content 字段；其余映射 files。
 */
export function SkillFilesEditor({
  content,
  onContentChange,
  files,
  onFilesChange,
  contentError,
  fill,
}: {
  content: string
  onContentChange: (v: string) => void
  files: SkillFile[]
  onFilesChange: (files: SkillFile[]) => void
  contentError?: string
  /** 撑满父容器高度：文件选择行固定，编辑区内部滚动(用于定高整页编辑器) */
  fill?: boolean
}) {
  // -1 = SKILL.md；>=0 = files 下标
  const [selected, setSelected] = useState(-1)
  // 编辑/预览：仅 markdown 文件可预览(渲染标题、列表、代码块)
  const [mode, setMode] = useState<'edit' | 'preview'>('edit')
  const current = selected >= 0 && selected < files.length ? files[selected] : null

  // 目录分组(仅一层，够用且贴 Claude 展示)：顶级目录 → 文件；根文件归 '' 组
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

  const addFile = () => {
    onFilesChange([...files, { path: '', content: '' }])
    setSelected(files.length)
    setMode('edit')
  }

  const removeCurrent = () => {
    if (selected < 0) return
    onFilesChange(files.filter((_, i) => i !== selected))
    setSelected(-1)
  }

  const pick = (index: number) => {
    setSelected(index)
    setMode('edit') // 切文件回到编辑，避免落到不可预览的文件上
  }

  const currentName = current
    ? (current.path || '').split('/').pop() || ''
    : 'SKILL.md'
  const canPreview = isMarkdownName(currentName)
  const effectiveMode = canPreview ? mode : 'edit'
  const currentText = current ? current.content : content

  const displayName = (f: SkillFile, i: number) => {
    const p = (f.path || '').trim()
    if (!p) return `(未命名文件 ${i + 1})`
    const slash = p.lastIndexOf('/')
    return slash >= 0 ? p.slice(slash + 1) : p
  }

  return (
    <div
      className={cn(
        'rounded-xl border border-border/60 bg-background',
        fill && 'flex min-h-0 flex-1 flex-col overflow-hidden'
      )}
    >
      {/* 文件选择行(类 Claude：SKILL.md ▾ · N files) */}
      <div className="flex shrink-0 items-center gap-2 border-b border-border/60 px-3 py-2">
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button type="button" variant="outline" size="sm" className="h-7 gap-1.5 font-mono text-xs">
              <FileText className="h-3.5 w-3.5" />
              {current ? displayName(current, selected) : 'SKILL.md'}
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
                    className={cn(
                      'gap-2 font-mono text-xs',
                      dir && 'pl-7',
                      selected === index && 'bg-muted'
                    )}
                    onSelect={() => pick(index)}
                  >
                    <FileText className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                    <span className="truncate">{displayName(file, index)}</span>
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
              className={cn('h-6 w-6', effectiveMode === 'edit' && 'bg-muted')}
              title="编辑"
              onClick={() => setMode('edit')}
            >
              <Pencil className="h-3.5 w-3.5" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className={cn('h-6 w-6', effectiveMode === 'preview' && 'bg-muted')}
              title="预览渲染效果"
              onClick={() => setMode('preview')}
            >
              <Eye className="h-3.5 w-3.5" />
            </Button>
          </div>
        )}
        <div className={cn('flex items-center gap-1', !canPreview && 'ml-auto')}>
          {current && (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="h-7 w-7 text-muted-foreground hover:text-destructive"
              title="删除此文件"
              onClick={removeCurrent}
            >
              <Trash2 className="h-3.5 w-3.5" />
            </Button>
          )}
          <Button type="button" variant="ghost" size="sm" className="h-7 gap-1 px-2 text-xs" onClick={addFile}>
            <Plus className="h-3.5 w-3.5" /> 添加文件
          </Button>
        </div>
      </div>

      {/* 编辑区：fill 模式下 textarea 吃满剩余高度并内部滚动，页面本身不再被撑长 */}
      <div className={cn('space-y-2 p-3', fill && 'flex min-h-0 flex-1 flex-col')}>
        {effectiveMode === 'preview' ? (
          <div className={cn('overflow-y-auto', fill ? 'min-h-0 flex-1' : 'max-h-[520px]')}>
            <MarkdownPreview text={currentText} />
          </div>
        ) : current ? (
          <>
            <Input
              value={current.path}
              onChange={(e) => {
                const next = [...files]
                next[selected] = { ...next[selected], path: e.target.value }
                onFilesChange(next)
              }}
              placeholder="相对路径，如 scripts/analyze.py、references/schema.md"
              className="h-8 shrink-0 font-mono text-xs"
            />
            <Textarea
              value={current.content}
              onChange={(e) => {
                const next = [...files]
                next[selected] = { ...next[selected], content: e.target.value }
                onFilesChange(next)
              }}
              placeholder="文件内容（脚本源码 / 参考文档 / 数据模板等纯文本）"
              className={cn(
                'min-h-[220px] rounded-lg border-border/60 bg-muted/20 font-mono text-xs leading-5',
                fill && 'min-h-[160px] flex-1 resize-none overflow-y-auto'
              )}
            />
          </>
        ) : (
          <>
            <Textarea
              value={content}
              onChange={(e) => onContentChange(e.target.value)}
              placeholder={
                '技能说明(SKILL.md 正文)：写清目标、步骤、输出格式、约束条件。\n' +
                '需要脚本/参考文档时用「添加文件」，按 scripts/ references/ assets/ 组织；\n' +
                '正文里可指引 AI 运行脚本(开启代码沙箱的会话会把文件放到沙箱里)。'
              }
              className={cn(
                'min-h-[220px] rounded-lg border-border/60 text-sm leading-6',
                fill && 'min-h-[160px] flex-1 resize-none overflow-y-auto'
              )}
              aria-invalid={Boolean(contentError)}
            />
            <div className="flex shrink-0 items-center justify-between text-xs text-muted-foreground">
              <span>已输入 {content.trim().length} 个字符</span>
              <span>SKILL.md 触发技能时才载入，保持精炼</span>
            </div>
            {contentError ? <p className="text-xs text-destructive">{contentError}</p> : null}
          </>
        )}
      </div>
    </div>
  )
}
