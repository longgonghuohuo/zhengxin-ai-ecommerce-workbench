import { useEffect, useMemo, useState } from 'react'
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Bot, Loader2, Search } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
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
import type { PageResult } from '@/types'
import { assignAgentCategory, getAgentList } from '../api'
import type { AgentCategory, AgentResponse as Agent } from '../types'

const PAGE_SIZE = 50
const SOURCE_ALL = 'all'
const SOURCE_UNCATEGORIZED = 'uncategorized'

interface AgentCandidateGroup {
  key: string
  name: string
  icon: string
  sortOrder: number
  agents: Agent[]
}

function getAgentCategoryID(agent: Agent): number | null {
  const categoryID = agent.categoryID ?? agent.category?.ID
  return categoryID && categoryID > 0 ? categoryID : null
}

function isAgentInTargetCategory(agent: Agent, targetCategoryID: string): boolean {
  const categoryID = getAgentCategoryID(agent)
  return targetCategoryID === 'none' ? categoryID === null : categoryID === Number(targetCategoryID)
}

function isSourceTargetCategory(sourceCategoryID: string, targetCategoryID: string): boolean {
  if (sourceCategoryID === SOURCE_ALL) return false
  if (sourceCategoryID === SOURCE_UNCATEGORIZED) return targetCategoryID === 'none'
  return sourceCategoryID === targetCategoryID
}

interface AgentCategoryAssignmentSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  categories: AgentCategory[]
  initialCategoryID?: number
}

export function AgentCategoryAssignmentSheet({
  open,
  onOpenChange,
  categories,
  initialCategoryID,
}: AgentCategoryAssignmentSheetProps) {
  const queryClient = useQueryClient()
  const [searchQuery, setSearchQuery] = useState('')
  const [sourceCategoryID, setSourceCategoryID] = useState(SOURCE_ALL)
  const [selectedAgents, setSelectedAgents] = useState<Map<string, Agent>>(new Map())
  const [targetCategoryID, setTargetCategoryID] = useState('none')

  const activeCategories = useMemo(
    () =>
      categories
        .filter((category) => category.status === 1)
        .sort((a, b) => a.sortOrder - b.sortOrder || a.ID - b.ID),
    [categories]
  )

  useEffect(() => {
    if (!open) return
    setSearchQuery('')
    setSourceCategoryID(SOURCE_ALL)
    setSelectedAgents(new Map())
    setTargetCategoryID(initialCategoryID ? String(initialCategoryID) : 'none')
  }, [initialCategoryID, open])

  useEffect(() => {
    if (!open || categories.length === 0) return
    const activeCategoryIDs = new Set(activeCategories.map((category) => String(category.ID)))
    if (targetCategoryID !== 'none' && !activeCategoryIDs.has(targetCategoryID)) {
      setTargetCategoryID('none')
    }
    if (
      sourceCategoryID !== SOURCE_ALL &&
      sourceCategoryID !== SOURCE_UNCATEGORIZED &&
      !activeCategoryIDs.has(sourceCategoryID)
    ) {
      setSourceCategoryID(SOURCE_ALL)
    }
  }, [activeCategories, categories.length, open, sourceCategoryID, targetCategoryID])

  const { data, error, fetchNextPage, hasNextPage, isFetchingNextPage, isLoading, refetch } =
    useInfiniteQuery<PageResult<Agent>, Error>({
      queryKey: ['agentCategoryAssignmentCandidates', searchQuery.trim(), sourceCategoryID],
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
      enabled: open,
      getNextPageParam: (lastPage, allPages) => {
        const loaded = allPages.reduce((total, page) => total + (page.list?.length ?? 0), 0)
        return loaded < (lastPage.total ?? 0) ? allPages.length + 1 : undefined
      },
    })

  const agents = useMemo(() => data?.pages.flatMap((page) => page.list ?? []) ?? [], [data])
  const candidateAgents = useMemo(
    () => agents.filter((agent) => !isAgentInTargetCategory(agent, targetCategoryID)),
    [agents, targetCategoryID]
  )
  const candidateGroups = useMemo(() => {
    const categoryByID = new Map(activeCategories.map((category) => [category.ID, category]))
    const groups = new Map<string, AgentCandidateGroup>()

    candidateAgents.forEach((agent) => {
      const categoryID = getAgentCategoryID(agent)
      const category = categoryID ? (categoryByID.get(categoryID) ?? agent.category) : undefined
      const key = categoryID ? String(categoryID) : SOURCE_UNCATEGORIZED
      const existingGroup = groups.get(key)
      if (existingGroup) {
        existingGroup.agents.push(agent)
        return
      }
      groups.set(key, {
        key,
        name: category?.name || '其他智能体（未分类）',
        icon: category?.icon || '🤖',
        sortOrder: category?.sortOrder ?? Number.MAX_SAFE_INTEGER,
        agents: [agent],
      })
    })

    return Array.from(groups.values()).sort(
      (a, b) => a.sortOrder - b.sortOrder || a.name.localeCompare(b.name, 'zh-CN')
    )
  }, [activeCategories, candidateAgents])

  const refreshAgentCatalog = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ['agents'] }),
      queryClient.invalidateQueries({ queryKey: ['agentCategoryGroups'] }),
      queryClient.invalidateQueries({ queryKey: ['agentGroupAll'] }),
      queryClient.invalidateQueries({ queryKey: ['agentCategoryAssignmentCandidates'] }),
      queryClient.invalidateQueries({ queryKey: ['workbench'] }),
    ])
  }

  const assignMutation = useMutation({
    mutationFn: assignAgentCategory,
    onSuccess: async (result) => {
      await refreshAgentCatalog()
      toast.success(`已归类 ${result.updated} 个智能体`)
      onOpenChange(false)
    },
    onError: (mutationError: Error) => {
      toast.error(mutationError.message || '批量归类失败')
    },
  })

  const toggleAgent = (agent: Agent, checked: boolean) => {
    const agentUUID = agent.uuid || ''
    if (!agentUUID) return
    setSelectedAgents((current) => {
      const next = new Map(current)
      if (checked) next.set(agentUUID, agent)
      else next.delete(agentUUID)
      return next
    })
  }

  const changeTargetCategory = (nextTargetCategoryID: string) => {
    setTargetCategoryID(nextTargetCategoryID)
    setSelectedAgents((current) => {
      const next = new Map(current)
      current.forEach((agent, agentUUID) => {
        if (isAgentInTargetCategory(agent, nextTargetCategoryID)) next.delete(agentUUID)
      })
      return next.size === current.size ? current : next
    })
    if (isSourceTargetCategory(sourceCategoryID, nextTargetCategoryID)) {
      setSourceCategoryID(SOURCE_ALL)
    }
  }

  const submitAssignment = () => {
    if (selectedAgents.size === 0) return
    assignMutation.mutate({
      agentUUIDs: Array.from(selectedAgents.keys()),
      categoryID: targetCategoryID === 'none' ? 0 : Number(targetCategoryID),
    })
  }

  const loadMoreButton = hasNextPage ? (
    <div className="flex justify-center pt-2">
      <Button
        variant="ghost"
        size="sm"
        disabled={isFetchingNextPage}
        onClick={() => fetchNextPage()}
      >
        {isFetchingNextPage && <Loader2 className="mr-2 size-4 animate-spin" />}
        加载更多
      </Button>
    </div>
  ) : null

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full gap-0 px-4 sm:max-w-xl">
        <SheetHeader className="shrink-0 px-0 pb-4">
          <SheetTitle>批量归类智能体</SheetTitle>
          <SheetDescription>
            先按来源分类找到智能体，再移动到目标分类。行业、品类、产品和能力标签不会改变。
          </SheetDescription>
        </SheetHeader>

        <div className="grid shrink-0 gap-3 border-y py-4">
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="grid gap-2">
              <Label>目标分类</Label>
              <Select value={targetCategoryID} onValueChange={changeTargetCategory}>
                <SelectTrigger aria-label="目标分类" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">🤖 其他智能体（未分类）</SelectItem>
                  {activeCategories.map((category) => (
                    <SelectItem key={category.ID} value={String(category.ID)}>
                      {category.icon || '🤖'} {category.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid gap-2">
              <Label>来源分类</Label>
              <Select value={sourceCategoryID} onValueChange={setSourceCategoryID}>
                <SelectTrigger aria-label="来源分类" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={SOURCE_ALL}>全部来源</SelectItem>
                  <SelectItem value={SOURCE_UNCATEGORIZED} disabled={targetCategoryID === 'none'}>
                    🤖 其他智能体（未分类）
                    {targetCategoryID === 'none' ? '（目标分类）' : ''}
                  </SelectItem>
                  {activeCategories.map((category) => {
                    const categoryID = String(category.ID)
                    const isTarget = categoryID === targetCategoryID
                    return (
                      <SelectItem key={category.ID} value={categoryID} disabled={isTarget}>
                        {category.icon || '🤖'} {category.name}
                        {isTarget ? '（目标分类）' : ''}
                      </SelectItem>
                    )
                  })}
                </SelectContent>
              </Select>
            </div>
          </div>
          <div className="relative min-w-0">
            <Search className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={searchQuery}
              onChange={(event) => setSearchQuery(event.target.value)}
              placeholder="在当前来源中搜索名称、说明或能力"
              className="pl-9"
            />
          </div>
        </div>

        <div className="min-h-0 flex-1 overflow-y-auto py-4 pr-1">
          {isLoading ? (
            <div className="flex justify-center py-16">
              <Loader2 className="size-5 animate-spin text-muted-foreground" />
            </div>
          ) : error ? (
            <div className="grid justify-items-center gap-3 py-16 text-center">
              <p className="text-sm text-destructive">加载智能体失败：{error.message}</p>
              <Button variant="outline" size="sm" onClick={() => refetch()}>
                重试
              </Button>
            </div>
          ) : agents.length === 0 ? (
            <div className="grid justify-items-center gap-2 py-16 text-center text-muted-foreground">
              <Bot className="size-8" />
              <p className="text-sm">没有找到符合条件的智能体</p>
            </div>
          ) : candidateAgents.length === 0 ? (
            <div className="grid justify-items-center gap-2 py-16 text-center text-muted-foreground">
              <Bot className="size-8" />
              <p className="text-sm">当前已加载结果中的智能体已经属于目标分类</p>
              {loadMoreButton}
            </div>
          ) : (
            <div className="space-y-5">
              {candidateGroups.map((group) => (
                <section key={group.key} className="space-y-2">
                  <div className="flex items-center gap-2 px-1">
                    <h3 className="text-sm font-semibold">
                      {group.icon} {group.name}
                    </h3>
                    <Badge variant="secondary" className="tabular-nums">
                      {group.agents.length}
                    </Badge>
                  </div>
                  <div className="space-y-2">
                    {group.agents.map((agent) => {
                      const agentUUID = agent.uuid || ''
                      const agentName = agent.name || '未命名智能体'
                      return (
                        <label
                          key={agent.ID || agentUUID}
                          className="flex cursor-pointer items-center gap-3 rounded-xl border bg-card p-3 hover:border-primary/40"
                        >
                          <Checkbox
                            aria-label={`选择 ${agentName}`}
                            checked={selectedAgents.has(agentUUID)}
                            disabled={!agentUUID}
                            onCheckedChange={(checked) => toggleAgent(agent, checked === true)}
                          />
                          <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-lg">
                            {agent.avatar || '🤖'}
                          </div>
                          <div className="min-w-0 flex-1">
                            <p className="truncate text-sm font-medium">{agentName}</p>
                            <p className="truncate text-xs text-muted-foreground">
                              {agent.description || agent.capability || '暂无能力说明'}
                            </p>
                          </div>
                          <Badge
                            variant={getAgentCategoryID(agent) ? 'secondary' : 'outline'}
                            className="shrink-0"
                          >
                            {agent.category?.name || '未分类'}
                          </Badge>
                        </label>
                      )
                    })}
                  </div>
                </section>
              ))}
              {loadMoreButton}
            </div>
          )}
        </div>

        <div className="flex shrink-0 items-center justify-between gap-3 border-t py-4">
          <span className="text-sm text-muted-foreground">已选择 {selectedAgents.size} 个</span>
          <Button
            onClick={submitAssignment}
            disabled={selectedAgents.size === 0 || assignMutation.isPending}
          >
            {assignMutation.isPending && <Loader2 className="mr-2 size-4 animate-spin" />}
            移动所选 {selectedAgents.size} 个智能体
          </Button>
        </div>
      </SheetContent>
    </Sheet>
  )
}
