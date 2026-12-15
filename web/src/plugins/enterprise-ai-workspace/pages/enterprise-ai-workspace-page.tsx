import { FormEvent, useMemo, useState } from 'react'
import {
  ArrowRight,
  BookOpenCheck,
  Bot,
  Building2,
  CalendarCheck2,
  CalendarClock,
  CircleAlert,
  CircleDot,
  ClipboardList,
  Clock3,
  LibraryBig,
  LockKeyhole,
  MessageSquareText,
  Search,
  Send,
  Sparkles,
  Users,
} from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/store/auth.store'
import { useRouterStore } from '@/store/router.store'
import { flattenMenuNamePaths } from '@/plugins/agent/config/workbench-tools'
import type { SessionResponse } from '@/plugins/agent/types/session'
import type { ScheduledTask } from '@/plugins/agent/types/scheduled-task'
import {
  RoleTaskManager,
  WorkspaceAgentCard,
  WorkspaceCatalog,
  WorkspaceScheduleRow,
  WorkspaceSessionCard,
  WorkspaceTodayItemRow,
  type WorkspaceAgentCardData,
} from '../components'
import {
  resolveWorkspacePageTools,
  type ResolvedWorkspacePageTool,
} from '../config/workspace-page-tools'
import {
  useWorkspaceAgentCatalog,
  useWorkspaceScheduledTasks,
  useWorkspaceSessions,
  useWorkspaceToday,
} from '../hooks'
import {
  deriveMyAgents,
  isForbiddenError,
  readWorkspaceActivities,
  recordWorkspaceActivity,
} from '../lib'

type WorkspaceView = 'home' | 'daily' | 'enterprise'

const prompts = ['整理今天的客户跟进重点', '为新品制定主图优化方案', '把会议内容整理成执行清单']

export function EnterpriseAIWorkspacePage() {
  const navigate = useNavigate()
  const [view, setView] = useState<WorkspaceView>('home')
  const [query, setQuery] = useState('')
  const [activities, setActivities] = useState(readWorkspaceActivities)

  const userID = useAuthStore((state) => state.user?.ID ?? null)
  const isSuperAdmin = useAuthStore((state) => state.user?.authorityId === 888)
  const menus = useRouterStore((state) => state.menus)

  const views = useMemo(() => {
    const base: Array<{ id: WorkspaceView; label: string }> = [
      { id: 'home', label: '首页' },
      { id: 'daily', label: '每日执行' },
    ]
    // 企业管理页签仅超管可见；隐藏入口不替代后端鉴权，指向的接口各自仍有权限控制。
    if (isSuperAdmin) base.push({ id: 'enterprise', label: '企业管理' })
    return base
  }, [isSuperAdmin])

  const activeView: WorkspaceView = view === 'enterprise' && !isSuperAdmin ? 'home' : view

  const todayQuery = useWorkspaceToday(activeView === 'home')
  const sessionsQuery = useWorkspaceSessions(6, activeView === 'home')
  const tasksQuery = useWorkspaceScheduledTasks(activeView === 'home' || activeView === 'daily')
  const catalogQuery = useWorkspaceAgentCatalog(activeView === 'home' || activeView === 'enterprise')

  const today = todayQuery.data
  const todayItems = today?.items ?? []
  const todayForbidden = isForbiddenError(todayQuery.error)
  const sessions = useMemo(() => sessionsQuery.data?.list ?? [], [sessionsQuery.data?.list])
  const catalogGroups = useMemo(() => catalogQuery.data ?? [], [catalogQuery.data])
  const scheduledTasks = useMemo(() => {
    const list = tasksQuery.data ?? []
    return [...list].sort((a, b) => a.hour * 60 + a.minute - (b.hour * 60 + b.minute))
  }, [tasksQuery.data])
  const homeTasks = scheduledTasks.slice(0, 4)

  const pageTools = useMemo(() => resolveWorkspacePageTools(menus), [menus])
  const menuPaths = useMemo(() => flattenMenuNamePaths(menus ?? []), [menus])
  const myAgents = useMemo(
    () => deriveMyAgents(sessions, catalogGroups, userID),
    [sessions, catalogGroups, userID]
  )

  const submitTask = (event?: FormEvent) => {
    event?.preventDefault()
    const task = query.trim()
    if (!task) {
      toast.info('请先描述今天想完成的事项')
      return
    }
    setActivities(
      recordWorkspaceActivity({
        taskTitle: task,
        source: 'home',
      })
    )
    navigate('/agent/conversations?new=true', {
      state: { initialMessage: task },
    })
  }

  const openAgent = (agent: WorkspaceAgentCardData) => {
    setActivities(
      recordWorkspaceActivity({
        taskTitle: agent.name,
        source: 'capability',
      })
    )
    navigate(`/agent/conversations?agentUUID=${encodeURIComponent(agent.uuid)}&new=true`)
  }

  const openSession = (session: SessionResponse) => {
    const sessionID = session.sessionID || ''
    if (!sessionID) {
      navigate('/agent/conversations')
      return
    }
    navigate(`/agent/conversations?sessionId=${encodeURIComponent(sessionID)}`)
  }

  const openScheduledTask = (task: ScheduledTask) => {
    if (task.sessionID) {
      navigate(`/agent/conversations?sessionId=${encodeURIComponent(task.sessionID)}`)
      return
    }
    navigate('/agent/conversations?view=scheduled')
  }

  const openPageTool = (tool: ResolvedWorkspacePageTool) => {
    navigate(tool.resolvedPath)
  }

  return (
    <div className="min-h-full w-full bg-background text-foreground">
      <header className="border-b bg-card/80 px-4 py-3 backdrop-blur sm:px-6 lg:px-8">
        <div className="flex flex-col justify-between gap-3 lg:flex-row lg:items-center">
          <div className="flex items-center gap-3">
            <div className="rounded-xl bg-primary p-2 text-primary-foreground">
              <Sparkles className="size-5" aria-hidden="true" />
            </div>
            <div>
              <p className="font-semibold">企业 AI 工作台</p>
              <p className="text-xs text-muted-foreground">从今天要完成的事项开始</p>
            </div>
          </div>
          <nav
            className="flex max-w-full gap-1 overflow-x-auto rounded-xl bg-muted p-1"
            aria-label="工作台导航"
          >
            {views.map((item) => (
              <Button
                key={item.id}
                type="button"
                variant={activeView === item.id ? 'secondary' : 'ghost'}
                size="sm"
                className="shrink-0"
                onClick={() => setView(item.id)}
              >
                {item.label}
              </Button>
            ))}
          </nav>
        </div>
      </header>

      {activeView === 'home' && (
        <main>
          <section className="border-b bg-gradient-to-br from-primary/10 via-background to-background px-4 py-10 sm:px-6 lg:px-8 lg:py-14">
            <div className="mx-auto max-w-5xl text-center">
              <Badge variant="secondary" className="mb-5 gap-1.5">
                <CalendarCheck2 className="size-3.5" aria-hidden="true" />
                今日工作
              </Badge>
              <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl lg:text-5xl">
                今天想先完成什么事项？
              </h1>
              <p className="mx-auto mt-4 max-w-2xl text-base leading-7 text-muted-foreground sm:text-lg">
                直接说明要完成的事，AI 会在对话中理解目标、补充信息，并和你一起推进到结果。
              </p>

              <form
                className="mx-auto mt-8 flex max-w-3xl flex-col gap-3 rounded-2xl border bg-card p-3 text-left shadow-lg sm:flex-row sm:items-center"
                onSubmit={submitTask}
              >
                <Input
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  aria-label="描述今天想完成的事项"
                  placeholder="例如：根据客户沟通记录，整理本周跟进重点和下一步"
                  className="h-12 flex-1 border-0 bg-transparent text-base shadow-none focus-visible:ring-0"
                />
                <Button type="submit" size="lg" className="shrink-0">
                  <Send className="mr-2 size-4" aria-hidden="true" />
                  开始处理
                </Button>
              </form>

              <div className="mt-4 flex flex-wrap justify-center gap-2">
                {prompts.map((prompt) => (
                  <button
                    key={prompt}
                    type="button"
                    className="rounded-full border bg-card/80 px-3 py-1.5 text-sm text-muted-foreground transition hover:border-primary/40 hover:text-foreground"
                    onClick={() => setQuery(prompt)}
                  >
                    {prompt}
                  </button>
                ))}
              </div>
            </div>
          </section>

          <div className="mx-auto max-w-7xl px-4 pb-14 sm:px-6 lg:px-8">
            {/* ===== 第一段：今日工作（岗位模板 + 推导状态） ===== */}
            <section aria-label="今日工作" className="pt-10">
              <SectionHead
                title="今日工作"
                hint={
                  today && todayItems.length > 0
                    ? `${today.authorityName || '本岗位'} · 已完成 ${today.doneCount}/${todayItems.length}`
                    : '按你的岗位预置，完成情况由系统根据真实记录判断'
                }
                actionLabel={isSuperAdmin ? '管理模板' : undefined}
                onAction={isSuperAdmin ? () => setView('enterprise') : undefined}
              />
              {todayQuery.isLoading && <Skeleton className="h-44 rounded-xl" />}
              {todayQuery.isError && todayForbidden && (
                <EmptyHintCard
                  icon={LockKeyhole}
                  title="你的角色还没有开通今日工作"
                  description="请联系企业管理员在「角色管理」中为你的角色开通工作台接口权限。"
                />
              )}
              {todayQuery.isError && !todayForbidden && (
                <InlineErrorCard
                  message="今日工作读取失败，请稍后重试。"
                  onRetry={() => todayQuery.refetch()}
                />
              )}
              {!todayQuery.isLoading && !todayQuery.isError && todayItems.length === 0 && (
                <EmptyHintCard
                  icon={ClipboardList}
                  title="你的岗位还没有配置工作模板"
                  description={
                    isSuperAdmin
                      ? '在「企业管理 → 岗位工作模板」里为这个岗位预置 3–6 条日常事项。'
                      : '管理员配置后，这里会按岗位列出今天要做的事。你仍然可以直接在上方描述事项开始。'
                  }
                  actionLabel={isSuperAdmin ? '去配置' : undefined}
                  onAction={isSuperAdmin ? () => setView('enterprise') : undefined}
                />
              )}
              {todayItems.length > 0 && (
                <Card className="border-border/70 py-1 shadow-sm">
                  <div>
                    {todayItems.map((item) => (
                      <WorkspaceTodayItemRow
                        key={item.ID}
                        item={item}
                        toolPath={item.menuName ? (menuPaths.get(item.menuName) ?? null) : null}
                        onNavigate={(target) => navigate(target)}
                      />
                    ))}
                  </div>
                </Card>
              )}
            </section>

            {/* ===== 第二段：我的（进行中事项 + 我的智能体） ===== */}
            <section aria-label="进行中事项" className="pt-10">
              <SectionHead
                title="进行中事项"
                hint="上次做到哪，从这里继续"
                actionLabel="全部对话"
                onAction={() => navigate('/agent/conversations')}
              />
              {sessionsQuery.isLoading && (
                <div className="grid gap-4 md:grid-cols-3">
                  {[0, 1, 2].map((item) => (
                    <Skeleton key={item} className="h-36 rounded-xl" />
                  ))}
                </div>
              )}
              {sessionsQuery.isError && (
                <InlineErrorCard
                  message="进行中事项读取失败，请稍后重试。"
                  onRetry={() => sessionsQuery.refetch()}
                />
              )}
              {!sessionsQuery.isLoading && !sessionsQuery.isError && sessions.length === 0 && (
                <EmptyHintCard
                  icon={MessageSquareText}
                  title="还没有进行中的事项"
                  description="从上面描述一个事项开始处理，它会出现在这里。"
                />
              )}
              {sessions.length > 0 && (
                <div className="grid gap-4 md:grid-cols-3">
                  {sessions.map((session) => (
                    <WorkspaceSessionCard
                      key={session.sessionID || session.ID}
                      session={session}
                      onOpen={openSession}
                    />
                  ))}
                </div>
              )}
            </section>

            <section aria-label="我的智能体" className="pt-10">
              <SectionHead
                title="我的智能体"
                hint="最近用过的和你自己创建的"
                actionLabel="智能体中心"
                onAction={() => navigate('/agent/conversations')}
              />
              {(sessionsQuery.isLoading || catalogQuery.isLoading) && myAgents.length === 0 && (
                <div className="grid gap-4 md:grid-cols-4">
                  {[0, 1, 2, 3].map((item) => (
                    <Skeleton key={item} className="h-28 rounded-xl" />
                  ))}
                </div>
              )}
              {!sessionsQuery.isLoading && !catalogQuery.isLoading && myAgents.length === 0 && (
                <EmptyHintCard
                  icon={Bot}
                  title="还没有常用的智能体"
                  description="从下方企业能力目录里选一个开始对话，它就会出现在这里。"
                />
              )}
              {myAgents.length > 0 && (
                <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
                  {myAgents.map((agent) => (
                    <WorkspaceAgentCard
                      key={agent.uuid}
                      compact
                      agent={{
                        uuid: agent.uuid,
                        name: agent.name,
                        description: agent.description,
                        avatar: agent.avatar,
                        tag: agent.source === 'mine' ? '自建' : '最近使用',
                      }}
                      onOpen={openAgent}
                    />
                  ))}
                </div>
              )}
            </section>

            <section aria-label="今日执行" className="pt-10">
              <SectionHead
                title="今日执行"
                hint="定时任务自动运行，结果回到对应对话"
                actionLabel="每日执行"
                onAction={() => setView('daily')}
              />
              {tasksQuery.isLoading && <Skeleton className="h-32 rounded-xl" />}
              {tasksQuery.isError && (
                <InlineErrorCard
                  message="定时任务读取失败，请稍后重试。"
                  onRetry={() => tasksQuery.refetch()}
                />
              )}
              {!tasksQuery.isLoading && !tasksQuery.isError && homeTasks.length === 0 && (
                <EmptyHintCard
                  icon={CalendarClock}
                  title="还没有定时任务"
                  description="在对话中把一次执行设为每日任务后，它会在这里按时运行并回报结果。"
                />
              )}
              {homeTasks.length > 0 && (
                <Card className="border-border/70 py-1 shadow-sm">
                  <div>
                    {homeTasks.map((task) => (
                      <WorkspaceScheduleRow key={task.ID} task={task} onOpen={openScheduledTask} />
                    ))}
                  </div>
                </Card>
              )}
            </section>

            {/* ===== 第三段：企业能力目录（智能体中心分类货架 + 页面工具） ===== */}
            <section aria-label="企业能力目录" className="pt-12">
              <div className="mb-4">
                <p className="text-sm font-medium text-primary">企业能力目录</p>
                <div className="mt-1 flex flex-wrap items-end justify-between gap-2">
                  <h2 className="text-2xl font-semibold">按你的事项选择能力</h2>
                  <span className="text-sm text-muted-foreground">先选分类，再挑一个智能体或工具开始</span>
                </div>
              </div>
              <WorkspaceCatalog
                groups={catalogGroups}
                pageTools={pageTools}
                isLoading={catalogQuery.isLoading}
                isError={catalogQuery.isError}
                onRetry={() => catalogQuery.refetch()}
                onOpenAgent={openAgent}
                onOpenTool={openPageTool}
              />
            </section>

            <div className="mt-12 flex flex-wrap items-center justify-center gap-x-6 gap-y-2 border-t pt-6 text-sm text-muted-foreground">
              <span>常用入口</span>
              <button
                type="button"
                className="font-medium text-foreground transition hover:text-primary"
                onClick={() => navigate('/agent/conversations')}
              >
                对话中心
              </button>
              <button
                type="button"
                className="font-medium text-foreground transition hover:text-primary"
                onClick={() => navigate('/organizationalMenu/my-team')}
              >
                我的团队
              </button>
            </div>
          </div>
        </main>
      )}

      {activeView === 'daily' && (
        <DailyView
          activities={activities}
          tasks={scheduledTasks}
          tasksLoading={tasksQuery.isLoading}
          tasksError={tasksQuery.isError}
          onRetryTasks={() => tasksQuery.refetch()}
          onOpenTask={openScheduledTask}
        />
      )}

      {activeView === 'enterprise' && isSuperAdmin && (
        <main className="px-4 py-8 sm:px-6 lg:px-8">
          <div className="mx-auto max-w-7xl">
            <p className="text-sm font-medium text-primary">企业管理</p>
            <h1 className="mt-1 text-3xl font-semibold">管理团队与企业资源</h1>
            <p className="mt-2 max-w-2xl text-muted-foreground">
              查看团队成员、企业可用服务与日常工作入口，并为各岗位维护工作模板。
            </p>
            <div className="mt-7 grid gap-4 md:grid-cols-3">
              <ManagementCard
                icon={Users}
                title="我的团队"
                description="查看团队成员、组织关系与协作入口"
                action="进入团队"
                onClick={() => navigate('/organizationalMenu/my-team')}
              />
              <ManagementCard
                icon={LibraryBig}
                title="企业能力库"
                description="维护企业可用的 Agent、Skill 与客户方案"
                action="管理能力"
                onClick={() => navigate('/capabilityLibrary/library')}
              />
              <ManagementCard
                icon={MessageSquareText}
                title="对话中心"
                description="查看已有对话并继续处理工作事项"
                action="查看对话"
                onClick={() => navigate('/agent/conversations')}
              />
            </div>

            <RoleTaskManager agentGroups={catalogGroups} />
          </div>
        </main>
      )}
    </div>
  )
}

function SectionHead({
  title,
  hint,
  actionLabel,
  onAction,
}: {
  title: string
  hint?: string
  actionLabel?: string
  onAction?: () => void
}) {
  return (
    <div className="mb-4 flex flex-wrap items-baseline gap-x-3 gap-y-1">
      <h2 className="text-lg font-semibold">{title}</h2>
      {hint && <span className="text-sm text-muted-foreground">{hint}</span>}
      {actionLabel && onAction && (
        <button
          type="button"
          className="ml-auto flex items-center gap-1 text-sm font-medium text-primary hover:underline"
          onClick={onAction}
        >
          {actionLabel}
          <ArrowRight className="size-4" aria-hidden="true" />
        </button>
      )}
    </div>
  )
}

function EmptyHintCard({
  icon: Icon,
  title,
  description,
  actionLabel,
  onAction,
}: {
  icon: typeof Search
  title: string
  description: string
  actionLabel?: string
  onAction?: () => void
}) {
  return (
    <div className="rounded-xl border border-dashed p-8 text-center">
      <Icon className="mx-auto size-6 text-muted-foreground" aria-hidden="true" />
      <p className="mt-3 font-medium">{title}</p>
      <p className="mx-auto mt-1 max-w-md text-sm leading-6 text-muted-foreground">{description}</p>
      {actionLabel && onAction && (
        <Button type="button" variant="outline" size="sm" className="mt-4" onClick={onAction}>
          {actionLabel}
        </Button>
      )}
    </div>
  )
}

function InlineErrorCard({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-dashed p-5">
      <div className="flex items-center gap-2 text-sm text-muted-foreground">
        <CircleAlert className="size-4 text-destructive" aria-hidden="true" />
        {message}
      </div>
      <Button type="button" variant="outline" size="sm" onClick={onRetry}>
        重新加载
      </Button>
    </div>
  )
}

function DailyView({
  activities,
  tasks,
  tasksLoading,
  tasksError,
  onRetryTasks,
  onOpenTask,
}: {
  activities: ReturnType<typeof readWorkspaceActivities>
  tasks: ScheduledTask[]
  tasksLoading: boolean
  tasksError: boolean
  onRetryTasks: () => void
  onOpenTask: (task: ScheduledTask) => void
}) {
  const summary =
    activities.length > 0
      ? `今天已从工作台发起 ${activities.length} 个事项，可以回到对应对话继续推进。`
      : ''

  return (
    <main className="px-4 py-8 sm:px-6 lg:px-8">
      <div className="mx-auto max-w-7xl">
        <p className="text-sm font-medium text-primary">每日执行</p>
        <h1 className="mt-1 text-3xl font-semibold">今天的工作进展</h1>
        <p className="mt-2 text-muted-foreground">
          汇总定时任务与今天从工作台发起的事项；完成情况以对应对话和执行结果为准。
        </p>

        <section aria-label="定时任务" className="mt-7">
          <div className="mb-3 flex items-center gap-3">
            <h2 className="font-semibold">定时任务</h2>
            <span className="text-sm text-muted-foreground">按设定时间自动运行</span>
          </div>
          {tasksLoading && <Skeleton className="h-40 rounded-xl" />}
          {tasksError && (
            <InlineErrorCard message="定时任务读取失败，请稍后重试。" onRetry={onRetryTasks} />
          )}
          {!tasksLoading && !tasksError && tasks.length === 0 && (
            <EmptyHintCard
              icon={CalendarClock}
              title="还没有定时任务"
              description="在对话中把一次执行设为每日任务后，这里会展示它的运行计划与结果。"
            />
          )}
          {tasks.length > 0 && (
            <Card className="border-border/70 py-1 shadow-sm">
              <div>
                {tasks.map((task) => (
                  <WorkspaceScheduleRow key={task.ID} task={task} onOpen={onOpenTask} />
                ))}
              </div>
            </Card>
          )}
        </section>

        <div className="mt-7 grid gap-5 lg:grid-cols-2">
          <Card>
            <CardContent className="p-6">
              <div className="flex items-center gap-3">
                <div className="rounded-lg bg-primary/10 p-2 text-primary">
                  <BookOpenCheck className="size-5" aria-hidden="true" />
                </div>
                <div>
                  <h2 className="font-semibold">个人日报总结</h2>
                  <p className="text-xs text-muted-foreground">基于本工作台今日记录自动整理</p>
                </div>
              </div>
              {activities.length === 0 ? (
                <div className="mt-6 rounded-xl border border-dashed p-6 text-center">
                  <Clock3 className="mx-auto size-6 text-muted-foreground" aria-hidden="true" />
                  <p className="mt-3 font-medium">今天还没有执行记录</p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    从首页开始处理一个事项后，这里会自动形成摘要。
                  </p>
                </div>
              ) : (
                <div className="mt-6">
                  <p className="rounded-xl bg-muted p-4 text-sm leading-6">{summary}</p>
                  <div className="mt-4 space-y-3">
                    {activities.map((item) => (
                      <div
                        key={item.id}
                        className="flex items-center justify-between gap-3 border-b pb-3 last:border-0"
                      >
                        <div className="flex min-w-0 items-center gap-2">
                          <CircleDot className="size-4 shrink-0 text-primary" aria-hidden="true" />
                          <span className="truncate text-sm">{item.taskTitle}</span>
                        </div>
                        <span className="shrink-0 text-xs text-muted-foreground">
                          {new Date(item.actionAt).toLocaleTimeString('zh-CN', {
                            hour: '2-digit',
                            minute: '2-digit',
                          })}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-6">
              <div className="flex items-center gap-3">
                <div className="rounded-lg bg-primary/10 p-2 text-primary">
                  <Send className="size-5" aria-hidden="true" />
                </div>
                <div>
                  <h2 className="font-semibold">跨部门事项同步</h2>
                  <p className="text-xs text-muted-foreground">需要你处理或了解的协作事项</p>
                </div>
              </div>
              <div className="mt-6 rounded-xl border border-dashed p-6 text-center">
                <Building2 className="mx-auto size-6 text-muted-foreground" aria-hidden="true" />
                <p className="mt-3 font-medium">当前没有需要同步的事项</p>
                <p className="mt-1 text-sm leading-6 text-muted-foreground">
                  当事项需要其他成员协作或有信息需要你了解时，会出现在这里。
                </p>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </main>
  )
}

function ManagementCard({
  icon: Icon,
  title,
  description,
  action,
  onClick,
}: {
  icon: typeof Users
  title: string
  description: string
  action: string
  onClick: () => void
}) {
  return (
    <Card>
      <CardContent className="flex h-full flex-col p-6">
        <div className="w-fit rounded-xl bg-primary/10 p-3 text-primary">
          <Icon className="size-6" aria-hidden="true" />
        </div>
        <h2 className="mt-5 text-lg font-semibold">{title}</h2>
        <p className="mt-2 text-sm leading-6 text-muted-foreground">{description}</p>
        <Button
          type="button"
          variant="outline"
          className="mt-6 w-full justify-between"
          onClick={onClick}
        >
          {action}
          <ArrowRight className="size-4" aria-hidden="true" />
        </Button>
      </CardContent>
    </Card>
  )
}
