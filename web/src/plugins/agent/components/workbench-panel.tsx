import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { ArrowUpRight, Bot, Plus, Sparkles } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Skeleton } from '@/components/ui/skeleton'
import { useMenus } from '@/store/router.store'
import {
  buildWorkbenchShelf,
  getWorkbenchGroupTotal,
  flattenMenuNamePaths,
  resolveWorkbenchTools,
  type ResolvedWorkbenchTool,
} from '../config/workbench-tools'
import { getMyToolBans } from '../api/workbench'
import { WorkbenchRecentCreations } from './workbench-recent-creations'
import { getAgentCategoryToneClass } from '../utils/agent-category-style'
import type { Workbench } from '../types/workbench'
import type { Agent, AgentVisibilityScope } from '../types/agent'
import type { AgentSkill } from '../types/agent-skill'

interface WorkbenchPanelProps {
  data?: Workbench
  isLoading?: boolean
  /** 以指定 agent 开新对话（复用 ChatPage type-first 机制，由父级实现） */
  onStartChat: (agentUUID: string) => void
  /** 开新对话并预挂指定技能（等价于用户在输入框手打 /技能名） */
  onStartSkill: (skillName: string) => void
}

/** emoji / 图片 URL 双形态头像（与 AgentPage 同口径：http|/ 开头或超长视为图片） */
export function AgentAvatar({
  avatar,
  name,
  className,
}: {
  avatar?: string | null
  name?: string | null
  className?: string
}) {
  const base = cn(
    'flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted',
    className
  )
  if (!avatar) {
    return (
      <div className={base}>
        <Bot className="size-4 text-muted-foreground" />
      </div>
    )
  }
  if (avatar.startsWith('http') || avatar.startsWith('/') || avatar.length > 10) {
    return <img src={avatar} alt={name ?? 'Agent'} className={cn(base, 'object-cover')} />
  }
  return <div className={cn(base, 'text-lg')}>{avatar}</div>
}

function SectionHeader({
  title,
  badge,
  count,
  extra,
}: {
  title: string
  badge?: React.ReactNode
  count?: number
  extra?: React.ReactNode
}) {
  return (
    <div className="mb-3 flex items-baseline justify-between">
      <h2 className="flex items-baseline text-sm font-medium text-foreground">
        {title}
        {badge}
        {count != null && (
          <span className="ml-1.5 text-xs font-normal text-muted-foreground">{count}</span>
        )}
      </h2>
      {extra}
    </div>
  )
}

/** 区块标题旁的说明徽章（目前只有「我的智能体」需要标注可见范围） */
function SectionBadge({ children }: { children: React.ReactNode }) {
  return (
    <span className="ml-2 rounded-full border border-slate-500/25 bg-slate-500/10 px-2 py-0.5 text-[11px] font-medium text-slate-600 dark:text-slate-300">
      {children}
    </span>
  )
}

/**
 * 卡片上的来源小标：组织定制 / 平台公用。
 * 两个来源同在「企业智能体」一个货架里混排——使用者的选择维度是业务分类，
 * 来源只是「这个是我们公司自己配的还是平台带的」，降级成小标而不是拆成两个区块。
 * scope 缺失（老数据 / 私有智能体）不渲染，绝不猜。
 */
const AGENT_SOURCE_META: Partial<
  Record<AgentVisibilityScope, { label: string; className: string }>
> = {
  organization: { label: '组织定制', className: 'border-primary/25 bg-primary/10 text-primary' },
  platform: {
    label: '平台公用',
    className:
      'border-emerald-500/25 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
  },
}

function AgentSourceBadge({ scope }: { scope?: AgentVisibilityScope }) {
  const meta = scope ? AGENT_SOURCE_META[scope] : undefined
  if (!meta) return null
  return (
    <span className={cn('shrink-0 rounded-full border px-1.5 text-[10px] leading-4', meta.className)}>
      {meta.label}
    </span>
  )
}

/**
 * 工作台落地页区块
 * 企业智能体(组织可见 + 获配 + 平台公用，按分类 chips 切换，工具卡按 categories 融合混排) →
 * 我的智能体(私有+新建)；未归类工具与其他未归类内容同框。
 * 只有两个智能体入口：来源差异走卡片小标，不再按来源拆区块。
 * 客户子账号视角靠数据与权限自然收敛，同一组件不做角色分支。
 * 渲染在新对话落地页输入框下方的可滚动区域内（见 ChatContent）。
 */
export function WorkbenchPanel({
  data,
  isLoading,
  onStartChat,
  onStartSkill,
}: WorkbenchPanelProps) {
  const navigate = useNavigate()
  const menus = useMenus()
  const [selectedCategory, setSelectedCategory] = useState<string | null>(null)
  // 组织禁用工具集合：接口在旧后端上会 404，api 层已兜底为空数组（失败 = 无禁用），工具区不会因此消失
  const { data: toolBans } = useQuery({
    queryKey: ['myToolBans'],
    queryFn: getMyToolBans,
    staleTime: 5 * 60 * 1000,
    retry: false,
  })
  // 工具可见 = 菜单可达 ∩ key 不在组织禁用集合
  const tools = useMemo(() => {
    const banned = new Set(toolBans ?? [])
    return resolveWorkbenchTools(menus).filter((tool) => !banned.has(tool.key))
  }, [menus, toolBans])
  // 智能体中心相关入口按菜单权限显隐：客户角色未获配对应菜单则不渲染（防点击落 404）
  const menuPaths = useMemo(() => flattenMenuNamePaths(menus), [menus])
  const createAgentPath = menuPaths.get('AgentEdit') ?? null
  const agentListPath = menuPaths.get('AgentList') ?? null
  const skillCenterPath = menuPaths.get('AgentSkill') ?? null

  // 先把当前用户可见工具并入启用分类，再过滤真正的空类。
  const { groups, toolsByCategory } = useMemo(
    () => buildWorkbenchShelf(data?.groups ?? [], tools),
    [data?.groups, tools]
  )
  // 没有「全部」这一档：混着看等于没分类，默认落在第一个分类上。
  // 分类可能被停用 / 改名 / 清空后消失，选中的 key 不在场就回退到第一个分类。
  const effectiveSelectedCategory = useMemo(() => {
    const keys = groups.map((group) => group.category?.key ?? 'other')
    if (selectedCategory && keys.includes(selectedCategory)) return selectedCategory
    return keys[0] ?? null
  }, [groups, selectedCategory])
  // 当前分类下的共享智能体（组织 + 平台混排）与该分类的真实总数：
  // 后端每个分类只预览 12 个，total 才是真实数量，超出时在网格末尾补一张「查看全部」卡。
  const { sharedAgents, sharedTotal, sharedSkills, sharedSkillTotal } = useMemo(() => {
    const group = groups.find(
      (item) => (item.category?.key ?? 'other') === effectiveSelectedCategory
    )
    const agents = group?.agents ?? []
    const skills = group?.skills ?? []
    return {
      sharedAgents: agents,
      sharedTotal: Math.max(group?.total ?? 0, agents.length),
      sharedSkills: skills,
      sharedSkillTotal: Math.max(group?.skillTotal ?? 0, skills.length),
    }
  }, [effectiveSelectedCategory, groups])
  // 当前分类下要混排展示的工具卡
  const selectedTools = useMemo(
    () => (effectiveSelectedCategory ? (toolsByCategory.get(effectiveSelectedCategory) ?? []) : []),
    [effectiveSelectedCategory, toolsByCategory]
  )

  if (isLoading) {
    return (
      <div className="w-full space-y-9 px-4 pt-10 pb-16 sm:px-6">
        <div>
          <Skeleton className="mb-3 h-4 w-20" />
          <div className="flex gap-2">
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} className="h-10 w-32 rounded-lg" />
            ))}
          </div>
        </div>
        <div>
          <Skeleton className="mb-3 h-4 w-16" />
          <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
            {[0, 1, 2, 3, 4, 5].map((i) => (
              <Skeleton key={i} className="h-16 rounded-lg" />
            ))}
          </div>
        </div>
      </div>
    )
  }

  const agentKey = (agent: Agent, idx: number) => agent.uuid ?? agent.ID ?? idx

  const renderAgent = (agent: Agent, idx: number) => (
    <button
      key={agentKey(agent, idx)}
      type="button"
      onClick={() => agent.uuid && onStartChat(agent.uuid)}
      className="group flex min-h-20 items-start gap-3 rounded-xl border bg-card p-3 text-left shadow-sm transition-all hover:-translate-y-0.5 hover:border-primary/30 hover:shadow-md active:scale-[0.99]"
    >
      <AgentAvatar avatar={agent.avatar} name={agent.name} />
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-1.5">
          <span className="truncate text-sm font-semibold text-foreground">
            {agent.name || '未命名智能体'}
          </span>
          <AgentSourceBadge scope={agent.visibilityScope} />
        </div>
        {agent.description && (
          <div className="mt-1 line-clamp-2 text-xs leading-5 text-muted-foreground">
            {agent.description}
          </div>
        )}
      </div>
    </button>
  )

  // 工具卡：与智能体卡同网格混排，「工具」徽标 + 悬浮箭头标示点击行为不同（跳插件页而非开对话）
  const renderTool = (tool: ResolvedWorkbenchTool) => {
    const Icon = tool.icon
    return (
      <button
        key={tool.key}
        type="button"
        onClick={() => navigate(tool.resolvedPath)}
        className="group relative flex min-h-20 items-start gap-3 rounded-xl border bg-card p-3 text-left shadow-sm transition-all hover:-translate-y-0.5 hover:border-primary/30 hover:shadow-md active:scale-[0.99]"
      >
        <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
          <Icon className="size-4" />
        </div>
        <div className="min-w-0 flex-1 pr-6">
          <div className="flex items-center gap-1.5">
            <span className="truncate text-sm font-semibold text-foreground">{tool.label}</span>
            <span className="shrink-0 rounded-full border px-1.5 text-[10px] leading-4 text-muted-foreground">
              工具
            </span>
          </div>
          <div className="mt-1 line-clamp-2 text-xs leading-5 text-muted-foreground">
            {tool.description}
          </div>
        </div>
        <ArrowUpRight className="absolute top-3 right-3 size-3.5 text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100" />
      </button>
    )
  }

  // 技能卡：和智能体卡同网格混排。点击不是「打开技能」而是「开新对话并挂上它」——
  // 技能本身不能对话，它是挂在对话上的一段能力，所以落地页的动作和点智能体一致：进对话。
  const renderSkill = (skill: AgentSkill) => (
    <button
      key={`skill-${skill.ID}`}
      type="button"
      onClick={() => skill.name && onStartSkill(skill.name)}
      className="group flex min-h-20 items-start gap-3 rounded-xl border bg-card p-3 text-left shadow-sm transition-all hover:-translate-y-0.5 hover:border-primary/30 hover:shadow-md active:scale-[0.99]"
    >
      <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
        <Sparkles className="size-4" />
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-1.5">
          <span className="truncate text-sm font-semibold text-foreground">
            {skill.name || '未命名技能'}
          </span>
          <span className="shrink-0 rounded-full border border-violet-500/25 bg-violet-500/10 px-1.5 text-[10px] leading-4 text-violet-700 dark:text-violet-300">
            技能
          </span>
        </div>
        {skill.description && (
          <div className="mt-1 line-clamp-2 text-xs leading-5 text-muted-foreground">
            {skill.description}
          </div>
        )}
      </div>
    </button>
  )

  // 「我的智能体」区块：私有智能体 + 个人技能同格铺开。
  // 新建卡占一格：有新建入口时只铺 7 张，保持 xl 4 列两行齐整（避免 8+1 的 4/4/1 孤行）
  const myAgents = data?.myAgents ?? []
  const mySkills = data?.mySkills ?? []
  const myItemsShown = createAgentPath ? 7 : 8
  const myTotal = myAgents.length + mySkills.length

  return (
    <div className="w-full space-y-10 px-4 pt-10 pb-16 sm:px-6 lg:px-8">
      <section>
        <SectionHeader
          title="企业智能体"
          extra={
            agentListPath ? (
              <button
                type="button"
                className="text-xs text-muted-foreground transition-colors hover:text-foreground"
                onClick={() => navigate(agentListPath)}
              >
                进入智能体中心
              </button>
            ) : undefined
          }
        />
        {groups.length > 0 ? (
          <>
            <div className="mb-4 grid grid-cols-2 gap-2 md:grid-cols-3 xl:grid-cols-6">
              {groups.map((group) => {
                const key = group.category?.key ?? 'other'
                return (
                  <button
                    key={key}
                    type="button"
                    onClick={() => setSelectedCategory(key)}
                    className={cn(
                      'flex min-w-0 items-center gap-2 rounded-xl border px-3 py-2 text-left transition-colors',
                      getAgentCategoryToneClass(
                        group.category?.tone ?? 'slate',
                        effectiveSelectedCategory === key
                      )
                    )}
                  >
                    <span className="text-lg">{group.category?.icon || '🤖'}</span>
                    <span>
                      <span className="block text-sm font-medium">
                        {/* 兜底组现在同时装未分类的智能体和技能，不能再叫「其他智能体」 */}
                        {group.category?.name ?? '待分类'}
                      </span>
                      <span className="block text-[11px] text-muted-foreground">
                        {getWorkbenchGroupTotal(group, toolsByCategory)}{' '}
                        个
                      </span>
                    </span>
                  </button>
                )
              })}
            </div>
            <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
              {sharedAgents.map(renderAgent)}
              {sharedSkills.map(renderSkill)}
              {selectedTools.map(renderTool)}
              {/* 预览被截断时补出口：智能体去智能体中心，技能去 Skills 中心，两者各算各的，
                  不合并成一个数字——点进去的地方不一样 */}
              {agentListPath && sharedTotal > sharedAgents.length && (
                <button
                  type="button"
                  onClick={() => navigate(agentListPath)}
                  className="flex min-h-20 items-center justify-center rounded-xl border border-dashed p-3 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
                >
                  查看全部 {sharedTotal} 个智能体
                </button>
              )}
              {skillCenterPath && sharedSkillTotal > sharedSkills.length && (
                <button
                  type="button"
                  onClick={() => navigate(skillCenterPath)}
                  className="flex min-h-20 items-center justify-center rounded-xl border border-dashed p-3 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
                >
                  查看全部 {sharedSkillTotal} 个技能
                </button>
              )}
            </div>
          </>
        ) : (
          <div className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
            暂无可用的企业智能体
          </div>
        )}
      </section>

      {(myTotal > 0 || createAgentPath) && (
        <section>
          <SectionHeader
            title="我的智能体"
            badge={<SectionBadge>仅自己可见</SectionBadge>}
            count={myTotal || undefined}
            extra={
              agentListPath && myTotal > myItemsShown ? (
                <button
                  type="button"
                  className="text-xs text-muted-foreground transition-colors hover:text-foreground"
                  onClick={() => navigate(agentListPath)}
                >
                  查看全部
                </button>
              ) : undefined
            }
          />
          <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            {/* 私有智能体 + 个人技能同框（区块名仍叫「我的智能体」，和「企业智能体」对仗）；
                智能体排在技能前面，两者共用一个展示预算，超出走 header 的「查看全部」 */}
            {myAgents.slice(0, myItemsShown).map(renderAgent)}
            {mySkills
              .slice(0, Math.max(myItemsShown - myAgents.length, 0))
              .map(renderSkill)}
            {createAgentPath && (
              <button
                type="button"
                onClick={() => navigate(createAgentPath)}
                className="flex min-h-20 items-center justify-center gap-2 rounded-xl border border-dashed p-3 text-xs text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
              >
                <Plus className="size-3.5" />
                新建智能体
              </button>
            )}
          </div>
        </section>
      )}

      {/* 最近生成：三来源（生图/生视频/数字人视频）按对应工具卡可见性查询，全空则整块隐藏 */}
      <WorkbenchRecentCreations tools={tools} />
    </div>
  )
}
