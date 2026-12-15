import { useMemo, useState } from 'react'
import { BookOpenText, Check, Database, Search } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'
import type { ProductAnalysisKnowledgeBaseOption } from '../types'

interface KnowledgeBaseSelectorProps {
  options: ProductAnalysisKnowledgeBaseOption[]
  value: number[]
  maxSelected: number
  disabled?: boolean
  loading?: boolean
  onChange: (ids: number[]) => void
}

export function KnowledgeBaseSelector({
  options,
  value,
  maxSelected,
  disabled = false,
  loading = false,
  onChange,
}: KnowledgeBaseSelectorProps) {
  const [search, setSearch] = useState('')
  const filtered = useMemo(() => {
    const keyword = search.trim().toLocaleLowerCase()
    if (!keyword) return options
    return options.filter((option) =>
      `${option.name} ${option.description}`.toLocaleLowerCase().includes(keyword)
    )
  }, [options, search])

  const toggle = (id: number) => {
    if (disabled) return
    if (value.includes(id)) {
      onChange(value.filter((selectedID) => selectedID !== id))
      return
    }
    if (value.length >= maxSelected) return
    onChange([...value, id].sort((left, right) => left - right))
  }

  return (
    <div className="space-y-3">
      <div className="relative">
        <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder="搜索知识库名称或描述"
          className="pl-9"
          disabled={disabled || loading}
        />
      </div>
      <div className="grid max-h-56 gap-2 overflow-y-auto pr-1 md:grid-cols-2 xl:grid-cols-3">
        {loading ? (
          <div className="col-span-full rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
            正在加载可用知识库…
          </div>
        ) : filtered.length === 0 ? (
          <div className="col-span-full rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
            当前没有可选知识库；不选择也可以使用原始分析能力。
          </div>
        ) : (
          filtered.map((option) => {
            const selected = value.includes(option.id)
            const selectionBlocked = !selected && value.length >= maxSelected
            return (
              <button
                key={option.id}
                type="button"
                onClick={() => toggle(option.id)}
                disabled={disabled || selectionBlocked}
                aria-pressed={selected}
                className={cn(
                  'flex min-h-24 items-start gap-3 rounded-xl border p-3 text-left transition-colors',
                  selected
                    ? 'border-primary bg-primary/5'
                    : 'border-border bg-background hover:border-primary/40 hover:bg-muted/40',
                  (disabled || selectionBlocked) && 'cursor-not-allowed opacity-55'
                )}
              >
                <span
                  className={cn(
                    'mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full',
                    selected ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'
                  )}
                >
                  {selected ? <Check className="size-4" /> : <Database className="size-4" />}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium">{option.name}</span>
                  <span className="mt-1 line-clamp-2 block text-xs leading-5 text-muted-foreground">
                    {option.description || '暂无描述'}
                  </span>
                  <span className="mt-2 flex items-center gap-1 text-[11px] text-muted-foreground">
                    <BookOpenText className="size-3" />
                    {option.contentType === 'qa' ? '问答库' : `${option.documentCount} 份文档`}
                  </span>
                </span>
              </button>
            )
          })
        )}
      </div>
      <p className="text-xs text-muted-foreground">
        已选择 {value.length}／{maxSelected} 个。知识库仅作为补充证据，不会覆盖固定分析规则和内功问诊门槛。
      </p>
    </div>
  )
}
