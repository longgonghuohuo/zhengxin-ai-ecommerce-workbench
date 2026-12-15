import { useEffect, useMemo, useState } from 'react'
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  ArrowLeft,
  Bot,
  ChevronDown,
  ChevronUp,
  FolderOpen,
  Inbox,
  Loader2,
  MoreHorizontal,
  Pencil,
  Plus,
  Search,
  Trash2,
} from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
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
import type { PageResult } from '@/types'
import {
  assignAgentCategory,
  createAgentCategory,
  deleteAgentCategory,
  getAgentCategoryGroups,
  getAgentCategoryList,
  getAgentList,
  reorderAgentCategories,
  updateAgentCategory,
} from '../api'
import type {
  AgentCategory,
  AgentCategoryInput,
  AgentCategoryTone,
  AgentResponse as Agent,
} from '../types'

const PAGE_SIZE = 50
const MAX_ASSIGNMENT_SIZE = 200
const SOURCE_ALL = 'all'
const SOURCE_UNCATEGORIZED = 'uncategorized'
const TARGET_UNCATEGORIZED = 'uncategorized'
const CATEGORY_KEY_PATTERN = /^[a-z][a-z0-9-]{1,63}$/

type ManageView = 'workspace' | 'form'

const emptyForm: AgentCategoryInput = {
  key: '',
  name: '',
  description: '',
  icon: '🤖',
  tone: 'slate',
  sortOrder: 0,
  status: 1,
}

const toneOptions: Array<{ value: AgentCategoryTone; label: string }> = [
  { value: 'blue', label: '蓝色' },
  { value: 'cyan', label: '青色' },
  { value: 'green', label: '绿色' },
  { value: 'amber', label: '琥珀色' },
  { value: 'rose', label: '玫红色' },
  { value: 'slate', label: '灰色' },
]

interface AgentCategoryManageSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

function getAgentCategoryID(agent: Agent): number | null {
  const categoryID = agent.categoryID ?? agent.category?.ID
  return categoryID && categoryID > 0 ? categoryID : null
}

function toCategoryInput(category: AgentCategory): AgentCategoryInput {
  return {
    key: category.key,
    name: category.name,
    description: category.description || '',
    icon: category.icon || '🤖',
    tone: category.tone,
    sortOrder: category.sortOrder,
    status: category.status,
  }
}

function isAgentAlreadyInTarget(agent: Agent, targetCategoryID: string): boolean {
  if (!targetCategoryID) return false
  const categoryID = getAgentCategoryID(agent)
  return targetCategoryID === TARGET_UNCATEGORIZED
    ? categoryID === null
    : categoryID === Number(targetCategoryID)
}

export function AgentCategoryManageSheet({
  open,
  onOpenChange,
}: AgentCategoryManageSheetProps) {
  const queryClient = useQueryClient()
  const [view, setView] = useState<ManageView>('workspace')
  const [editingCategory, setEditingCategory] = useState<AgentCategory | null>(null)
  const [form, setForm] = useState<AgentCategoryInput>(emptyForm)
  const [deleteTarget, setDeleteTarget] = useState<AgentCategory | null>(null)
  const [sourceCategoryID, setSourceCategoryID] = useState(SOURCE_UNCATEGORIZED)
  const [targetCategoryID, setTargetCategoryID] = useState('')
  const [searchQuery, setSearchQuery] = useState('')
  const [selectedAgents, setSelectedAgents] = useState<Map<string, Agent>>(new Map())

  const {
    data: categories = [],
    error: categoryError,
    isLoading: isLoadingCategories,
    refetch: refetchCategories,
  } = useQuery({
    queryKey: ['agentCategories', 'all'],
    queryFn: () => getAgentCategoryList(true),
    enabled: open,
  })

  const {
    data: categoryGroups = [],
    error: categoryGroupError,
    refetch: refetchCategoryGroups,
  } = useQuery({
    queryKey: ['agentCategoryGroups', 'management'],
    queryFn: () => getAgentCategoryGroups({ limit: 1 }),
    enabled: open,
  })

  const sortedCategories = useMemo(
    () => [...categories].sort((a, b) => a.sortOrder - b.sortOrder || a.ID - b.ID),
    [categories]
  )
  const activeCategories = useMemo(
    () => sortedCategories.filter((category) => category.status === 1),
    [sortedCategories]
  )
  const categoryCounts = useMemo(
    () =>
      new Map(
        categoryGroups.flatMap((group) =>
          group.category ? [[group.category.ID, group.total] as const] : []
        )
      ),
    [categoryGroups]
  )
  const uncategorizedCount = useMemo(
    () => categoryGroups.find((group) => !group.category)?.total ?? 0,
    [categoryGroups]
  )
  const totalAgentCount = useMemo(
    () => categoryGroups.reduce((total, group) => total + group.total, 0),
    [categoryGroups]
  )

  const selectedSourceCategory = useMemo(
    () => sortedCategories.find((category) => String(category.ID) === sourceCategoryID),
    [sortedCategories, sourceCategoryID]
  )
  const sourceTitle =
    sourceCategoryID === SOURCE_ALL
      ? '全部智能体'
      : sourceCategoryID === SOURCE_UNCATEGORIZED
        ? '未分类智能体'
        : `${selectedSourceCategory?.name || '当前分类'}智能体`
  const sourceDescription =
    sourceCategoryID === SOURCE_ALL
      ? '跨分类搜索和整理全部智能体。'
      : sourceCategoryID === SOURCE_UNCATEGORIZED
        ? '优先处理还没有一级分类的智能体。'
        : selectedSourceCategory?.description || '查看并整理这个分类下的智能体。'

  useEffect(() => {
    if (!open) return
    setView('workspace')
    setEditingCategory(null)
    setForm(emptyForm)
    setDeleteTarget(null)
    setSourceCategoryID(SOURCE_UNCATEGORIZED)
    setTargetCategoryID('')
    setSearchQuery('')
    setSelectedAgents(new Map())
  }, [open])

  useEffect(() => {
    if (
      sourceCategoryID !== SOURCE_ALL &&
      sourceCategoryID !== SOURCE_UNCATEGORIZED &&
      !sortedCategories.some((category) => String(category.ID) === sourceCategoryID)
    ) {
      setSourceCategoryID(SOURCE_UNCATEGORIZED)
    }
    if (
      targetCategoryID &&
      targetCategoryID !== TARGET_UNCATEGORIZED &&
      !activeCategories.some((category) => String(category.ID) === targetCategoryID)
    ) {
      setTargetCategoryID('')
    }
  }, [activeCategories, sortedCategories, sourceCategoryID, targetCategoryID])

  const {
    data: agentData,
    error: agentError,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
    isLoading: isLoadingAgents,
    refetch: refetchAgents,
  } = useInfiniteQuery<PageResult<Agent>, Error>({
    queryKey: ['agentCategoryManagementAgents', sourceCategoryID, searchQuery.trim()],
    queryFn: ({ pageParam = 1 }) =>
      getAgentList({
        page: pageParam as number,
        pageSize: PAGE_SIZE,
        ...(searchQuery.trim() ? { name: searchQuery.trim() } : {}),
        ...(sourceCategoryID === SOURCE_UNCATEGORIZED ? { uncategorized: true } : {}),
        ...(sourceCategoryID !== SOURCE_ALL && sourceCategoryID !== SOURCE_UNCATEGORIZED
          ? { categoryID: Number(sourceCategoryID) }
          : {}),
      }),
    initialPageParam: 1,
    enabled: open && view === 'workspace',
    getNextPageParam: (lastPage, allPages) => {
      const loaded = allPages.reduce((total, page) => total + (page.list?.length ?? 0), 0)
      return loaded < (lastPage.total ?? 0) ? allPages.length + 1 : undefined
    },
  })

  const agents = useMemo(
    () => agentData?.pages.flatMap((page) => page.list ?? []) ?? [],
    [agentData]
  )
  const selectableAgents = useMemo(
    () =>
      agents.filter(
        (agent) => Boolean(agent.uuid) && !isAgentAlreadyInTarget(agent, targetCategoryID)
      ),
    [agents, targetCategoryID]
  )
  const selectedLoadedCount = useMemo(
    () => selectableAgents.filter((agent) => selectedAgents.has(agent.uuid || '')).length,
    [selectableAgents, selectedAgents]
  )
  const allLoadedSelected =
    selectableAgents.length > 0 && selectedLoadedCount === selectableAgents.length
  const someLoadedSelected = selectedLoadedCount > 0 && !allLoadedSelected

  const refreshCatalog = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ['agentCategories'] }),
      queryClient.invalidateQueries({ queryKey: ['agentCategoryGroups'] }),
      queryClient.invalidateQueries({ queryKey: ['agentCategoryManagementAgents'] }),
      queryClient.invalidateQueries({ queryKey: ['agentCategoryAssignmentCandidates'] }),
      queryClient.invalidateQueries({ queryKey: ['agentGroupAll'] }),
      queryClient.invalidateQueries({ queryKey: ['agents'] }),
      queryClient.invalidateQueries({ queryKey: ['workbench'] }),
    ])
  }

  const saveMutation = useMutation({
    mutationFn: async () => {
      if (editingCategory) {
        await updateAgentCategory({ ...form, id: editingCategory.ID })
        return { ...editingCategory, ...form } as AgentCategory
      }
      return createAgentCategory({
        ...form,
        sortOrder: form.sortOrder || (sortedCategories.length + 1) * 10,
      })
    },
    onSuccess: async (savedCategory) => {
      queryClient.setQueryData<AgentCategory[]>(['agentCategories', 'all'], (current = []) => {
        const exists = current.some((category) => category.ID === savedCategory.ID)
        return exists
          ? current.map((category) =>
              category.ID === savedCategory.ID ? savedCategory : category
            )
          : [...current, savedCategory]
      })
      setSourceCategoryID(String(savedCategory.ID))
      setTargetCategoryID('')
      setEditingCategory(null)
      setForm(emptyForm)
      setView('workspace')
      await refreshCatalog()
      toast.success(editingCategory ? '分类已更新' : '分类已创建')
    },
    onError: (error: Error) => toast.error(error.message || '保存分类失败'),
  })

  const reorderMutation = useMutation({
    mutationFn: reorderAgentCategories,
    onSuccess: refreshCatalog,
    onError: (error: Error) => toast.error(error.message || '调整顺序失败'),
  })

  const statusMutation = useMutation({
    mutationFn: (category: AgentCategory) =>
      updateAgentCategory({
        ...toCategoryInput(category),
        id: category.ID,
        status: category.status === 1 ? 0 : 1,
      }),
    onSuccess: async () => {
      await refreshCatalog()
      toast.success('分类状态已更新')
    },
    onError: (error: Error) => toast.error(error.message || '更新分类状态失败'),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteAgentCategory,
    onSuccess: async (_result, deletedID) => {
      if (sourceCategoryID === String(deletedID)) {
        setSourceCategoryID(SOURCE_UNCATEGORIZED)
      }
      setDeleteTarget(null)
      await refreshCatalog()
      toast.success('分类已删除')
    },
    onError: (error: Error) => toast.error(error.message || '删除分类失败'),
  })

  const assignMutation = useMutation({
    mutationFn: assignAgentCategory,
    onSuccess: async (result) => {
      await refreshCatalog()
      setSelectedAgents(new Map())
      toast.success(`已移动 ${result.updated} 个智能体`)
    },
    onError: (error: Error) => toast.error(error.message || '批量移动失败'),
  })

  const startCreate = () => {
    setEditingCategory(null)
    setForm(emptyForm)
    setView('form')
  }

  const startEdit = (category: AgentCategory) => {
    setEditingCategory(category)
    setForm(toCategoryInput(category))
    setView('form')
  }

  const returnToWorkspace = () => {
    setEditingCategory(null)
    setForm(emptyForm)
    setView('workspace')
  }

  const changeSourceCategory = (nextSourceCategoryID: string) => {
    setSourceCategoryID(nextSourceCategoryID)
    setSearchQuery('')
    if (
      nextSourceCategoryID !== SOURCE_ALL &&
      (nextSourceCategoryID === SOURCE_UNCATEGORIZED
        ? targetCategoryID === TARGET_UNCATEGORIZED
        : nextSourceCategoryID === targetCategoryID)
    ) {
      setTargetCategoryID('')
    }
  }

  const changeTargetCategory = (nextTargetCategoryID: string) => {
    setTargetCategoryID(nextTargetCategoryID)
    setSelectedAgents((current) => {
      const next = new Map(current)
      current.forEach((agent, agentUUID) => {
        if (isAgentAlreadyInTarget(agent, nextTargetCategoryID)) next.delete(agentUUID)
      })
      return next.size === current.size ? current : next
    })
  }

  const toggleAgent = (agent: Agent, checked: boolean) => {
    const agentUUID = agent.uuid || ''
    if (!agentUUID || isAgentAlreadyInTarget(agent, targetCategoryID)) return
    if (checked && !selectedAgents.has(agentUUID) && selectedAgents.size >= MAX_ASSIGNMENT_SIZE) {
      toast.warning(`单次最多移动 ${MAX_ASSIGNMENT_SIZE} 个智能体`)
      return
    }
    setSelectedAgents((current) => {
      const next = new Map(current)
      if (checked) next.set(agentUUID, agent)
      else next.delete(agentUUID)
      return next
    })
  }

  const toggleLoadedAgents = (checked: boolean) => {
    if (!checked) {
      setSelectedAgents((current) => {
        const next = new Map(current)
        selectableAgents.forEach((agent) => next.delete(agent.uuid || ''))
        return next
      })
      return
    }

    const unselectedAgents = selectableAgents.filter(
      (agent) => agent.uuid && !selectedAgents.has(agent.uuid)
    )
    const remainingSlots = Math.max(0, MAX_ASSIGNMENT_SIZE - selectedAgents.size)
    const agentsToAdd = unselectedAgents.slice(0, remainingSlots)
    setSelectedAgents((current) => {
      const next = new Map(current)
      agentsToAdd.forEach((agent) => {
        const agentUUID = agent.uuid || ''
        if (agentUUID) next.set(agentUUID, agent)
      })
      return next
    })
    if (agentsToAdd.length < unselectedAgents.length) {
      toast.warning(`已达到单次 ${MAX_ASSIGNMENT_SIZE} 个智能体的上限`)
    }
  }

  const moveCategory = (index: number, direction: -1 | 1) => {
    const targetIndex = index + direction
    if (targetIndex < 0 || targetIndex >= sortedCategories.length) return
    const ids = sortedCategories.map((category) => category.ID)
    ;[ids[index], ids[targetIndex]] = [ids[targetIndex], ids[index]]
    reorderMutation.mutate(ids)
  }

  const submitAssignment = () => {
    if (
      !targetCategoryID ||
      selectedAgents.size === 0 ||
      selectedAgents.size > MAX_ASSIGNMENT_SIZE
    )
      return
    assignMutation.mutate({
      agentUUIDs: Array.from(selectedAgents.keys()),
      categoryID:
        targetCategoryID === TARGET_UNCATEGORIZED ? 0 : Number(targetCategoryID),
    })
  }

  const canSave =
    form.name.trim().length > 0 &&
    CATEGORY_KEY_PATTERN.test(form.key.trim()) &&
    !saveMutation.isPending

  const renderCategoryButton = (
    id: string,
    name: string,
    icon: string,
    count: number,
    description: string
  ) => {
    const selected = sourceCategoryID === id
    return (
      <button
        type="button"
        aria-label={`查看分类 ${name}`}
        onClick={() => changeSourceCategory(id)}
        className={`flex w-full items-center gap-3 rounded-xl border px-3 py-3 text-left transition-colors ${
          selected
            ? 'border-primary/40 bg-primary/10'
            : 'border-transparent hover:border-border hover:bg-muted/60'
        }`}
      >
        <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-background text-lg shadow-sm">
          {icon}
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm font-medium">{name}</span>
          <span className="block truncate text-xs text-muted-foreground">{description}</span>
        </span>
        <Badge variant="secondary" className="tabular-nums">
          {count}
        </Badge>
      </button>
    )
  }

  return (
    <>
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent className="w-full gap-0 overflow-hidden px-0 sm:w-[92vw] sm:max-w-6xl">
          {view === 'form' ? (
            <div className="flex h-full min-h-0 flex-col">
              <SheetHeader className="shrink-0 border-b px-5 py-4 pr-12 text-left">
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="mb-2 w-fit px-0 text-muted-foreground hover:bg-transparent hover:text-foreground"
                  onClick={returnToWorkspace}
                >
                  <ArrowLeft className="mr-2 size-4" />
                  返回分类管理
                </Button>
                <SheetTitle>{editingCategory ? '编辑分类' : '新建分类'}</SheetTitle>
                <SheetDescription>
                  分类负责智能体货架分区；行业、品类、产品和能力继续使用标签管理。
                </SheetDescription>
              </SheetHeader>

              <div className="min-h-0 flex-1 overflow-y-auto px-5 py-6">
                <div className="grid w-full max-w-2xl gap-5">
                  <div className="grid gap-4 sm:grid-cols-[112px_minmax(0,1fr)]">
                    <div className="grid gap-2">
                      <Label htmlFor="category-icon">分类图标</Label>
                      <Input
                        id="category-icon"
                        value={form.icon}
                        maxLength={8}
                        onChange={(event) =>
                          setForm((current) => ({ ...current, icon: event.target.value }))
                        }
                      />
                    </div>
                    <div className="grid gap-2">
                      <Label htmlFor="category-name">分类名称</Label>
                      <Input
                        id="category-name"
                        value={form.name}
                        maxLength={64}
                        placeholder="例如：小红书"
                        onChange={(event) =>
                          setForm((current) => ({ ...current, name: event.target.value }))
                        }
                      />
                    </div>
                  </div>
                  <div className="grid gap-2">
                    <Label htmlFor="category-key">稳定标识</Label>
                      <Input
                        id="category-key"
                        value={form.key}
                        maxLength={64}
                      disabled={editingCategory !== null}
                      placeholder="例如：xiaohongshu"
                      onChange={(event) =>
                        setForm((current) => ({ ...current, key: event.target.value }))
                      }
                    />
                    <p className="text-xs text-muted-foreground">
                      小写字母开头，长度 2-64 位，仅使用字母、数字和连字符；创建后不可修改。
                    </p>
                  </div>
                  <div className="grid gap-2">
                    <Label htmlFor="category-description">分类说明</Label>
                    <Textarea
                      id="category-description"
                      value={form.description}
                      maxLength={240}
                      rows={4}
                      placeholder="说明这个分类包含哪些智能体和业务场景"
                      onChange={(event) =>
                        setForm((current) => ({ ...current, description: event.target.value }))
                      }
                    />
                  </div>
                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="grid gap-2">
                      <Label>色调</Label>
                      <Select
                        value={form.tone}
                        onValueChange={(tone) =>
                          setForm((current) => ({
                            ...current,
                            tone: tone as AgentCategoryTone,
                          }))
                        }
                      >
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          {toneOptions.map((tone) => (
                            <SelectItem key={tone.value} value={tone.value}>
                              {tone.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>
                    <div className="flex items-end">
                      <div className="flex w-full items-center justify-between rounded-lg border px-3 py-2">
                        <div>
                          <Label htmlFor="category-status">启用分类</Label>
                          <p className="mt-1 text-xs text-muted-foreground">
                            停用后不再作为新的移动目标。
                          </p>
                        </div>
                        <Switch
                          id="category-status"
                          checked={form.status === 1}
                          onCheckedChange={(checked) =>
                            setForm((current) => ({ ...current, status: checked ? 1 : 0 }))
                          }
                        />
                      </div>
                    </div>
                  </div>
                  <div className="flex justify-end gap-3 border-t pt-5">
                    <Button type="button" variant="outline" onClick={returnToWorkspace}>
                      取消
                    </Button>
                    <Button
                      type="button"
                      onClick={() => saveMutation.mutate()}
                      disabled={!canSave}
                    >
                      {saveMutation.isPending && <Loader2 className="mr-2 size-4 animate-spin" />}
                      {editingCategory ? '保存修改' : '创建分类'}
                    </Button>
                  </div>
                </div>
              </div>
            </div>
          ) : (
            <div className="flex h-full min-h-0 flex-col">
              <SheetHeader className="shrink-0 border-b px-5 py-4 pr-12 text-left">
                <div className="flex items-start justify-between gap-4">
                  <div>
                    <SheetTitle>智能体分类管理</SheetTitle>
                    <SheetDescription className="mt-1">
                      先选择来源分类，再在右侧搜索、选择并移动智能体。
                    </SheetDescription>
                  </div>
                  <Button type="button" size="sm" onClick={startCreate}>
                    <Plus className="mr-2 size-4" />
                    新建分类
                  </Button>
                </div>
              </SheetHeader>

              <div className="grid min-h-0 flex-1 grid-rows-[auto_minmax(0,1fr)] md:grid-cols-[300px_minmax(0,1fr)] md:grid-rows-1">
                <aside className="max-h-64 overflow-y-auto border-b bg-muted/20 p-3 md:max-h-none md:border-b-0 md:border-r">
                  <div className="mb-2 flex items-center justify-between px-2">
                    <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                      当前分类
                    </h3>
                    <span className="text-xs text-muted-foreground">
                      {sortedCategories.length} 个
                    </span>
                  </div>

                  {categoryError || categoryGroupError ? (
                    <div className="grid justify-items-center gap-3 px-3 py-8 text-center">
                      <p className="text-sm text-destructive">
                        加载分类失败：{categoryError?.message || categoryGroupError?.message}
                      </p>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => {
                          refetchCategories()
                          refetchCategoryGroups()
                        }}
                      >
                        重试
                      </Button>
                    </div>
                  ) : isLoadingCategories ? (
                    <div className="flex justify-center py-10">
                      <Loader2 className="size-5 animate-spin text-muted-foreground" />
                    </div>
                  ) : (
                    <div className="space-y-1">
                      {renderCategoryButton(
                        SOURCE_ALL,
                        '全部智能体',
                        '◫',
                        totalAgentCount,
                        '跨分类搜索与整理'
                      )}
                      {renderCategoryButton(
                        SOURCE_UNCATEGORIZED,
                        '未分类',
                        '🤖',
                        uncategorizedCount,
                        '等待整理的智能体'
                      )}

                      <div className="my-3 h-px bg-border" />

                      {sortedCategories.map((category, index) => {
                        const selected = sourceCategoryID === String(category.ID)
                        return (
                          <div
                            key={category.ID}
                            className={`group flex items-center rounded-xl border transition-colors ${
                              selected
                                ? 'border-primary/40 bg-primary/10'
                                : 'border-transparent hover:border-border hover:bg-muted/60'
                            }`}
                          >
                            <button
                              type="button"
                              aria-label={`查看分类 ${category.name}`}
                              onClick={() => changeSourceCategory(String(category.ID))}
                              className="flex min-w-0 flex-1 items-center gap-3 px-3 py-3 text-left"
                            >
                              <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-background text-lg shadow-sm">
                                {category.icon || '🤖'}
                              </span>
                              <span className="min-w-0 flex-1">
                                <span className="flex items-center gap-2">
                                  <span className="truncate text-sm font-medium">
                                    {category.name}
                                  </span>
                                  {category.status === 0 && (
                                    <span className="shrink-0 text-[10px] text-muted-foreground">
                                      已停用
                                    </span>
                                  )}
                                </span>
                                <span className="block truncate text-xs text-muted-foreground">
                                  {category.description || category.key}
                                </span>
                              </span>
                              <Badge variant="secondary" className="tabular-nums">
                                {categoryCounts.get(category.ID) ?? 0}
                              </Badge>
                            </button>

                            <DropdownMenu>
                              <DropdownMenuTrigger asChild>
                                <Button
                                  type="button"
                                  variant="ghost"
                                  size="icon"
                                  aria-label={`管理分类 ${category.name}`}
                                  className="mr-1 size-8 shrink-0"
                                >
                                  <MoreHorizontal className="size-4" />
                                </Button>
                              </DropdownMenuTrigger>
                              <DropdownMenuContent align="end" className="min-w-44">
                                <DropdownMenuItem onClick={() => startEdit(category)}>
                                  <Pencil className="mr-2 size-4" />
                                  编辑分类
                                </DropdownMenuItem>
                                <DropdownMenuItem
                                  disabled={index === 0 || reorderMutation.isPending}
                                  onClick={() => moveCategory(index, -1)}
                                >
                                  <ChevronUp className="mr-2 size-4" />
                                  上移
                                </DropdownMenuItem>
                                <DropdownMenuItem
                                  disabled={
                                    index === sortedCategories.length - 1 ||
                                    reorderMutation.isPending
                                  }
                                  onClick={() => moveCategory(index, 1)}
                                >
                                  <ChevronDown className="mr-2 size-4" />
                                  下移
                                </DropdownMenuItem>
                                <DropdownMenuItem
                                  disabled={statusMutation.isPending}
                                  onClick={() => statusMutation.mutate(category)}
                                >
                                  {category.status === 1 ? '停用分类' : '启用分类'}
                                </DropdownMenuItem>
                                <DropdownMenuSeparator />
                                <DropdownMenuItem
                                  className="text-destructive focus:text-destructive"
                                  onClick={() => setDeleteTarget(category)}
                                >
                                  <Trash2 className="mr-2 size-4" />
                                  删除分类
                                </DropdownMenuItem>
                              </DropdownMenuContent>
                            </DropdownMenu>
                          </div>
                        )
                      })}
                    </div>
                  )}
                </aside>

                <section className="flex min-h-0 flex-col">
                  <div className="shrink-0 border-b px-4 py-4 sm:px-5">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          {sourceCategoryID === SOURCE_UNCATEGORIZED ? (
                            <Inbox className="size-5 text-muted-foreground" />
                          ) : sourceCategoryID === SOURCE_ALL ? (
                            <FolderOpen className="size-5 text-muted-foreground" />
                          ) : (
                            <span className="text-lg">
                              {selectedSourceCategory?.icon || '🤖'}
                            </span>
                          )}
                          <h3 className="truncate text-base font-semibold">{sourceTitle}</h3>
                        </div>
                        <p className="mt-1 text-xs text-muted-foreground">{sourceDescription}</p>
                      </div>

                      <label className="flex shrink-0 cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-sm">
                        <Checkbox
                          aria-label="选择当前已加载结果"
                          checked={
                            allLoadedSelected ? true : someLoadedSelected ? 'indeterminate' : false
                          }
                          disabled={selectableAgents.length === 0}
                          onCheckedChange={(checked) => toggleLoadedAgents(checked === true)}
                        />
                        选择当前结果
                      </label>
                    </div>

                    <div className="relative mt-4">
                      <Search className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                      <Input
                        aria-label="搜索智能体"
                        value={searchQuery}
                        onChange={(event) => setSearchQuery(event.target.value)}
                        placeholder="搜索智能体名称、说明或能力"
                        className="pl-9"
                      />
                    </div>
                  </div>

                  <div className="min-h-0 flex-1 overflow-y-auto p-4 sm:p-5">
                    {isLoadingAgents ? (
                      <div className="flex justify-center py-16">
                        <Loader2 className="size-5 animate-spin text-muted-foreground" />
                      </div>
                    ) : agentError ? (
                      <div className="grid justify-items-center gap-3 py-16 text-center">
                        <p className="text-sm text-destructive">
                          加载智能体失败：{agentError.message}
                        </p>
                        <Button variant="outline" size="sm" onClick={() => refetchAgents()}>
                          重试
                        </Button>
                      </div>
                    ) : agents.length === 0 ? (
                      <div className="grid justify-items-center gap-2 rounded-xl border border-dashed py-16 text-center text-muted-foreground">
                        <Bot className="size-9" />
                        <p className="text-sm">
                          {searchQuery ? '没有找到符合条件的智能体' : '这个分类暂时没有智能体'}
                        </p>
                      </div>
                    ) : (
                      <div className="space-y-2">
                        {agents.map((agent) => {
                          const agentUUID = agent.uuid || ''
                          const agentName = agent.name || '未命名智能体'
                          const alreadyInTarget = isAgentAlreadyInTarget(agent, targetCategoryID)
                          return (
                            <label
                              key={agent.ID || agentUUID}
                              className={`flex items-center gap-3 rounded-xl border bg-card p-3 transition-colors ${
                                alreadyInTarget
                                  ? 'cursor-not-allowed opacity-55'
                                  : 'cursor-pointer hover:border-primary/40'
                              }`}
                            >
                              <Checkbox
                                aria-label={`选择 ${agentName}`}
                                checked={selectedAgents.has(agentUUID)}
                                disabled={!agentUUID || alreadyInTarget}
                                onCheckedChange={(checked) =>
                                  toggleAgent(agent, checked === true)
                                }
                              />
                              <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted text-lg">
                                {agent.avatar || '🤖'}
                              </div>
                              <div className="min-w-0 flex-1">
                                <p className="truncate text-sm font-medium">{agentName}</p>
                                <p className="truncate text-xs text-muted-foreground">
                                  {agent.description || agent.capability || '暂无能力说明'}
                                </p>
                              </div>
                              <Badge variant={getAgentCategoryID(agent) ? 'secondary' : 'outline'}>
                                {agent.category?.name || '未分类'}
                              </Badge>
                            </label>
                          )
                        })}

                        {hasNextPage && (
                          <div className="flex justify-center pt-3">
                            <Button
                              variant="ghost"
                              size="sm"
                              disabled={isFetchingNextPage}
                              onClick={() => fetchNextPage()}
                            >
                              {isFetchingNextPage && (
                                <Loader2 className="mr-2 size-4 animate-spin" />
                              )}
                              加载更多
                            </Button>
                          </div>
                        )}
                      </div>
                    )}
                  </div>

                  <div className="flex shrink-0 flex-col gap-3 border-t bg-background px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-5">
                    <span className="text-sm text-muted-foreground">
                      已选择 {selectedAgents.size} 个，单次最多 {MAX_ASSIGNMENT_SIZE} 个
                    </span>
                    <div className="flex items-center gap-2">
                      <Select value={targetCategoryID} onValueChange={changeTargetCategory}>
                        <SelectTrigger aria-label="移动到分类" className="min-w-48 flex-1 sm:flex-none">
                          <SelectValue placeholder="选择目标分类" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem
                            value={TARGET_UNCATEGORIZED}
                            disabled={sourceCategoryID === SOURCE_UNCATEGORIZED}
                          >
                            🤖 未分类
                          </SelectItem>
                          {activeCategories.map((category) => {
                            const categoryID = String(category.ID)
                            return (
                              <SelectItem
                                key={category.ID}
                                value={categoryID}
                                disabled={sourceCategoryID === categoryID}
                              >
                                {category.icon || '🤖'} {category.name}
                              </SelectItem>
                            )
                          })}
                        </SelectContent>
                      </Select>
                      <Button
                        type="button"
                        onClick={submitAssignment}
                        disabled={
                          selectedAgents.size === 0 ||
                          selectedAgents.size > MAX_ASSIGNMENT_SIZE ||
                          !targetCategoryID ||
                          assignMutation.isPending
                        }
                      >
                        {assignMutation.isPending && (
                          <Loader2 className="mr-2 size-4 animate-spin" />
                        )}
                        移动 {selectedAgents.size} 个智能体
                      </Button>
                    </div>
                  </div>
                </section>
              </div>
            </div>
          )}
        </SheetContent>
      </Sheet>

      <AlertDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(next) => !next && setDeleteTarget(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除分类“{deleteTarget?.name}”？</AlertDialogTitle>
            <AlertDialogDescription>
              只有分类下没有智能体时才能删除；已有智能体请先移动到其他分类。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => deleteTarget && deleteMutation.mutate(deleteTarget.ID)}
            >
              确认删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}
