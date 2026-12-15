import { useDeferredValue, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  BookOpen,
  Eye,
  LayoutGrid,
  List as ListIcon,
  Loader2,
  Lock,
  Pencil,
  Plus,
  Search,
  Trash2,
  Users,
} from 'lucide-react'
import { toast } from 'sonner'
import { PageHeader } from '@/components/ui/page-header'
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
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { skillToneStyle } from '../lib/skill-tone'
import { useAuthStore } from '@/store/auth.store'
import { cn } from '@/lib/utils'
import type { AgentSkill, SkillVisibilityScope } from '../types'
import {
  assignAgentSkillCategory,
  deleteAgentSkill,
  deleteAgentSkillByIds,
  getAgentCategoryList,
  getAgentSkillList,
  updateAgentSkill,
} from '../api'

type StatusFilter = 'all' | '1' | '0'
type ScopeFilter = 'all' | 'organization' | 'private'
type ViewMode = 'card' | 'table'

const VIEW_STORAGE_KEY = 'agent-skill-center-view'
const PAGE_SIZE_OPTIONS = [12, 24, 48, 96]

const SCOPE_TABS: Array<{ value: ScopeFilter; label: string }> = [
  { value: 'all', label: '全部' },
  { value: 'organization', label: '团队共享' },
  { value: 'private', label: '我的私有' },
]

const toErrorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}

const formatDateTime = (value?: string) => {
  if (!value) {
    return '—'
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '—'
  }

  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const getSkillStatusText = (status?: number) => (status === 0 ? '已禁用' : '已启用')

/** 老数据（可见范围列默认值时期）落的是 organization，缺省按团队共享展示 */
const getSkillScope = (skill: Pick<AgentSkill, 'visibilityScope'>): SkillVisibilityScope =>
  skill.visibilityScope === 'private' ? 'private' : 'organization'

function ScopeBadge({ scope, className }: { scope: SkillVisibilityScope; className?: string }) {
  if (scope === 'private') {
    return (
      <Badge
        variant="outline"
        className={cn('gap-1 border-border/70 font-normal text-muted-foreground', className)}
      >
        <Lock className="h-3 w-3" />
        个人
      </Badge>
    )
  }
  return (
    <Badge
      className={cn(
        'gap-1 border-transparent bg-primary/10 font-normal text-primary hover:bg-primary/10',
        className
      )}
    >
      <Users className="h-3 w-3" />
      团队共享
    </Badge>
  )
}

export function AgentSkillPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const currentUser = useAuthStore((state) => state.user)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(12)
  const [keyword, setKeyword] = useState('')
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all')
  const [scopeFilter, setScopeFilter] = useState<ScopeFilter>('all')
  const [viewMode, setViewMode] = useState<ViewMode>(() =>
    localStorage.getItem(VIEW_STORAGE_KEY) === 'table' ? 'table' : 'card'
  )
  const [selectedIds, setSelectedIds] = useState<number[]>([])
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deletingSkill, setDeletingSkill] = useState<AgentSkill | null>(null)
  const [togglingSkillId, setTogglingSkillId] = useState<number | null>(null)

  const deferredKeyword = useDeferredValue(keyword.trim())

  /** 管理权限(编辑/删除/查看详情)：优先用后端下发的 canManage；老响应兜底本地判定(创建者或超管) */
  const canManageSkill = (skill: AgentSkill) => {
    if (skill.canManage != null) return skill.canManage
    if (!currentUser) return false
    if (currentUser.authorityId === 888) return true
    return skill.createdBy != null && skill.createdBy === currentUser.ID
  }

  const searchParams = useMemo(() => {
    return {
      page,
      pageSize,
      name: deferredKeyword || undefined,
      status: statusFilter === 'all' ? undefined : Number(statusFilter),
      scope: scopeFilter === 'all' ? undefined : scopeFilter,
    }
  }, [deferredKeyword, page, pageSize, statusFilter, scopeFilter])

  const { data, isLoading, isFetching } = useQuery({
    queryKey: ['agentSkillList', searchParams],
    queryFn: () => getAgentSkillList(searchParams),
  })

  const invalidateSkillQueries = () => {
    queryClient.invalidateQueries({ queryKey: ['agentSkillList'] })
    queryClient.invalidateQueries({ queryKey: ['agentSkills', 'all'] })
    queryClient.invalidateQueries({ queryKey: ['agentSkillCatalog', 'all'] })
  }

  const deleteMutation = useMutation({
    mutationFn: deleteAgentSkill,
    onSuccess: () => {
      toast.success('技能删除成功')
      setDeleteDialogOpen(false)
      setDeletingSkill(null)
      invalidateSkillQueries()
    },
    onError: (error: unknown) => {
      toast.error(toErrorMessage(error, '技能删除失败'))
    },
  })

  const batchDeleteMutation = useMutation({
    mutationFn: deleteAgentSkillByIds,
    onSuccess: () => {
      toast.success('批量删除成功')
      setSelectedIds([])
      invalidateSkillQueries()
    },
    onError: (error: unknown) => {
      toast.error(toErrorMessage(error, '批量删除失败'))
    },
  })

  const batchToggleMutation = useMutation({
    mutationFn: async (payload: { ids: number[]; status: 0 | 1 }) => {
      const targetSkills = list.filter((skill) => payload.ids.includes(skill.ID))
      await Promise.all(
        targetSkills.map((skill) =>
          updateAgentSkill({
            id: skill.ID,
            name: skill.name,
            description: skill.description || '',
            content: skill.content,
            status: payload.status,
            visibilityScope: getSkillScope(skill),
            files: skill.files ?? [], // update 整体覆盖:不带会清空技能文件
            categoryID: skill.categoryID ?? undefined, // 不带 = 后端保持原分类，绝不能因为开关状态把归类抹掉
          })
        )
      )
    },
    onSuccess: (_data, variables) => {
      toast.success(variables.status === 1 ? '批量启用成功' : '批量禁用成功')
      setSelectedIds([])
      invalidateSkillQueries()
    },
    onError: (error: unknown) => {
      toast.error(toErrorMessage(error, '批量更新状态失败'))
    },
  })

  const toggleStatusMutation = useMutation({
    mutationFn: updateAgentSkill,
    onMutate: (payload) => {
      setTogglingSkillId(payload.id)
    },
    onSuccess: (_data, variables) => {
      toast.success(variables.status === 1 ? '技能已启用' : '技能已禁用')
      invalidateSkillQueries()
    },
    onError: (error: unknown) => {
      toast.error(toErrorMessage(error, '状态切换失败'))
    },
    onSettled: () => {
      setTogglingSkillId(null)
    },
  })

  const list = data?.list || []
  const total = data?.total || 0
  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const filtersActive =
    Boolean(keyword.trim()) || statusFilter !== 'all' || scopeFilter !== 'all'
  // 批量归类：分类目录与智能体共用，只列启用中的（已归入停用分类的技能保持原值，不在这里被动改掉）
  const [categoryDialogOpen, setCategoryDialogOpen] = useState(false)
  const [pendingCategoryId, setPendingCategoryId] = useState('0')
  const { data: categories = [] } = useQuery({
    queryKey: ['agentCategories', 'enabled'],
    queryFn: () => getAgentCategoryList(false),
    staleTime: 5 * 60 * 1000,
  })

  const batchCategoryMutation = useMutation({
    mutationFn: assignAgentSkillCategory,
    onSuccess: () => {
      toast.success('批量归类成功')
      setCategoryDialogOpen(false)
      setSelectedIds([])
      invalidateSkillQueries()
    },
    onError: (error: unknown) => {
      toast.error(toErrorMessage(error, '批量归类失败'))
    },
  })

  const selectedCount = selectedIds.length
  const selectedDeletableCount = list.filter(
    (skill) => selectedIds.includes(skill.ID) && (skill.usageCount || 0) === 0
  ).length
  const isBatchOperating =
    batchDeleteMutation.isPending || batchToggleMutation.isPending || batchCategoryMutation.isPending
  const allSelected = list.length > 0 && list.every((skill) => selectedIds.includes(skill.ID))
  // 首次空态：还没有任何技能且未筛选，隐藏筛选工具直接给创建引导
  const isFirstTimeEmpty = !isLoading && total === 0 && !filtersActive

  useEffect(() => {
    if (page > totalPages) {
      setPage(totalPages)
    }
  }, [page, totalPages])

  useEffect(() => {
    setSelectedIds([])
  }, [page, deferredKeyword, statusFilter, scopeFilter])

  const switchViewMode = (mode: ViewMode) => {
    setViewMode(mode)
    localStorage.setItem(VIEW_STORAGE_KEY, mode)
  }

  // 详情/编辑是脱壳独立页(blank)，新标签打开，列表状态不丢
  const goCreate = () => window.open('/agent/skill-edit', '_blank')
  const goEdit = (skill: AgentSkill) => window.open(`/agent/skill-edit?id=${skill.ID}`, '_blank')
  const goDetail = (skill: AgentSkill) => window.open(`/agent/skill-detail?id=${skill.ID}`, '_blank')

  const handleToggleStatus = (skill: AgentSkill, checked: boolean) => {
    toggleStatusMutation.mutate({
      id: skill.ID,
      name: skill.name,
      description: skill.description || '',
      content: skill.content,
      status: checked ? 1 : 0,
      visibilityScope: getSkillScope(skill),
      files: skill.files ?? [], // update 整体覆盖:不带会清空技能文件
    })
  }

  const toggleSelectAll = (checked: boolean) => {
    setSelectedIds(checked ? list.map((skill) => skill.ID) : [])
  }

  const toggleSelectOne = (skillId: number, checked: boolean) => {
    setSelectedIds((prev) =>
      checked ? [...new Set([...prev, skillId])] : prev.filter((id) => id !== skillId)
    )
  }

  const handleBatchToggle = (status: 0 | 1) => {
    if (selectedIds.length === 0) {
      toast.error('请先选择技能')
      return
    }

    batchToggleMutation.mutate({ ids: selectedIds, status })
  }

  const handleBatchDelete = () => {
    const deletableIds = list
      .filter((skill) => selectedIds.includes(skill.ID) && (skill.usageCount || 0) === 0)
      .map((skill) => skill.ID)

    if (deletableIds.length === 0) {
      toast.error('所选技能均存在引用，无法删除')
      return
    }

    batchDeleteMutation.mutate(deletableIds)
  }

  const renderSkillCard = (skill: AgentSkill) => {
    const scope = getSkillScope(skill)
    const manageable = canManageSkill(skill)
    const isDeleteDisabled = (skill.usageCount || 0) > 0
    const isTogglePending = togglingSkillId === skill.ID
    const fileCount = skill.files?.length || 0

    return (
      <div
        key={skill.ID}
        role={manageable ? 'button' : undefined}
        tabIndex={manageable ? 0 : undefined}
        title={manageable ? undefined : '团队共享技能，仅创建者可查看详情'}
        onClick={() => {
          if (manageable) goDetail(skill)
        }}
        onKeyDown={(event) => {
          if (manageable && event.key === 'Enter') goDetail(skill)
        }}
        className={cn(
          'group relative flex flex-col gap-3 rounded-2xl border border-border/70 bg-background p-4 text-left transition-all',
          manageable &&
            'cursor-pointer hover:-translate-y-0.5 hover:border-primary/30 hover:shadow-[0_8px_24px_-12px_rgb(0_0_0/0.15)]',
          skill.status === 0 && 'opacity-70'
        )}
      >
        <div className="flex items-start gap-3">
          <div
            className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-base font-semibold"
            style={skillToneStyle(skill.name)}
          >
            {(skill.name || '?').charAt(0).toUpperCase()}
          </div>
          <div className="min-w-0 flex-1">
            <div className="truncate font-medium leading-6">{skill.name}</div>
            <div className="mt-1 flex flex-wrap items-center gap-1.5">
              <ScopeBadge scope={scope} className="h-5 px-1.5 text-[11px]" />
              {skill.status === 0 ? (
                <Badge variant="secondary" className="h-5 px-1.5 text-[11px] font-normal">
                  已禁用
                </Badge>
              ) : null}
            </div>
          </div>
        </div>

        {/* 悬浮操作：absolute 不占位，避免把标题/徽章挤成竖排 */}
        <div
          className="absolute right-3 top-3 z-10 hidden items-center gap-0.5 rounded-lg border border-border/60 bg-background p-0.5 shadow-sm group-hover:flex"
          onClick={(event) => event.stopPropagation()}
        >
          <Tooltip>
            <TooltipTrigger asChild>
              <span>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-8 w-8"
                  disabled={!manageable}
                  onClick={() => goEdit(skill)}
                >
                  <Pencil className="h-4 w-4" />
                </Button>
              </span>
            </TooltipTrigger>
            <TooltipContent>{manageable ? '编辑' : '仅创建者可编辑'}</TooltipContent>
          </Tooltip>
          <Tooltip>
            <TooltipTrigger asChild>
              <span>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-8 w-8"
                  disabled={!manageable || isDeleteDisabled}
                  onClick={() => {
                    setDeletingSkill(skill)
                    setDeleteDialogOpen(true)
                  }}
                >
                  <Trash2 className="h-4 w-4 text-destructive" />
                </Button>
              </span>
            </TooltipTrigger>
            <TooltipContent>
              {!manageable
                ? '仅创建者可删除'
                : isDeleteDisabled
                  ? `被 ${skill.usageCount} 个智能体引用，不可删除`
                  : '删除'}
            </TooltipContent>
          </Tooltip>
        </div>

        <p className="line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground">
          {skill.description?.trim() || '暂无描述'}
        </p>

        <div className="mt-auto flex items-center justify-between border-t border-border/50 pt-3 text-xs text-muted-foreground">
          <div className="flex items-center gap-3">
            <span>被引用 {skill.usageCount || 0}</span>
            {fileCount > 0 ? <span>文件 {fileCount + 1}</span> : null}
            <span>{formatDateTime(skill.UpdatedAt)}</span>
          </div>
          <div onClick={(event) => event.stopPropagation()}>
            {isTogglePending ? (
              <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />
            ) : (
              <Switch
                checked={skill.status !== 0}
                disabled={!canManageSkill(skill)}
                onCheckedChange={(checked) => handleToggleStatus(skill, checked)}
              />
            )}
          </div>
        </div>
      </div>
    )
  }

  // 一屏高度锚定（详见 AGENTS.md「一屏页面布局」）：父级 MainLayout 是 min-h-svh 非定高，
  // h-full 解析不出会被撑开；按真实 chrome 反推（base 80 / md 112），padding 由父级 <main> 提供。
  return (
    <div className="flex h-[calc(100dvh-80px)] flex-col gap-6 overflow-hidden md:h-[calc(100dvh-112px)]">
      <PageHeader
        className="shrink-0"
        title="Skills 中心"
        description="团队共享与个人 Skills 的统一管理：个人技能自动在你的会话生效，团队共享技能可挂载到任意智能体。"
      >
        <Button onClick={goCreate}>
          <Plus className="mr-2 h-4 w-4" />
          新建 Skill
        </Button>
      </PageHeader>

      <Card className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl border-border/70 py-0 shadow-sm">
        <CardContent className="flex min-h-0 flex-1 flex-col gap-5 p-4 sm:p-6">
          {isFirstTimeEmpty ? (
            <div className="flex flex-1 flex-col items-center justify-center gap-4 text-center">
              <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-primary/10">
                <BookOpen className="h-7 w-7 text-primary" />
              </div>
              <div className="space-y-1.5">
                <p className="text-base font-medium">还没有任何 Skill</p>
                <p className="max-w-md text-sm text-muted-foreground">
                  Skill 是一份可复用的技能说明（SKILL.md + 脚本/参考文件）。创建后可以设为个人专用，
                  也可以共享给整个团队，在智能体和会话中挂载使用。
                </p>
              </div>
              <Button onClick={goCreate}>
                <Plus className="mr-2 h-4 w-4" />
                创建第一个 Skill
              </Button>
            </div>
          ) : (
            <>
              <div className="flex shrink-0 flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                <div className="flex flex-1 flex-col gap-3 sm:flex-row sm:items-center">
                  <div className="flex shrink-0 items-center gap-1 rounded-lg border border-border/60 bg-muted/30 p-1">
                    {SCOPE_TABS.map((tab) => (
                      <button
                        key={tab.value}
                        type="button"
                        onClick={() => {
                          setScopeFilter(tab.value)
                          setPage(1)
                        }}
                        className={cn(
                          'rounded-md px-3 py-1.5 text-sm transition-colors',
                          scopeFilter === tab.value
                            ? 'bg-background font-medium text-foreground shadow-sm'
                            : 'text-muted-foreground hover:text-foreground'
                        )}
                      >
                        {tab.label}
                      </button>
                    ))}
                  </div>
                  <div className="relative flex-1 sm:max-w-xs">
                    <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                    <Input
                      value={keyword}
                      onChange={(event) => {
                        setKeyword(event.target.value)
                        setPage(1)
                      }}
                      placeholder="搜索技能名称"
                      className="h-9 rounded-lg border-border/60 bg-background pl-9 shadow-none"
                    />
                  </div>
                  <Select
                    value={statusFilter}
                    onValueChange={(value: StatusFilter) => {
                      setStatusFilter(value)
                      setPage(1)
                    }}
                  >
                    <SelectTrigger className="h-9 w-full rounded-lg border-border/60 bg-background sm:w-[130px]">
                      <SelectValue placeholder="筛选状态" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="all">全部状态</SelectItem>
                      <SelectItem value="1">已启用</SelectItem>
                      <SelectItem value="0">已禁用</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div className="flex items-center gap-3">
                  <div className="flex items-center gap-2 text-sm text-muted-foreground">
                    <span>共 {total} 条</span>
                    {isFetching ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
                  </div>
                  <div className="flex items-center gap-1 rounded-lg border border-border/60 bg-muted/30 p-1">
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <button
                          type="button"
                          onClick={() => switchViewMode('card')}
                          className={cn(
                            'rounded-md p-1.5 transition-colors',
                            viewMode === 'card'
                              ? 'bg-background text-foreground shadow-sm'
                              : 'text-muted-foreground hover:text-foreground'
                          )}
                        >
                          <LayoutGrid className="h-4 w-4" />
                        </button>
                      </TooltipTrigger>
                      <TooltipContent>卡片视图</TooltipContent>
                    </Tooltip>
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <button
                          type="button"
                          onClick={() => switchViewMode('table')}
                          className={cn(
                            'rounded-md p-1.5 transition-colors',
                            viewMode === 'table'
                              ? 'bg-background text-foreground shadow-sm'
                              : 'text-muted-foreground hover:text-foreground'
                          )}
                        >
                          <ListIcon className="h-4 w-4" />
                        </button>
                      </TooltipTrigger>
                      <TooltipContent>表格视图</TooltipContent>
                    </Tooltip>
                  </div>
                </div>
              </div>

              {viewMode === 'table' && selectedCount > 0 ? (
                <div className="flex shrink-0 flex-col gap-2 rounded-xl border border-primary/30 bg-primary/5 px-4 py-2.5 sm:flex-row sm:items-center sm:justify-between">
                  <div className="text-sm">
                    已选择 <span className="font-semibold text-foreground">{selectedCount}</span> 项
                    {selectedDeletableCount < selectedCount ? (
                      <span className="text-muted-foreground">
                        （{selectedCount - selectedDeletableCount} 项因被引用不可删除）
                      </span>
                    ) : null}
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={isBatchOperating}
                      onClick={() => handleBatchToggle(1)}
                    >
                      {batchToggleMutation.isPending ? (
                        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      ) : null}
                      批量启用
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={isBatchOperating}
                      onClick={() => handleBatchToggle(0)}
                    >
                      批量禁用
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={isBatchOperating}
                      onClick={() => {
                        setPendingCategoryId('0')
                        setCategoryDialogOpen(true)
                      }}
                    >
                      {batchCategoryMutation.isPending ? (
                        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      ) : null}
                      批量归类
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={selectedDeletableCount === 0 || isBatchOperating}
                      onClick={handleBatchDelete}
                    >
                      {batchDeleteMutation.isPending ? (
                        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      ) : null}
                      批量删除
                    </Button>
                    <Button variant="ghost" size="sm" onClick={() => setSelectedIds([])}>
                      取消选择
                    </Button>
                  </div>
                </div>
              ) : null}

              {viewMode === 'card' ? (
                <div className="min-h-0 flex-1 overflow-y-auto">
                  {isLoading ? (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4">
                      {Array.from({ length: 8 }).map((_, index) => (
                        <div
                          key={index}
                          className="flex flex-col gap-3 rounded-2xl border border-border/70 p-4"
                        >
                          <div className="flex items-center gap-3">
                            <Skeleton className="h-10 w-10 rounded-xl" />
                            <div className="flex-1 space-y-2">
                              <Skeleton className="h-4 w-2/3" />
                              <Skeleton className="h-3 w-1/3" />
                            </div>
                          </div>
                          <Skeleton className="h-10 w-full" />
                          <Skeleton className="h-4 w-1/2" />
                        </div>
                      ))}
                    </div>
                  ) : list.length === 0 ? (
                    <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
                      没有符合条件的技能
                    </div>
                  ) : (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4">
                      {list.map(renderSkillCard)}
                    </div>
                  )}
                </div>
              ) : (
                <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border/70 bg-background">
                  <div className="flex-1 overflow-y-auto">
                    {/* table-fixed + 描述列吃剩余宽度：列宽总和恒等于容器宽，杜绝横向滚动条 */}
                    <Table className="table-fixed">
                      <TableHeader className="sticky top-0 z-10 bg-background [&_th]:bg-background">
                        <TableRow className="bg-muted/20 hover:bg-muted/20">
                          <TableHead className="w-10">
                            <Checkbox
                              checked={allSelected}
                              onCheckedChange={(checked) => toggleSelectAll(checked === true)}
                            />
                          </TableHead>
                          <TableHead className="w-[230px]">技能名称</TableHead>
                          <TableHead className="w-[110px]">可见范围</TableHead>
                          <TableHead>描述</TableHead>
                          <TableHead className="w-[70px]">状态</TableHead>
                          <TableHead className="w-[64px] text-center">被引用</TableHead>
                          <TableHead className="hidden w-[150px] xl:table-cell">更新时间</TableHead>
                          <TableHead className="w-[124px] text-right">操作</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {isLoading ? (
                          Array.from({ length: 5 }).map((_, index) => (
                            <TableRow key={index}>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-5" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-32" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-16" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-full max-w-[420px]" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-24" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="mx-auto h-5 w-10" />
                              </TableCell>
                              <TableCell className="hidden py-4 xl:table-cell">
                                <Skeleton className="h-5 w-32" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="ml-auto h-8 w-24" />
                              </TableCell>
                            </TableRow>
                          ))
                        ) : list.length === 0 ? (
                          <TableRow>
                            <TableCell
                              colSpan={8}
                              className="h-40 text-center text-sm text-muted-foreground"
                            >
                              没有符合条件的技能
                            </TableCell>
                          </TableRow>
                        ) : (
                          list.map((skill) => {
                            const manageable = canManageSkill(skill)
                            const isDeleteDisabled = (skill.usageCount || 0) > 0
                            const isTogglePending = togglingSkillId === skill.ID

                            return (
                              <TableRow
                                key={skill.ID}
                                className={cn(
                                  'transition-colors hover:bg-muted/20',
                                  manageable && 'cursor-pointer'
                                )}
                                onClick={() => {
                                  if (manageable) goDetail(skill)
                                }}
                              >
                                <TableCell
                                  className="py-4 align-top"
                                  onClick={(event) => event.stopPropagation()}
                                >
                                  <Checkbox
                                    checked={selectedIds.includes(skill.ID)}
                                    onCheckedChange={(checked) =>
                                      toggleSelectOne(skill.ID, checked === true)
                                    }
                                  />
                                </TableCell>
                                <TableCell className="py-4 align-top">
                                  <div className="flex items-center gap-2.5">
                                    <div
                                      className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-sm font-semibold"
                                      style={skillToneStyle(skill.name)}
                                    >
                                      {(skill.name || '?').charAt(0).toUpperCase()}
                                    </div>
                                    <div className="min-w-0">
                                      <div className="truncate font-medium">{skill.name}</div>
                                      <div className="mt-0.5 text-xs text-muted-foreground">
                                        ID: {skill.ID}
                                      </div>
                                    </div>
                                  </div>
                                </TableCell>
                                <TableCell className="py-4 align-top">
                                  <ScopeBadge scope={getSkillScope(skill)} />
                                </TableCell>
                                <TableCell className="py-4 align-top text-sm text-muted-foreground">
                                  <div className="line-clamp-2 leading-6">
                                    {skill.description?.trim() || '—'}
                                  </div>
                                </TableCell>
                                <TableCell
                                  className="py-4 align-top"
                                  onClick={(event) => event.stopPropagation()}
                                >
                                  {isTogglePending ? (
                                    <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />
                                  ) : (
                                    <Tooltip>
                                      <TooltipTrigger asChild>
                                        <span>
                                          <Switch
                                            checked={skill.status !== 0}
                                            disabled={!manageable}
                                            onCheckedChange={(checked) =>
                                              handleToggleStatus(skill, checked)
                                            }
                                          />
                                        </span>
                                      </TooltipTrigger>
                                      <TooltipContent>
                                        {getSkillStatusText(skill.status)}
                                      </TooltipContent>
                                    </Tooltip>
                                  )}
                                </TableCell>
                                <TableCell className="py-4 text-center align-top font-medium">
                                  {skill.usageCount || 0}
                                </TableCell>
                                <TableCell className="hidden py-4 align-top text-sm text-muted-foreground xl:table-cell">
                                  {formatDateTime(skill.UpdatedAt)}
                                </TableCell>
                                <TableCell
                                  className="py-4 align-top"
                                  onClick={(event) => event.stopPropagation()}
                                >
                                  <div className="flex justify-end gap-0.5">
                                    <Tooltip>
                                      <TooltipTrigger asChild>
                                        <span>
                                          <Button
                                            variant="ghost"
                                            size="icon"
                                            className="h-8 w-8"
                                            disabled={!manageable}
                                            onClick={() => goDetail(skill)}
                                          >
                                            <Eye className="h-4 w-4" />
                                          </Button>
                                        </span>
                                      </TooltipTrigger>
                                      <TooltipContent>
                                        {manageable ? '详情' : '团队共享技能，仅创建者可查看详情'}
                                      </TooltipContent>
                                    </Tooltip>
                                    <Tooltip>
                                      <TooltipTrigger asChild>
                                        <span>
                                          <Button
                                            variant="ghost"
                                            size="icon"
                                            className="h-8 w-8"
                                            disabled={!manageable}
                                            onClick={() => goEdit(skill)}
                                          >
                                            <Pencil className="h-4 w-4" />
                                          </Button>
                                        </span>
                                      </TooltipTrigger>
                                      <TooltipContent>
                                        {manageable ? '编辑' : '仅创建者或管理员可编辑'}
                                      </TooltipContent>
                                    </Tooltip>
                                    <Tooltip>
                                      <TooltipTrigger asChild>
                                        <span>
                                          <Button
                                            variant="ghost"
                                            size="icon"
                                            className="h-8 w-8"
                                            disabled={!manageable || isDeleteDisabled}
                                            onClick={() => {
                                              setDeletingSkill(skill)
                                              setDeleteDialogOpen(true)
                                            }}
                                          >
                                            <Trash2 className="h-4 w-4 text-destructive" />
                                          </Button>
                                        </span>
                                      </TooltipTrigger>
                                      <TooltipContent>
                                        {!manageable
                                          ? '仅创建者或管理员可删除'
                                          : isDeleteDisabled
                                            ? `被 ${skill.usageCount} 个智能体引用，不可删除`
                                            : '删除'}
                                      </TooltipContent>
                                    </Tooltip>
                                  </div>
                                </TableCell>
                              </TableRow>
                            )
                          })
                        )}
                      </TableBody>
                    </Table>
                  </div>
                </div>
              )}

              {total > 0 && (
                <div className="shrink-0 border-t border-border/50 pt-4">
                  <CustomPagination
                    current={page}
                    pageSize={pageSize}
                    total={total}
                    pageSizeOptions={PAGE_SIZE_OPTIONS}
                    onChange={(nextPage, nextSize) => {
                      setPage(nextPage)
                      if (nextSize !== pageSize) {
                        setPageSize(nextSize)
                      }
                    }}
                  />
                </div>
              )}
            </>
          )}
        </CardContent>
      </Card>

      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent className="overflow-hidden p-0">
          <AlertDialogHeader className="border-b bg-muted/20 px-6 py-5">
            <AlertDialogTitle>确认删除技能？</AlertDialogTitle>
            <AlertDialogDescription>
              {deletingSkill
                ? `删除后不可恢复，你将移除技能「${deletingSkill.name}」。`
                : '删除后不可恢复。'}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter className="px-6 py-4">
            <AlertDialogCancel onClick={() => setDeletingSkill(null)}>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => deletingSkill?.ID && deleteMutation.mutate(deletingSkill.ID)}
              disabled={deleteMutation.isPending}
            >
              {deleteMutation.isPending ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
              确认删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* 批量归类：轻量单选操作，用 Dialog 而不是 Sheet */}
      <Dialog open={categoryDialogOpen} onOpenChange={setCategoryDialogOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>批量归类</DialogTitle>
            <DialogDescription>
              把选中的 {selectedCount} 个技能移到同一个一级分类。分类与智能体共用，团队共享技能会
              出现在对话首页对应分类的货架里。只有你创建的技能可以归类，批里混入他人技能会整批失败。
            </DialogDescription>
          </DialogHeader>
          <Select value={pendingCategoryId} onValueChange={setPendingCategoryId}>
            <SelectTrigger>
              <SelectValue placeholder="选择分类" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="0">其他（不归类）</SelectItem>
              {categories.map((category) => (
                <SelectItem key={category.ID} value={String(category.ID)}>
                  {category.icon ? `${category.icon} ` : ''}
                  {category.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <DialogFooter>
            <Button variant="ghost" onClick={() => setCategoryDialogOpen(false)}>
              取消
            </Button>
            <Button
              disabled={batchCategoryMutation.isPending || selectedCount === 0}
              onClick={() =>
                batchCategoryMutation.mutate({
                  ids: selectedIds,
                  categoryID: Number(pendingCategoryId),
                })
              }
            >
              {batchCategoryMutation.isPending ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              确认归类
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
