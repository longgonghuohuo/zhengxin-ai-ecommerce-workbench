import React, { useState, useEffect } from 'react'
import { useMutation, useQueryClient, useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { CapabilityInstallSheet } from '../components/capability-install-sheet'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import {
  PlusCircle,
  Search,
  Loader2,
  MoreVertical,
  Pencil,
  Copy,
  MessageSquare,
  Trash2,
  Bot,
  LayoutGrid,
  List,
  SortDesc,
  Tag,
  Layers,
  X,
  ChevronDown,
  Settings2,
  FolderInput,
  Download,
} from 'lucide-react'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Checkbox } from '@/components/ui/checkbox'
import { Skeleton } from '@/components/ui/skeleton'
import { Badge } from '@/components/ui/badge'
import { CreateAgentDialog } from '../components/create-agent-dialog'
import { CardTagSelector } from '../components/card-tag-selector'
import { TagManageDialog } from '../components/tag-manage-dialog'
import { AgentCategoryManageSheet } from '../components/agent-category-manage-sheet'
import { toast } from 'sonner'
import { useInView } from 'react-intersection-observer'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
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
  getAgentList,
  getAgentCategoryGroups,
  deleteAgent,
  type AgentResponse as Agent,
  copyAgent,
  getAllAgentTags,
  getAgentCategoryList,
  assignAgentCategory,
} from '../api'
import type { AgentCategory, AgentCategoryGroup } from '../types'
import type { PageResult } from '@/types'
import { getStoredUserInfo } from '../api/api-base'
import { useAuthStore } from '@/store/auth.store'
import { getAgentCategoryToneClass } from '../utils/agent-category-style'
import { canManageAgentCategories } from '../utils/agent-category-permission'

const PAGE_SIZE = 12 // 定义每页显示的Agent数量
const GROUP_PREVIEW = 8

type SortOption = 'newest' | 'oldest' | 'name'
type ViewMode = 'grid' | 'list'

// 卡片容器栅格类（网格/列表两种形态，分类区块与平铺共用）
const gridClass = (viewMode: ViewMode) =>
  viewMode === 'grid'
    ? 'grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4 items-stretch'
    : 'flex flex-col gap-3'

const getVisibilityLabel = (scope?: Agent['visibilityScope']) => {
  if (scope === 'private') return '仅自己'
  if (scope === 'platform') return '全体可见'
  return '组织可见'
}

// 单个分类区块（分类展示）：精炼分区头 + 预览网格 + 「查看全部」展开后按需加载该组全部
function CategorySectionInner({
  group,
  searchQuery,
  selectedTags,
  viewMode,
  renderCard,
}: {
  group: AgentCategoryGroup
  searchQuery: string
  selectedTags: number[]
  viewMode: ViewMode
  renderCard: (agent: Agent, index: number) => React.ReactNode
}) {
  const [expanded, setExpanded] = useState(false)
  const categoryID = group.category?.ID
  const isUncategorized = !group.category
  const preview = group.agents ?? []
  const hasMore = group.total > preview.length

  // 展开时一次性加载该分类全部
  const { data: fullPage, isFetching } = useQuery<PageResult<Agent>, Error>({
    queryKey: [
      'agentGroupAll',
      isUncategorized ? 'uncategorized' : categoryID,
      searchQuery,
      selectedTags,
    ],
    queryFn: () =>
      getAgentList({
        page: 1,
        pageSize: group.total,
        ...(searchQuery ? { name: searchQuery } : {}),
        ...(selectedTags.length > 0 ? { tagIDs: selectedTags.join(',') } : {}),
        ...(isUncategorized ? { uncategorized: true } : { categoryID }),
      }),
    enabled: expanded && hasMore,
    staleTime: 30_000,
  })

  const agents = expanded && fullPage?.list ? fullPage.list : preview

  return (
    <section>
      {/* 分区头：标题 + 数量 + 贯穿到行尾的细分隔线 */}
      <div className="mb-4 flex items-center gap-2.5">
        <span className="text-lg">{group.category?.icon || '🤖'}</span>
        <h2 className="text-base font-semibold tracking-tight text-foreground">
          {group.category?.name ?? '其他智能体'}
        </h2>
        <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
          {group.total}
        </span>
        <div className="ml-1 h-px flex-1 bg-border/60" />
      </div>

      <div className={gridClass(viewMode)}>{agents.map(renderCard)}</div>

      {hasMore && (
        <div className="mt-4 flex justify-center">
          <Button
            variant="ghost"
            size="sm"
            className="gap-1.5 text-muted-foreground hover:text-foreground"
            onClick={() => setExpanded((v) => !v)}
            disabled={isFetching}
          >
            {isFetching ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <>
                {expanded ? '收起' : `查看全部 ${group.total} 个`}
                <ChevronDown
                  className={`h-4 w-4 transition-transform ${expanded ? 'rotate-180' : ''}`}
                />
              </>
            )}
          </Button>
        </div>
      )}
    </section>
  )
}

export function AgentPage() {
  const queryClient = useQueryClient()
  const authorityID = useAuthStore((state) => state.user?.authorityId)
  const canManageCategories = canManageAgentCategories(authorityID)
  const [searchQuery, setSearchQuery] = useState('')
  const [sortBy, setSortBy] = useState<SortOption>('newest')
  const [viewMode, setViewMode] = useState<ViewMode>('grid')
  const [groupByCategory, setGroupByCategory] = useState(true)
  const [selectedCategory, setSelectedCategory] = useState('all')
  const [selectedTags, setSelectedTags] = useState<number[]>([])
  const [tagFilterOpen, setTagFilterOpen] = useState(false)
  const [createDialogOpen, setCreateDialogOpen] = useState(false)
  const [tagManageDialogOpen, setTagManageDialogOpen] = useState(false)
  const [categoryManageOpen, setCategoryManageOpen] = useState(false)
  const [installSheetOpen, setInstallSheetOpen] = useState(false)
  const [deleteConfirm, setDeleteConfirm] = useState<{
    show: boolean
    agent: Agent | null
  }>({ show: false, agent: null })
  const { ref: scrollTriggerRef, inView } = useInView()

  // 获取标签列表
  const { data: tagListData } = useQuery({
    queryKey: ['agentTags', 'all'],
    queryFn: getAllAgentTags,
    select: (data) => (Array.isArray(data) ? data : []),
  })

  const { data: manageableCategories = [] } = useQuery<AgentCategory[]>({
    queryKey: ['agentCategories', 'active'],
    queryFn: () => getAgentCategoryList(false),
    enabled: canManageCategories,
  })

  // 一级分类负责货架分区，多个标签使用 AND 语义继续收窄每个分区。
  const {
    data: groupData,
    isLoading: isLoadingGroups,
    error: groupError,
  } = useQuery<AgentCategoryGroup[], Error>({
    queryKey: ['agentCategoryGroups', searchQuery, selectedTags],
    queryFn: () =>
      getAgentCategoryGroups({
        limit: GROUP_PREVIEW,
        ...(searchQuery && { name: searchQuery }),
        ...(selectedTags.length > 0 && { tagIDs: selectedTags.join(',') }),
      }),
    enabled: groupByCategory,
  })

  // 平铺模式：无限查询获取 Agent 列表（分类展示开启时禁用）
  const {
    data: agentData,
    isLoading: isLoadingAgents,
    error: agentError,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
  } = useInfiniteQuery<PageResult<Agent>, Error>({
    queryKey: ['agents', searchQuery, selectedTags],
    queryFn: ({ pageParam = 1 }) =>
      getAgentList({
        page: pageParam as number,
        pageSize: PAGE_SIZE,
        ...(searchQuery && { name: searchQuery }),
        ...(selectedTags.length > 0 && { tagIDs: selectedTags.join(',') }),
      }),
    initialPageParam: 1,
    enabled: !groupByCategory,
    getNextPageParam: (lastPage, allPages) => {
      const currentPage = allPages.length
      const totalPages = Math.ceil((lastPage.total ?? 0) / PAGE_SIZE)
      return currentPage < totalPages ? currentPage + 1 : undefined
    },
  })

  // 当滚动到底部时，加载更多数据（仅平铺模式）
  useEffect(() => {
    if (!groupByCategory && inView && hasNextPage && !isFetchingNextPage) {
      fetchNextPage()
    }
  }, [groupByCategory, inView, hasNextPage, isFetchingNextPage, fetchNextPage])

  const effectiveSelectedCategory = React.useMemo(() => {
    if (selectedCategory === 'all') return 'all'
    const categoryExists = (groupData ?? []).some(
      (group) => (group.category?.key ?? 'other') === selectedCategory
    )
    return categoryExists ? selectedCategory : 'all'
  }, [groupData, selectedCategory])

  const visibleGroups: AgentCategoryGroup[] = React.useMemo(() => {
    const groups = groupData ?? []
    if (effectiveSelectedCategory === 'all') return groups
    return groups.filter((group) => (group.category?.key ?? 'other') === effectiveSelectedCategory)
  }, [effectiveSelectedCategory, groupData])

  // 删除Agent的mutation
  const deleteAgentMutation = useMutation({
    mutationFn: deleteAgent,
    onSuccess: () => {
      toast.success(`Agent 删除成功!`)
      queryClient.invalidateQueries({ queryKey: ['agents'] })
      queryClient.invalidateQueries({ queryKey: ['agentCategoryGroups'] })
      setDeleteConfirm({ show: false, agent: null })
    },
    onError: (error: Error) => {
      toast.error(`删除失败: ${error.message}`)
      setDeleteConfirm({ show: false, agent: null })
    },
  })

  // 复制Agent的mutation
  const copyAgentMutation = useMutation({
    mutationFn: copyAgent,
    onSuccess: () => {
      toast.success('Agent 复制成功!')
      queryClient.invalidateQueries({ queryKey: ['agents'] })
      queryClient.invalidateQueries({ queryKey: ['agentCategoryGroups'] })
    },
    onError: (error: Error) => {
      toast.error(`复制失败: ${error.message}`)
    },
  })

  const assignCategoryMutation = useMutation({
    mutationFn: ({ agentUUID, categoryID }: { agentUUID: string; categoryID: number }) =>
      assignAgentCategory({ agentUUIDs: [agentUUID], categoryID }),
    onSuccess: async (_result, variables) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['agents'] }),
        queryClient.invalidateQueries({ queryKey: ['agentCategoryGroups'] }),
        queryClient.invalidateQueries({ queryKey: ['agentGroupAll'] }),
        queryClient.invalidateQueries({ queryKey: ['agentCategoryAssignmentCandidates'] }),
        queryClient.invalidateQueries({ queryKey: ['workbench'] }),
      ])
      const category = manageableCategories.find((item) => item.ID === variables.categoryID)
      toast.success(category ? `已移动到“${category.name}”` : '已移到其他智能体')
    },
    onError: (error: Error) => toast.error(error.message || '调整分类失败'),
  })

  // 确认删除
  const confirmDelete = () => {
    if (deleteConfirm.agent?.uuid) {
      deleteAgentMutation.mutate(deleteConfirm.agent.uuid)
    }
  }

  // 将多页数据扁平化为一个列表
  const agents: Agent[] = React.useMemo(() => {
    const list = agentData?.pages.flatMap((page) => page.list || []) ?? []

    // 根据排序选项排序
    return [...list].sort((a, b) => {
      switch (sortBy) {
        case 'newest': {
          const dateA = a.CreatedAt ? new Date(a.CreatedAt).getTime() : 0
          const dateB = b.CreatedAt ? new Date(b.CreatedAt).getTime() : 0
          return dateB - dateA
        }
        case 'oldest': {
          const dateA = a.CreatedAt ? new Date(a.CreatedAt).getTime() : 0
          const dateB = b.CreatedAt ? new Date(b.CreatedAt).getTime() : 0
          return dateA - dateB
        }
        case 'name':
          return (a.name || '').localeCompare(b.name || '')
        default:
          return 0
      }
    })
  }, [agentData, sortBy])
  const totalAgents = agentData?.pages[0]?.total ?? 0

  // 判断是否为 emoji（不是 URL）
  const isEmoji = (str: string) => {
    // 如果是 URL 或者长度超过 10，则不是 emoji
    if (str.startsWith('http') || str.startsWith('/') || str.length > 10) {
      return false
    }
    return true
  }

  // 骨架屏组件
  function AgentCardSkeleton({ viewMode = 'grid' }: { viewMode?: ViewMode }) {
    if (viewMode === 'list') {
      return (
        <Card>
          <div className="flex items-center gap-3 p-3">
            <Skeleton className="h-10 w-10 rounded-lg shrink-0" />
            <div className="flex-1 min-w-0 space-y-1.5">
              <Skeleton className="h-4 w-32" />
              <Skeleton className="h-3 w-48" />
            </div>
            <Skeleton className="h-8 w-16 hidden sm:block" />
            <Skeleton className="h-8 w-8" />
          </div>
        </Card>
      )
    }

    return (
      <Card className="p-3">
        <div className="flex items-start gap-3">
          <Skeleton className="h-10 w-10 rounded-lg shrink-0" />
          <div className="flex-1 min-w-0 space-y-1.5">
            <Skeleton className="h-4 w-24" />
            <Skeleton className="h-3 w-16" />
          </div>
        </div>
        <Skeleton className="h-3 w-full mt-3" />
        <Skeleton className="h-8 w-full mt-3" />
      </Card>
    )
  }

  // Agent 头像组件
  function AgentAvatar({ avatar, name }: { avatar?: string | null; name?: string | null }) {
    if (!avatar) {
      return (
        <div className="w-10 h-10 rounded-lg bg-muted flex items-center justify-center text-muted-foreground shrink-0">
          <Bot className="w-5 h-5" />
        </div>
      )
    }

    if (isEmoji(avatar)) {
      return (
        <div className="w-10 h-10 rounded-lg bg-muted flex items-center justify-center text-xl shrink-0">
          {avatar}
        </div>
      )
    }

    return (
      <img
        src={avatar}
        alt={name ?? 'Agent'}
        className="w-10 h-10 rounded-lg object-cover shrink-0"
      />
    )
  }

  // Agent卡片组件
  function AgentCard({ agent, viewMode = 'grid' }: { agent: Agent; viewMode?: ViewMode }) {
    // 直接打开聊天页面，不预先创建 session
    // Session 会在用户发送第一条消息时创建
    const handleStartChat = (e: React.MouseEvent) => {
      e.stopPropagation()
      if (!agent.uuid) {
        toast.error('无法开始聊天: Agent UUID 缺失')
        return
      }

      const userInfo = getStoredUserInfo()
      if (!userInfo?.ID) {
        toast.error('用户信息缺失，请重新登录')
        return
      }

      // 直接打开聊天页面，不带 sessionId
      window.open(`/agent/chat?id=${agent.uuid}`, '_blank')
    }

    // 编辑Agent：编辑页为 blank 独立页，新标签打开
    const handleEdit = () => {
      if (agent.uuid) {
        window.open(`/agent/edit?id=${agent.uuid}`, '_blank')
      } else {
        toast.error('无法编辑: Agent UUID 缺失')
      }
    }

    // 复制Agent
    const handleDuplicate = () => {
      if (!agent.uuid) {
        toast.error('无法复制: Agent UUID 缺失')
        return
      }

      copyAgentMutation.mutate(agent.uuid)
    }

    // 删除Agent
    const handleDelete = () => {
      setDeleteConfirm({ show: true, agent })
    }

    const handleAssignCategory = (categoryID: number) => {
      if (!agent.uuid) {
        toast.error('无法调整分类: Agent UUID 缺失')
        return
      }
      assignCategoryMutation.mutate({ agentUUID: agent.uuid, categoryID })
    }

    const categoryAssignmentMenu = canManageCategories ? (
      <DropdownMenuSub>
        <DropdownMenuSubTrigger onClick={(event) => event.stopPropagation()}>
          <FolderInput className="mr-2 h-4 w-4" />
          移动到分类
        </DropdownMenuSubTrigger>
        <DropdownMenuSubContent className="max-h-72 min-w-48 overflow-y-auto">
          {manageableCategories.map((category) => (
            <DropdownMenuItem
              key={category.ID}
              disabled={agent.categoryID === category.ID || assignCategoryMutation.isPending}
              onClick={(event) => {
                event.stopPropagation()
                handleAssignCategory(category.ID)
              }}
            >
              <span className="w-5 text-center">{category.icon || '🤖'}</span>
              <span className="truncate">{category.name}</span>
            </DropdownMenuItem>
          ))}
          {manageableCategories.length > 0 && <DropdownMenuSeparator />}
          <DropdownMenuItem
            disabled={!agent.categoryID || assignCategoryMutation.isPending}
            onClick={(event) => {
              event.stopPropagation()
              handleAssignCategory(0)
            }}
          >
            <span className="w-5 text-center">🤖</span>
            其他智能体（未分类）
          </DropdownMenuItem>
        </DropdownMenuSubContent>
      </DropdownMenuSub>
    ) : null

    // 提示词预览：剥离 markdown 标记（#、>、列表符、强调符、代码块/图片/链接），合并成干净一段
    const getPromptPreview = (prompt?: string | null) => {
      if (!prompt) return '暂无提示词'
      const text = prompt
        .replace(/```[\s\S]*?```/g, ' ') // 代码块
        .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ') // 图片
        .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1') // 链接保留文字
        .split('\n')
        .map((line) => line.replace(/^[\s>#*\-+]+/, '').trim()) // 行首标题/引用/列表符号
        .filter(Boolean)
        .join('  ')
        .replace(/[*_`~]/g, '') // 行内强调/代码符号
        .replace(/\s+/g, ' ')
        .trim()
      return text || '暂无提示词'
    }

    // 元信息：可见范围 + 编辑/创建时间，作为名称下方的次级信息
    const metaText = (() => {
      const stamp = agent.UpdatedAt || agent.CreatedAt
      const label = agent.UpdatedAt ? '编辑于' : '创建于'
      const visibility = getVisibilityLabel(agent.visibilityScope)
      if (!stamp) return visibility
      return `${visibility} · ${label} ${new Date(stamp).toLocaleDateString('zh-CN')}`
    })()

    // 列表视图
    if (viewMode === 'list') {
      return (
        <Card className="group hover:shadow-md transition-all relative">
          <div className="flex items-center gap-3 p-3">
            <AgentAvatar avatar={agent.avatar} name={agent.name} />
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-1.5">
                <h3 className="truncate text-sm font-medium transition-colors group-hover:text-primary">
                  {agent.name || '未命名Agent'}
                </h3>
                {agent.isPublic && (
                  <Badge
                    variant="secondary"
                    className="hidden shrink-0 px-1.5 py-0 text-[10px] sm:inline-flex"
                  >
                    公开
                  </Badge>
                )}
                {agent.category && (
                  <Badge
                    variant="outline"
                    className="hidden shrink-0 px-1.5 py-0 text-[10px] sm:inline-flex"
                  >
                    {agent.category.icon || '🤖'} {agent.category.name}
                  </Badge>
                )}
                {/* 标签 */}
                {agent.tags && agent.tags.length > 0 && (
                  <div className="hidden shrink-0 items-center gap-1.5 sm:flex">
                    {agent.tags.slice(0, 2).map((tag, index) => (
                      <span
                        key={`${tag.ID}-${index}`}
                        className="inline-flex items-center gap-0.5 text-[10px] text-muted-foreground"
                      >
                        <Tag className="h-2.5 w-2.5" />
                        {tag.name}
                      </span>
                    ))}
                    {agent.tags.length > 2 && (
                      <span className="text-[10px] text-muted-foreground">
                        +{agent.tags.length - 2}
                      </span>
                    )}
                  </div>
                )}
              </div>
              <p className="truncate text-xs text-muted-foreground">
                {agent.description?.trim() || getPromptPreview(agent.systemPrompt)}
              </p>
            </div>
            <div className="text-xs text-muted-foreground hidden sm:block whitespace-nowrap">
              {agent.CreatedAt ? new Date(agent.CreatedAt).toLocaleDateString() : ''}
            </div>
            <div className="flex items-center gap-1">
              <Button onClick={handleStartChat} variant="ghost" size="sm" className="h-8 px-2">
                <MessageSquare className="h-4 w-4" />
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="icon" className="h-8 w-8">
                    <MoreVertical className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onClick={handleEdit}>
                    <Pencil className="mr-2 h-4 w-4" />
                    编辑
                  </DropdownMenuItem>
                  {categoryAssignmentMenu}
                  <DropdownMenuItem onClick={handleDuplicate}>
                    <Copy className="mr-2 h-4 w-4" />
                    复制
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    onClick={handleDelete}
                    className="text-destructive focus:text-destructive"
                  >
                    <Trash2 className="mr-2 h-4 w-4" />
                    删除
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>
        </Card>
      )
    }

    // 网格视图（默认）- 参考 Dify 设计
    return (
      <Card
        className="group relative overflow-hidden hover:shadow-lg transition-all duration-200 cursor-pointer flex flex-col"
        onClick={handleEdit}
      >
        {/* 头部区域 */}
        <div className="flex items-start gap-3 p-3 pb-2">
          <AgentAvatar avatar={agent.avatar} name={agent.name} />
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-1.5">
              <h3 className="min-w-0 flex-1 truncate text-sm font-semibold text-foreground">
                {agent.name || '未命名Agent'}
              </h3>
              {agent.isPublic && (
                <Badge variant="secondary" className="shrink-0 px-1.5 py-0 text-[10px]">
                  公开
                </Badge>
              )}
              {agent.category && (
                <Badge variant="outline" className="shrink-0 px-1.5 py-0 text-[10px]">
                  {agent.category.icon || '🤖'} {agent.category.name}
                </Badge>
              )}
            </div>
            <p className="mt-0.5 truncate text-[10px] text-muted-foreground">{metaText}</p>
          </div>
          {/* 操作菜单 */}
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                className="h-6 w-6 opacity-0 group-hover:opacity-100 transition-opacity shrink-0"
                onClick={(e) => e.stopPropagation()}
              >
                <MoreVertical className="h-3.5 w-3.5" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem
                onClick={(e) => {
                  e.stopPropagation()
                  handleEdit()
                }}
              >
                <Pencil className="mr-2 h-4 w-4" />
                编辑
              </DropdownMenuItem>
              {categoryAssignmentMenu}
              <DropdownMenuItem
                onClick={(e) => {
                  e.stopPropagation()
                  handleDuplicate()
                }}
              >
                <Copy className="mr-2 h-4 w-4" />
                复制
              </DropdownMenuItem>
              <DropdownMenuItem
                onClick={(e) => {
                  e.stopPropagation()
                  handleDelete()
                }}
                className="text-destructive focus:text-destructive"
              >
                <Trash2 className="mr-2 h-4 w-4" />
                删除
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        {/* 提示词预览区域 */}
        <div className="flex-1 px-3 pb-2">
          <p className="text-xs text-muted-foreground line-clamp-2">
            {agent.description?.trim() || getPromptPreview(agent.systemPrompt)}
          </p>
        </div>

        {/* 底部区域 - 标签左下角，聊天按钮右下角 */}
        <div className="px-3 pb-3 flex items-center justify-between">
          {/* 左侧标签 - 使用 CardTagSelector */}
          <CardTagSelector agent={agent} onOpenManageDialog={() => setTagManageDialogOpen(true)}>
            <div className="flex items-center gap-1 cursor-pointer">
              {agent.tags && agent.tags.length > 0 ? (
                <>
                  {agent.tags.slice(0, 2).map((tag, index) => (
                    <span
                      key={`${tag.ID}-${index}`}
                      className="inline-flex items-center gap-0.5 text-[10px] text-muted-foreground border rounded px-1.5 py-0.5 hover:border-primary hover:text-primary transition-colors"
                    >
                      <Tag className="h-2.5 w-2.5" />
                      {tag.name}
                    </span>
                  ))}
                  {agent.tags.length > 2 && (
                    <span className="text-[10px] text-muted-foreground">
                      +{agent.tags.length - 2}
                    </span>
                  )}
                </>
              ) : (
                <span className="inline-flex items-center gap-1 text-[10px] text-muted-foreground border border-dashed rounded px-1.5 py-0.5 hover:border-primary hover:text-primary transition-colors">
                  <Tag className="h-2.5 w-2.5" />
                  添加标签
                </span>
              )}
            </div>
          </CardTagSelector>

          {/* 右侧聊天按钮 */}
          <Button
            onClick={handleStartChat}
            variant="default"
            size="icon"
            className="h-7 w-7 rounded-full shadow-md"
          >
            <MessageSquare className="h-3.5 w-3.5" />
          </Button>
        </div>
      </Card>
    )
  }

  // 渲染一组 Agent 卡片（网格/列表两种形态共用，分类区块与平铺都复用）
  function renderAgentGrid(list: Agent[]) {
    return (
      <div className={gridClass(viewMode)}>
        {list.map((agent, index) => (
          <AgentCard key={agent.ID || agent.uuid || index} agent={agent} viewMode={viewMode} />
        ))}
      </div>
    )
  }

  // 卡片渲染回调，交给模块级的 CategorySectionInner（避免在 render 内定义组件导致展开态丢失）
  const renderAgentCard = (agent: Agent, index: number) => (
    <AgentCard key={agent.ID || agent.uuid || index} agent={agent} viewMode={viewMode} />
  )

  // 一屏高度锚定（详见 AGENTS.md「一屏页面布局」）：父级 MainLayout 是 min-h-svh 非定高，
  // h-full 解析不出会被撑开；按真实 chrome 反推（base 80 / md 112），padding 由父级 <main> 提供。
  return (
    <div className="flex h-[calc(100dvh-80px)] flex-col gap-6 overflow-hidden md:h-[calc(100dvh-112px)]">
      {/* 页面头部 */}
      <div className="flex shrink-0 flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div className="flex-1 min-w-0">
          <h1 className="text-2xl font-bold tracking-tight sm:text-3xl">Agent 中心</h1>
          <p className="text-muted-foreground mt-1 text-sm sm:text-base">
            创建和管理您的智能 Agent
          </p>
        </div>
        <div className="flex items-center gap-3">
          {canManageCategories && (
            <Button variant="outline" onClick={() => setCategoryManageOpen(true)} className="gap-2">
              <Settings2 className="h-4 w-4" />
              分类管理
            </Button>
          )}
          <Button variant="outline" onClick={() => setInstallSheetOpen(true)} className="gap-2">
            <Download className="h-4 w-4" />
            从能力库安装
          </Button>
          <Button onClick={() => setCreateDialogOpen(true)} className="gap-2">
            <PlusCircle className="h-4 w-4" />
            创建 Agent
          </Button>
        </div>
      </div>

      {/* 搜索和筛选栏 */}
      <div className="flex shrink-0 flex-col sm:flex-row gap-4 items-start sm:items-center justify-between">
        <div className="flex items-center gap-2 flex-1">
          <div className="relative flex-1 max-w-md">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="搜索 Agent 名称..."
              className="pl-10"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
            />
          </div>

          {/* 标签筛选 */}
          <Popover open={tagFilterOpen} onOpenChange={setTagFilterOpen}>
            <PopoverTrigger asChild>
              <Button variant="outline" className="gap-2 min-w-[120px]">
                <Tag className="h-4 w-4" />
                {selectedTags.length > 0 ? (
                  <span className="flex items-center gap-1">
                    标签
                    <Badge variant="secondary" className="h-5 px-1.5 text-xs">
                      {selectedTags.length}
                    </Badge>
                  </span>
                ) : (
                  <span>标签筛选</span>
                )}
                <ChevronDown className="h-3.5 w-3.5 opacity-50" />
              </Button>
            </PopoverTrigger>
            <PopoverContent className="w-64 p-0" align="start">
              <div className="p-3 border-b">
                <div className="flex items-center justify-between">
                  <span className="text-sm font-medium">选择标签</span>
                  {selectedTags.length > 0 && (
                    <Button
                      variant="ghost"
                      size="sm"
                      className="h-6 px-2 text-xs"
                      onClick={() => setSelectedTags([])}
                    >
                      清除
                    </Button>
                  )}
                </div>
              </div>
              <div className="max-h-[280px] overflow-y-auto p-2 space-y-1">
                {tagListData && tagListData.length > 0 ? (
                  tagListData.map((tag) => (
                    <label
                      key={tag.ID}
                      className="flex items-center gap-2 px-2 py-1.5 rounded-md hover:bg-muted cursor-pointer"
                    >
                      <Checkbox
                        checked={selectedTags.includes(tag.ID)}
                        onCheckedChange={(checked) => {
                          if (checked) {
                            setSelectedTags([...selectedTags, tag.ID])
                          } else {
                            setSelectedTags(selectedTags.filter((id) => id !== tag.ID))
                          }
                        }}
                      />
                      <Tag className="h-3 w-3 text-muted-foreground flex-shrink-0" />
                      <span className="text-sm truncate">{tag.name}</span>
                    </label>
                  ))
                ) : (
                  <p className="text-sm text-muted-foreground text-center py-4">暂无标签</p>
                )}
              </div>
            </PopoverContent>
          </Popover>

          {/* 已选标签显示 */}
          {selectedTags.length > 0 && (
            <div className="hidden md:flex items-center gap-1">
              {tagListData
                ?.filter((tag) => selectedTags.includes(tag.ID))
                .slice(0, 3)
                .map((tag) => (
                  <Badge key={tag.ID} variant="secondary" className="gap-1 pr-1">
                    {tag.name}
                    <button
                      className="ml-0.5 rounded-full p-0.5 hover:bg-muted-foreground/20"
                      onClick={() => setSelectedTags(selectedTags.filter((id) => id !== tag.ID))}
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </Badge>
                ))}
              {selectedTags.length > 3 && (
                <span className="text-xs text-muted-foreground">+{selectedTags.length - 3}</span>
              )}
            </div>
          )}
        </div>
        <div className="flex items-center gap-2">
          {/* 排序仅平铺模式有意义（分类展示下每组按最新预览） */}
          {!groupByCategory && (
            <Select value={sortBy} onValueChange={(v) => setSortBy(v as SortOption)}>
              <SelectTrigger className="w-[140px]">
                <SortDesc className="h-4 w-4 mr-2" />
                <SelectValue placeholder="排序方式" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="newest">最新创建</SelectItem>
                <SelectItem value="oldest">最早创建</SelectItem>
                <SelectItem value="name">名称排序</SelectItem>
              </SelectContent>
            </Select>
          )}
          <Button
            variant={groupByCategory ? 'secondary' : 'outline'}
            className="gap-2"
            onClick={() => setGroupByCategory((prev) => !prev)}
          >
            <Layers className="h-4 w-4" />
            分类
          </Button>
          <div className="flex items-center border rounded-md">
            <Button
              variant={viewMode === 'grid' ? 'secondary' : 'ghost'}
              size="icon"
              className="h-9 w-9 rounded-none rounded-l-md"
              onClick={() => setViewMode('grid')}
            >
              <LayoutGrid className="h-4 w-4" />
            </Button>
            <Button
              variant={viewMode === 'list' ? 'secondary' : 'ghost'}
              size="icon"
              className="h-9 w-9 rounded-none rounded-r-md"
              onClick={() => setViewMode('list')}
            >
              <List className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </div>

      {groupByCategory && (groupData?.length ?? 0) > 0 && (
        <div className="scrollbar-none flex shrink-0 gap-2 overflow-x-auto pb-1">
          <Button
            variant={effectiveSelectedCategory === 'all' ? 'default' : 'outline'}
            onClick={() => setSelectedCategory('all')}
            className="shrink-0"
          >
            全部分类
          </Button>
          {groupData?.map((group) => {
            const key = group.category?.key ?? 'other'
            return (
              <Button
                key={key}
                variant="outline"
                onClick={() => setSelectedCategory(key)}
                className={`shrink-0 gap-2 ${getAgentCategoryToneClass(
                  group.category?.tone ?? 'slate',
                  effectiveSelectedCategory === key
                )}`}
              >
                <span>{group.category?.icon || '🤖'}</span>
                {group.category?.name ?? '其他智能体'}
                <Badge variant="secondary" className="h-5 px-1.5">
                  {group.total}
                </Badge>
              </Button>
            )
          })}
        </div>
      )}

      {/* Agent 列表区域：滚动条默认隐藏，hover 时才显现 */}
      <div className="scrollbar-hover min-h-0 flex-1 overflow-y-auto pr-1">
        {(() => {
          const isLoading = groupByCategory ? isLoadingGroups : isLoadingAgents
          const error = groupByCategory ? groupError : agentError
          const isEmpty = groupByCategory ? visibleGroups.length === 0 : agents.length === 0

          // 加载骨架
          if (isLoading) {
            return (
              <div className={gridClass(viewMode)}>
                {Array.from({ length: 8 }).map((_, i) => (
                  <AgentCardSkeleton key={i} viewMode={viewMode} />
                ))}
              </div>
            )
          }

          // 错误
          if (error) {
            return (
              <div className="flex flex-col items-center justify-center py-20 gap-4">
                <div className="p-4 rounded-full bg-destructive/10">
                  <Bot className="h-8 w-8 text-destructive" />
                </div>
                <p className="text-destructive">加载失败: {error.message}</p>
                <Button
                  variant="outline"
                  onClick={() =>
                    queryClient.invalidateQueries({
                      queryKey: [groupByCategory ? 'agentCategoryGroups' : 'agents'],
                    })
                  }
                >
                  重试
                </Button>
              </div>
            )
          }

          // 空态
          if (isEmpty) {
            return (
              <div className="flex flex-col items-center justify-center py-20 gap-4 border-2 border-dashed rounded-xl">
                <div className="p-4 rounded-full bg-muted">
                  <Bot className="h-12 w-12 text-muted-foreground" />
                </div>
                <div className="text-center space-y-2">
                  <h3 className="text-lg font-medium">
                    {searchQuery || selectedTags.length > 0
                      ? '没有找到匹配的 Agent'
                      : '还没有创建 Agent'}
                  </h3>
                  <p className="text-muted-foreground max-w-sm">
                    {searchQuery || selectedTags.length > 0
                      ? '请尝试修改搜索关键词或筛选条件'
                      : '创建您的第一个 Agent，开启智能对话体验'}
                  </p>
                </div>
                {!searchQuery && selectedTags.length === 0 && (
                  <Button onClick={() => setCreateDialogOpen(true)} className="mt-2 gap-2">
                    <PlusCircle className="h-4 w-4" />
                    创建第一个 Agent
                  </Button>
                )}
              </div>
            )
          }

          // 分类展示：每个标签一个区块（预览 + 展开看全部）
          if (groupByCategory) {
            return (
              <div className="space-y-10">
                {visibleGroups.map((group) => (
                  <CategorySectionInner
                    key={group.category ? `category-${group.category.ID}` : 'uncategorized'}
                    group={group}
                    searchQuery={searchQuery}
                    selectedTags={selectedTags}
                    viewMode={viewMode}
                    renderCard={renderAgentCard}
                  />
                ))}
              </div>
            )
          }

          // 平铺：无限滚动
          return (
            <>
              {renderAgentGrid(agents)}
              <div ref={scrollTriggerRef} className="h-16 flex justify-center items-center mt-4">
                {isFetchingNextPage && <Loader2 className="h-6 w-6 animate-spin text-primary" />}
                {!hasNextPage && agents.length > 0 && (
                  <p className="text-muted-foreground text-sm">已加载全部 {totalAgents} 个 Agent</p>
                )}
              </div>
            </>
          )
        })()}
      </div>

      {/* 删除确认对话框 */}
      <AlertDialog
        open={deleteConfirm.show}
        onOpenChange={(open) => !open && setDeleteConfirm({ show: false, agent: null })}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除 Agent</AlertDialogTitle>
            <AlertDialogDescription>
              您确定要删除 Agent "{deleteConfirm.agent?.name || '未命名Agent'}" 吗？此操作无法撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={confirmDelete}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              确认删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* 创建 Agent 弹窗 */}
      <CreateAgentDialog open={createDialogOpen} onOpenChange={setCreateDialogOpen} />

      {/* 标签管理弹窗 */}
      <TagManageDialog open={tagManageDialogOpen} onOpenChange={setTagManageDialogOpen} />
      <CapabilityInstallSheet open={installSheetOpen} onOpenChange={setInstallSheetOpen} />
      <AgentCategoryManageSheet
        open={categoryManageOpen}
        onOpenChange={setCategoryManageOpen}
      />
    </div>
  )
}
