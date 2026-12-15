import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import {
  FilePenLine,
  MessageSquareText,
  Plus,
  RefreshCw,
  ShieldCheck,
  Sparkles,
  Users,
} from 'lucide-react'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { StandaloneChatPage } from '@/plugins/agent/pages'
import { useAuthStore } from '@/store/auth.store'
import {
  CreateWorkspaceAgentDialog,
  DeletionReviewDialog,
  ProfileAccessDialog,
  PromptVersionsSheet,
  VersionFeedbackSheet,
} from '../components'
import {
  useAnnotationSessionContext,
  useSessionVisibility,
  useWorkspaceAgents,
  useWorkspaceSessions,
} from '../hooks'

const CHAT_SHELL = 'h-[calc(100dvh-80px)] w-full md:h-[calc(100dvh-112px)]'

export const AnnotationAgentChatPage = () => {
  const user = useAuthStore((state) => state.user)
  const orgID = user?.org_id ?? 0
  const [searchParams, setSearchParams] = useSearchParams()
  const agentsQuery = useWorkspaceAgents()
  const agents = useMemo(() => agentsQuery.data ?? [], [agentsQuery.data])
  const requestedProfileID = Number(searchParams.get('profileID')) || undefined
  const [selectedProfileID, setSelectedProfileID] = useState<number>()
  const [createOpen, setCreateOpen] = useState(false)
  const [accessOpen, setAccessOpen] = useState(false)
  const [promptOpen, setPromptOpen] = useState(false)
  const [feedbackOpen, setFeedbackOpen] = useState(false)
  const [reviewOpen, setReviewOpen] = useState(false)

  useEffect(() => {
    if (agents.length === 0) {
      setSelectedProfileID(undefined)
      return
    }
    setSelectedProfileID((current) =>
      current && agents.some((agent) => agent.profileID === current)
        ? current
        : requestedProfileID && agents.some((agent) => agent.profileID === requestedProfileID)
          ? requestedProfileID
          : agents[0].profileID
    )
  }, [agents, requestedProfileID])

  const selectedAgent = agents.find((agent) => agent.profileID === selectedProfileID)
  const sessionsQuery = useWorkspaceSessions(selectedAgent?.profileID)
  const sessionMetaByID = useMemo(
    () =>
      Object.fromEntries(
        (sessionsQuery.data ?? []).map((session) => [
          session.sessionID,
          {
            badge: `v${session.versionNo}`,
            meta: session.visibilityScope === 'agent_members' ? '成员可见' : undefined,
          },
        ])
      ),
    [sessionsQuery.data]
  )
  const currentSessionID = searchParams.get('sessionId') ?? undefined
  const sessionContextQuery = useAnnotationSessionContext(
    currentSessionID ?? '',
    Boolean(currentSessionID)
  )
  const visibilityMutation = useSessionVisibility(currentSessionID)

  const chooseAgent = (profileID: number) => {
    setSelectedProfileID(profileID)
    setSearchParams({ profileID: String(profileID) }, { replace: true })
  }

  if (agentsQuery.isLoading) {
    return (
      <div className={`${CHAT_SHELL} flex overflow-hidden rounded-2xl border bg-background`}>
        <div className="flex flex-1 flex-col">
          <Skeleton className="h-16 w-full rounded-none" />
          <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
            正在打开批注式智能体工作台…
          </div>
        </div>
      </div>
    )
  }

  if (agentsQuery.isError) {
    return (
      <div className={`${CHAT_SHELL} flex items-center justify-center`}>
        <Alert className="max-w-xl">
          <RefreshCw className="h-4 w-4" />
          <AlertTitle>智能体列表读取失败</AlertTitle>
          <AlertDescription className="space-y-3">
            <p>请检查网络后重试。</p>
            <Button variant="outline" size="sm" onClick={() => agentsQuery.refetch()}>
              重新读取
            </Button>
          </AlertDescription>
        </Alert>
      </div>
    )
  }

  return (
    <div
      className={`${CHAT_SHELL} flex min-h-0 overflow-hidden rounded-2xl border bg-background shadow-sm`}
    >
      <main className="flex min-w-0 flex-1 flex-col">
        <header className="flex min-h-16 shrink-0 items-center gap-3 border-b bg-background/95 px-3 backdrop-blur sm:px-4">
          {selectedAgent ? (
            <>
              <div className="flex min-w-0 flex-1 items-center gap-2">
                <Select
                  value={String(selectedAgent.profileID)}
                  onValueChange={(value) => chooseAgent(Number(value))}
                >
                  <SelectTrigger className="w-[180px] sm:w-[240px]" aria-label="选择智能体">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {agents.map((agent) => (
                      <SelectItem key={agent.profileID} value={String(agent.profileID)}>
                        <span className="truncate">{agent.name}</span>
                        <span className="text-xs text-muted-foreground">
                          v{agent.stableVersionNo || '—'}
                        </span>
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setCreateOpen(true)}
                  aria-label="创建智能体"
                >
                  <Plus className="h-4 w-4" />
                  <span className="hidden sm:inline">创建</span>
                </Button>
                {selectedAgent.canManage && (
                  <Button variant="ghost" size="sm" onClick={() => setPromptOpen(true)}>
                    <FilePenLine className="mr-1.5 h-4 w-4" />
                    <span className="hidden xl:inline">编辑提示词</span>
                  </Button>
                )}
              </div>
              <div className="flex shrink-0 items-center gap-1.5 sm:gap-2">
                <Button variant="ghost" size="sm" onClick={() => setFeedbackOpen(true)}>
                  <MessageSquareText className="mr-1.5 h-4 w-4" />
                  <span className="hidden xl:inline">同版本反馈</span>
                </Button>
                {selectedAgent.canManage && (
                  <Button variant="outline" size="sm" onClick={() => setAccessOpen(true)}>
                    <Users className="mr-1.5 h-4 w-4" />
                    <span className="hidden sm:inline">权限管理</span>
                  </Button>
                )}
                {user?.authorityId === 888 && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => setReviewOpen(true)}
                    aria-label="删除审核"
                  >
                    <ShieldCheck className="h-4 w-4" />
                    <span className="hidden 2xl:inline">删除审核</span>
                  </Button>
                )}
                <Select
                  value={sessionContextQuery.data?.visibilityScope ?? 'private'}
                  onValueChange={(value) =>
                    visibilityMutation.mutate(value as 'private' | 'agent_members')
                  }
                  disabled={
                    !currentSessionID ||
                    !sessionContextQuery.data?.canEditVisibility ||
                    visibilityMutation.isPending
                  }
                >
                  <SelectTrigger className="w-[118px] sm:w-[146px]" aria-label="对话可见范围">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="private">仅自己可见</SelectItem>
                    <SelectItem value="agent_members">智能体成员可见</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </>
          ) : (
            <Button variant="outline" size="sm" onClick={() => setCreateOpen(true)}>
              <Plus className="h-4 w-4" />
              创建智能体
            </Button>
          )}
        </header>

        <div className="min-h-0 flex-1">
          {selectedAgent ? (
            <StandaloneChatPage
              key={selectedAgent.managedAgentUUID}
              mode="internal"
              fixedAgentUUID={selectedAgent.managedAgentUUID}
              embedded
              sidebarWidth="15.5rem"
              sessionMetaByID={sessionMetaByID}
              disableSessionShare
              conversationSidebarTitle="对话"
              hideWelcomeHeader
              placeholderOverride="和这个智能体开始对话…"
            />
          ) : (
            <div className="flex h-full items-center justify-center p-6">
              <div className="max-w-md text-center">
                <div className="mx-auto mb-5 flex size-16 items-center justify-center rounded-2xl bg-primary/10 text-primary">
                  <Sparkles className="size-7" />
                </div>
                <h2 className="text-xl font-semibold">创建第一个批注式智能体</h2>
                <p className="mt-2 text-sm leading-6 text-muted-foreground">
                  每个人都可以创建。员工只在使用它时自愿批注 AI
                  回复，这些真实反馈再用来人工优化提示词。
                </p>
                <Button className="mt-5" onClick={() => setCreateOpen(true)}>
                  <Plus className="mr-2 h-4 w-4" />
                  创建智能体
                </Button>
              </div>
            </div>
          )}
        </div>
      </main>

      <CreateWorkspaceAgentDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        orgID={orgID}
        onCreated={chooseAgent}
      />
      <ProfileAccessDialog
        agent={selectedAgent}
        open={accessOpen}
        onOpenChange={setAccessOpen}
        orgID={orgID}
        currentUserID={user?.ID}
      />
      <PromptVersionsSheet
        agent={selectedAgent}
        open={promptOpen}
        onOpenChange={setPromptOpen}
        orgID={orgID}
      />
      <VersionFeedbackSheet
        agent={selectedAgent}
        versionID={
          sessionContextQuery.data?.versionID ?? selectedAgent?.stableVersionID ?? undefined
        }
        versionNo={sessionContextQuery.data?.versionNo ?? selectedAgent?.stableVersionNo}
        open={feedbackOpen}
        onOpenChange={setFeedbackOpen}
      />
      <DeletionReviewDialog open={reviewOpen} onOpenChange={setReviewOpen} />
    </div>
  )
}

export default AnnotationAgentChatPage
