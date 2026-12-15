/**
 * Agent 编辑页面 (Dify 风格三栏布局)
 * 左侧: Agent 信息 + 导航
 * 中间: 配置区域
 * 右侧: 调试与预览
 */
import React, { useEffect, useState } from 'react'
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm, FormProvider, Controller, type FieldErrors } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import * as z from 'zod'
import { toast } from 'sonner'
import {
  Building2,
  ChevronDown,
  Globe,
  Landmark,
  Loader2,
  Lock,
  Save,
  SlidersHorizontal,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { AgentEditSidebar, type NavItem } from '../components/agent-edit-sidebar'
import { AgentEditConfigPanel } from '../components/agent-edit-config-panel'
import { AgentPreviewPanel } from '../components/agent-preview-panel'
import { AgentApiAccess } from '../components/agent-api-access'
import { AgentShareManager } from '../components/agent-share-manager'
import { AgentShareRecords } from '../components/agent-share-records'
import { AgentConversationAudit } from '../components/agent-conversation-audit'
import { BotChannelPanel } from '../components/agent-bot-channel-panel'
import { AgentSettingsDialog } from '../components/agent-settings-dialog'
import { AgentVisibilityDialog } from '../components/agent-visibility-dialog'
import {
  SHARE_TIER_META,
  resolveShareTier,
  type AgentShareConfig,
} from '../utils/agent-visibility'
import type { AvatarData } from '../components/avatar-picker'
import {
  getAgentById,
  updateAgent,
  createAgent,
  getAllAgentSkills,
  getAllAgentTags,
  getAgentCategoryList,
  type Agent,
  type CreateAgentRequest,
} from '../api'
import type { AgentSkill } from '../types'
import { getAllModels } from '@/plugins/model-manager/api'
import type { AllModelInfo } from '@/plugins/model-manager/types'
import { LLMGenerationConfigPanel, ProviderAvatar } from '@/plugins/model-manager'
import { getMcpServerList } from '@/plugins/agent/api'
import type { McpServer } from '@/plugins/agent/mcp/types'
import type { AgentTag } from '../types'
import { useAuthStore } from '@/store/auth.store'
import { canManageAgentCategories } from '../utils/agent-category-permission'
import { firstErrorField, flattenFieldErrors } from '../utils/form-errors'
import { toOptionalModelID } from '../utils/model-id'

// 表单验证 schema
const agentFormSchema = z.object({
  name: z.string().min(1, '名称不能为空'),
  avatar: z.string().min(1, '请设置头像'),
  systemPrompt: z.string().optional(),
  capability: z.string().optional(),
  openingRemark: z.string().optional(),
  inputGuide: z.string().optional(),
  description: z.string().optional(),
  variables: z
    .array(
      z.object({
        key: z.string(),
        label: z.string(),
        type: z.enum(['text', 'paragraph', 'select', 'number']),
        required: z.boolean().optional(),
        options: z.array(z.string()).optional(),
        default: z.string().optional(),
        maxLength: z.number().optional(),
      })
    )
    .optional(),
  skills: z.array(z.string()).optional(),
  llmID: z.string().min(1, '请选择对话模型'),
  imageGenLLMID: z.string().optional(),
  kbs: z.array(z.coerce.number()).optional(),
  workflowIDs: z.array(z.coerce.number()).optional(),
  mcpServers: z.array(z.coerce.number()).optional(),
  tags: z.array(z.coerce.number()).optional(),
  categoryID: z.coerce.number().default(0),
  displayOrder: z.coerce.number().default(0),
  featured: z.boolean().default(false),
  showInWorkbench: z.boolean().default(true),
  modelConfig: z
    .object({
      temperature: z.number().min(0).max(2).optional(),
      topP: z.number().min(0).max(1).optional(),
      maxCompletionTokens: z.number().int().positive().optional(),
      thinkingType: z.enum(['enabled', 'disabled', 'auto']).optional(),
      reasoningEffort: z.enum(['minimal', 'low', 'medium', 'high', 'xhigh', 'max']).optional(),
    })
    .optional(),
  status: z.coerce.number().default(1),
  isPublic: z.boolean().default(false),
  visibilityScope: z.enum(['private', 'organization', 'platform']).default('organization'),
  enableUI: z.boolean().default(false),
  enableSandbox: z.boolean().default(false),
  enableBrowser: z.boolean().default(false),
})

type AgentFormData = z.infer<typeof agentFormSchema>

export function AgentEditNew() {
  const [searchParams] = useSearchParams()
  const uuid = searchParams.get('id')
  const navigate = useNavigate()
  const location = useLocation()
  const queryClient = useQueryClient()
  const isCreateMode = !uuid
  const authorityID = useAuthStore((state) => state.user?.authorityId)
  const canManageCategories = canManageAgentCategories(authorityID)
  const isSuperAdmin = authorityID === 888

  const [activeNav, setActiveNav] = useState<NavItem>('edit')
  const [settingsDialogOpen, setSettingsDialogOpen] = useState(false)
  const [modelPopoverOpen, setModelPopoverOpen] = useState(false)
  const [visibilityDialogOpen, setVisibilityDialogOpen] = useState(false)
  const [visibilityDialogVariant, setVisibilityDialogVariant] = useState<'post-create' | 'manage'>('manage')

  // 获取 Agent 数据
  const {
    data: agentData,
    isLoading: isLoadingAgent,
    error: agentError,
  } = useQuery<Agent, Error>({
    queryKey: ['agent', uuid],
    queryFn: () => getAgentById(uuid as string),
    enabled: !!uuid,
  })

  // 获取 LLM 列表
  const { data: llmListData, isLoading: isLoadingLLMs } = useQuery({
    queryKey: ['llms', 'all'],
    queryFn: () => getAllModels('llm'),
    select: (data): AllModelInfo[] => (Array.isArray(data) ? data : []),
  })

  // 获取图像生成模型列表
  const { data: imageGenLLMListData, isLoading: isLoadingImageGenLLMs } = useQuery({
    queryKey: ['imageGenLLMs', 'all'],
    queryFn: () => getAllModels('image'),
    select: (data): AllModelInfo[] => (Array.isArray(data) ? data : []),
  })

  // 获取 MCP 服务器列表
  const { data: mcpServerListData, isLoading: isLoadingMcpServers } = useQuery({
    queryKey: ['mcpServers', 'all'],
    queryFn: () => getMcpServerList({ page: 1, pageSize: 999 }),
    select: (data): McpServer[] => (data && Array.isArray(data.list) ? data.list : []),
  })

  // 获取标签列表
  const { data: tagListData, isLoading: isLoadingTags } = useQuery({
    queryKey: ['agentTags', 'all'],
    queryFn: getAllAgentTags,
    select: (data): AgentTag[] => (Array.isArray(data) ? data : []),
  })

  const { data: categoryListData, isLoading: isLoadingCategories } = useQuery({
    queryKey: ['agentCategories', 'all'],
    queryFn: () => getAgentCategoryList(true),
    enabled: canManageCategories,
  })

  // 获取 Skills 列表：走可见性过滤后的数据源(本组织团队共享 + 自己的私有)，与对话中心一致
  const { data: skillListData, isLoading: isLoadingSkills } = useQuery<AgentSkill[]>({
    queryKey: ['agentSkillCatalog', 'all'],
    queryFn: getAllAgentSkills,
    select: (data) => (Array.isArray(data) ? data : []),
  })

  // 表单设置
  const form = useForm<AgentFormData>({
    resolver: zodResolver(agentFormSchema),
    defaultValues: {
      name: '',
      avatar: '🤖',
      systemPrompt: '',
      capability: '',
      openingRemark: '',
      inputGuide: '',
      description: '',
      variables: [],
      skills: [],
      llmID: '',
      imageGenLLMID: 'none',
      kbs: [],
      workflowIDs: [],
      mcpServers: [],
      tags: [],
      categoryID: 0,
      displayOrder: 0,
      featured: false,
      showInWorkbench: true,
      modelConfig: {},
      status: 1,
      isPublic: false,
      visibilityScope: 'organization',
      enableUI: false,
      enableSandbox: false,
      enableBrowser: false,
    },
  })

  const {
    handleSubmit,
    setValue,
    watch,
    reset,
    control,
    formState: { isDirty },
  } = form

  // 监听表单值
  const currentName = watch('name')
  const currentAvatar = watch('avatar')
  const currentLLMID = watch('llmID')
  const currentModelConfig = watch('modelConfig') || {}
  const currentIsPublic = watch('isPublic')
  const currentVisibilityScope = watch('visibilityScope')

  // 初始化表单数据
  useEffect(() => {
    if (agentData && !isCreateMode) {
      const kbIds = agentData.kbs
        ?.filter((kb) => kb?.ID != null)
        .map((kb) => Number(kb.ID))
        .filter((id) => !isNaN(id)) || []

      const mcpServerIds = agentData.mcpServers
        ?.filter((mcp) => mcp?.ID != null)
        .map((mcp) => Number(mcp.ID))
        .filter((id) => !isNaN(id)) || []

      const tagIds = agentData.tags
        ?.filter((tag) => tag?.ID != null)
        .map((tag) => Number(tag.ID))
        .filter((id) => !isNaN(id)) || []

      const skillNames = (agentData.skillNames || [])
        .filter((name): name is string => typeof name === 'string')
        .map((name) => name.trim())
        .filter((name) => name.length > 0)

      reset({
        name: agentData.name || '',
        avatar: agentData.avatar || '🤖',
        systemPrompt: agentData.systemPrompt || '',
        capability: agentData.capability || '',
        openingRemark: agentData.openingRemark || '',
        inputGuide: agentData.inputGuide || '',
        description: agentData.description || '',
        variables: agentData.variables || [],
        skills: skillNames,
        llmID: agentData.llmID ? String(agentData.llmID) : '',
        imageGenLLMID: agentData.imageGenLLMID ? String(agentData.imageGenLLMID) : 'none',
        kbs: kbIds,
        workflowIDs: agentData.workflowIDs || [],
        mcpServers: mcpServerIds,
        tags: tagIds,
        categoryID: agentData.categoryID ?? 0,
        displayOrder: agentData.displayOrder ?? 0,
        featured: agentData.featured ?? false,
        showInWorkbench: agentData.showInWorkbench ?? true,
        modelConfig: agentData.modelConfig || {},
        status: agentData.status ?? 1,
        isPublic: agentData.isPublic ?? false,
        visibilityScope: agentData.visibilityScope ?? 'organization',
        enableUI: agentData.enableUI ?? false,
        enableSandbox: agentData.enableSandbox ?? false,
        enableBrowser: agentData.enableBrowser ?? false,
      })
    }
  }, [agentData, reset, isCreateMode])

  // 创建成功跳转到编辑态后，自动弹一次分享设置；弹出即清掉路由 state，防刷新复弹
  useEffect(() => {
    const justCreated = (location.state as { justCreated?: boolean } | null)?.justCreated
    if (!isCreateMode && justCreated) {
      setVisibilityDialogVariant('post-create')
      setVisibilityDialogOpen(true)
      navigate(`${location.pathname}${location.search}`, { replace: true, state: null })
    }
  }, [isCreateMode, location.state, location.pathname, location.search, navigate])

  // 创建 Agent mutation
  const createAgentMutation = useMutation({
    mutationFn: createAgent,
    onSuccess: (data) => {
      toast.success('Agent 创建成功!')
      queryClient.invalidateQueries({ queryKey: ['agents'] })
      if (data.uuid) {
        navigate(`/agent/edit?id=${data.uuid}`, { replace: true, state: { justCreated: true } })
      }
    },
    onError: (error: Error) => {
      toast.error(error?.message || '创建失败')
    },
  })

  // 更新 Agent mutation
  const updateAgentMutation = useMutation({
    mutationFn: updateAgent,
    onSuccess: () => {
      toast.success('Agent 更新成功!')
      queryClient.invalidateQueries({ queryKey: ['agent', uuid] })
      queryClient.invalidateQueries({ queryKey: ['agents'] })
    },
    onError: (error: Error) => {
      toast.error(error?.message || '更新失败')
    },
  })

  // 处理头像变更
  const handleAvatarChange = (avatar: AvatarData) => {
    setValue('avatar', avatar.value, { shouldDirty: true })
  }

  // 处理名称变更
  const handleNameChange = (name: string) => {
    setValue('name', name, { shouldDirty: true })
  }

  // 处理设置保存
  const handleSettingsSave = (data: {
    avatar: string
    name: string
    description: string
    capability: string
    openingRemark: string
    inputGuide: string
    isPublic: boolean
    tags: number[]
    visibilityScope: 'private' | 'organization' | 'platform'
    categoryID: number
    displayOrder: number
    featured: boolean
    showInWorkbench: boolean
  }) => {
    // 更新本地表单状态
    setValue('avatar', data.avatar, { shouldDirty: true })
    setValue('name', data.name, { shouldDirty: true })
    setValue('description', data.description, { shouldDirty: true })
    setValue('capability', data.capability, { shouldDirty: true })
    setValue('openingRemark', data.openingRemark, { shouldDirty: true })
    setValue('inputGuide', data.inputGuide, { shouldDirty: true })
    setValue('isPublic', data.isPublic, { shouldDirty: true })
    setValue('tags', data.tags, { shouldDirty: true })
    setValue('visibilityScope', data.visibilityScope, { shouldDirty: true })
    setValue('categoryID', data.categoryID, { shouldDirty: true })
    setValue('displayOrder', data.displayOrder, { shouldDirty: true })
    setValue('featured', data.featured, { shouldDirty: true })
    setValue('showInWorkbench', data.showInWorkbench, { shouldDirty: true })

    // 编辑模式下直接调用 API 保存
    if (!isCreateMode && uuid) {
      const currentFormData = form.getValues()
      const payload = {
        uuid: uuid,
        name: data.name,
        description: data.description,
        avatar: data.avatar,
        // ?? 而非 ||：空串要原样发给后端（空串=清空，null=不更新），否则清空永远存不上。
        // systemPrompt 当初漏改，导致「把提示词整段删空再保存」刷新后原样回来
        systemPrompt: currentFormData.systemPrompt ?? null,
        capability: data.capability ?? null,
        openingRemark: data.openingRemark ?? null,
        inputGuide: data.inputGuide ?? null,
        variables: currentFormData.variables || [],
        skillNames: currentFormData.skills || [],
        workflowIDs: currentFormData.workflowIDs || [],
        llmID: toOptionalModelID(currentFormData.llmID),
        imageGenLLMID:
          currentFormData.imageGenLLMID && currentFormData.imageGenLLMID !== 'none'
            ? Number(currentFormData.imageGenLLMID)
            : undefined,
        kbIDs: currentFormData.kbs || [],
        mcpServerIDs: currentFormData.mcpServers || [],
        tagIDs: data.tags || [],
        modelConfig: currentFormData.modelConfig || {},
        status: currentFormData.status,
        isPublic: data.isPublic,
        // scope 未变化不发：后端对 platform 不豁免「未变化」校验，恒发会让非超管在
        // 平台公用 Agent 上开关公开访问被整体拒绝（分享弹窗同一根因，一并收口）
        visibilityScope:
          (agentData?.visibilityScope ?? 'organization') !== data.visibilityScope
            ? data.visibilityScope
            : undefined,
        categoryID: data.categoryID,
        displayOrder: data.displayOrder,
        featured: data.featured,
        showInWorkbench: data.showInWorkbench,
        enableUI: currentFormData.enableUI,
        enableSandbox: currentFormData.enableSandbox,
        enableBrowser: currentFormData.enableBrowser,
      }
      updateAgentMutation.mutate(payload)
    }
  }

  // 分享设置快捷保存。三个关键点（对抗审查修正）：
  // 1. 相等比对用服务端真值 agentData 而非 form——form 会被失败的保存污染，导致重试被静默吞掉
  // 2. scope 未变化就不发该字段——后端对 platform 值不豁免「未变化」校验，恒发会让非超管
  //    在平台公用 Agent 上连开个链接都被「仅超级管理员可设平台公用」拒绝
  // 3. setValue 挪到 onSuccess——失败时表单和头部档位徽标不能先于服务端变脸
  const handleVisibilityConfirm = async (config: AgentShareConfig) => {
    if (isCreateMode || !uuid || !agentData) return
    const serverScope = agentData.visibilityScope ?? 'organization'
    const serverIsPublic = agentData.isPublic ?? false
    if (serverScope === config.visibilityScope && serverIsPublic === config.isPublic) {
      setVisibilityDialogOpen(false)
      return
    }
    // 快捷保存绕过了 handleSubmit 的 zod 校验，这里自己拦名称。
    // 不拦 llmID：改「谁可以访问」与对话模型无关，历史上没配模型的 Agent
    // 不该因此连可见性都改不了；llmID 已改为空值不发，不会被写成 0。
    const valid = await form.trigger(['name'])
    if (!valid) {
      toast.error('请先完善名称，再调整分享设置')
      return
    }
    const currentFormData = form.getValues()
    const scopeChanged = serverScope !== config.visibilityScope
    const payload = {
      uuid: uuid,
      name: currentFormData.name,
      description: currentFormData.description || '',
      avatar: currentFormData.avatar,
      // ?? 而非 ||：空串要原样发给后端（空串=清空，null=不更新），否则清空永远存不上。
      // systemPrompt 当初漏改，导致「把提示词整段删空再保存」刷新后原样回来
      systemPrompt: currentFormData.systemPrompt ?? null,
      capability: currentFormData.capability ?? null,
      openingRemark: currentFormData.openingRemark ?? null,
      inputGuide: currentFormData.inputGuide ?? null,
      variables: currentFormData.variables || [],
      skillNames: currentFormData.skills || [],
      workflowIDs: currentFormData.workflowIDs || [],
      llmID: toOptionalModelID(currentFormData.llmID),
      imageGenLLMID:
        currentFormData.imageGenLLMID && currentFormData.imageGenLLMID !== 'none'
          ? Number(currentFormData.imageGenLLMID)
          : undefined,
      kbIDs: currentFormData.kbs || [],
      mcpServerIDs: currentFormData.mcpServers || [],
      tagIDs: currentFormData.tags || [],
      modelConfig: currentFormData.modelConfig || {},
      status: currentFormData.status,
      isPublic: config.isPublic,
      visibilityScope: scopeChanged ? config.visibilityScope : undefined,
      categoryID: currentFormData.categoryID,
      displayOrder: currentFormData.displayOrder,
      featured: currentFormData.featured,
      showInWorkbench: currentFormData.showInWorkbench,
      enableUI: currentFormData.enableUI,
      enableSandbox: currentFormData.enableSandbox,
      enableBrowser: currentFormData.enableBrowser,
    }
    updateAgentMutation.mutate(payload, {
      onSuccess: () => {
        setValue('isPublic', config.isPublic)
        setValue('visibilityScope', config.visibilityScope)
        // 开启链接后保持弹窗打开：此刻链接才真正生效，用户可以直接复制
        if (!config.isPublic) {
          setVisibilityDialogOpen(false)
        }
      },
    })
  }

  // 表单校验失败的兜底：名称藏在设置弹窗、模型藏在顶部下拉，都不在可见表单区域，
  // 缺了它们 handleSubmit 会直接静默返回——点「创建」毫无反应，用户无从判断哪里不对。
  // 这里必须提示，并把对应的面板打开到用户眼前。
  const handleFormInvalid = (errors: FieldErrors<AgentFormData>) => {
    // 变量是数组、模型参数是嵌套对象，它们的错误不在顶层——只看顶层 message 会一条都取不到，
    // 退化成没有定位信息的通用提示。这里递归展平，拿到真正的字段路径与原因。
    const flattened = flattenFieldErrors(errors)
    if (flattened.length === 0) {
      toast.error('还有必填项没填完，请检查后再提交')
      return
    }
    // 一次说全：否则用户补完名称再点，才发现还缺模型，得来回试两轮
    toast.error(flattened.map((item) => item.message).join('；'))
    const firstField = firstErrorField(flattened)
    if (firstField === 'name' || firstField === 'avatar') {
      setSettingsDialogOpen(true)
    } else if (firstField === 'llmID') {
      setModelPopoverOpen(true)
    }
  }

  // 处理表单提交
  const handleFormSubmit = (data: AgentFormData) => {
    if (isCreateMode) {
      const payload: CreateAgentRequest = {
        name: data.name,
        description: data.description || '',
        avatar: data.avatar,
        systemPrompt: data.systemPrompt || '',
        capability: data.capability || '',
        openingRemark: data.openingRemark || '',
        inputGuide: data.inputGuide || '',
        variables: data.variables || [],
        skillNames: data.skills || [],
        workflowIDs: data.workflowIDs || [],
        llmID: Number(data.llmID),
        imageGenLLMID:
          data.imageGenLLMID && data.imageGenLLMID !== 'none'
            ? Number(data.imageGenLLMID)
            : undefined,
        kbIDs: data.kbs || [],
        mcpServerIDs: data.mcpServers || [],
        tagIDs: data.tags || [],
        modelConfig: data.modelConfig || {},
        status: data.status,
        isPublic: data.isPublic,
        visibilityScope: data.visibilityScope,
        categoryID: data.categoryID,
        displayOrder: data.displayOrder,
        featured: data.featured,
        showInWorkbench: data.showInWorkbench,
        enableUI: data.enableUI,
        enableSandbox: data.enableSandbox,
        enableBrowser: data.enableBrowser,
      }
      createAgentMutation.mutate(payload)
    } else {
      const payload = {
        uuid: uuid as string,
        name: data.name,
        description: data.description || '',
        avatar: data.avatar,
        // ?? 而非 ||：空串要原样发给后端（空串=清空，null=不更新），否则清空永远存不上。
        // systemPrompt 当初漏改，导致「把提示词整段删空再保存」刷新后原样回来
        systemPrompt: data.systemPrompt ?? null,
        capability: data.capability ?? null,
        openingRemark: data.openingRemark ?? null,
        inputGuide: data.inputGuide ?? null,
        variables: data.variables || [],
        skillNames: data.skills || [],
        workflowIDs: data.workflowIDs || [],
        llmID: Number(data.llmID),
        imageGenLLMID:
          data.imageGenLLMID && data.imageGenLLMID !== 'none'
            ? Number(data.imageGenLLMID)
            : undefined,
        kbIDs: data.kbs || [],
        mcpServerIDs: data.mcpServers || [],
        tagIDs: data.tags || [],
        modelConfig: data.modelConfig || {},
        status: data.status,
        isPublic: data.isPublic,
        visibilityScope: data.visibilityScope,
        categoryID: data.categoryID,
        displayOrder: data.displayOrder,
        featured: data.featured,
        showInWorkbench: data.showInWorkbench,
        enableUI: data.enableUI,
        enableSandbox: data.enableSandbox,
        enableBrowser: data.enableBrowser,
      }
      updateAgentMutation.mutate(payload)
    }
  }

  // 处理选项数据
  const imageGenLLMOptions = React.useMemo(() => {
    return (imageGenLLMListData || [])
      .filter((llm) => llm?.id != null)
      .map((llm) => ({
        value: String(llm.id),
        label: llm.displayName || llm.name || `图像模型 ${llm.id}`,
      }))
  }, [imageGenLLMListData])

  const mcpServerOptions = React.useMemo(() => {
    return (mcpServerListData || [])
      .filter((mcp) => mcp?.ID != null && mcp?.status === 1)
      .map((mcp) => ({
        value: String(mcp.ID),
        label: mcp.name || `MCP ${mcp.ID}`,
      }))
  }, [mcpServerListData])

  const tagOptions = React.useMemo(() => {
    return (tagListData || [])
      .filter((tag) => tag?.ID != null)
      .map((tag) => ({
        value: String(tag.ID),
        label: tag.name || `标签 ${tag.ID}`,
      }))
  }, [tagListData])

  const categoryOptions = React.useMemo(() => {
    return (categoryListData || [])
      .filter((category) => category.ID != null && category.status !== 0)
      .map((category) => ({
        value: String(category.ID),
        label: category.name,
        icon: category.icon,
      }))
  }, [categoryListData])

  const skillOptions = React.useMemo(() => {
    return (skillListData || [])
      .filter((skill) => skill?.name && skill.status !== 0)
      .map((skill) => ({
        value: skill.name,
        label: skill.name,
        description: skill.description || '',
        scope: (skill.visibilityScope === 'private' ? 'private' : 'organization') as
          | 'private'
          | 'organization',
      }))
  }, [skillListData])

  const selectedLLM = React.useMemo(
    () => (llmListData || []).find((llm: AllModelInfo) => String(llm.id) === currentLLMID) || null,
    [currentLLMID, llmListData]
  )
  // 获取当前选中的模型名称
  const currentModelName = React.useMemo(() => {
    return selectedLLM?.displayName || selectedLLM?.name || '选择模型'
  }, [selectedLLM])

  // 加载状态
  const isLoading =
    (isLoadingAgent && !isCreateMode) ||
    isLoadingLLMs ||
    isLoadingImageGenLLMs ||
    isLoadingMcpServers ||
    isLoadingTags ||
    isLoadingSkills ||
    (canManageCategories && isLoadingCategories)

  if (isLoading) {
    // 骨架贴合编辑页三栏布局（左导航 + 编排表单 + 预览），避免整屏 spinner 的跳变
    return (
      <div className="flex h-dvh bg-background">
        {/* 左侧导航骨架 */}
        <div className="w-[220px] shrink-0 border-r p-4">
          <div className="mb-6 flex flex-col items-center gap-3">
            <Skeleton className="size-16 rounded-full" />
            <Skeleton className="h-4 w-24" />
          </div>
          <div className="space-y-2">
            {Array.from({ length: 4 }).map((_, i) => (
              <Skeleton key={i} className="h-9 w-full rounded-md" />
            ))}
          </div>
        </div>
        {/* 内容区骨架：顶部操作条 + 表单 / 预览两栏 */}
        <div className="flex flex-1 flex-col">
          <div className="flex items-center justify-between border-b px-6 py-3">
            <Skeleton className="h-6 w-20" />
            <div className="flex items-center gap-2">
              <Skeleton className="h-9 w-40 rounded-md" />
              <Skeleton className="h-9 w-20 rounded-md" />
            </div>
          </div>
          <div className="grid flex-1 grid-cols-1 gap-6 p-6 lg:grid-cols-2">
            <div className="space-y-4">
              <Skeleton className="h-5 w-28" />
              <Skeleton className="h-36 w-full rounded-lg" />
              <Skeleton className="h-5 w-24" />
              <Skeleton className="h-24 w-full rounded-lg" />
              <Skeleton className="h-5 w-20" />
              <Skeleton className="h-10 w-full rounded-lg" />
            </div>
            <div className="hidden space-y-4 lg:block">
              <Skeleton className="h-5 w-20" />
              <Skeleton className="h-[360px] w-full rounded-lg" />
            </div>
          </div>
        </div>
      </div>
    )
  }

  // 错误状态
  if (agentError && !isCreateMode) {
    return (
      <div className="flex justify-center items-center h-screen">
        <div className="text-center space-y-4">
          <h3 className="text-xl font-medium text-destructive">加载失败</h3>
          <p className="text-muted-foreground">{agentError.message}</p>
        </div>
      </div>
    )
  }

  const isSaving = createAgentMutation.isPending || updateAgentMutation.isPending

  // 当前分享档位（platform 是超管专属档，单独展示，不折叠进三档文案）
  const currentShareTier = resolveShareTier(currentVisibilityScope, currentIsPublic)
  const isPlatformBadge = currentVisibilityScope === 'platform' && !currentIsPublic
  const shareTierLabel = isPlatformBadge ? '平台公用' : SHARE_TIER_META[currentShareTier].label
  const shareTierIcon = isPlatformBadge ? (
    <Landmark className="h-4 w-4 text-muted-foreground" />
  ) : currentShareTier === 'link' ? (
    <Globe className="h-4 w-4 text-muted-foreground" />
  ) : currentShareTier === 'private' ? (
    <Lock className="h-4 w-4 text-muted-foreground" />
  ) : (
    <Building2 className="h-4 w-4 text-muted-foreground" />
  )

  return (
    <FormProvider {...form}>
      <div className="flex h-dvh bg-background">
        {/* 左侧导航 - 固定宽度 */}
        <div className="w-[220px] shrink-0">
          <AgentEditSidebar
            avatar={currentAvatar}
            name={currentName}
            onAvatarChange={handleAvatarChange}
            onNameChange={handleNameChange}
            activeNav={activeNav}
            onNavChange={setActiveNav}
            onOpenSettings={() => setSettingsDialogOpen(true)}
            isCreateMode={isCreateMode}
          />
        </div>

        {/* 内容区域 - 中间 + 右侧 分割剩余空间 */}
        <div className="flex flex-1 flex-col h-full">
          {activeNav === 'edit' ? (
            <>
              {/* 顶部 Header Bar - 仅编排页面显示 */}
              <div className="flex items-center justify-between px-6 py-3 border-b bg-background">
                <div className="flex items-center gap-2">
                  <h2 className="text-lg font-semibold">编排</h2>
                </div>

                {/* 右侧操作区 */}
                <div className="flex items-center gap-2">
                  {/* 模型选择 */}
                  <Popover open={modelPopoverOpen} onOpenChange={setModelPopoverOpen}>
                    <PopoverTrigger asChild>
                      <Button variant="outline" size="sm" className="h-9 gap-2 rounded-xl px-3">
                        {selectedLLM ? (
                          <ProviderAvatar provider={selectedLLM.providerType} size="xs" />
                        ) : (
                          <SlidersHorizontal className="h-4 w-4 text-muted-foreground" />
                        )}
                        <span className="max-w-[140px] truncate">{currentModelName}</span>
                        <ChevronDown className="h-3.5 w-3.5 opacity-50" />
                      </Button>
                    </PopoverTrigger>
                    <PopoverContent className="w-[344px] rounded-xl border-border p-3" align="end">
                      <LLMGenerationConfigPanel
                        modelId={currentLLMID ? Number(currentLLMID) : undefined}
                        model={selectedLLM}
                        value={currentModelConfig}
                        onModelChange={(modelId) => {
                          setValue('llmID', modelId ? String(modelId) : '', { shouldDirty: true })
                        }}
                        onChange={(nextConfig) => {
                          setValue('modelConfig', nextConfig, { shouldDirty: true })
                        }}
                        onSanitized={(clearedFields, model) => {
                          if (clearedFields.length === 0) {
                            return
                          }
                          const modelName = model?.displayName || model?.name || '当前模型'
                          const messages: string[] = []
                          if (clearedFields.includes('thinkingType')) {
                            messages.push('深度思考')
                          }
                          if (clearedFields.includes('reasoningEffort')) {
                            messages.push('思考强度')
                          }
                          toast.info(`${modelName} 暂不支持 ${messages.join(' / ')}，已恢复为跟随模型默认`)
                        }}
                        showModelSelector
                        modelSelectorPlaceholder={isLoadingLLMs ? '加载中...' : '选择对话模型'}
                        // Agent 的对话模型是必填项，不能提供「使用默认模型(0)」——
                        // 它会被预选中且看起来已选好，实际过不了表单校验
                        allowDefaultModel={false}
                        defaults={{
                          temperature: 0.6,
                          topP: 1,
                          maxCompletionTokens: 512,
                          thinkingType: 'enabled',
                          reasoningEffort: 'medium',
                        }}
                        footer={
                          <div className="space-y-1.5">
                            <label className="text-xs font-medium text-muted-foreground">图像生成模型</label>
                            <Controller
                              name="imageGenLLMID"
                              control={control}
                              render={({ field }) => (
                                <Select
                                  value={field.value || 'none'}
                                  onValueChange={field.onChange}
                                  disabled={isLoadingImageGenLLMs}
                                >
                                  <SelectTrigger size="sm" className="w-full rounded-md text-sm shadow-none">
                                      <SelectValue
                                        placeholder={
                                          isLoadingImageGenLLMs ? '加载中...' : '选择图像生成模型'
                                        }
                                      />
                                    </SelectTrigger>
                                    <SelectContent>
                                      <SelectItem value="none">不使用图像生成</SelectItem>
                                      {imageGenLLMOptions.map((option) => (
                                        <SelectItem key={option.value} value={option.value}>
                                          {option.label}
                                        </SelectItem>
                                      ))}
                                    </SelectContent>
                                  </Select>
                              )}
                            />
                          </div>
                        }
                      />
                    </PopoverContent>
                  </Popover>

                  {/* 分享档位快捷入口（创建模式还没有 UUID，由创建成功后的弹窗承接） */}
                  {!isCreateMode && (
                    <Button
                      variant="outline"
                      size="sm"
                      className="h-9 gap-1.5 rounded-xl px-3"
                      onClick={() => {
                        setVisibilityDialogVariant('manage')
                        setVisibilityDialogOpen(true)
                      }}
                    >
                      {shareTierIcon}
                      <span className="max-w-[160px] truncate">{shareTierLabel}</span>
                      <ChevronDown className="h-3.5 w-3.5 opacity-50" />
                    </Button>
                  )}

                  {/* 保存/发布按钮 */}
                  <Button
                    size="sm"
                    onClick={handleSubmit(handleFormSubmit, handleFormInvalid)}
                    disabled={isSaving || (!isDirty && !isCreateMode)}
                  >
                    {isSaving ? (
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    ) : (
                      <Save className="mr-2 h-4 w-4" />
                    )}
                    {isSaving ? '保存中...' : isCreateMode ? '创建' : '发布'}
                  </Button>
                </div>
              </div>

              {/* 内容区域 - 编排页面两栏布局 */}
              <div className="flex flex-1 min-h-0 overflow-hidden">
                {/* 中间配置区域 - 自适应宽度 */}
                <div className="flex min-h-0 w-1/2 min-w-[320px] max-w-[600px] shrink-0 flex-col overflow-hidden">
                  <AgentEditConfigPanel
                    mcpServerOptions={mcpServerOptions}
                    skillOptions={skillOptions}
                    isLoadingMcpServers={isLoadingMcpServers}
                    isLoadingSkills={isLoadingSkills}
                  />
                </div>

                {/* 右侧预览面板 - 自适应填充剩余空间 */}
                <div className="relative flex min-h-0 min-w-[300px] flex-1 flex-col overflow-hidden">
                  <AgentPreviewPanel
                    agentUUID={uuid || undefined}
                    agentName={currentName}
                    isCreateMode={isCreateMode}
                  />
                </div>
              </div>
            </>
          ) : activeNav === 'publish' ? (
            /* 对外发布 - 全宽布局，把智能体做成免登录链接 / 网页嵌入 */
            <div className="flex flex-1 min-h-0 flex-col overflow-hidden">
              <div className="flex items-center justify-between border-b bg-background px-6 py-3">
                <h2 className="text-lg font-semibold">对外发布</h2>
                <span className="text-xs text-muted-foreground">
                  生成免登录分享链接 / 网页嵌入，对外提供对话
                </span>
              </div>
              {uuid ? (
                <AgentShareManager agentUUID={uuid} />
              ) : (
                <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
                  请先保存智能体后再发布对外分享
                </div>
              )}
            </div>
          ) : activeNav === 'shares' ? (
            /* 分享记录 - 全宽布局，按当前智能体过滤，角色感知 */
            <div className="flex flex-1 min-h-0 flex-col overflow-hidden">
              <div className="flex items-center justify-between border-b bg-background px-6 py-3">
                <h2 className="text-lg font-semibold">分享记录</h2>
                <span className="text-xs text-muted-foreground">
                  当前智能体的会话分享（管理员可见全员，成员仅见本人）
                </span>
              </div>
              {uuid ? (
                <AgentShareRecords agentUUID={uuid} />
              ) : (
                <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
                  请先保存智能体后再查看分享记录
                </div>
              )}
            </div>
          ) : activeNav === 'audit' ? (
            /* 对话审计 - 全宽布局，只看本智能体的对话（复用会话审计接口，按 agentUUID 过滤） */
            <div className="flex flex-1 min-h-0 flex-col overflow-hidden">
              <div className="flex items-center justify-between border-b bg-background px-6 py-3">
                <h2 className="text-lg font-semibold">对话审计</h2>
                <span className="text-xs text-muted-foreground">
                  审计该智能体的内部成员与对外匿名访客对话（需会话审计权限）
                </span>
              </div>
              {uuid ? (
                <AgentConversationAudit agentUUID={uuid} />
              ) : (
                <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
                  请先保存智能体后再查看对话审计
                </div>
              )}
            </div>
          ) : activeNav === 'feishu' ? (
            /* 机器人 - 全宽布局，把智能体一键对接成机器人（当前支持飞书，未来可接企业微信等） */
            <div className="flex flex-1 min-h-0 flex-col overflow-hidden">
              <div className="flex items-center justify-between border-b bg-background px-6 py-3">
                <h2 className="text-lg font-semibold">机器人</h2>
                <span className="text-xs text-muted-foreground">
                  把该智能体一键对接成机器人，让用户直接对话
                </span>
              </div>
              {uuid ? (
                <BotChannelPanel targetType="agent" targetUUID={uuid} />
              ) : (
                <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground">
                  请先保存智能体后再对接机器人
                </div>
              )}
            </div>
          ) : (
            /* API 访问页面 - 全宽布局 */
            <div className="scrollbar-hover flex-1 overflow-auto">
              {agentData && <AgentApiAccess agent={agentData} />}
            </div>
          )}
        </div>
      </div>

      {/* 设置对话框 */}
      <AgentSettingsDialog
        open={settingsDialogOpen}
        onOpenChange={setSettingsDialogOpen}
        avatar={currentAvatar}
        name={currentName}
        description={watch('description')}
        capability={watch('capability')}
        openingRemark={watch('openingRemark')}
        inputGuide={watch('inputGuide')}
        systemPrompt={watch('systemPrompt')}
        isPublic={currentIsPublic}
        agentUUID={uuid}
        tagOptions={tagOptions}
        selectedTags={watch('tags') || []}
        categoryOptions={categoryOptions}
        categoryID={watch('categoryID')}
        displayOrder={watch('displayOrder')}
        featured={watch('featured')}
        showInWorkbench={watch('showInWorkbench')}
        visibilityScope={currentVisibilityScope}
        onSave={handleSettingsSave}
      />

      {/* 分享设置弹窗：创建成功后自动弹一次，头部档位按钮可随时再开 */}
      {!isCreateMode && uuid && (
        <AgentVisibilityDialog
          open={visibilityDialogOpen}
          onOpenChange={setVisibilityDialogOpen}
          agentUUID={uuid}
          currentScope={currentVisibilityScope}
          currentIsPublic={currentIsPublic}
          isSuperAdmin={isSuperAdmin}
          isSaving={updateAgentMutation.isPending}
          onConfirm={handleVisibilityConfirm}
          variant={visibilityDialogVariant}
        />
      )}
    </FormProvider>
  )
}
