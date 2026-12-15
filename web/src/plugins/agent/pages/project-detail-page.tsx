import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import { MultiSelect } from '@/components/ui/multi-select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { Skeleton } from '@/components/ui/skeleton'
import { DateDisplay } from '@/components/ui/date-display'
import { ArrowLeft, Loader2, MessageSquarePlus, Plus, Save, Sparkles, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { LLMModelSelector } from '@/plugins/model-manager/components/llm-model-selector'
import { getAgentList } from '../api/agent'
import { createAgentSession } from '../api/session'
import { KnowledgeBaseMultiSelect } from '../components/knowledge-base-multi-select'
import { BotChannelPanel } from '../components/agent-bot-channel-panel'
import type {
  CreateProjectMemoryRequest,
  ProjectMemory,
  ProjectVisibilityScope,
} from '../types'
import {
  createProjectMemory,
  deleteProjectMemory,
  getProjectById,
  getProjectMemoryList,
  getProjectSessionList,
  updateProject,
  updateProjectMemory,
} from '../api'

const VISIBILITY_OPTIONS: { value: ProjectVisibilityScope; label: string }[] = [
  { value: 'organization', label: '组织可见' },
  { value: 'private', label: '仅自己' },
]

interface ProjectInfoForm {
  name: string
  icon: string
  description: string
  instructions: string
  visibilityScope: ProjectVisibilityScope
  kbIDs: number[]
  leaderSystemPrompt: string
  leaderLLMID: number
  memberAgentUUIDs: string[]
}

interface MemoryForm {
  ID?: number
  title: string
  content: string
}

const emptyMemoryForm: MemoryForm = { title: '', content: '' }

const getErrorMessage = (error: unknown, fallback: string) =>
  error instanceof Error ? error.message : fallback

export default function ProjectDetailPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [searchParams] = useSearchParams()
  const uuid = searchParams.get('uuid') || ''

  // 基本信息表单
  const [infoForm, setInfoForm] = useState<ProjectInfoForm | null>(null)

  // 项目记忆
  const [memoryPage, setMemoryPage] = useState(1)
  const [memoryPageSize, setMemoryPageSize] = useState(30)
  const [memorySheetOpen, setMemorySheetOpen] = useState(false)
  const [memoryForm, setMemoryForm] = useState<MemoryForm>(emptyMemoryForm)
  const [deleteMemoryTarget, setDeleteMemoryTarget] = useState<ProjectMemory | null>(null)

  // 会话
  const [sessionPage, setSessionPage] = useState(1)
  const [sessionPageSize, setSessionPageSize] = useState(30)
  const [newChatAgentUUID, setNewChatAgentUUID] = useState<string>('')

  const projectQuery = useQuery({
    queryKey: ['agentProjectDetail', uuid],
    queryFn: () => getProjectById(uuid),
    enabled: !!uuid,
  })

  const project = projectQuery.data
  const projectID = project?.ID

  useEffect(() => {
    if (project) {
      setInfoForm({
        name: project.name || '',
        icon: project.icon || '',
        description: project.description || '',
        instructions: project.instructions || '',
        visibilityScope: (project.visibilityScope as ProjectVisibilityScope) || 'organization',
        kbIDs: (project.kbs || []).map((kb) => kb.ID),
        leaderSystemPrompt: project.leaderSystemPrompt || '',
        leaderLLMID: project.leaderLLMID || 0,
        memberAgentUUIDs: project.memberAgentUUIDs || [],
      })
    }
  }, [project])

  const agentQuery = useQuery({
    queryKey: ['agentProjectAgentOptions'],
    queryFn: () => getAgentList({ page: 1, pageSize: 999 }),
    select: (data) => data.list || [],
  })

  const agentMap = new Map(
    (agentQuery.data || []).map((agent) => [agent.uuid || '', agent])
  )

  // 群成员可选项：排除没有 uuid 的无意义项；MultiSelect 用 string 值（agent uuid）
  const agentMemberOptions = (agentQuery.data || [])
    .filter((agent) => !!agent.uuid)
    .map((agent) => ({
      label: `${agent.avatar || '🤖'} ${agent.name || '未命名 Agent'}`,
      value: agent.uuid as string,
    }))

  const memoryQuery = useQuery({
    queryKey: ['agentProjectMemoryList', projectID, memoryPage, memoryPageSize],
    queryFn: () =>
      getProjectMemoryList({ projectID: projectID!, page: memoryPage, pageSize: memoryPageSize }),
    enabled: !!projectID,
  })

  const sessionQuery = useQuery({
    queryKey: ['agentProjectSessionList', projectID, sessionPage, sessionPageSize],
    queryFn: () =>
      getProjectSessionList({ projectID: projectID!, page: sessionPage, pageSize: sessionPageSize }),
    enabled: !!projectID,
  })

  const updateProjectMutation = useMutation({
    mutationFn: () =>
      updateProject({
        uuid,
        name: infoForm?.name.trim(),
        icon: infoForm?.icon.trim() || undefined,
        description: infoForm?.description.trim() || undefined,
        instructions: infoForm?.instructions.trim() || undefined,
        visibilityScope: infoForm?.visibilityScope,
        kbIDs: infoForm?.kbIDs || [],
        leaderSystemPrompt: infoForm?.leaderSystemPrompt.trim() || undefined,
        leaderLLMID: infoForm?.leaderLLMID || undefined,
        memberAgentUUIDs: infoForm?.memberAgentUUIDs || [],
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectDetail', uuid] })
      toast.success('项目已保存')
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '保存失败'))
    },
  })

  const createMemoryMutation = useMutation({
    mutationFn: (data: CreateProjectMemoryRequest) => createProjectMemory(data),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectMemoryList', projectID] })
      toast.success('记忆已添加')
      setMemorySheetOpen(false)
      setMemoryForm(emptyMemoryForm)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '添加记忆失败'))
    },
  })

  const updateMemoryMutation = useMutation({
    mutationFn: (data: { ID: number; title?: string; content?: string }) =>
      updateProjectMemory(data),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectMemoryList', projectID] })
      toast.success('记忆已更新')
      setMemorySheetOpen(false)
      setMemoryForm(emptyMemoryForm)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '更新记忆失败'))
    },
  })

  const deleteMemoryMutation = useMutation({
    mutationFn: (id: number) => deleteProjectMemory(id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectMemoryList', projectID] })
      toast.success('记忆已删除')
      setDeleteMemoryTarget(null)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '删除记忆失败'))
    },
  })

  const newChatMutation = useMutation({
    mutationFn: () =>
      createAgentSession({ agentUUID: newChatAgentUUID, projectID: projectID! }),
    onSuccess: (data) => {
      navigate(`/agent/chat?sessionId=${data.sessionID}`)
    },
    onError: (error: unknown) => {
      toast.error(getErrorMessage(error, '创建会话失败'))
    },
  })

  const handleSaveMemory = () => {
    if (!memoryForm.content.trim()) {
      toast.error('请填写记忆内容')
      return
    }
    if (memoryForm.ID) {
      updateMemoryMutation.mutate({
        ID: memoryForm.ID,
        title: memoryForm.title.trim() || undefined,
        content: memoryForm.content.trim(),
      })
    } else {
      createMemoryMutation.mutate({
        projectID: projectID!,
        title: memoryForm.title.trim() || undefined,
        content: memoryForm.content.trim(),
      })
    }
  }

  const memoryTotal = memoryQuery.data?.total || 0
  const sessionTotal = sessionQuery.data?.total || 0

  if (!uuid) {
    return (
      <div className="p-6 text-center text-muted-foreground">缺少项目参数</div>
    )
  }

  return (
    <div className="flex h-[calc(100dvh-80px)] flex-col gap-6 overflow-hidden md:h-[calc(100dvh-112px)]">
      <PageHeader
        className="shrink-0"
        title={
          projectQuery.isLoading
            ? '加载中…'
            : `${project?.icon || '📁'} ${project?.name || '项目详情'}`
        }
        description={project?.description || '项目指令、关联知识库、项目记忆与会话'}
      >
        <Button variant="outline" onClick={() => navigate('/agent/projects')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          返回项目列表
        </Button>
      </PageHeader>

      <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
        <Tabs defaultValue="info" className="flex min-h-0 flex-1 flex-col gap-4">
          <TabsList className="shrink-0 self-start">
            <TabsTrigger value="info">基本信息与项目指令</TabsTrigger>
            <TabsTrigger value="memory">项目记忆</TabsTrigger>
            <TabsTrigger value="session">会话列表</TabsTrigger>
            <TabsTrigger value="feishu">机器人</TabsTrigger>
          </TabsList>

          {/* 基本信息与项目指令 */}
          <TabsContent value="info" className="mt-0 min-h-0 flex-1 overflow-hidden">
            <Card className="flex h-full flex-col overflow-hidden">
              <CardContent className="min-h-0 flex-1 space-y-5 overflow-y-auto p-6">
                {!infoForm ? (
                  <Skeleton className="h-64 w-full" />
                ) : (
                  <>
                    <div className="space-y-2">
                      <Label>
                        项目名称 <span className="text-destructive">*</span>
                      </Label>
                      <Input
                        value={infoForm.name}
                        onChange={(event) =>
                          setInfoForm((prev) => prev && { ...prev, name: event.target.value })
                        }
                      />
                    </div>

                    <div className="space-y-2">
                      <Label>描述</Label>
                      <Textarea
                        value={infoForm.description}
                        onChange={(event) =>
                          setInfoForm((prev) => prev && { ...prev, description: event.target.value })
                        }
                        rows={2}
                      />
                    </div>

                    <div className="space-y-2">
                      <Label>项目指令</Label>
                      <Textarea
                        value={infoForm.instructions}
                        onChange={(event) =>
                          setInfoForm(
                            (prev) => prev && { ...prev, instructions: event.target.value }
                          )
                        }
                        placeholder="项目级 system prompt，将拼入该项目下所有会话"
                        rows={8}
                      />
                    </div>

                    <div className="grid gap-5 md:grid-cols-2">
                      <div className="space-y-2">
                        <Label>可见范围</Label>
                        <Select
                          value={infoForm.visibilityScope}
                          onValueChange={(value) =>
                            setInfoForm(
                              (prev) =>
                                prev && {
                                  ...prev,
                                  visibilityScope: value as ProjectVisibilityScope,
                                }
                            )
                          }
                        >
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            {VISIBILITY_OPTIONS.map((option) => (
                              <SelectItem key={option.value} value={option.value}>
                                {option.label}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </div>

                      <div className="space-y-2">
                        <Label>关联知识库</Label>
                        <KnowledgeBaseMultiSelect
                          value={infoForm.kbIDs}
                          onChange={(ids) =>
                            setInfoForm((prev) => prev && { ...prev, kbIDs: ids })
                          }
                          placeholder="选择关联知识库"
                        />
                      </div>
                    </div>

                    {/* 项目组长：编排单元的主持人（提示词 + 模型） */}
                    <div className="space-y-4 rounded-lg border border-border/60 bg-muted/20 p-4">
                      <div>
                        <Label className="text-sm font-semibold">项目组长</Label>
                        <p className="mt-1 text-xs text-muted-foreground">
                          组长负责理解任务、按能力把子任务派给团队专家、最后汇总。
                        </p>
                      </div>
                      <div className="space-y-2">
                        <Label>组长提示词</Label>
                        <Textarea
                          value={infoForm.leaderSystemPrompt}
                          onChange={(event) =>
                            setInfoForm(
                              (prev) =>
                                prev && { ...prev, leaderSystemPrompt: event.target.value }
                            )
                          }
                          placeholder="组长负责理解任务、按能力把子任务派给团队专家、最后汇总；编排纪律系统会自动注入，这里只写组长的角色/风格。留空用默认"
                          rows={6}
                        />
                      </div>
                      <div className="space-y-2">
                        <Label>组长模型</Label>
                        <LLMModelSelector
                          value={infoForm.leaderLLMID}
                          onChange={(modelId) =>
                            setInfoForm((prev) => prev && { ...prev, leaderLLMID: modelId })
                          }
                          className="h-9 w-full text-sm"
                          placeholder="使用默认模型"
                        />
                      </div>
                    </div>

                    {/* 团队专家：组长按能力把子任务派给这些专家 */}
                    <div className="space-y-2">
                      <Label>团队专家</Label>
                      <MultiSelect
                        options={agentMemberOptions}
                        value={infoForm.memberAgentUUIDs}
                        onValueChange={(value) =>
                          setInfoForm(
                            (prev) =>
                              prev && { ...prev, memberAgentUUIDs: value.map((v) => String(v)) }
                          )
                        }
                        placeholder={
                          agentQuery.isLoading ? '加载 Agent 中…' : '选择团队专家（其它 Agent）'
                        }
                      />
                      <p className="text-xs text-muted-foreground">
                        组长会按能力把子任务派给这些团队专家，最后汇总它们的结果（多 Agent 协作）。
                      </p>
                    </div>

                    <div className="flex justify-end">
                      <Button
                        onClick={() => {
                          if (!infoForm.name.trim()) {
                            toast.error('请填写项目名称')
                            return
                          }
                          updateProjectMutation.mutate()
                        }}
                        disabled={updateProjectMutation.isPending}
                      >
                        {updateProjectMutation.isPending ? (
                          <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                        ) : (
                          <Save className="mr-2 h-4 w-4" />
                        )}
                        保存
                      </Button>
                    </div>
                  </>
                )}
              </CardContent>
            </Card>
          </TabsContent>

          {/* 项目记忆 */}
          <TabsContent value="memory" className="mt-0 min-h-0 flex-1 overflow-hidden">
            <Card className="flex h-full flex-col gap-0 overflow-hidden py-0">
              <CardHeader className="shrink-0 flex flex-row items-center justify-between space-y-0 border-b py-4">
                <CardTitle className="text-base">项目记忆（共 {memoryTotal} 条）</CardTitle>
                <Button
                  size="sm"
                  onClick={() => {
                    setMemoryForm(emptyMemoryForm)
                    setMemorySheetOpen(true)
                  }}
                >
                  <Plus className="mr-2 h-4 w-4" />
                  新增记忆
                </Button>
              </CardHeader>
              <CardContent className="flex min-h-0 flex-1 flex-col gap-4 overflow-hidden p-4 sm:p-6">
                <div className="flex shrink-0 items-start gap-2 rounded-lg border border-border/60 bg-muted/20 px-3 py-2 text-xs text-muted-foreground">
                  <Sparkles className="mt-0.5 h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                  <span>
                    项目记忆会随项目指令一并拼入该项目下会话的上下文。对话中模型会自动沉淀关键信息（标记为
                    <Badge variant="secondary" className="mx-1 align-middle">自动沉淀</Badge>
                    ），你也可以手动新增、编辑或删除。
                  </span>
                </div>
                <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border/70">
                  <div className="flex-1 overflow-auto">
                  <Table>
                    <TableHeader className="sticky top-0 z-10 bg-background [&_th]:bg-background">
                      <TableRow className="bg-muted/20 hover:bg-muted/20">
                        <TableHead className="min-w-[160px]">标题</TableHead>
                        <TableHead className="min-w-[280px]">内容</TableHead>
                        <TableHead className="whitespace-nowrap">来源</TableHead>
                        <TableHead className="whitespace-nowrap">创建时间</TableHead>
                        <TableHead className="text-right">操作</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {memoryQuery.isLoading &&
                        Array.from({ length: 3 }).map((_, index) => (
                          <TableRow key={`mem-skeleton-${index}`}>
                            <TableCell colSpan={5} className="py-4">
                              <Skeleton className="h-6 w-full" />
                            </TableCell>
                          </TableRow>
                        ))}
                      {(memoryQuery.data?.list || []).map((item) => (
                        <TableRow key={item.ID}>
                          <TableCell className="font-medium align-top">{item.title || '—'}</TableCell>
                          <TableCell className="max-w-[420px] align-top text-muted-foreground">
                            <div className="line-clamp-2 whitespace-normal break-words leading-6">
                              {item.content}
                            </div>
                          </TableCell>
                          <TableCell className="align-top">
                            <Badge variant={item.source === 'auto' ? 'secondary' : 'outline'}>
                              {item.source === 'auto' ? '自动沉淀' : '手动'}
                            </Badge>
                          </TableCell>
                          <TableCell className="align-top text-muted-foreground">
                            <DateDisplay date={item.CreatedAt} />
                          </TableCell>
                          <TableCell className="text-right">
                            <div className="flex justify-end gap-1">
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => {
                                  setMemoryForm({
                                    ID: item.ID,
                                    title: item.title || '',
                                    content: item.content,
                                  })
                                  setMemorySheetOpen(true)
                                }}
                              >
                                编辑
                              </Button>
                              <Button
                                variant="ghost"
                                size="icon"
                                className="text-muted-foreground hover:text-destructive"
                                onClick={() => setDeleteMemoryTarget(item)}
                              >
                                <Trash2 className="h-4 w-4" />
                              </Button>
                            </div>
                          </TableCell>
                        </TableRow>
                      ))}
                      {!memoryQuery.isLoading && (memoryQuery.data?.list || []).length === 0 && (
                        <TableRow>
                          <TableCell colSpan={5} className="py-10 text-center text-muted-foreground">
                            暂无项目记忆
                          </TableCell>
                        </TableRow>
                      )}
                    </TableBody>
                  </Table>
                  </div>
                </div>
                {memoryTotal > 0 && (
                  <div className="shrink-0">
                    <CustomPagination
                      current={memoryPage}
                      pageSize={memoryPageSize}
                      total={memoryTotal}
                      onChange={(nextPage, nextSize) => {
                        setMemoryPage(nextPage)
                        if (nextSize !== memoryPageSize) {
                          setMemoryPageSize(nextSize)
                        }
                      }}
                    />
                  </div>
                )}
              </CardContent>
            </Card>
          </TabsContent>

          {/* 会话列表 */}
          <TabsContent value="session" className="mt-0 min-h-0 flex-1 overflow-hidden">
            <Card className="flex h-full flex-col gap-0 overflow-hidden py-0">
              <CardHeader className="shrink-0 flex flex-col gap-3 border-b py-4 sm:flex-row sm:items-center sm:justify-between space-y-0">
                <CardTitle className="text-base">项目会话（共 {sessionTotal} 条）</CardTitle>
                <div className="flex items-center gap-2">
                  <Select value={newChatAgentUUID} onValueChange={setNewChatAgentUUID}>
                    <SelectTrigger className="w-[200px]">
                      <SelectValue placeholder="选择 Agent" />
                    </SelectTrigger>
                    <SelectContent>
                      {(agentQuery.data || []).map((agent) => (
                        <SelectItem key={agent.uuid || ''} value={agent.uuid || ''}>
                          {agent.avatar || '🤖'} {agent.name || '未命名 Agent'}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <Button
                    size="sm"
                    disabled={!newChatAgentUUID || !projectID || newChatMutation.isPending}
                    onClick={() => newChatMutation.mutate()}
                  >
                    <MessageSquarePlus className="mr-2 h-4 w-4" />
                    在此项目新建对话
                  </Button>
                </div>
              </CardHeader>
              <CardContent className="flex min-h-0 flex-1 flex-col gap-4 overflow-hidden p-4 sm:p-6">
                <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border/70">
                  <div className="flex-1 overflow-auto">
                  <Table>
                    <TableHeader className="sticky top-0 z-10 bg-background [&_th]:bg-background">
                      <TableRow className="bg-muted/20 hover:bg-muted/20">
                        <TableHead className="min-w-[240px]">会话标题</TableHead>
                        <TableHead className="min-w-[160px]">Agent</TableHead>
                        <TableHead className="whitespace-nowrap">更新时间</TableHead>
                        <TableHead className="text-right">操作</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {sessionQuery.isLoading &&
                        Array.from({ length: 3 }).map((_, index) => (
                          <TableRow key={`sess-skeleton-${index}`}>
                            <TableCell colSpan={4} className="py-4">
                              <Skeleton className="h-6 w-full" />
                            </TableCell>
                          </TableRow>
                        ))}
                      {(sessionQuery.data?.list || []).map((item) => {
                        const sessionAgent = item.agentUUID ? agentMap.get(item.agentUUID) : undefined
                        return (
                        <TableRow key={item.sessionID || item.ID}>
                          <TableCell className="font-medium">
                            {item.title || '未命名会话'}
                          </TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2 text-sm">
                              <span>{sessionAgent?.avatar || item.agent?.avatar || '🤖'}</span>
                              <span className="truncate">
                                {sessionAgent?.name || item.agent?.name || '—'}
                              </span>
                            </div>
                          </TableCell>
                          <TableCell className="text-muted-foreground">
                            <DateDisplay date={item.UpdatedAt} />
                          </TableCell>
                          <TableCell className="text-right">
                            <Button
                              variant="ghost"
                              size="sm"
                              disabled={!item.sessionID}
                              onClick={() =>
                                item.sessionID &&
                                navigate(`/agent/chat?sessionId=${item.sessionID}`)
                              }
                            >
                              进入对话
                            </Button>
                          </TableCell>
                        </TableRow>
                        )
                      })}
                      {!sessionQuery.isLoading && (sessionQuery.data?.list || []).length === 0 && (
                        <TableRow>
                          <TableCell colSpan={4} className="py-10 text-center text-muted-foreground">
                            该项目下暂无会话
                          </TableCell>
                        </TableRow>
                      )}
                    </TableBody>
                  </Table>
                  </div>
                </div>
                {sessionTotal > 0 && (
                  <div className="shrink-0">
                    <CustomPagination
                      current={sessionPage}
                      pageSize={sessionPageSize}
                      total={sessionTotal}
                      onChange={(nextPage, nextSize) => {
                        setSessionPage(nextPage)
                        if (nextSize !== sessionPageSize) {
                          setSessionPageSize(nextSize)
                        }
                      }}
                    />
                  </div>
                )}
              </CardContent>
            </Card>
          </TabsContent>

          {/* 机器人（当前支持飞书，未来可接企业微信等） */}
          <TabsContent value="feishu" className="mt-0 min-h-0 flex-1 overflow-hidden">
            <Card className="flex h-full flex-col overflow-hidden">
              {uuid ? (
                <BotChannelPanel targetType="project" targetUUID={uuid} />
              ) : (
                <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
                  项目无效
                </div>
              )}
            </Card>
          </TabsContent>
        </Tabs>
      </div>

      {/* 记忆 新增/编辑 Sheet */}
      <Sheet open={memorySheetOpen} onOpenChange={setMemorySheetOpen}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[520px]">
          <SheetHeader className="shrink-0 space-y-1 border-b px-6 py-4 pr-12">
            <SheetTitle>{memoryForm.ID ? '编辑项目记忆' : '新增项目记忆'}</SheetTitle>
            <SheetDescription>记忆会随项目指令一并拼入该项目下会话的上下文</SheetDescription>
          </SheetHeader>
          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-4">
            <div className="space-y-2">
              <Label>标题</Label>
              <Input
                value={memoryForm.title}
                onChange={(event) =>
                  setMemoryForm((prev) => ({ ...prev, title: event.target.value }))
                }
                placeholder="记忆标题（可选）"
              />
            </div>
            <div className="space-y-2">
              <Label>
                内容 <span className="text-destructive">*</span>
              </Label>
              <Textarea
                value={memoryForm.content}
                onChange={(event) =>
                  setMemoryForm((prev) => ({ ...prev, content: event.target.value }))
                }
                placeholder="请输入记忆内容"
                rows={8}
              />
            </div>
          </div>
          <SheetFooter className="shrink-0 flex-row justify-end gap-2 border-t px-6 py-3">
            <Button variant="outline" onClick={() => setMemorySheetOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleSaveMemory}
              disabled={createMemoryMutation.isPending || updateMemoryMutation.isPending}
            >
              {createMemoryMutation.isPending || updateMemoryMutation.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              保存
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>

      {/* 删除记忆确认 */}
      <AlertDialog
        open={!!deleteMemoryTarget}
        onOpenChange={(open) => !open && setDeleteMemoryTarget(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除项目记忆</AlertDialogTitle>
            <AlertDialogDescription>
              确认删除该条记忆？该操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteMemoryMutation.isPending}
              onClick={() => {
                if (deleteMemoryTarget) {
                  deleteMemoryMutation.mutate(deleteMemoryTarget.ID)
                }
              }}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
