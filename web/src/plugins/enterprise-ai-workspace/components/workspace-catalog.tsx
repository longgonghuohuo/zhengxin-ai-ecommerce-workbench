import { useMemo, useState } from 'react'
import { LayoutTemplate, LibraryBig } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { cn } from '@/lib/utils'
import type { Agent, AgentCategoryGroup } from '@/plugins/agent/types/agent'
import type { ResolvedWorkspacePageTool } from '../config/workspace-page-tools'
import { WorkspaceAgentCard, type WorkspaceAgentCardData } from './workspace-agent-card'
import { WorkspacePageToolCard } from './workspace-page-tool-card'

const ALL_KEY = '__all__'
const TOOLS_KEY = '__tools__'

interface WorkspaceCatalogProps {
  groups: AgentCategoryGroup[]
  pageTools: ResolvedWorkspacePageTool[]
  isLoading: boolean
  isError: boolean
  onRetry: () => void
  onOpenAgent: (agent: WorkspaceAgentCardData) => void
  onOpenTool: (tool: ResolvedWorkspacePageTool) => void
}

/**
 * 企业能力目录：智能体中心的一级分类货架 + 页面工具，按分类 tab（带计数）切换。
 * 分类与计数与对话中心一致，权限隔离由后端完成。
 */
export function WorkspaceCatalog({
  groups,
  pageTools,
  isLoading,
  isError,
  onRetry,
  onOpenAgent,
  onOpenTool,
}: WorkspaceCatalogProps) {
  const [active, setActive] = useState<string>(ALL_KEY)

  const tabs = useMemo(() => {
    const categoryTabs = groups
      .filter((group) => (group.agents?.length ?? 0) > 0)
      .map((group, index) => ({
        key: group.category?.key || `uncategorized-${index}`,
        label: group.category?.name || '其他智能体',
        icon: group.category?.icon || '',
        count: group.total || group.agents?.length || 0,
      }))
    const agentTotal = categoryTabs.reduce((sum, tab) => sum + tab.count, 0)
    const result = [{ key: ALL_KEY, label: '全部', icon: '', count: agentTotal + pageTools.length }, ...categoryTabs]
    if (pageTools.length > 0) {
      result.push({ key: TOOLS_KEY, label: '页面工具', icon: '', count: pageTools.length })
    }
    return result
  }, [groups, pageTools])

  const visibleAgents = useMemo<WorkspaceAgentCardData[]>(() => {
    if (active === TOOLS_KEY) return []
    const pick = (group: AgentCategoryGroup, index: number) =>
      (group.agents ?? []).map((agent: Agent) => ({
        uuid: agent.uuid || '',
        name: agent.name || '未命名智能体',
        description: agent.description || '',
        avatar: agent.avatar || '',
        tag: group.category?.name || (index >= 0 ? '其他' : undefined),
      }))
    if (active === ALL_KEY) return groups.flatMap(pick).filter((item) => item.uuid)
    return groups
      .map((group, index) => ({ group, index }))
      .filter(({ group, index }) => (group.category?.key || `uncategorized-${index}`) === active)
      .flatMap(({ group, index }) => pick(group, index))
      .filter((item) => item.uuid)
  }, [active, groups])

  const visibleTools = active === ALL_KEY || active === TOOLS_KEY ? pageTools : []

  return (
    <div>
      <div className="flex gap-2 overflow-x-auto pb-2" role="tablist" aria-label="能力分类">
        {tabs.map((tab) => (
          <button
            key={tab.key}
            type="button"
            role="tab"
            aria-selected={active === tab.key}
            className={cn(
              'flex shrink-0 items-center gap-2 rounded-xl border px-4 py-2 text-sm transition',
              active === tab.key
                ? 'border-primary bg-primary text-primary-foreground shadow-sm'
                : 'border-border bg-card text-foreground hover:border-primary/40'
            )}
            onClick={() => setActive(tab.key)}
          >
            {tab.icon && <span aria-hidden="true">{tab.icon}</span>}
            <span className="font-medium">{tab.label}</span>
            <span className={cn('text-xs', active === tab.key ? 'opacity-80' : 'text-muted-foreground')}>
              {tab.count}
            </span>
          </button>
        ))}
      </div>

      <div className="mt-4" aria-live="polite">
        {isLoading && (
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            {[0, 1, 2, 3].map((item) => (
              <Skeleton key={item} className="h-44 rounded-xl" />
            ))}
          </div>
        )}
        {isError && (
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-dashed p-5 text-sm text-muted-foreground">
            <span>智能体目录读取失败，请稍后重试。</span>
            <Button type="button" variant="outline" size="sm" onClick={onRetry}>
              重新加载
            </Button>
          </div>
        )}
        {!isLoading && !isError && visibleAgents.length === 0 && visibleTools.length === 0 && (
          <div className="rounded-xl border border-dashed p-8 text-center">
            {active === TOOLS_KEY ? (
              <LayoutTemplate className="mx-auto size-6 text-muted-foreground" aria-hidden="true" />
            ) : (
              <LibraryBig className="mx-auto size-6 text-muted-foreground" aria-hidden="true" />
            )}
            <p className="mt-3 font-medium">这个分类下还没有可用能力</p>
            <p className="mt-1 text-sm text-muted-foreground">企业开放更多智能体或工具后会出现在这里。</p>
          </div>
        )}
        {(visibleAgents.length > 0 || visibleTools.length > 0) && (
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            {visibleAgents.map((agent) => (
              <WorkspaceAgentCard key={agent.uuid} agent={agent} onOpen={onOpenAgent} />
            ))}
            {visibleTools.map((tool) => (
              <WorkspacePageToolCard key={tool.key} tool={tool} onOpen={onOpenTool} />
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
