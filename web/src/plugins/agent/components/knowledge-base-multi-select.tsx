import React from 'react'
import { useQuery } from '@tanstack/react-query'
import { Check, ChevronsUpDown, Database, Search, X } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { getKnowledgeBaseList } from '@/plugins/knowledge/api'

/**
 * 知识库多选选择器使用到的最小字段集合
 * 兼容 knowledge 插件的 KnowledgeBaseResponse 与 agent 插件本地的 KnowledgeBase 类型
 */
export interface KnowledgeBaseOption {
  ID: number
  name: string
  description?: string
  documentCount?: number
}

interface KnowledgeBaseMultiSelectProps {
  /** 已选知识库 ID 列表（KB 的 number ID） */
  value: number[]
  /** 选中变化回调 */
  onChange: (ids: number[]) => void
  /** 空态占位文案 */
  placeholder?: string
  /** 可选：外部传入候选列表（不传则组件内部自取） */
  options?: KnowledgeBaseOption[]
  className?: string
}

/** 圆形底色 + Database 图标（知识库没有头像） */
const KnowledgeBaseIcon: React.FC<{ size?: 'sm' | 'xs' }> = ({ size = 'sm' }) => {
  const sizeCls = size === 'xs' ? 'size-5' : 'size-8'
  const iconCls = size === 'xs' ? 'size-3' : 'size-4'
  return (
    <span
      className={cn(
        'flex shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary',
        sizeCls
      )}
    >
      <Database className={iconCls} />
    </span>
  )
}

export const KnowledgeBaseMultiSelect: React.FC<KnowledgeBaseMultiSelectProps> = ({
  value,
  onChange,
  placeholder = '选择知识库',
  options,
  className,
}) => {
  const [open, setOpen] = React.useState(false)
  const [search, setSearch] = React.useState('')

  const kbQuery = useQuery({
    queryKey: ['knowledgeBaseMultiSelect'],
    queryFn: () => getKnowledgeBaseList({ page: 1, pageSize: 999 }),
    select: (data): KnowledgeBaseOption[] => data.list || [],
    enabled: !options, // 外部传入则不自取
    refetchOnMount: 'always', // 返回编辑页时不复用创建知识库前的空缓存
  })

  const kbs = React.useMemo<KnowledgeBaseOption[]>(
    () => (options ?? kbQuery.data ?? []).filter((kb) => kb.ID != null),
    [options, kbQuery.data]
  )
  const loading = !options && kbQuery.isLoading

  const kbMap = React.useMemo(
    () => new Map(kbs.map((kb) => [kb.ID, kb])),
    [kbs]
  )
  const selected = React.useMemo(
    () => value.map((id) => kbMap.get(id)).filter((kb): kb is KnowledgeBaseOption => !!kb),
    [value, kbMap]
  )

  // 自己按 name + description 过滤（不依赖 cmdk）
  const filtered = React.useMemo<KnowledgeBaseOption[]>(() => {
    const kw = search.trim().toLowerCase()
    if (!kw) return kbs
    return kbs.filter((kb) =>
      `${kb.name || ''} ${kb.description || ''}`.toLowerCase().includes(kw)
    )
  }, [kbs, search])

  const toggle = (id: number) => {
    if (value.includes(id)) {
      onChange(value.filter((v) => v !== id))
    } else {
      onChange([...value, id])
    }
  }

  const remove = (id: number, e: React.MouseEvent) => {
    e.stopPropagation()
    onChange(value.filter((v) => v !== id))
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="outline"
          role="combobox"
          aria-expanded={open}
          className={cn(
            'h-auto min-h-9 w-full justify-between gap-2 px-3 py-1.5',
            className
          )}
        >
          {selected.length === 0 ? (
            <span className="text-muted-foreground">
              {loading ? '加载知识库…' : placeholder}
            </span>
          ) : (
            <span className="flex flex-1 flex-wrap items-center gap-1.5">
              {selected.map((kb) => (
                <Badge
                  key={kb.ID}
                  variant="secondary"
                  className="flex items-center gap-1 pl-0.5 pr-1"
                >
                  <KnowledgeBaseIcon size="xs" />
                  <span className="max-w-[120px] truncate">{kb.name || '未命名知识库'}</span>
                  <span
                    role="button"
                    tabIndex={-1}
                    onClick={(e) => remove(kb.ID, e)}
                    className="ml-0.5 rounded-full p-0.5 hover:bg-muted-foreground/20"
                  >
                    <X className="size-3" />
                  </span>
                </Badge>
              ))}
            </span>
          )}
          <ChevronsUpDown className="size-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-[var(--radix-popover-trigger-width)] p-0" align="start">
        {/* 普通搜索 Input（受控，自己过滤，不用 cmdk CommandInput） */}
        <div className="flex items-center gap-2 border-b px-3 py-2">
          <Search className="size-4 shrink-0 text-muted-foreground" />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="搜索知识库名称 / 描述…"
            className="h-7 border-0 px-0 shadow-none focus-visible:ring-0"
          />
        </div>
        {/* 普通可滚动容器（max-h + overflow-y-auto），鼠标/触摸板可滚 */}
        <div className="max-h-72 overflow-y-auto p-1">
          {filtered.length === 0 ? (
            <div className="py-6 text-center text-sm text-muted-foreground">
              {loading ? '加载中…' : '没有匹配的知识库'}
            </div>
          ) : (
            filtered.map((kb) => {
              const checked = value.includes(kb.ID)
              const desc = kb.description?.trim() || '暂无描述'
              return (
                <button
                  key={kb.ID}
                  type="button"
                  onClick={() => toggle(kb.ID)}
                  className={cn(
                    'flex w-full items-center gap-2.5 rounded-sm px-2 py-2 text-left transition-colors hover:bg-accent',
                    checked && 'bg-accent/50'
                  )}
                >
                  <KnowledgeBaseIcon size="sm" />
                  <div className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-sm font-medium">
                      {kb.name || '未命名知识库'}
                    </span>
                    <span className="truncate text-xs text-muted-foreground">{desc}</span>
                  </div>
                  {kb.documentCount != null && (
                    <span className="shrink-0 text-xs text-muted-foreground">
                      {kb.documentCount} 篇
                    </span>
                  )}
                  <Check
                    className={cn(
                      'size-4 shrink-0 text-primary',
                      checked ? 'opacity-100' : 'opacity-0'
                    )}
                  />
                </button>
              )
            })
          )}
        </div>
      </PopoverContent>
    </Popover>
  )
}
