import { useEffect, useMemo, useState } from 'react'
import {
  Eye,
  LayoutGrid,
  List as ListIcon,
  Loader2,
  Lock,
  Pencil,
  Plus,
  RefreshCw,
  Search,
  Server,
  Trash2,
  Users,
} from 'lucide-react'
import { toast } from 'sonner'
import { PageHeader } from '@/components/ui/page-header'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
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
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { skillToneStyle } from '../../lib/skill-tone'
import { cn } from '@/lib/utils'
import {
  useMcpServerList,
  useMcpTypes,
  useCreateMcpServer,
  useUpdateMcpServer,
  useDeleteMcpServer,
  useRefreshMcpServer,
} from '../hooks'
import { ServerForm } from '../components'
import type { McpServer } from '../types'

type StatusFilter = 'all' | '1' | '2'
type ScopeFilter = 'all' | 'organization' | 'private'
type ViewMode = 'card' | 'table'

const VIEW_STORAGE_KEY = 'agent-mcp-center-view'
const PAGE_SIZE_OPTIONS = [12, 24, 48, 96]

const SCOPE_TABS: Array<{ value: ScopeFilter; label: string }> = [
  { value: 'all', label: '全部' },
  { value: 'organization', label: '团队共享' },
  { value: 'private', label: '我的私有' },
]

const formatDateTime = (value?: string) => {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

/** toolsList 可能是数组 / JSON 字符串 / 空，统一解析出工具数量 */
const getToolsCount = (server: McpServer): number => {
  const raw = server.toolsList ?? server.tools
  if (Array.isArray(raw)) return raw.length
  if (typeof raw === 'string' && raw.trim()) {
    try {
      const parsed = JSON.parse(raw)
      return Array.isArray(parsed) ? parsed.length : 0
    } catch {
      return 0
    }
  }
  return 0
}

const getConnectionTypeName = (type: string) =>
  type === 'sse' ? 'SSE' : type === 'streamableHttp' ? '流式HTTP' : type

function ScopeBadge({ scope, className }: { scope?: string; className?: string }) {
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

/** 状态点：1=正常(primary) 2=异常(destructive) */
function StatusDot({ status, withLabel }: { status: number; withLabel?: boolean }) {
  const ok = status === 1
  return (
    <span className="inline-flex items-center gap-1.5 text-xs">
      <span
        className={cn('h-2 w-2 rounded-full', ok ? 'bg-primary' : 'bg-destructive')}
      />
      {withLabel ? (
        <span className={ok ? 'text-foreground' : 'text-destructive'}>
          {ok ? '正常' : '异常'}
        </span>
      ) : null}
    </span>
  )
}

export function McpServerPage() {
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(12)
  const [keyword, setKeyword] = useState('')
  const [typeFilter, setTypeFilter] = useState('all')
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all')
  const [scopeFilter, setScopeFilter] = useState<ScopeFilter>('all')
  const [viewMode, setViewMode] = useState<ViewMode>(() =>
    localStorage.getItem(VIEW_STORAGE_KEY) === 'table' ? 'table' : 'card'
  )

  // 表单状态（详情已拆独立页 /agent/mcp-detail）
  const [formOpen, setFormOpen] = useState(false)
  const [formMode, setFormMode] = useState<'create' | 'edit'>('create')
  const [editingServer, setEditingServer] = useState<McpServer | null>(null)
  const [refreshingId, setRefreshingId] = useState<number | null>(null)

  // 一次拉全量后客户端筛选+分页（此前服务端 pageSize=12 会把 12 条之后的服务器直接截断）
  const { data: serverListData, isLoading, isFetching } = useMcpServerList({
    page: 1,
    pageSize: 999,
  })
  const { data: typesData } = useMcpTypes()

  const createMutation = useCreateMcpServer()
  const updateMutation = useUpdateMcpServer()
  const deleteMutation = useDeleteMcpServer()
  const refreshMutation = useRefreshMcpServer()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const allServers = useMemo(() => serverListData?.list || [], [serverListData])
  const mcpTypes = typesData || []

  const filteredServers = useMemo(() => {
    const query = keyword.trim().toLowerCase()
    return allServers.filter((server) => {
      if (!server.name) return false
      if (
        query &&
        !server.name.toLowerCase().includes(query) &&
        !(server.description || '').toLowerCase().includes(query)
      ) {
        return false
      }
      if (typeFilter !== 'all' && server.type !== typeFilter) return false
      if (statusFilter !== 'all' && server.status !== Number(statusFilter)) return false
      if (scopeFilter === 'private' && server.visibilityScope !== 'private') return false
      if (scopeFilter === 'organization' && server.visibilityScope === 'private') return false
      return true
    })
  }, [allServers, keyword, typeFilter, statusFilter, scopeFilter])

  const total = filteredServers.length
  const totalPages = Math.max(1, Math.ceil(total / pageSize))
  const pagedServers = filteredServers.slice((page - 1) * pageSize, page * pageSize)
  const filtersActive =
    Boolean(keyword.trim()) ||
    typeFilter !== 'all' ||
    statusFilter !== 'all' ||
    scopeFilter !== 'all'
  const isFirstTimeEmpty = !isLoading && allServers.length === 0

  useEffect(() => {
    if (page > totalPages) {
      setPage(totalPages)
    }
  }, [page, totalPages])

  const switchViewMode = (mode: ViewMode) => {
    setViewMode(mode)
    localStorage.setItem(VIEW_STORAGE_KEY, mode)
  }

  const handleCreate = () => {
    setFormMode('create')
    setEditingServer(null)
    setFormOpen(true)
  }

  const handleEdit = (server: McpServer) => {
    setFormMode('edit')
    setEditingServer(server)
    setFormOpen(true)
  }

  // 详情是脱壳独立页(blank)，新标签打开，列表状态不丢
  const handleViewDetail = (server: McpServer) => {
    window.open(`/agent/mcp-detail?id=${server.ID}`, '_blank')
  }

  const handleDelete = async (server: McpServer) => {
    const confirmed = await confirm({
      title: '确认删除服务器',
      description: `确定要删除「${server.name}」吗？此操作不可撤销。`,
      variant: 'destructive',
      confirmText: '确认删除',
      cancelText: '取消',
    })
    if (confirmed) {
      deleteMutation.mutate(server.ID)
    }
  }

  const handleRefresh = (server: McpServer) => {
    setRefreshingId(server.ID)
    refreshMutation.mutate(server.ID, {
      onSettled: () => setRefreshingId(null),
    })
  }

  const handleFormSubmit = async (data: any) => {
    try {
      if (formMode === 'create') {
        await createMutation.mutateAsync(data)
        setFormOpen(false)
        toast.success('服务器创建成功')
      } else {
        await updateMutation.mutateAsync(data)
        setFormOpen(false)
        toast.success('服务器更新成功')
      }
    } catch (error) {
      console.error('操作失败:', error)
      toast.error('操作失败，请稍后重试')
    }
  }

  /** 管理权限(详情/编辑/刷新/删除)：详情可见性=管理权限，团队共享的他人连接器只展示「名片」。
   *  老后端响应不带 canManage 时放行(数据已由后端裁剪，此处只管入口显隐)，避免过渡期全员按钮被禁 */
  const canManageServer = (server: McpServer) => server.canManage !== false

  const renderServerActions = (server: McpServer) => {
    const manageable = canManageServer(server)
    return (
      <>
        <Tooltip>
          <TooltipTrigger asChild>
            <span>
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8"
                disabled={!manageable}
                onClick={() => handleViewDetail(server)}
              >
                <Eye className="h-4 w-4" />
              </Button>
            </span>
          </TooltipTrigger>
          <TooltipContent>
            {manageable ? '详情' : '团队共享连接器，仅创建者可查看详情'}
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
                onClick={() => handleEdit(server)}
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
                disabled={!manageable || refreshingId === server.ID}
                onClick={() => handleRefresh(server)}
              >
                <RefreshCw
                  className={cn('h-4 w-4', refreshingId === server.ID && 'animate-spin')}
                />
              </Button>
            </span>
          </TooltipTrigger>
          <TooltipContent>
            {manageable ? '刷新工具列表' : '仅创建者可刷新'}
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
                onClick={() => handleDelete(server)}
              >
                <Trash2 className="h-4 w-4 text-destructive" />
              </Button>
            </span>
          </TooltipTrigger>
          <TooltipContent>{manageable ? '删除' : '仅创建者可删除'}</TooltipContent>
        </Tooltip>
      </>
    )
  }

  const renderServerCard = (server: McpServer) => {
    const toolsCount = getToolsCount(server)
    const manageable = canManageServer(server)

    return (
      <div
        key={server.ID}
        role={manageable ? 'button' : undefined}
        tabIndex={manageable ? 0 : undefined}
        title={manageable ? undefined : '团队共享连接器，仅创建者可查看详情'}
        onClick={() => {
          if (manageable) handleViewDetail(server)
        }}
        onKeyDown={(event) => {
          if (manageable && event.key === 'Enter') handleViewDetail(server)
        }}
        className={cn(
          'group relative flex flex-col gap-3 rounded-2xl border border-border/70 bg-background p-4 text-left transition-all',
          manageable &&
            'cursor-pointer hover:-translate-y-0.5 hover:border-primary/30 hover:shadow-[0_8px_24px_-12px_rgb(0_0_0/0.15)]'
        )}
      >
        {/* 悬浮操作：absolute 不占位，避免把标题/徽章挤成竖排 */}
        <div
          className="absolute right-3 top-3 z-10 hidden items-center gap-0.5 rounded-lg border border-border/60 bg-background p-0.5 shadow-sm group-hover:flex"
          onClick={(event) => event.stopPropagation()}
        >
          {renderServerActions(server)}
        </div>
        <div className="flex items-start gap-3">
          {server.avatar ? (
            <Avatar className="h-10 w-10 shrink-0 rounded-xl">
              <AvatarImage src={server.avatar} alt={server.name} />
              <AvatarFallback className="rounded-xl" style={skillToneStyle(server.name)}>
                {(server.name || 'S').charAt(0).toUpperCase()}
              </AvatarFallback>
            </Avatar>
          ) : (
            <div
              className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-base font-semibold"
              style={skillToneStyle(server.name)}
            >
              {(server.name || 'S').charAt(0).toUpperCase()}
            </div>
          )}
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2">
              <span className="truncate font-medium leading-6">{server.name}</span>
              <StatusDot status={server.status} />
            </div>
            <div className="mt-1 flex flex-wrap items-center gap-1.5">
              <ScopeBadge scope={server.visibilityScope} className="h-5 px-1.5 text-[11px]" />
              <Badge variant="secondary" className="h-5 px-1.5 text-[11px] font-normal">
                {getConnectionTypeName(server.connectionType)}
              </Badge>
              {server.type ? (
                <Badge
                  variant="outline"
                  className="h-5 border-border/70 px-1.5 text-[11px] font-normal text-muted-foreground"
                >
                  {server.type}
                </Badge>
              ) : null}
            </div>
          </div>
        </div>

        <p className="line-clamp-2 min-h-10 text-sm leading-5 text-muted-foreground">
          {server.description?.trim() || '暂无描述'}
        </p>

        <div className="mt-auto flex items-center justify-between border-t border-border/50 pt-3 text-xs text-muted-foreground">
          <div className="flex items-center gap-3">
            {/* 非管理者后端已裁掉 toolsList，显示 0 会误导，直接不展示工具数 */}
            {manageable ? <span>工具 {toolsCount}</span> : null}
            <span>被引用 {server.usageCount || 0}</span>
          </div>
          <span>{formatDateTime(server.UpdatedAt)}</span>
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
        title="MCP 服务"
        description="管理 MCP 服务器连接：接入外部工具后，可在智能体配置或会话「+」菜单中挂载使用。"
      >
        <Button onClick={handleCreate}>
          <Plus className="mr-2 h-4 w-4" />
          新增服务器
        </Button>
      </PageHeader>

      <Card className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl border-border/70 py-0 shadow-sm">
        <CardContent className="flex min-h-0 flex-1 flex-col gap-5 p-4 sm:p-6">
          {isFirstTimeEmpty ? (
            <div className="flex flex-1 flex-col items-center justify-center gap-4 text-center">
              <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-primary/10">
                <Server className="h-7 w-7 text-primary" />
              </div>
              <div className="space-y-1.5">
                <p className="text-base font-medium">还没有任何 MCP 服务器</p>
                <p className="max-w-md text-sm text-muted-foreground">
                  MCP 服务器为智能体提供外部工具能力（搜索、数据库、第三方 API 等）。
                  接入后可在智能体配置或会话中挂载使用。
                </p>
              </div>
              <Button onClick={handleCreate}>
                <Plus className="mr-2 h-4 w-4" />
                接入第一个服务器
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
                      placeholder="搜索名称或描述"
                      className="h-9 rounded-lg border-border/60 bg-background pl-9 shadow-none"
                    />
                  </div>
                  {mcpTypes.length > 0 ? (
                    <Select
                      value={typeFilter}
                      onValueChange={(value) => {
                        setTypeFilter(value)
                        setPage(1)
                      }}
                    >
                      <SelectTrigger className="h-9 w-full rounded-lg border-border/60 bg-background sm:w-[140px]">
                        <SelectValue placeholder="全部分类" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="all">全部分类</SelectItem>
                        {mcpTypes.map((type) => (
                          <SelectItem key={type} value={type}>
                            {type}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  ) : null}
                  <Select
                    value={statusFilter}
                    onValueChange={(value: StatusFilter) => {
                      setStatusFilter(value)
                      setPage(1)
                    }}
                  >
                    <SelectTrigger className="h-9 w-full rounded-lg border-border/60 bg-background sm:w-[120px]">
                      <SelectValue placeholder="全部状态" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="all">全部状态</SelectItem>
                      <SelectItem value="1">正常</SelectItem>
                      <SelectItem value="2">异常</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div className="flex items-center gap-3">
                  <div className="flex items-center gap-2 text-sm text-muted-foreground">
                    <span>共 {total} 个</span>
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
                  ) : pagedServers.length === 0 ? (
                    <div className="flex h-full flex-col items-center justify-center gap-3 text-center">
                      <p className="text-sm text-muted-foreground">没有符合条件的服务器</p>
                      {filtersActive ? (
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => {
                            setKeyword('')
                            setTypeFilter('all')
                            setStatusFilter('all')
                            setScopeFilter('all')
                            setPage(1)
                          }}
                        >
                          清除筛选
                        </Button>
                      ) : null}
                    </div>
                  ) : (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4">
                      {pagedServers.map(renderServerCard)}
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
                          <TableHead className="w-[240px]">名称</TableHead>
                          <TableHead className="w-[110px]">可见范围</TableHead>
                          <TableHead>描述</TableHead>
                          <TableHead className="hidden w-[110px] lg:table-cell">分类</TableHead>
                          <TableHead className="w-[80px]">状态</TableHead>
                          <TableHead className="w-[64px] text-center">工具</TableHead>
                          <TableHead className="hidden w-[150px] xl:table-cell">更新时间</TableHead>
                          <TableHead className="w-[156px] text-right">操作</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {isLoading ? (
                          Array.from({ length: 5 }).map((_, index) => (
                            <TableRow key={index}>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-40" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-16" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-full" />
                              </TableCell>
                              <TableCell className="hidden py-4 lg:table-cell">
                                <Skeleton className="h-5 w-16" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="h-5 w-12" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="mx-auto h-5 w-8" />
                              </TableCell>
                              <TableCell className="hidden py-4 xl:table-cell">
                                <Skeleton className="h-5 w-32" />
                              </TableCell>
                              <TableCell className="py-4">
                                <Skeleton className="ml-auto h-8 w-32" />
                              </TableCell>
                            </TableRow>
                          ))
                        ) : pagedServers.length === 0 ? (
                          <TableRow>
                            <TableCell
                              colSpan={8}
                              className="h-40 text-center text-sm text-muted-foreground"
                            >
                              没有符合条件的服务器
                            </TableCell>
                          </TableRow>
                        ) : (
                          pagedServers.map((server) => (
                            <TableRow
                              key={server.ID}
                              className={cn(
                                'transition-colors hover:bg-muted/20',
                                canManageServer(server) && 'cursor-pointer'
                              )}
                              onClick={() => {
                                if (canManageServer(server)) handleViewDetail(server)
                              }}
                            >
                              <TableCell className="py-3.5 align-top">
                                <div className="flex items-center gap-2.5">
                                  <div
                                    className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-sm font-semibold"
                                    style={skillToneStyle(server.name)}
                                  >
                                    {(server.name || 'S').charAt(0).toUpperCase()}
                                  </div>
                                  <div className="min-w-0">
                                    <div className="truncate font-medium">{server.name}</div>
                                    <div className="mt-0.5 truncate text-xs text-muted-foreground">
                                      {getConnectionTypeName(server.connectionType)} · ID:{' '}
                                      {server.ID}
                                    </div>
                                  </div>
                                </div>
                              </TableCell>
                              <TableCell className="py-3.5 align-top">
                                <ScopeBadge scope={server.visibilityScope} />
                              </TableCell>
                              <TableCell className="py-3.5 align-top text-sm text-muted-foreground">
                                <div className="line-clamp-2 leading-6">
                                  {server.description?.trim() || '—'}
                                </div>
                              </TableCell>
                              <TableCell className="hidden py-3.5 align-top text-sm text-muted-foreground lg:table-cell">
                                <span className="truncate">{server.type || '—'}</span>
                              </TableCell>
                              <TableCell className="py-3.5 align-top">
                                <StatusDot status={server.status} withLabel />
                              </TableCell>
                              <TableCell className="py-3.5 text-center align-top font-medium">
                                {canManageServer(server) ? getToolsCount(server) : '—'}
                              </TableCell>
                              <TableCell className="hidden py-3.5 align-top text-sm text-muted-foreground xl:table-cell">
                                {formatDateTime(server.UpdatedAt)}
                              </TableCell>
                              <TableCell
                                className="py-3.5 align-top"
                                onClick={(event) => event.stopPropagation()}
                              >
                                <div className="flex justify-end gap-0.5">
                                  {renderServerActions(server)}
                                </div>
                              </TableCell>
                            </TableRow>
                          ))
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

      {/* 表单抽屉 */}
      <ServerForm
        open={formOpen}
        onOpenChange={setFormOpen}
        mode={formMode}
        initialData={editingServer}
        mcpTypes={mcpTypes}
        onSubmit={handleFormSubmit}
        loading={createMutation.isPending || updateMutation.isPending}
      />

      {/* 确认对话框 */}
      <ConfirmDialog />
    </div>
  )
}
