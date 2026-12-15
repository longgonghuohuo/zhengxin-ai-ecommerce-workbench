import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { Bot, MessageSquarePlus, Search, Settings2, Tag } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { getAgentList } from '../api'
import type { AgentResponse } from '../api'

/** 智能体头像：http/长串当图片，短串当 emoji，缺省用机器人图标 */
function AgentAvatar({ agent, className }: { agent: AgentResponse; className?: string }) {
  const a = agent.avatar
  if (a && (a.startsWith('http') || a.startsWith('/') || a.length > 10)) {
    return (
      <img
        src={a}
        alt={agent.name ?? ''}
        className={cn('rounded-xl object-cover', className)}
      />
    )
  }
  if (a) {
    return (
      <div className={cn('flex items-center justify-center rounded-xl bg-muted text-xl', className)}>
        {a}
      </div>
    )
  }
  return (
    <div className={cn('flex items-center justify-center rounded-xl bg-muted', className)}>
      <Bot className="h-5 w-5 text-muted-foreground" />
    </div>
  )
}

/**
 * 智能体选择视图（类 Claude 的智能体中心，内嵌对话中心主区）：
 * 卡片网格 + 搜索 + 标签筛选，点卡片即用该智能体开新对话。右上角「管理」进后台增删改。
 */
export function AgentsView({
  onSelectAgent,
}: {
  /** 选中某智能体 → 在其下开新对话 */
  onSelectAgent: (uuid: string) => void
}) {
  const navigate = useNavigate()
  const [keyword, setKeyword] = useState('')
  const [activeTag, setActiveTag] = useState<string>('')

  const { data, isLoading } = useQuery({
    queryKey: ['agents', { page: 1, pageSize: 200 }],
    queryFn: () => getAgentList({ page: 1, pageSize: 200 }),
    staleTime: 5 * 60_000,
  })
  const agents = useMemo(() => data?.list ?? [], [data])

  // 收集所有标签（用于顶部筛选 chips）
  const tags = useMemo(() => {
    const set = new Map<string, string>()
    for (const a of agents) {
      for (const t of a.tags ?? []) {
        if (t?.name) set.set(t.name, t.name)
      }
    }
    return [...set.values()].sort((a, b) => a.localeCompare(b))
  }, [agents])

  const filtered = useMemo(() => {
    const k = keyword.trim().toLowerCase()
    return agents.filter((a) => {
      if (activeTag && !(a.tags ?? []).some((t) => t?.name === activeTag)) return false
      if (!k) return true
      return (
        (a.name ?? '').toLowerCase().includes(k) ||
        (a.description ?? '').toLowerCase().includes(k) ||
        (a.systemPrompt ?? '').toLowerCase().includes(k)
      )
    })
  }, [agents, keyword, activeTag])

  return (
    <div className="flex h-full flex-col overflow-hidden bg-background">
      <div className="flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-5xl px-6 py-8">
          {/* 头部 */}
          <div className="flex items-end justify-between gap-4">
            <div>
              <h1 className="text-[28px] font-semibold leading-none tracking-tight">智能体</h1>
              <p className="mt-1.5 text-sm text-muted-foreground">
                选择一个智能体直接开始对话；每个智能体自带专属指令、技能与知识库。
              </p>
            </div>
            <Button variant="outline" onClick={() => navigate('/agent/list')}>
              <Settings2 className="mr-1.5 h-4 w-4" />
              管理
            </Button>
          </div>

          {/* 搜索 */}
          {agents.length > 6 && (
            <div className="relative mt-6">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                placeholder="搜索智能体…"
                className="pl-9"
              />
            </div>
          )}

          {/* 标签筛选 */}
          {tags.length > 0 && (
            <div className="mt-4 flex flex-wrap items-center gap-1.5">
              <button
                type="button"
                onClick={() => setActiveTag('')}
                className={cn(
                  'rounded-full px-2.5 py-1 text-xs transition-colors',
                  activeTag === ''
                    ? 'bg-foreground/[0.08] font-medium text-foreground'
                    : 'text-muted-foreground hover:bg-foreground/[0.04] hover:text-foreground'
                )}
              >
                全部
              </button>
              {tags.map((t) => (
                <button
                  key={t}
                  type="button"
                  onClick={() => setActiveTag(t === activeTag ? '' : t)}
                  className={cn(
                    'inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-xs transition-colors',
                    activeTag === t
                      ? 'bg-foreground/[0.08] font-medium text-foreground'
                      : 'text-muted-foreground hover:bg-foreground/[0.04] hover:text-foreground'
                  )}
                >
                  <Tag className="h-3 w-3" />
                  {t}
                </button>
              ))}
            </div>
          )}

          {/* 卡片网格 */}
          {isLoading ? (
            <div className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {Array.from({ length: 6 }).map((_, i) => (
                <Skeleton key={i} className="h-28 w-full rounded-xl" />
              ))}
            </div>
          ) : filtered.length === 0 ? (
            <div className="mt-16 text-center text-sm text-muted-foreground">
              {agents.length === 0 ? '还没有智能体，点右上角「管理」去创建' : '没有匹配的智能体'}
            </div>
          ) : (
            <div className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {filtered.map((agent) => (
                <button
                  key={agent.uuid || agent.ID}
                  type="button"
                  disabled={!agent.uuid}
                  onClick={() => agent.uuid && onSelectAgent(agent.uuid)}
                  className="group relative flex flex-col rounded-xl border border-border/70 bg-card p-4 text-left transition-colors hover:border-border hover:bg-muted/40"
                >
                  <div className="flex items-start gap-3">
                    <AgentAvatar agent={agent} className="h-10 w-10 shrink-0" />
                    <div className="min-w-0 flex-1">
                      <div className="truncate font-medium leading-snug">
                        {agent.name || '未命名智能体'}
                      </div>
                      <p className="mt-1 line-clamp-2 text-sm text-muted-foreground">
                        {agent.description?.split('\n')[0] ||
                          agent.systemPrompt?.split('\n')[0] ||
                          '暂无简介'}
                      </p>
                    </div>
                  </div>
                  <div className="mt-3 flex items-center justify-between">
                    <div className="flex min-w-0 flex-wrap gap-1">
                      {(agent.tags ?? []).slice(0, 2).map((t) => (
                        <span
                          key={t.ID ?? t.name}
                          className="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
                        >
                          {t.name}
                        </span>
                      ))}
                    </div>
                    <span className="inline-flex items-center gap-1 text-xs text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100">
                      <MessageSquarePlus className="h-3.5 w-3.5" /> 开始对话
                    </span>
                  </div>
                </button>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
