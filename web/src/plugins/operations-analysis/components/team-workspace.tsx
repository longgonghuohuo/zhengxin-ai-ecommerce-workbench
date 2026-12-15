import { lazy, Suspense, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import {
  Image,
  ChartNoAxesCombined,
  PanelsTopLeft,
  ListChecks,
  MessagesSquare,
  ArrowUp,
  ChevronDown,
  ChevronRight,
  Plus,
  Settings2,
  Users,
  MessageSquare,
  Bot,
  UserPlus,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { useHeaderExtension } from '@/hooks/useHeaderExtensions'
import { cn } from '@/lib/utils'
import { useCreateConversation, useMemberSessions, useTeam, teamKeys } from '../hooks'
import { MemberConfigSheet } from './member-config-sheet'
import { MemberCreateSheet } from './member-create-sheet'
import { ShareDialog } from './share-dialog'
import { MemberDeleteMenu } from './member-delete-menu'
import { ConversationActions } from './conversation-actions'
import type { AnalysisProject, MemberKey, TeamMember, TeamScope } from '../types'
const NativeChat = lazy(() =>
  import('@/plugins/agent/components/standalone-chat-content').then((module) => ({
    default: module.StandaloneChatContent,
  }))
)
const builtinRoles = [
  {
    memberKey: 'leader',
    name: '组长',
    icon: Users,
    description:
      '把需求、产品信息和资料发给组长。组长识别任务，交给对应分析员，再将分析结果汇总到这段对话。',
    hint: '主对话 · 接收资料 · 协调分析',
  },
  {
    memberKey: 'market',
    name: '市场分析',
    icon: ChartNoAxesCombined,
    description: '提供类目、竞品、销量、流量与推广数据，与市场分析员讨论市场机会和价格带。',
    hint: '类目机会 · 竞品数据 · 价格带',
  },
  {
    memberKey: 'main_image',
    name: '主图分析',
    icon: Image,
    description: '上传商品主图，与主图分析员单独讨论画面和卖点。',
    hint: '商品主图 · 视觉表达',
  },
  {
    memberKey: 'detail',
    name: '详情分析',
    icon: PanelsTopLeft,
    description: '上传详情页图片，与详情分析员讨论内容表达与购买决策信息。',
    hint: '详情页面 · 信息结构',
  },
  {
    memberKey: 'sku',
    name: 'SKU 分析',
    icon: ListChecks,
    description: '提供 SKU 图片、规格与价格，与 SKU 分析员讨论选购信息。',
    hint: '规格组合 · 选购信息',
  },
  {
    memberKey: 'review',
    name: '评价分析',
    icon: MessagesSquare,
    description: '提供用户评价，与评价分析员讨论使用反馈与购买顾虑。',
    hint: '用户反馈 · 购买顾虑',
  },
] as const
interface ChatView {
  generation: number
  sessionID: string
}
export function TeamWorkspace({
  scope,
  project,
  onBack,
  initialMemberKey,
  initialSessionID,
}: {
  scope: TeamScope
  project: AnalysisProject
  onBack: () => void
  initialMemberKey?: MemberKey
  initialSessionID?: string
}) {
  const { data: team, isPending, isError, refetch } = useTeam(scope)
  const create = useCreateConversation(scope)
  const client = useQueryClient()
  const [activeKey, setActiveKey] = useState<MemberKey>(initialMemberKey ?? 'leader')
  const [editing, setEditing] = useState<TeamMember | null>(null)
  const [adding, setAdding] = useState(false)
  const [teamOpen, setTeamOpen] = useState(true)
  const historyOpen = teamOpen
  const [views, setViews] = useState<Partial<Record<MemberKey, ChatView>>>(() =>
    initialMemberKey && initialSessionID
      ? { [initialMemberKey]: { generation: 0, sessionID: initialSessionID } }
      : {}
  )
  const [sharing, setSharing] = useState<{
    memberKey: MemberKey
    sessionID: string
    title: string
  } | null>(null)
  const members = team?.members ?? []
  const canConfigure = team?.canConfigure ?? false
  const roles = members.map((member) => {
    const builtin = builtinRoles.find((item) => item.memberKey === member.memberKey)
    return (
      builtin ?? {
        memberKey: member.memberKey,
        name: member.name,
        icon: Bot,
        description: member.description,
        hint: '项目自定义成员 · 专项分析',
      }
    )
  })
  const role = roles.find((item) => item.memberKey === activeKey) ?? builtinRoles[0]
  const selected = members.find((item) => item.memberKey === activeKey)
  const {
    data: sessions = [],
    isFetching: sessionsFetching,
    isError: sessionsError,
    refetch: refetchSessions,
  } = useMemberSessions(scope, activeKey)
  const ready = !!selected?.configured && !!selected.modelReady
  const navigationRailCollapsed = !teamOpen && !historyOpen
  const Icon = role.icon
  useHeaderExtension({
    id: 'operations-analysis-project-path',
    pluginId: 'operations-analysis',
    position: 'breadcrumb',
    component: (
      <nav
        aria-label="项目路径"
        className="flex min-w-0 items-center gap-2 text-sm text-muted-foreground"
      >
        <button
          type="button"
          className="shrink-0 transition-colors hover:text-foreground"
          onClick={onBack}
        >
          项目管理
        </button>
        <ChevronRight className="size-4 shrink-0 text-muted-foreground/50" />
        <span className="truncate font-medium text-foreground">{project.name}</span>
      </nav>
    ),
  })
  function openSession(key: MemberKey, sessionID: string) {
    setViews((current) => ({
      ...current,
      [key]: { generation: (current[key]?.generation ?? 0) + 1, sessionID },
    }))
  }
  function startConversation() {
    const key = activeKey
    create.mutate(key, { onSuccess: (session) => openSession(key, session.sessionID) })
  }
  function refreshSessions(key: MemberKey) {
    void client.invalidateQueries({ queryKey: teamKeys.sessions(scope, key) })
  }
  const renderHistory = (compact = false) => (
    <>
      {sessionsFetching && <Skeleton className="my-3 h-8 w-full" />}
      {sessionsError ? (
        <div className="px-2 text-xs" role="alert">
          记录加载失败。
          <Button variant="link" size="sm" onClick={() => void refetchSessions()}>
            重试
          </Button>
        </div>
      ) : (
        !sessionsFetching &&
        sessions.length === 0 && (
          <p
            className={cn(
              'px-2 py-3 text-xs leading-6 text-muted-foreground',
              compact && 'sr-only'
            )}
          >
            {activeKey === 'leader'
              ? '组长会话与汇总结果保存在这里。'
              : '与这位成员的单独对话保存在这里。'}
          </p>
        )
      )}
      {sessions.map((session) => (
        <div
          key={session.sessionID}
          className={cn(
            'group flex w-full items-center rounded-md hover:bg-muted',
            views[activeKey]?.sessionID === session.sessionID && 'bg-muted'
          )}
        >
          <button
            type="button"
            title={session.title || '未命名对话'}
            aria-label={session.title || '未命名对话'}
            aria-pressed={views[activeKey]?.sessionID === session.sessionID}
            onClick={() => openSession(activeKey, session.sessionID)}
            className={cn(
              'flex min-w-0 flex-1 items-center gap-2 px-2 py-2 text-left text-sm',
              compact && 'h-10 justify-center px-0'
            )}
          >
            <MessageSquare className="size-3.5 shrink-0 text-muted-foreground" />
            <span className={compact ? 'sr-only' : 'truncate'}>
              {session.title || '未命名对话'}
            </span>
          </button>
          {!compact && (
            <ConversationActions
              key={`${activeKey}:${session.sessionID}`}
              scope={scope}
              memberKey={activeKey}
              session={session}
              onDeleted={(key, sessionID) =>
                setViews((current) => {
                  if (current[key]?.sessionID !== sessionID) return current
                  const next = { ...current }
                  delete next[key]
                  return next
                })
              }
              onShare={() =>
                setSharing({
                  memberKey: activeKey,
                  sessionID: session.sessionID,
                  title: session.title || '未命名对话',
                })
              }
            />
          )}
        </div>
      ))}
    </>
  )
  return (
    <div className="full-bleed flex h-[calc(100dvh-64px)] min-h-0 w-full flex-col p-2">
      {isPending ? (
        <div
          role="status"
          aria-label="正在加载分析小组"
          className="grid flex-1 gap-4 md:grid-cols-[256px_1fr]"
        >
          <Skeleton className="min-h-96" />
          <Skeleton className="min-h-96" />
        </div>
      ) : isError ? (
        <div className="rounded-xl border p-8" role="alert">
          <p>分析小组加载失败，请检查连接后重试。</p>
          <Button className="mt-4" variant="outline" onClick={() => void refetch()}>
            重新加载
          </Button>
        </div>
      ) : (
        <div
          className={cn(
            'relative isolate flex min-h-0 flex-1 flex-col overflow-hidden bg-background'
          )}
        >
          <aside className="pointer-events-none absolute inset-y-1 left-1 z-20 flex min-h-0 max-w-[calc(100%-8px)] flex-col items-start gap-2">
            <div
              className={cn(
                'operations-glass-panel pointer-events-auto flex max-h-[62%] shrink-0 flex-col overflow-hidden rounded-2xl border shadow-sm transition-[width] duration-200 motion-reduce:transition-none',
                teamOpen ? 'w-64' : 'w-14'
              )}
            >
              <div
                className={cn(
                  'flex min-h-11 items-center gap-2 px-3',
                  !teamOpen ? 'justify-center' : 'justify-between'
                )}
              >
                <p
                  className={cn(
                    'text-xs font-medium text-muted-foreground',
                    !teamOpen && 'sr-only'
                  )}
                >
                  项目小组
                </p>
                <div className="flex items-center gap-1">
                  {canConfigure && teamOpen && (
                    <Button
                      size="sm"
                      variant="ghost"
                      className="h-7 px-2 text-xs"
                      onClick={() => setAdding(true)}
                    >
                      <UserPlus className="mr-1 size-3.5" />
                      添加组员
                    </Button>
                  )}
                  <Button
                    type="button"
                    size="icon"
                    variant="ghost"
                    className="size-8"
                    aria-label={`${teamOpen ? '收起' : '展开'}小组与记录`}
                    aria-expanded={teamOpen}
                    onClick={() => setTeamOpen((open) => !open)}
                  >
                    <ChevronDown
                      className={cn(
                        'size-4 transition-transform duration-300 motion-reduce:transition-none',
                        !teamOpen && '-rotate-90'
                      )}
                    />
                  </Button>
                </div>
              </div>
              <div className="min-h-0 overflow-y-auto">
                <nav aria-label="分析员" className="grid grid-cols-1 gap-1 px-2 pb-2">
                  {roles.map((item) => {
                    const member = members.find(
                      (candidate) => candidate.memberKey === item.memberKey
                    )
                    const RoleIcon = item.icon
                    return (
                      <div
                        key={item.memberKey}
                        className={cn(
                          'group flex min-w-0 items-center rounded-lg transition-colors hover:bg-muted',
                          activeKey === item.memberKey && 'bg-muted'
                        )}
                      >
                        <button
                          type="button"
                          aria-pressed={activeKey === item.memberKey}
                          title={item.name}
                          onClick={() => setActiveKey(item.memberKey)}
                          className={cn(
                            'flex min-w-0 flex-1 gap-3 text-left',
                            teamOpen ? 'px-3 py-2.5' : 'justify-center py-1'
                          )}
                        >
                          <span className="mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-lg border bg-background">
                            <RoleIcon className="size-4" />
                          </span>
                          <span className={teamOpen ? 'min-w-0 flex-1' : 'sr-only'}>
                            <span className="block text-sm font-medium">
                              {item.name}
                              {item.memberKey === 'leader' && (
                                <span className="ml-2 text-xs font-normal text-muted-foreground">
                                  主对话
                                </span>
                              )}
                            </span>
                            <span className="mt-1 block text-xs text-muted-foreground">
                              {member?.configured
                                ? member.modelReady
                                  ? '已就绪'
                                  : '待配置模型'
                                : '待配置指令'}
                            </span>
                          </span>
                        </button>
                        {teamOpen && canConfigure && member && (
                          <MemberDeleteMenu
                            scope={scope}
                            member={member}
                            onConfigure={() => setEditing(member)}
                            onDeleted={() => {
                              if (activeKey === member.memberKey) setActiveKey('leader')
                              setViews((current) => {
                                const next = { ...current }
                                delete next[member.memberKey]
                                return next
                              })
                              if (editing?.memberKey === member.memberKey) setEditing(null)
                            }}
                          />
                        )}
                      </div>
                    )
                  })}
                </nav>
              </div>
            </div>
            <div
              className={cn(
                'operations-glass-panel pointer-events-auto hidden min-h-0 max-h-[45%] flex-col overflow-hidden rounded-2xl border shadow-sm transition-[width] duration-200 motion-reduce:transition-none md:flex',
                historyOpen ? 'w-64' : 'w-14'
              )}
            >
              <div
                className={cn(
                  'flex min-h-11 shrink-0 items-center gap-2 px-3',
                  !historyOpen ? 'hidden' : 'justify-between'
                )}
              >
                <span
                  className={cn(
                    'truncate text-xs font-medium text-muted-foreground',
                    !historyOpen && 'sr-only'
                  )}
                >
                  {role.name}的记录
                </span>
                <div className="flex items-center gap-1">
                  {historyOpen && (
                    <Button
                      size="icon"
                      variant="ghost"
                      className="size-8"
                      aria-label="新建对话"
                      disabled={!ready || create.isPending}
                      onClick={startConversation}
                    >
                      <Plus className="size-4" />
                    </Button>
                  )}
                </div>
              </div>
              <div
                className={cn('min-h-0 overflow-y-auto pb-2', historyOpen ? 'px-3' : 'px-2 pt-2')}
              >
                {renderHistory(!historyOpen)}
              </div>
            </div>
          </aside>
          <section
            className={cn(
              'flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden bg-background pl-[68px] transition-[padding] duration-200 motion-reduce:transition-none',
              !navigationRailCollapsed && 'md:pl-[268px]'
            )}
            aria-label={`${role.name}工作区`}
          >
            <div className="flex flex-wrap items-center justify-between gap-3 border-b px-5 py-3">
              <div className="flex items-center gap-3">
                <h2 className="text-base font-semibold">
                  {activeKey === 'leader' ? '组长主对话' : `与${role.name}单独对话`}
                </h2>
                <Badge variant="outline">
                  {ready ? '已就绪' : selected?.configured ? '待配置模型' : '待配置指令'}
                </Badge>
              </div>
              <div className="flex items-center gap-2">
                {ready && views[activeKey] && (
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={create.isPending}
                    onClick={startConversation}
                  >
                    <Plus className="mr-1.5 size-4" />
                    新对话
                  </Button>
                )}
              </div>
            </div>
            <details className="border-b px-5 py-2 text-sm md:hidden">
              <summary className="cursor-pointer text-muted-foreground">
                {role.name}的历史记录
              </summary>
              <div className="max-h-40 overflow-y-auto py-2">{renderHistory()}</div>
            </details>
            {(!ready || !views[activeKey]) && (
              <div className="flex min-h-0 flex-1 flex-col overflow-y-auto px-5 py-5 sm:px-8">
                <div className="flex flex-1 flex-col items-center justify-center py-3 text-center">
                  <div className="mb-4 flex size-12 items-center justify-center rounded-xl border bg-muted/40">
                    <Icon className="size-5" />
                  </div>
                  <p className="mb-2 text-xs tracking-wide text-muted-foreground">{role.hint}</p>
                  <h3 className="text-xl font-semibold">
                    {activeKey === 'leader'
                      ? ready
                        ? '和组长聊聊这个项目'
                        : '组长已就位，连接模型后开始对话'
                      : selected?.configured
                        ? ready
                          ? `开始与${role.name}对话`
                          : '选择模型，开始分析'
                        : `${role.name}，等待你的指令`}
                  </h3>
                  <p className="mt-3 max-w-xl text-sm leading-7 text-muted-foreground">
                    {role.description}
                  </p>
                  {activeKey === 'leader' && (
                    <p className="mt-2 max-w-xl text-xs leading-6 text-muted-foreground">
                      类目与竞品数据 → 市场分析员 · 主图 → 主图分析员 · 详情 → 详情分析员 ·
                      规格与价格 → SKU 分析员 · 用户反馈 → 评价分析员
                      <br />
                      尚未配置指令的成员会保持待配置状态。
                    </p>
                  )}
                  {!ready && (
                    <p className="mt-3 text-sm text-muted-foreground">
                      {!selected?.configured
                        ? '专属提示词尚未配置，填入后即可开始。'
                        : selected.reason || '请先选择站内已接入的模型。'}
                    </p>
                  )}
                  {ready ? (
                    <Button
                      className="mt-5"
                      disabled={create.isPending}
                      onClick={startConversation}
                    >
                      {create.isPending ? '正在准备对话…' : `开始与${role.name}对话`}
                    </Button>
                  ) : canConfigure && selected ? (
                    <Button className="mt-5" onClick={() => setEditing(selected)}>
                      <Settings2 className="mr-2 size-4" />
                      {activeKey === 'leader' ? '配置组长模型' : '配置这位分析员'}
                    </Button>
                  ) : (
                    <p className="mt-5 text-sm text-muted-foreground">
                      请联系管理员配置该分析员的指令与模型。
                    </p>
                  )}
                </div>
                {!ready && (
                  <div className="mt-5 w-full rounded-xl border bg-muted/20 p-4">
                    <p className="text-sm text-muted-foreground">
                      {activeKey === 'leader'
                        ? '向组长描述任务，或上传产品图片、详情页、规格和评价资料…'
                        : role.description}
                    </p>
                    <div className="mt-4 flex items-center justify-between gap-3">
                      <span className="text-xs text-muted-foreground">
                        配置完成后可上传资料、开始对话
                      </span>
                      <Button size="icon" disabled aria-label="发送分析（待配置）">
                        <ArrowUp className="size-4" />
                      </Button>
                    </div>
                  </div>
                )}
              </div>
            )}
            <div
              hidden={!ready || !views[activeKey]}
              className={cn(
                'min-h-0 flex-1 overflow-hidden',
                (!ready || !views[activeKey]) && 'hidden'
              )}
            >
              {members
                .filter(
                  (member) =>
                    member.configured && member.modelReady && views[member.memberKey]?.sessionID
                )
                .map((member) => {
                  const view = views[member.memberKey]!
                  return (
                    <div
                      key={member.memberKey}
                      hidden={member.memberKey !== activeKey}
                      className={cn('h-full min-h-0', member.memberKey !== activeKey && 'hidden')}
                    >
                      <Suspense fallback={<Skeleton className="h-full w-full" />}>
                        <NativeChat
                          key={`${scope.projectID}:${member.agentUUID}:${view.generation}`}
                          agentUUID={member.agentUUID}
                          mode="internal"
                          focusExpandableComposer
                          showUserMessageNavigator
                          initialSessionId={view.sessionID}
                          onSessionCreated={(sessionID) => {
                            setViews((current) => ({
                              ...current,
                              [member.memberKey]: { ...view, sessionID },
                            }))
                            refreshSessions(member.memberKey)
                          }}
                          onFirstReplyComplete={() => refreshSessions(member.memberKey)}
                        />
                      </Suspense>
                    </div>
                  )
                })}
            </div>
          </section>
        </div>
      )}
      {editing && (
        <MemberConfigSheet
          key={`${scope.projectID}:${editing.memberKey}`}
          scope={scope}
          member={editing}
          open
          onOpenChange={(open) => {
            if (!open) setEditing(null)
          }}
        />
      )}
      <MemberCreateSheet
        scope={scope}
        open={adding}
        onOpenChange={setAdding}
        onCreated={(member) => setActiveKey(member.memberKey)}
      />
      {sharing && (
        <ShareDialog
          scope={scope}
          target={{ scope: 'conversation', projectID: project.ID, ...sharing }}
          open
          onOpenChange={(open) => {
            if (!open) setSharing(null)
          }}
        />
      )}
    </div>
  )
}
