import React from 'react'
import { useQuery } from '@tanstack/react-query'
import { Bot, Check, ChevronsUpDown, Search, X } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { Input } from '@/components/ui/input'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { getAgentList } from '../../api/agent'
import type { Agent } from '../../types/agent'

interface ExpertMultiSelectProps {
  /** 已选专家 uuid 列表 */
  value: string[]
  /** 选中变化回调 */
  onChange: (uuids: string[]) => void
  /** 空态占位文案 */
  placeholder?: string
  /** 可选：外部传入候选列表（不传则组件内部自取） */
  options?: Agent[]
  className?: string
  /**
   * 可选自定义触发器。传入时用它作为 PopoverTrigger（asChild），
   * 不再渲染默认的「已选 chips」按钮——用于把已选展示交给外部（如竖向花名册），
   * 触发器只作「+ 添加专家」入口。
   */
  trigger?: React.ReactNode
}

/** avatar 是 http(s)/ 开头当图片，否则视为 emoji/字符；空则用 Bot 兜底 */
const isImageAvatar = (avatar?: string | null): boolean => {
  if (!avatar) return false
  const v = avatar.trim()
  return v.startsWith('http://') || v.startsWith('https://') || v.startsWith('/')
}

/** 取能力声明：capability > systemPrompt 首行 > 兜底文案 */
export const getCapabilityText = (agent: Agent): string => {
  const cap = agent.capability?.trim()
  if (cap) return cap
  const sp = agent.systemPrompt?.trim()
  if (sp) {
    const firstLine = sp.split('\n').find((l) => l.trim())?.trim()
    if (firstLine) return firstLine
  }
  return '未填写能力声明'
}

/** 头像渲染：图片 → Avatar；emoji/字符 → 圆形底色字符；空 → Bot 图标 */
export const ExpertAvatar: React.FC<{ agent: Agent; size?: 'sm' | 'xs' }> = ({ agent, size = 'sm' }) => {
  const sizeCls = size === 'xs' ? 'size-5 text-[11px]' : 'size-8 text-sm'
  const name = agent.name?.trim() || '未命名'
  if (isImageAvatar(agent.avatar)) {
    return (
      <Avatar className={sizeCls}>
        <AvatarImage src={agent.avatar as string} alt={name} />
        <AvatarFallback>{name.slice(0, 1)}</AvatarFallback>
      </Avatar>
    )
  }
  const ch = agent.avatar?.trim()
  return (
    <span
      className={cn(
        'flex shrink-0 items-center justify-center rounded-full bg-muted text-foreground',
        sizeCls
      )}
    >
      {ch ? ch : <Bot className={size === 'xs' ? 'size-3' : 'size-4'} />}
    </span>
  )
}

export const ExpertMultiSelect: React.FC<ExpertMultiSelectProps> = ({
  value,
  onChange,
  placeholder = '选择团队专家',
  options,
  className,
  trigger,
}) => {
  const [open, setOpen] = React.useState(false)
  const [search, setSearch] = React.useState('')

  const agentQuery = useQuery({
    queryKey: ['expertMultiSelectAgents'],
    queryFn: () => getAgentList({ page: 1, pageSize: 999 }),
    select: (data) => data.list || [],
    enabled: !options, // 外部传入则不自取
  })

  const agents = React.useMemo<Agent[]>(
    () => (options ?? agentQuery.data ?? []).filter((a) => !!a.uuid),
    [options, agentQuery.data]
  )
  const loading = !options && agentQuery.isLoading

  const agentMap = React.useMemo(
    () => new Map(agents.map((a) => [a.uuid as string, a])),
    [agents]
  )
  const selected = React.useMemo(
    () => value.map((u) => agentMap.get(u)).filter((a): a is Agent => !!a),
    [value, agentMap]
  )

  // 自己按 name + capability/systemPrompt 过滤（不依赖 cmdk）
  const filtered = React.useMemo<Agent[]>(() => {
    const kw = search.trim().toLowerCase()
    if (!kw) return agents
    return agents.filter((a) => {
      const hay = `${a.name || ''} ${getCapabilityText(a)}`.toLowerCase()
      return hay.includes(kw)
    })
  }, [agents, search])

  const toggle = (uuid: string) => {
    if (value.includes(uuid)) {
      onChange(value.filter((v) => v !== uuid))
    } else {
      onChange([...value, uuid])
    }
  }

  const remove = (uuid: string, e: React.MouseEvent) => {
    e.stopPropagation()
    onChange(value.filter((v) => v !== uuid))
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        {trigger ?? (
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
              {loading ? '加载 Agent…' : placeholder}
            </span>
          ) : (
            <span className="flex flex-1 flex-wrap items-center gap-1.5">
              {selected.map((a) => (
                <Badge
                  key={a.uuid}
                  variant="secondary"
                  className="flex items-center gap-1 pl-0.5 pr-1"
                >
                  <ExpertAvatar agent={a} size="xs" />
                  <span className="max-w-[120px] truncate">{a.name || '未命名'}</span>
                  <span
                    role="button"
                    tabIndex={-1}
                    onClick={(e) => remove(a.uuid as string, e)}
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
        )}
      </PopoverTrigger>
      <PopoverContent className="w-[var(--radix-popover-trigger-width)] p-0" align="start">
        {/* 普通搜索 Input（受控，自己过滤，不用 cmdk CommandInput） */}
        <div className="flex items-center gap-2 border-b px-3 py-2">
          <Search className="size-4 shrink-0 text-muted-foreground" />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="搜索专家名称 / 能力…"
            className="h-7 border-0 px-0 shadow-none focus-visible:ring-0"
          />
        </div>
        {/* 普通可滚动容器（max-h + overflow-y-auto），鼠标/触摸板可滚 */}
        <div className="max-h-72 overflow-y-auto p-1">
          {loading ? (
            <div className="space-y-1 p-1">
              {Array.from({ length: 5 }).map((_, i) => (
                <div key={i} className="flex items-center gap-2.5 px-2 py-2">
                  <Skeleton className="size-8 shrink-0 rounded-full" />
                  <div className="flex-1 space-y-1.5">
                    <Skeleton className="h-3.5 w-24" />
                    <Skeleton className="h-3 w-40" />
                  </div>
                </div>
              ))}
            </div>
          ) : filtered.length === 0 ? (
            <div className="py-6 text-center text-sm text-muted-foreground">没有匹配的专家</div>
          ) : (
            filtered.map((a) => {
              const uuid = a.uuid as string
              const checked = value.includes(uuid)
              const cap = getCapabilityText(a)
              return (
                <button
                  key={uuid}
                  type="button"
                  onClick={() => toggle(uuid)}
                  className={cn(
                    'flex w-full items-center gap-2.5 rounded-sm px-2 py-2 text-left transition-colors hover:bg-accent',
                    checked && 'bg-accent/50'
                  )}
                >
                  <ExpertAvatar agent={a} size="sm" />
                  <div className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-sm font-medium">
                      {a.name || '未命名 Agent'}
                    </span>
                    <span className="truncate text-xs text-muted-foreground">{cap}</span>
                  </div>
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
