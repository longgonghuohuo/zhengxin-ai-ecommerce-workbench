/**
 * 对话中心 · 项目详情视图（类 Claude 项目页）
 * 在 hub 主区内：返回全部项目、项目内发起新对话、项目会话列表 + 右栏 Memory / Instructions / 关联知识库。
 * 不再跳转独立后台页；进入会话通过 onEnterSession 在 hub 内切到聊天视图。
 */
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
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
import { Skeleton } from '@/components/ui/skeleton'
import { DateDisplay } from '@/components/ui/date-display'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Archive,
  ArrowUp,
  BookOpen,
  Crown,
  Loader2,
  Lock,
  MessageSquare,
  MessageSquarePlus,
  MoreHorizontal,
  Pencil,
  Pin,
  Plus,
  Save,
  Sparkles,
  Trash2,
  UserPlus,
  Users,
} from 'lucide-react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { toast } from 'sonner'
import { LLMModelSelector } from '@/plugins/model-manager/components/llm-model-selector'
import { getAgentList, getDefaultAgent } from '../../api/agent'
import { createAgentSession, getAgentSessionBySessionID } from '../../api/session'
import { updateAgentSession } from '../../api/agent-session'
import { ModelEffortSelector } from '../model-effort-selector'
import type { ReasoningMode } from '../reasoning-mode-selector'
import { getAllModels } from '@/plugins/model-manager/api/model-new'
import { getDefaults } from '@/plugins/model-manager/api/default'
import {
  supportsClaudeEffort,
  supportsReasoningEffort,
} from '@/plugins/model-manager/types/llm-generation-config'
import { ExpertMultiSelect, ExpertAvatar, getCapabilityText } from './expert-multi-select'
import { stripProjectIcon } from './project-name'
import { KnowledgeBaseMultiSelect } from '../knowledge-base-multi-select'
import type {
  CreateProjectMemoryRequest,
  ProjectMemory,
  ProjectVisibilityScope,
} from '../../types'
import {
  createProjectMemory,
  rewriteProjectMemory,
  deleteProject,
  deleteProjectMemory,
  getProjectById,
  getProjectMemoryList,
  getProjectSessionList,
  updateProject,
  updateProjectMemory,
} from '../../api'

const VISIBILITY_OPTIONS: { value: ProjectVisibilityScope; label: string }[] = [
  { value: 'organization', label: '组织可见' },
  { value: 'private', label: '仅自己' },
]

// 各组件独立即时保存（类 Claude，无底部「保存修改」）：元信息→「编辑详情」Dialog；团队→「团队设定」Dialog；
// 项目指令→「项目指令」Dialog；记忆→「管理记忆」Dialog；关联知识库→改动即存。
interface MemoryForm {
  ID?: number
  title: string
  content: string
}

// 「编辑详情」Dialog 表单：项目元信息（名称/描述/可见范围）
interface ProjectDetailsForm {
  name: string
  description: string
  visibilityScope: ProjectVisibilityScope
}

// 「团队设定」Dialog 表单：组长（设定 + 模型）+ 组员（团队专家）
interface ProjectTeamForm {
  leaderSystemPrompt: string
  leaderLLMID: number
  memberAgentUUIDs: string[]
}

const emptyMemoryForm: MemoryForm = { title: '', content: '' }
const getErrorMessage = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

// 相对时间（对齐 Claude「Last updated X ago」）
const relativeTime = (iso?: string | null) => {
  if (!iso) return ''
  const t = new Date(iso).getTime()
  if (Number.isNaN(t)) return ''
  const min = Math.floor((Date.now() - t) / 60000)
  if (min < 1) return '刚刚'
  if (min < 60) return `${min} 分钟前`
  const hr = Math.floor(min / 60)
  if (hr < 24) return `${hr} 小时前`
  const day = Math.floor(hr / 24)
  if (day < 30) return `${day} 天前`
  const mon = Math.floor(day / 30)
  if (mon < 12) return `${mon} 个月前`
  return `${Math.floor(mon / 12)} 年前`
}

const buildTeamForm = (project: {
  leaderSystemPrompt?: string | null
  leaderLLMID?: number | null
  memberAgentUUIDs?: string[] | null
}): ProjectTeamForm => ({
  leaderSystemPrompt: project.leaderSystemPrompt || '',
  leaderLLMID: project.leaderLLMID || 0,
  memberAgentUUIDs: project.memberAgentUUIDs || [],
})

const buildDetailsForm = (project: {
  name?: string | null
  description?: string | null
  visibilityScope?: string | null
}): ProjectDetailsForm => ({
  name: project.name || '',
  description: project.description || '',
  visibilityScope: (project.visibilityScope as ProjectVisibilityScope) || 'organization',
})

export function ProjectDetailView({
  uuid,
  onBack,
  onEnterSession,
}: {
  uuid: string
  onBack: () => void
  onEnterSession: (sessionId: string, initialMessage?: string) => void
}) {
  const queryClient = useQueryClient()

  const [deleteProjectOpen, setDeleteProjectOpen] = useState(false)
  // 「编辑详情」Dialog（类 Claude：名称/描述/可见范围在弹窗里即时保存）
  const [detailsOpen, setDetailsOpen] = useState(false)
  const [detailsForm, setDetailsForm] = useState<ProjectDetailsForm>({
    name: '',
    description: '',
    visibilityScope: 'organization',
  })

  const [memorySheetOpen, setMemorySheetOpen] = useState(false)
  const [memoryForm, setMemoryForm] = useState<MemoryForm>(emptyMemoryForm)
  const [deleteMemoryTarget, setDeleteMemoryTarget] = useState<ProjectMemory | null>(null)
  // 记忆弹窗：默认渲染 Markdown 只读；铅笔切换手动编辑；底部一句话指令交给快速模型改写
  const [memoryEditing, setMemoryEditing] = useState(false)
  const [memoryInstruction, setMemoryInstruction] = useState('')

  // 「团队设定」Dialog（组长 + 组员，在弹窗里即时保存）
  const [teamOpen, setTeamOpen] = useState(false)
  const [teamForm, setTeamForm] = useState<ProjectTeamForm>({
    leaderSystemPrompt: '',
    leaderLLMID: 0,
    memberAgentUUIDs: [],
  })

  // 「项目指令」Dialog（类 Claude Instructions：折叠卡片 → 弹窗编辑，即时保存）
  const [instructionsOpen, setInstructionsOpen] = useState(false)
  const [instructionsDraft, setInstructionsDraft] = useState('')

  const [newChatText, setNewChatText] = useState<string>('')

  // 简介（对齐 Claude）：默认 2 行截断 + 「展开/收起」；仅当真的溢出时才显示切换
  const [descExpanded, setDescExpanded] = useState(false)
  const [descClamped, setDescClamped] = useState(false)
  const descRef = useRef<HTMLParagraphElement>(null)

  const projectQuery = useQuery({
    queryKey: ['agentProjectDetail', uuid],
    queryFn: () => getProjectById(uuid),
    enabled: !!uuid,
  })
  const project = projectQuery.data
  const projectID = project?.ID

  // 关联知识库当前值（直接取自项目实体，改动即时保存，无 sticky 草稿态）
  // 去重：project_knowledge 历史上可能有重复关联行，避免右栏出现重复的知识库 chip
  const kbIDs = useMemo(
    () => [...new Set((project?.kbs || []).map((kb) => kb.ID))],
    [project?.kbs]
  )

  // 切项目/简介变化时收起
  useEffect(() => {
    setDescExpanded(false)
  }, [project?.description])

  // 测量简介是否溢出 2 行（仅折叠态测；展开后保留 descClamped 以保留「收起」入口）
  useLayoutEffect(() => {
    const el = descRef.current
    if (el && !descExpanded) {
      setDescClamped(el.scrollHeight > el.clientHeight + 1)
    }
  }, [project?.description, descExpanded])

  const agentQuery = useQuery({
    queryKey: ['agentProjectAgentOptions'],
    queryFn: () => getAgentList({ page: 1, pageSize: 999 }),
    select: (data) => data.list || [],
  })

  // 通用助手：仅作为创建会话接口的 agentUUID 占位（v2 host=项目组长，按 project_id 解析）
  const defaultAgentQuery = useQuery({
    queryKey: ['defaultAgent'],
    queryFn: getDefaultAgent,
    staleTime: 1000 * 60 * 10,
    retry: false,
  })

  // 已保存的团队专家数（右栏「团队」摘要卡用，跟随项目实体）
  const memberCount = project?.memberAgentUUIDs?.length ?? 0

  // 摘要卡：已保存专家的头像栈（前几位）
  const summaryExperts = useMemo(() => {
    const map = new Map((agentQuery.data || []).map((a) => [a.uuid as string, a]))
    return (project?.memberAgentUUIDs || [])
      .map((u) => map.get(u))
      .filter((a): a is NonNullable<typeof a> => !!a)
  }, [agentQuery.data, project?.memberAgentUUIDs])

  // 「团队设定」Dialog 内的专家花名册（头像 + 名称 + 能力声明），跟随弹窗草稿 teamForm
  const teamExperts = useMemo(() => {
    const map = new Map((agentQuery.data || []).map((a) => [a.uuid as string, a]))
    return teamForm.memberAgentUUIDs
      .map((u) => map.get(u))
      .filter((a): a is NonNullable<typeof a> => !!a)
  }, [agentQuery.data, teamForm.memberAgentUUIDs])

  const memoryQuery = useQuery({
    queryKey: ['agentProjectMemoryList', projectID],
    queryFn: () => getProjectMemoryList({ projectID: projectID!, page: 1, pageSize: 100 }),
    enabled: !!projectID,
  })

  const sessionQuery = useQuery({
    queryKey: ['agentProjectSessionList', projectID],
    queryFn: () => getProjectSessionList({ projectID: projectID!, page: 1, pageSize: 100 }),
    enabled: !!projectID,
  })

  // 关联知识库：改动即时保存（无底部「保存修改」，后端按非 nil 字段部分更新，与其它 Dialog 互不干扰）
  const updateKbMutation = useMutation({
    mutationFn: (ids: number[]) => updateProject({ uuid, kbIDs: ids }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectDetail', uuid] })
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('关联知识库已更新')
    },
    onError: (e) => toast.error(getErrorMessage(e, '保存失败')),
  })

  // 「团队设定」即时保存（只动 组长设定 / 组长模型 / 团队专家）
  const updateTeamMutation = useMutation({
    mutationFn: () =>
      updateProject({
        uuid,
        leaderSystemPrompt: teamForm.leaderSystemPrompt.trim(),
        leaderLLMID: teamForm.leaderLLMID || undefined,
        memberAgentUUIDs: teamForm.memberAgentUUIDs,
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectDetail', uuid] })
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('团队已更新')
      setTeamOpen(false)
    },
    onError: (e) => toast.error(getErrorMessage(e, '保存失败')),
  })

  const openTeam = () => {
    if (project) setTeamForm(buildTeamForm(project))
    setTeamOpen(true)
  }

  // 「项目指令」即时保存（送空串可清空；类 Claude）
  const updateInstructionsMutation = useMutation({
    mutationFn: () => updateProject({ uuid, instructions: instructionsDraft.trim() }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectDetail', uuid] })
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('项目指令已保存')
      setInstructionsOpen(false)
    },
    onError: (e) => toast.error(getErrorMessage(e, '保存失败')),
  })

  const openInstructions = () => {
    setInstructionsDraft(project?.instructions || '')
    setInstructionsOpen(true)
  }

  // 「编辑详情」即时保存（只动名称/描述/可见范围）
  const updateDetailsMutation = useMutation({
    mutationFn: () =>
      updateProject({
        uuid,
        name: detailsForm.name.trim(),
        description: detailsForm.description.trim(),
        visibilityScope: detailsForm.visibilityScope,
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectDetail', uuid] })
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('项目详情已更新')
      setDetailsOpen(false)
    },
    onError: (e) => toast.error(getErrorMessage(e, '保存失败')),
  })

  const handleSaveDetails = () => {
    if (!detailsForm.name.trim()) {
      toast.error('请填写项目名称')
      return
    }
    updateDetailsMutation.mutate()
  }

  const openDetails = () => {
    if (project) setDetailsForm(buildDetailsForm(project))
    setDetailsOpen(true)
  }

  // 归档（类 Claude 的「⋯」菜单项）：status=2
  const archiveProjectMutation = useMutation({
    mutationFn: () => updateProject({ uuid, status: 2 }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('项目已归档')
      onBack()
    },
    onError: (e) => toast.error(getErrorMessage(e, '归档失败')),
  })

  // 置顶（类 Claude 标题旁的 📌）
  const togglePinMutation = useMutation({
    mutationFn: () => updateProject({ uuid, isPinned: !project?.isPinned }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectDetail', uuid] })
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
    },
    onError: (e) => toast.error(getErrorMessage(e, '操作失败')),
  })

  const deleteProjectMutation = useMutation({
    mutationFn: () => deleteProject(uuid),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectList'] })
      toast.success('项目已删除')
      onBack()
    },
    onError: (e) => toast.error(getErrorMessage(e, '删除失败')),
  })

  const createMemoryMutation = useMutation({
    mutationFn: (data: CreateProjectMemoryRequest) => createProjectMemory(data),
    onSuccess: async (mem) => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectMemoryList', projectID] })
      toast.success('记忆已保存')
      // 保存后停留在弹窗、切回只读预览（不关闭），同步新 ID
      setMemoryForm((p) => ({ ...p, ID: mem?.ID }))
      setMemoryEditing(false)
    },
    onError: (e) => toast.error(getErrorMessage(e, '保存记忆失败')),
  })

  const updateMemoryMutation = useMutation({
    mutationFn: (data: { ID: number; title?: string; content?: string }) => updateProjectMemory(data),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectMemoryList', projectID] })
      toast.success('记忆已更新')
      setMemoryEditing(false)
    },
    onError: (e) => toast.error(getErrorMessage(e, '更新记忆失败')),
  })

  // 一句话指令 → 快速模型改写记忆（对齐 Claude）。后端已落库为单文档，这里同步表单 + 刷新。
  const rewriteMemoryMutation = useMutation({
    mutationFn: (instruction: string) =>
      rewriteProjectMemory({ projectID: projectID!, instruction }),
    onSuccess: async (mem) => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectMemoryList', projectID] })
      setMemoryForm({ ID: mem?.ID, title: mem?.title || '', content: mem?.content || '' })
      setMemoryInstruction('')
      setMemoryEditing(false)
      toast.success('记忆已按指令更新')
    },
    onError: (e) => toast.error(getErrorMessage(e, 'AI 改写失败')),
  })

  const handleRewriteMemory = () => {
    const instruction = memoryInstruction.trim()
    if (!instruction || !projectID || rewriteMemoryMutation.isPending) return
    rewriteMemoryMutation.mutate(instruction)
  }

  const deleteMemoryMutation = useMutation({
    mutationFn: (id: number) => deleteProjectMemory(id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['agentProjectMemoryList', projectID] })
      toast.success('记忆已删除')
      setDeleteMemoryTarget(null)
    },
    onError: (e) => toast.error(getErrorMessage(e, '删除记忆失败')),
  })

  // 新对话的模型/思考力度选择（与普通聊天输入框同款选择器）
  const [newChatModelId, setNewChatModelId] = useState(0)
  const [newChatReasoning, setNewChatReasoning] = useState<ReasoningMode>('off')
  const reasoningTouchedRef = useRef(false)
  const { data: llmModels = [] } = useQuery({
    queryKey: ['all-models', 'llm'],
    queryFn: () => getAllModels('llm'),
    staleTime: 5 * 60_000,
  })
  const { data: mmDefaults } = useQuery({
    queryKey: ['model-defaults'],
    queryFn: getDefaults,
    staleTime: 5 * 60_000,
  })
  const defaultLlm = mmDefaults?.llm?.model ?? null
  const effectiveNewChatModel =
    newChatModelId > 0 ? (llmModels.find((m) => m.id === newChatModelId) ?? null) : defaultLlm
  const newChatClaudeEffort = supportsClaudeEffort(effectiveNewChatModel)
  const newChatOpenAIEffort = supportsReasoningEffort(effectiveNewChatModel)
  // 未手动选过档位时跟随模型体系给默认：Claude 默认「高」，其余「普通」
  useEffect(() => {
    if (reasoningTouchedRef.current) return
    setNewChatReasoning(newChatClaudeEffort ? 'high' : 'off')
  }, [newChatClaudeEffort])

  const newChatMutation = useMutation({
    // v2：host 固定为项目组长（后端按 session 的 project_id 解析），不再让用户选 agent。
    // 接口仍需 agentUUID，传默认 agent uuid 占位（没有则空字符串），关键是 projectID 必带。
    mutationFn: () =>
      createAgentSession({
        agentUUID: defaultAgentQuery.data?.uuid || '',
        projectID: projectID!,
      }),
    onSuccess: async (data) => {
      // 把选择带进新会话：模型存 session.llmID(聊天输入框会读)；
      // 思考力度写组长 agent 的本地记忆(与聊天输入框同一 localStorage 键)。均为尽力而为，不阻塞进会话。
      try {
        if (newChatModelId > 0) {
          await updateAgentSession({ sessionID: data.sessionID, llmID: newChatModelId })
        }
        if (reasoningTouchedRef.current) {
          const sess = await getAgentSessionBySessionID({ sessionID: data.sessionID })
          const hostUUID = sess?.agentUUID
          if (hostUUID) localStorage.setItem('agent-reasoning-mode:' + hostUUID, newChatReasoning)
        }
      } catch {
        /* 模型/档位落库失败不影响会话本身 */
      }
      queryClient.invalidateQueries({ queryKey: ['agentSessions'] })
      queryClient.invalidateQueries({ queryKey: ['agentProjectSessionList', projectID] })
      const firstMessage = newChatText.trim()
      setNewChatText('')
      onEnterSession(data.sessionID, firstMessage || undefined)
    },
    onError: (e) => toast.error(getErrorMessage(e, '创建会话失败')),
  })

  const handleStartNewChat = () => {
    // 没输入首条消息就不建会话（避免空会话进库并窜进列表）
    if (!newChatText.trim()) return
    if (!projectID || newChatMutation.isPending) return
    newChatMutation.mutate()
  }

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

  const memories = memoryQuery.data?.list || []
  // 记忆是单文档：只取一条（对齐 Claude；后端已保证每项目仅一条）
  const memory = memories[0]
  const sessions = sessionQuery.data?.list || []

  // 打开「管理记忆」弹窗（默认只读预览，类 Claude）
  const openMemory = () => {
    setMemoryForm({ ID: memory?.ID, title: memory?.title || '', content: memory?.content || '' })
    setMemoryInstruction('')
    setMemoryEditing(false)
    setMemorySheetOpen(true)
  }

  return (
    <div className="flex h-full justify-center overflow-hidden bg-background">
      {/* 主区 + 右栏：作为一个整体居中（对齐 Claude，避免右栏被甩到屏幕最右边） */}
      <div className="flex h-full w-full min-w-0 max-w-[1400px]">
        {/* 主区：整列固定高，顶部(标题/新对话/说明)固定，仅「项目对话」列表内部滚动 */}
        <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
          <div className="flex h-full w-full flex-col px-4 pt-6 pb-6">
          <div className="mb-6 flex items-start justify-between gap-4">
            <div className="flex min-w-0 items-center gap-3">
              <div className="min-w-0">
                {projectQuery.isLoading ? (
                  <div className="space-y-2 py-1">
                    <Skeleton className="h-7 w-48" />
                    <Skeleton className="h-4 w-72" />
                  </div>
                ) : (
                <h1 className="truncate text-2xl font-semibold tracking-tight">
                  {stripProjectIcon(project?.name) || '项目'}
                </h1>
                )}
                {project?.description && (
                  <>
                    <p
                      ref={descRef}
                      className={
                        descExpanded
                          ? 'mt-1 whitespace-pre-wrap text-sm leading-relaxed text-muted-foreground'
                          : 'mt-1 line-clamp-2 whitespace-pre-wrap text-sm leading-relaxed text-muted-foreground'
                      }
                    >
                      {project.description}
                    </p>
                    {(descClamped || descExpanded) && (
                      <button
                        type="button"
                        onClick={() => setDescExpanded((v) => !v)}
                        className="mt-1 text-sm text-muted-foreground underline-offset-2 transition-colors hover:text-foreground hover:underline"
                      >
                        {descExpanded ? '收起' : '展开'}
                      </button>
                    )}
                  </>
                )}
              </div>
            </div>
            <div className="flex shrink-0 items-center gap-1">
              <Button
                variant="ghost"
                size="icon"
                title={project?.isPinned ? '取消置顶' : '置顶项目'}
                className={
                  project?.isPinned
                    ? 'text-amber-500 hover:text-amber-600'
                    : 'text-muted-foreground hover:text-foreground'
                }
                disabled={togglePinMutation.isPending}
                onClick={() => togglePinMutation.mutate()}
              >
                <Pin className={project?.isPinned ? 'h-4 w-4 fill-current' : 'h-4 w-4'} />
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    title="更多"
                    className="text-muted-foreground hover:text-foreground"
                  >
                    <MoreHorizontal className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-44">
                  <DropdownMenuItem onClick={openDetails}>
                    <Pencil className="mr-2 h-4 w-4" />
                    编辑详情
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    onClick={() => archiveProjectMutation.mutate()}
                    disabled={archiveProjectMutation.isPending}
                  >
                    <Archive className="mr-2 h-4 w-4" />
                    归档
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    onClick={() => setDeleteProjectOpen(true)}
                    className="text-destructive focus:text-destructive"
                  >
                    <Trash2 className="mr-2 h-4 w-4" />
                    删除
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>

          {/* 在此项目开始新对话（类 Claude 的输入框：打字 + 回车直接建会话并发出首条） */}
          <div className="rounded-2xl border border-border/60 bg-card shadow-sm transition-colors focus-within:border-border hover:border-border">
            <Textarea
              value={newChatText}
              onChange={(e) => setNewChatText(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
                  e.preventDefault()
                  handleStartNewChat()
                }
              }}
              placeholder="在本项目里开始新对话…（Enter 发送，Shift+Enter 换行）"
              rows={2}
              className="max-h-[200px] resize-none overflow-y-auto border-0 bg-transparent px-4 pt-4 text-base shadow-none focus-visible:ring-0"
            />
            <div className="flex items-center gap-2 px-3 pb-3">
              <div className="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
                <Crown className="h-3.5 w-3.5 shrink-0 text-amber-500" />
                <span className="truncate">
                  由本项目组长接待
                  {memberCount > 0 && ` · ${memberCount} 位团队专家协作`}
                </span>
              </div>
              <div className="ml-auto flex items-center gap-1.5">
                <ModelEffortSelector
                  value={newChatModelId}
                  onChange={setNewChatModelId}
                  fallbackModel={defaultLlm}
                  reasoningMode={newChatReasoning}
                  onReasoningModeChange={(m) => {
                    reasoningTouchedRef.current = true
                    setNewChatReasoning(m)
                  }}
                  reasoningEffortSupported={newChatOpenAIEffort}
                  claudeEffortSupported={newChatClaudeEffort}
                />
              <Button
                size="icon"
                className="h-9 w-9 rounded-lg"
                title="开始新对话"
                disabled={!projectID || !newChatText.trim() || newChatMutation.isPending}
                onClick={handleStartNewChat}
              >
                {newChatMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <MessageSquarePlus className="h-4 w-4" />
                )}
              </Button>
              </div>
            </div>
          </div>
          <p className="mt-2 px-1 text-xs text-muted-foreground">
            新对话归属本项目，由项目组长接待并自动带上项目指令、记忆与关联知识库。
          </p>

          {/* 项目会话列表：标题固定，列表内部滚动 */}
          <div className="mt-8 flex min-h-0 flex-1 flex-col">
            <h2 className="mb-3 shrink-0 text-sm font-medium text-muted-foreground">
              项目对话（{sessions.length}）
            </h2>
            {sessionQuery.isLoading ? (
              <div className="space-y-2">
                {Array.from({ length: 3 }).map((_, i) => (
                  <Skeleton key={i} className="h-14 w-full rounded-lg" />
                ))}
              </div>
            ) : sessions.length === 0 ? (
              <div className="rounded-lg border border-dashed border-border/70 py-10 text-center text-sm text-muted-foreground">
                该项目下还没有对话
              </div>
            ) : (
              <div className="scrollbar-hover min-h-0 flex-1 divide-y divide-border/60 overflow-y-auto rounded-xl border border-border/60 pb-0">
                {sessions.map((item) => (
                  <button
                    key={item.sessionID || item.ID}
                    disabled={!item.sessionID}
                    onClick={() => item.sessionID && onEnterSession(item.sessionID)}
                    className="flex w-full items-center gap-3 px-4 py-3 text-left transition-colors hover:bg-muted/50"
                  >
                    <MessageSquare className="h-4 w-4 shrink-0 text-muted-foreground" />
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-sm font-medium">{item.title || '未命名会话'}</p>
                      <p className="flex items-center gap-1 truncate text-xs text-muted-foreground">
                        <Crown className="h-3 w-3 shrink-0 text-amber-500" />
                        项目组长接待
                      </p>
                    </div>
                    <span className="shrink-0 text-xs text-muted-foreground">
                      <DateDisplay date={item.UpdatedAt} />
                    </span>
                  </button>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>

      {/* 右栏：内联编辑（基本信息 / 编排团队 / 记忆 / 项目指令 / 关联知识库） */}
      <aside className="scrollbar-hover relative hidden w-[384px] shrink-0 flex-col overflow-y-auto bg-background lg:flex">
        {!project ? (
          <div className="space-y-3 p-4">
            <Skeleton className="h-40 w-full rounded-2xl" />
            <Skeleton className="h-24 w-full rounded-2xl" />
          </div>
        ) : (
          <>
            <div className="p-4">
              <div className="divide-y divide-border/60 overflow-hidden rounded-2xl border border-border/60 bg-card shadow-sm">
              {/* ① 团队：摘要卡（组长 + 专家头像栈），点「编辑」开「团队设定」Dialog 配置 */}
              <section className="p-4">
                <div className="mb-3 flex items-center justify-between">
                  <div className="flex items-center gap-1.5">
                    <Users className="h-4 w-4 shrink-0 text-muted-foreground" />
                    <h3 className="text-sm font-semibold">团队</h3>
                  </div>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-6 w-6"
                    title="团队设定"
                    onClick={openTeam}
                  >
                    <Pencil className="h-3.5 w-3.5" />
                  </Button>
                </div>
                <button
                  type="button"
                  onClick={openTeam}
                  className="block w-full space-y-2 text-left"
                >
                  {/* 组长行 */}
                  <div className="flex items-center gap-2.5 rounded-lg border border-border/60 bg-background px-2.5 py-2 transition-colors hover:bg-muted/40">
                    <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-amber-500/15 text-amber-600">
                      <Crown className="h-3.5 w-3.5" />
                    </span>
                    <div className="min-w-0 flex-1">
                      <p className="text-xs font-medium">组长</p>
                      <p className="truncate text-[11px] text-muted-foreground">
                        {project?.leaderSystemPrompt?.trim() ? '已自定义设定' : '默认设定'} · 理解任务、派活、汇总
                      </p>
                    </div>
                  </div>
                  {/* 专家行 */}
                  <div className="flex items-center gap-2.5 rounded-lg border border-border/60 bg-background px-2.5 py-2 transition-colors hover:bg-muted/40">
                    {summaryExperts.length === 0 ? (
                      <p className="text-[11px] text-muted-foreground">
                        暂无专家 · 组长独立完成（点此添加）
                      </p>
                    ) : (
                      <>
                        <div className="flex -space-x-1.5">
                          {summaryExperts.slice(0, 5).map((a) => (
                            <span key={a.uuid} className="rounded-full ring-2 ring-background">
                              <ExpertAvatar agent={a} size="xs" />
                            </span>
                          ))}
                        </div>
                        <p className="text-[11px] text-muted-foreground">{memberCount} 位团队专家</p>
                      </>
                    )}
                  </div>
                </button>
              </section>

              {/* ② 记忆：个人私有单文档（仅自己可见，不计入团队；类 Claude 的「Only you」Memory） */}
              <section className="p-4">
                <div className="mb-1 flex items-center justify-between">
                  <div className="flex min-w-0 items-center gap-1.5">
                    <Sparkles className="h-4 w-4 shrink-0 text-muted-foreground" />
                    <h3 className="text-sm font-semibold">记忆</h3>
                    <span className="ml-0.5 inline-flex items-center gap-1 rounded-full bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground">
                      <Lock className="h-2.5 w-2.5" />
                      仅自己
                    </span>
                  </div>
                  {memory && (
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-6 w-6 shrink-0"
                      title="管理记忆"
                      onClick={openMemory}
                    >
                      <Pencil className="h-3.5 w-3.5" />
                    </Button>
                  )}
                </div>
                {memoryQuery.isLoading ? (
                  <Skeleton className="h-16 w-full rounded-lg" />
                ) : !memory ? (
                  <button
                    onClick={openMemory}
                    className="flex w-full items-center gap-1.5 rounded-lg border border-dashed border-border/60 px-2.5 py-3 text-left text-xs text-muted-foreground transition-colors hover:text-foreground"
                  >
                    <Sparkles className="h-3 w-3 shrink-0" /> 对话几轮后会自动沉淀要点，或点此手动编写 / AI 改写
                  </button>
                ) : (
                  // 完整参考 Claude「Memory · Only you」：缩略正文(2 行) + 最后更新时间，点整块进弹窗看全文 / 编辑
                  <button
                    type="button"
                    onClick={openMemory}
                    title="点击查看 / 编辑"
                    className="block w-full text-left"
                  >
                    <p className="line-clamp-2 whitespace-pre-wrap text-xs leading-relaxed text-foreground">
                      {memory.content}
                    </p>
                    <p className="mt-1.5 text-[11px] text-muted-foreground">
                      最后更新于 {relativeTime(memory.CreatedAt)}
                    </p>
                  </button>
                )}
              </section>

              {/* ③ 项目指令：类 Claude Instructions——折叠卡片，点开弹窗编辑 */}
              <section className="p-4">
                <div className="mb-2 flex items-center justify-between">
                  <h3 className="text-sm font-semibold">项目指令</h3>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-6 w-6 shrink-0"
                    title="编辑项目指令"
                    onClick={openInstructions}
                  >
                    {project?.instructions?.trim() ? (
                      <Pencil className="h-3.5 w-3.5" />
                    ) : (
                      <Plus className="h-4 w-4" />
                    )}
                  </Button>
                </div>
                {project?.instructions?.trim() ? (
                  <button
                    type="button"
                    onClick={openInstructions}
                    title="点击编辑"
                    className="block w-full rounded-lg border border-border/60 bg-background p-2.5 text-left transition-colors hover:bg-muted/40"
                  >
                    <p className="line-clamp-4 whitespace-pre-wrap text-xs leading-relaxed text-foreground">
                      {project.instructions}
                    </p>
                  </button>
                ) : (
                  <button
                    type="button"
                    onClick={openInstructions}
                    className="flex w-full items-center gap-1.5 rounded-lg border border-dashed border-border/60 px-2.5 py-3 text-left text-xs text-muted-foreground transition-colors hover:text-foreground"
                  >
                    <Plus className="h-3.5 w-3.5 shrink-0" /> 添加指令以定制本项目的回复
                  </button>
                )}
              </section>

              {/* ④ 关联知识库：策展资料（区别于「记忆」），改动即时保存 */}
              <section className="p-4">
                <div className="mb-1 flex items-center gap-1.5">
                  <BookOpen className="h-4 w-4 text-muted-foreground" />
                  <h3 className="text-sm font-semibold">关联知识库</h3>
                </div>
                <p className="mb-2 text-[11px] leading-relaxed text-muted-foreground">
                  团队可检索的资料库——你策展的固定资料；与「记忆」（对话自动沉淀的要点）不同。
                </p>
                <KnowledgeBaseMultiSelect
                  value={kbIDs}
                  onChange={(ids) => updateKbMutation.mutate(ids)}
                  placeholder="选择关联知识库"
                />
              </section>
              </div>
            </div>
          </>
        )}
      </aside>
      </div>

      {/* 编辑详情 Dialog（类 Claude：名称 / 描述 / 可见范围，即时保存） */}
      <Dialog open={detailsOpen} onOpenChange={setDetailsOpen}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>编辑详情</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-1">
            <div className="space-y-1.5">
              <Label>
                项目名称 <span className="text-destructive">*</span>
              </Label>
              <Input
                value={detailsForm.name}
                onChange={(e) => setDetailsForm((p) => ({ ...p, name: e.target.value }))}
                placeholder="给项目起个名字"
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && !e.nativeEvent.isComposing) {
                    e.preventDefault()
                    handleSaveDetails()
                  }
                }}
              />
            </div>
            <div className="space-y-1.5">
              <Label>描述</Label>
              <Textarea
                value={detailsForm.description}
                onChange={(e) => setDetailsForm((p) => ({ ...p, description: e.target.value }))}
                placeholder="一句话说明这个项目是做什么的（可空）"
                className="max-h-[160px] min-h-[88px] resize-none overflow-y-auto"
              />
            </div>
            <div className="space-y-1.5">
              <Label>可见范围</Label>
              <Select
                value={detailsForm.visibilityScope}
                onValueChange={(v) =>
                  setDetailsForm((p) => ({ ...p, visibilityScope: v as ProjectVisibilityScope }))
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {VISIBILITY_OPTIONS.map((o) => (
                    <SelectItem key={o.value} value={o.value}>
                      {o.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <p className="text-xs leading-relaxed text-muted-foreground">
                决定谁能进入此项目及其全部对话与记忆。组织可见=同组织成员可见；仅自己=只有你。
              </p>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDetailsOpen(false)}>
              取消
            </Button>
            <Button onClick={handleSaveDetails} disabled={updateDetailsMutation.isPending}>
              {updateDetailsMutation.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              保存
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 团队设定 Dialog（组长 + 组员，居中弹窗，即时保存） */}
      <Dialog open={teamOpen} onOpenChange={setTeamOpen}>
        <DialogContent className="flex max-h-[85vh] flex-col gap-0 p-0 sm:max-w-3xl">
          <DialogHeader className="shrink-0 space-y-1 border-b px-6 py-4">
            <DialogTitle>团队设定</DialogTitle>
            <DialogDescription>
              组长理解任务、按能力把子任务派给专家、最后汇总（多 Agent 协作）。
            </DialogDescription>
          </DialogHeader>
          <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-4">
            {/* 组长 */}
            <div className="space-y-3 rounded-lg border border-border/60 bg-muted/30 p-3">
              <div className="flex items-center gap-1.5">
                <Crown className="h-3.5 w-3.5 shrink-0 text-amber-500" />
                <span className="text-sm font-semibold">组长</span>
                <span className="text-[11px] text-muted-foreground">· 带队 / 派活 / 汇总</span>
              </div>
              <div className="space-y-1.5">
                <Label className="text-xs">组长设定</Label>
                <Textarea
                  value={teamForm.leaderSystemPrompt}
                  onChange={(e) =>
                    setTeamForm((p) => ({ ...p, leaderSystemPrompt: e.target.value }))
                  }
                  placeholder="只写组长本人的角色与说话风格；编排纪律自动注入，留空用默认。给全项目定规矩请用「项目指令」。"
                  className="max-h-[200px] min-h-[104px] resize-none overflow-y-auto text-sm"
                />
              </div>
              <div className="space-y-1.5">
                <Label className="text-xs">组长模型</Label>
                <LLMModelSelector
                  value={teamForm.leaderLLMID}
                  onChange={(modelId) => setTeamForm((p) => ({ ...p, leaderLLMID: modelId }))}
                  className="h-8 w-full text-sm"
                  placeholder="使用默认模型"
                />
              </div>
            </div>

            {/* 组员（团队专家） */}
            <div className="space-y-1.5">
              <div className="flex items-center gap-1.5">
                <Users className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                <Label className="text-xs">团队专家（{teamExperts.length}）</Label>
              </div>
              <p className="text-[11px] leading-relaxed text-muted-foreground">
                组长按能力把任务派给这些专家；每位专家擅长什么见下方能力声明。
              </p>
              {teamExperts.length === 0 ? (
                <div className="rounded-lg border border-dashed border-border/60 px-2.5 py-3 text-[11px] leading-relaxed text-muted-foreground">
                  还没有专家，组长会独自完成。点「添加专家」按能力组建团队。
                </div>
              ) : (
                <div className="scrollbar-hover grid max-h-72 grid-cols-1 gap-2 overflow-y-auto pr-1 sm:grid-cols-2">
                  {teamExperts.map((a) => (
                    <div
                      key={a.uuid}
                      className="group relative flex items-center gap-2.5 rounded-lg border border-border/60 bg-card px-2.5 py-2 transition-colors hover:border-border hover:bg-muted/40"
                    >
                      <ExpertAvatar agent={a} size="xs" />
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-xs font-medium">{a.name || '未命名'}</p>
                        <p className="truncate text-[11px] text-muted-foreground">
                          {getCapabilityText(a)}
                        </p>
                      </div>
                      <button
                        type="button"
                        title="移除该专家"
                        onClick={() =>
                          setTeamForm((p) => ({
                            ...p,
                            memberAgentUUIDs: p.memberAgentUUIDs.filter((u) => u !== a.uuid),
                          }))
                        }
                        className="shrink-0 rounded p-1 text-muted-foreground opacity-0 transition hover:text-destructive group-hover:opacity-100"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  ))}
                </div>
              )}
              <ExpertMultiSelect
                options={agentQuery.data || []}
                value={teamForm.memberAgentUUIDs}
                onChange={(uuids) => setTeamForm((p) => ({ ...p, memberAgentUUIDs: uuids }))}
                trigger={
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    className="h-8 w-full justify-center gap-1.5 border-dashed text-xs text-muted-foreground"
                  >
                    <UserPlus className="h-3.5 w-3.5" /> 添加专家
                  </Button>
                }
              />
            </div>
          </div>
          <DialogFooter className="shrink-0 flex-row justify-end gap-2 border-t px-6 py-3">
            <Button variant="outline" onClick={() => setTeamOpen(false)}>
              取消
            </Button>
            <Button onClick={() => updateTeamMutation.mutate()} disabled={updateTeamMutation.isPending}>
              {updateTeamMutation.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              保存
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 项目指令 Dialog（类 Claude Instructions：弹窗编辑，即时保存；送空串可清空） */}
      <Dialog open={instructionsOpen} onOpenChange={setInstructionsOpen}>
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>项目指令</DialogTitle>
            <DialogDescription>
              项目通用指令，会拼进本项目每一次对话；写「这个项目怎么做事」，区别于只描述组长本人的「组长设定」。
            </DialogDescription>
          </DialogHeader>
          <Textarea
            value={instructionsDraft}
            onChange={(e) => setInstructionsDraft(e.target.value)}
            placeholder="添加指令以定制本项目的回复。例：统一的输出口吻、必须遵守的红线、固定的结尾格式。"
            className="max-h-[50vh] min-h-[220px] resize-none overflow-y-auto text-sm"
          />
          <DialogFooter>
            <Button variant="outline" onClick={() => setInstructionsOpen(false)}>
              取消
            </Button>
            <Button
              onClick={() => updateInstructionsMutation.mutate()}
              disabled={updateInstructionsMutation.isPending}
            >
              {updateInstructionsMutation.isPending && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              保存
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 管理记忆 Dialog（类 Claude：Markdown 只读预览 + 铅笔手动编辑 + 一句话指令交快速模型改写） */}
      <Dialog open={memorySheetOpen} onOpenChange={setMemorySheetOpen}>
        <DialogContent className="flex h-[80vh] max-h-[680px] flex-col gap-4 p-6 sm:max-w-[720px]">
          <DialogHeader className="space-y-1.5 text-left">
            <DialogTitle className="text-xl font-semibold tracking-tight">管理记忆</DialogTitle>
            <DialogDescription className="text-sm leading-relaxed">
              记忆会随你的对话自动沉淀；仅你自己可见、不计入团队，只带进你在本项目的每次对话。可手动编辑，或用一句话指令让 AI 帮你改。
            </DialogDescription>
          </DialogHeader>

          {/* 内容框：bordered rounded，Markdown 滚动 + 底部指令 pill / 保存条（对齐 Claude） */}
          <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border/70 bg-background">
            <div className="scrollbar-hover min-h-0 flex-1 overflow-y-auto px-5 py-4">
              {memoryEditing ? (
                <Textarea
                  value={memoryForm.content}
                  onChange={(e) => setMemoryForm((p) => ({ ...p, content: e.target.value }))}
                  placeholder="记忆文档（支持 Markdown；可手动编辑整篇）"
                  className="h-full min-h-[280px] resize-none border-0 p-0 font-mono text-sm leading-relaxed shadow-none focus-visible:ring-0"
                  autoFocus
                />
              ) : memoryForm.content.trim() ? (
                <div className="prose prose-sm max-w-none break-words dark:prose-invert">
                  <ReactMarkdown remarkPlugins={[remarkGfm]}>{memoryForm.content}</ReactMarkdown>
                </div>
              ) : (
                <div className="flex min-h-[220px] flex-col items-center justify-center gap-2 text-center text-sm text-muted-foreground">
                  <Sparkles className="h-6 w-6" />
                  还没有记忆。在下面用一句话告诉 AI 要记什么，或点铅笔自己写。
                </div>
              )}
            </div>

            {memoryEditing ? (
              <div className="flex items-center gap-2 border-t border-border/70 bg-muted/20 px-3 py-2">
                {memoryForm.ID && (
                  <Button
                    variant="ghost"
                    size="sm"
                    className="mr-auto text-muted-foreground hover:text-destructive"
                    onClick={() => {
                      setMemorySheetOpen(false)
                      if (memory) setDeleteMemoryTarget(memory)
                    }}
                  >
                    <Trash2 className="mr-1.5 h-4 w-4" /> 清空
                  </Button>
                )}
                <Button
                  variant="ghost"
                  size="sm"
                  className={memoryForm.ID ? '' : 'ml-auto'}
                  onClick={() => {
                    setMemoryForm({ ID: memory?.ID, title: memory?.title || '', content: memory?.content || '' })
                    setMemoryEditing(false)
                  }}
                >
                  取消
                </Button>
                <Button
                  size="sm"
                  onClick={handleSaveMemory}
                  disabled={createMemoryMutation.isPending || updateMemoryMutation.isPending}
                >
                  {createMemoryMutation.isPending || updateMemoryMutation.isPending ? (
                    <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />
                  ) : (
                    <Save className="mr-1.5 h-4 w-4" />
                  )}
                  保存
                </Button>
              </div>
            ) : (
              <div className="flex items-center gap-2 border-t border-border/70 bg-muted/10 p-2.5">
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  title="手动编辑"
                  className="h-9 w-9 shrink-0 rounded-full border border-border/70 bg-background text-muted-foreground shadow-sm hover:text-foreground"
                  onClick={() => setMemoryEditing(true)}
                >
                  <Pencil className="h-4 w-4" />
                </Button>
                <div className="flex flex-1 items-center gap-2 rounded-full border border-border/70 bg-background px-4 py-1 shadow-sm transition-colors focus-within:border-foreground/40">
                  <Input
                    value={memoryInstruction}
                    onChange={(e) => setMemoryInstruction(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' && !e.nativeEvent.isComposing) {
                        e.preventDefault()
                        handleRewriteMemory()
                      }
                    }}
                    placeholder="用一句话让 AI 改记忆，例：删掉关于猫的部分"
                    className="h-7 border-0 bg-transparent px-0 text-sm shadow-none focus-visible:ring-0"
                    disabled={rewriteMemoryMutation.isPending}
                  />
                  <Button
                    size="icon"
                    title="让 AI 按指令改写"
                    className="h-7 w-7 shrink-0 rounded-full"
                    disabled={!memoryInstruction.trim() || rewriteMemoryMutation.isPending}
                    onClick={handleRewriteMemory}
                  >
                    {rewriteMemoryMutation.isPending ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <ArrowUp className="h-4 w-4" />
                    )}
                  </Button>
                </div>
              </div>
            )}
          </div>
        </DialogContent>
      </Dialog>

      {/* 删除记忆确认 */}
      <AlertDialog
        open={!!deleteMemoryTarget}
        onOpenChange={(open) => !open && setDeleteMemoryTarget(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除记忆</AlertDialogTitle>
            <AlertDialogDescription>确认删除该条记忆？该操作不可撤销。</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteMemoryMutation.isPending}
              onClick={() => deleteMemoryTarget && deleteMemoryMutation.mutate(deleteMemoryTarget.ID)}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* 删除项目确认 */}
      <AlertDialog open={deleteProjectOpen} onOpenChange={setDeleteProjectOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除项目</AlertDialogTitle>
            <AlertDialogDescription>
              确认删除项目「{project?.name}」？该操作不可撤销，记忆将一并删除。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteProjectMutation.isPending}
              onClick={() => deleteProjectMutation.mutate()}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
