/**
 * AgentQuestionPanel - Claude 式提问面板
 *
 * AI 通过 render_ui question 组件提问时，不进消息流，而是渲染在聊天输入框正上方（等宽）。
 * - 单选：编号选项行，点击即作为回复发送；底行「✎ 其他」自由输入 + Skip
 * - 多选(multiple)：checkbox 选项行 + 底栏「已选 N 项 | 跳过 | ↑ 提交」
 * 用户回复（新用户消息）后面板自动消失；× 可手动关掉改为直接输入。
 */
import { useState } from 'react'
import { ArrowUp, Pencil, X } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Checkbox } from '@/components/ui/checkbox'
import type { ExtractedQuestion } from './chat-ui-view'

export const QUESTION_SKIP_TEXT = '跳过这个问题，按你的判断继续'

interface AgentQuestionPanelProps {
  question: ExtractedQuestion
  /** 把选择/输入作为一条用户消息发送 */
  onSubmit: (text: string) => void
  /** 关闭面板（不发送），用户改为直接输入 */
  onDismiss: () => void
  className?: string
}

export function AgentQuestionPanel({
  question,
  onSubmit,
  onDismiss,
  className,
}: AgentQuestionPanelProps) {
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [customText, setCustomText] = useState('')

  const { multiple, options } = question

  const toggle = (value: string) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(value)) next.delete(value)
      else next.add(value)
      return next
    })
  }

  const submitMulti = () => {
    const parts = options.filter((o) => selected.has(o.value)).map((o) => o.label)
    if (customText.trim()) parts.push(customText.trim())
    if (parts.length === 0) return
    onSubmit(parts.join('、'))
  }

  const submitCustom = () => {
    if (multiple) {
      submitMulti()
      return
    }
    if (customText.trim()) onSubmit(customText.trim())
  }

  const canSubmit = multiple ? selected.size > 0 || !!customText.trim() : !!customText.trim()

  return (
    <div
      className={cn(
        'overflow-hidden rounded-xl border bg-background shadow-lg',
        className
      )}
    >
      {/* 问题标题 + 关闭 */}
      <div className="flex items-start justify-between gap-3 px-4 py-3">
        <span className="text-sm font-medium text-foreground">
          {question.question}
          {multiple && <span className="ml-1 text-muted-foreground">（可多选）</span>}
        </span>
        <button
          type="button"
          onClick={onDismiss}
          className="shrink-0 rounded p-0.5 text-muted-foreground/70 transition-colors hover:text-foreground"
          aria-label="关闭"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      {/* 选项行 */}
      <div>
        {options.map((opt, idx) =>
          multiple ? (
            <label
              key={idx}
              className="flex w-full cursor-pointer items-center gap-3 border-t border-border/50 px-4 py-2.5 text-left text-sm transition-colors hover:bg-muted/60"
            >
              <Checkbox
                checked={selected.has(opt.value)}
                onCheckedChange={() => toggle(opt.value)}
              />
              <span className="flex-1 text-foreground">{opt.label}</span>
            </label>
          ) : (
            <button
              key={idx}
              type="button"
              onClick={() => onSubmit(opt.value)}
              className="flex w-full items-center gap-3 border-t border-border/50 px-4 py-2.5 text-left text-sm transition-colors hover:bg-muted/60"
            >
              <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-muted text-xs text-muted-foreground">
                {idx + 1}
              </span>
              <span className="flex-1 text-foreground">{opt.label}</span>
            </button>
          )
        )}

        {/* 其他：自由输入行（Claude 的 Something else） */}
        <div className="flex items-center gap-3 border-t border-border/50 px-4 py-2">
          <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded bg-muted">
            <Pencil className="h-3 w-3 text-muted-foreground" />
          </span>
          <input
            value={customText}
            onChange={(e) => setCustomText(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                submitCustom()
              }
            }}
            placeholder="其他，直接输入…"
            className="h-7 flex-1 border-0 bg-transparent text-sm text-foreground outline-none placeholder:text-muted-foreground/70"
          />
          {!multiple && (
            <div className="flex shrink-0 items-center gap-1.5">
              <button
                type="button"
                onClick={() => onSubmit(QUESTION_SKIP_TEXT)}
                className="rounded-lg border px-2.5 py-1 text-xs font-medium text-foreground transition-colors hover:bg-muted"
              >
                跳过
              </button>
              {customText.trim() && (
                <button
                  type="button"
                  onClick={submitCustom}
                  className="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-primary-foreground transition-opacity hover:opacity-90"
                  aria-label="发送"
                >
                  <ArrowUp className="h-3.5 w-3.5" />
                </button>
              )}
            </div>
          )}
        </div>
      </div>

      {/* 多选底栏：已选计数 + 跳过 + 提交 */}
      {multiple && (
        <div className="flex items-center justify-between border-t px-4 py-2">
          <span className="text-xs text-muted-foreground">已选 {selected.size} 项</span>
          <div className="flex items-center gap-1.5">
            <button
              type="button"
              onClick={() => onSubmit(QUESTION_SKIP_TEXT)}
              className="rounded-lg border px-2.5 py-1 text-xs font-medium text-foreground transition-colors hover:bg-muted"
            >
              跳过
            </button>
            <button
              type="button"
              onClick={submitMulti}
              disabled={!canSubmit}
              className="flex h-7 w-7 items-center justify-center rounded-full bg-primary text-primary-foreground transition-opacity hover:opacity-90 disabled:opacity-40"
              aria-label="提交"
            >
              <ArrowUp className="h-4 w-4" />
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
