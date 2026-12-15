/**
 * 自定义 · 连接器（直接复用 MCP 服务作为连接器，类 Claude Connectors）
 * 中栏 MCP 服务列表 + 右栏内联详情（状态/类型/地址/工具/刷新/编辑/删除）。增改复用现有 ServerForm。
 */
import { useEffect, useMemo, useState } from 'react'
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
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Boxes,
  MoreHorizontal,
  Pencil,
  Plug,
  Plus,
  RefreshCw,
  Search,
  Trash2,
  Users,
  Wrench,
} from 'lucide-react'
import { toast } from 'sonner'
import { ServerForm } from '../../mcp/components'
import {
  createMcpServer,
  deleteMcpServer,
  getAllMCPType,
  getMcpServerList,
  refreshMcpServer,
  updateMcpServer,
} from '../../mcp/api/mcp'
import type {
  CreateMcpServerRequest,
  McpServer,
  UpdateMcpServerRequest,
} from '../../mcp/types'

const getErrorMessage = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

// 工具名（toolsList 可能是字符串/数组/对象，做容错）
function toolNames(tl: unknown): string[] {
  let arr: unknown = tl
  if (typeof tl === 'string') {
    try {
      arr = JSON.parse(tl)
    } catch {
      return []
    }
  }
  if (!Array.isArray(arr)) return []
  return arr
    .map((t) => {
      const o = t as Record<string, unknown>
      const fn = o?.function as Record<string, unknown> | undefined
      return (o?.name as string) || (fn?.name as string) || ''
    })
    .filter(Boolean)
}

export function ConnectorsPanel() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [formOpen, setFormOpen] = useState(false)
  const [formMode, setFormMode] = useState<'create' | 'edit'>('create')
  const [editing, setEditing] = useState<McpServer | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<McpServer | null>(null)

  const listQuery = useQuery({
    queryKey: ['mcpConnectorsAll'],
    queryFn: () => getMcpServerList({ page: 1, pageSize: 200 }),
  })

  const mcpTypesQuery = useQuery({
    queryKey: ['mcpAllTypes'],
    queryFn: getAllMCPType,
  })

  const servers = useMemo(() => {
    const kw = search.trim().toLowerCase()
    return (listQuery.data?.list || []).filter(
      (s) => !kw || (s.name || '').toLowerCase().includes(kw)
    )
  }, [listQuery.data, search])

  // 按可见范围分组：团队共享 + 个人
  const teamServers = useMemo(
    () => servers.filter((s) => s.visibilityScope !== 'private'),
    [servers]
  )
  const personalServers = useMemo(
    () => servers.filter((s) => s.visibilityScope === 'private'),
    [servers]
  )

  useEffect(() => {
    if (selectedId == null && servers.length > 0) {
      setSelectedId(servers[0].ID)
    }
  }, [servers, selectedId])

  const selected = servers.find((s) => s.ID === selectedId) || null

  const invalidate = () => queryClient.invalidateQueries({ queryKey: ['mcpConnectorsAll'] })

  const submitMutation = useMutation({
    mutationFn: (data: CreateMcpServerRequest | UpdateMcpServerRequest) =>
      formMode === 'edit'
        ? updateMcpServer(data as UpdateMcpServerRequest)
        : createMcpServer(data as CreateMcpServerRequest),
    onSuccess: async () => {
      await invalidate()
      toast.success(formMode === 'edit' ? '连接器已保存' : '连接器已添加')
      setFormOpen(false)
    },
    onError: (e) => toast.error(getErrorMessage(e, '保存失败')),
  })

  const refreshMutation = useMutation({
    mutationFn: (id: number) => refreshMcpServer(id),
    onSuccess: async () => {
      await invalidate()
      toast.success('已刷新连接')
    },
    onError: (e) => toast.error(getErrorMessage(e, '刷新失败')),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => deleteMcpServer(id),
    onSuccess: async () => {
      await invalidate()
      toast.success('连接器已删除')
      setDeleteTarget(null)
      setSelectedId(null)
    },
    onError: (e) => toast.error(getErrorMessage(e, '删除失败')),
  })

  const openCreate = () => {
    setFormMode('create')
    setEditing(null)
    setFormOpen(true)
  }
  const openEdit = (s: McpServer) => {
    setFormMode('edit')
    setEditing(s)
    setFormOpen(true)
  }

  const tools = selected ? toolNames(selected.toolsList) : []

  const renderServerItem = (s: McpServer) => (
    <button
      key={s.ID}
      onClick={() => setSelectedId(s.ID)}
      className={
        'flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-sm transition-colors ' +
        (selectedId === s.ID ? 'bg-muted font-medium' : 'hover:bg-muted/60')
      }
    >
      <Avatar className="h-6 w-6 shrink-0">
        <AvatarImage src={s.avatar || ''} alt={s.name || ''} />
        <AvatarFallback className="text-[10px]">
          {s.name?.charAt(0).toUpperCase() || 'M'}
        </AvatarFallback>
      </Avatar>
      <span className="min-w-0 flex-1 truncate">{s.name}</span>
      <span
        className={
          'h-1.5 w-1.5 shrink-0 rounded-full ' +
          (s.status === 1 ? 'bg-emerald-500' : 'bg-destructive')
        }
        title={s.status === 1 ? '正常' : '异常'}
      />
    </button>
  )

  return (
    <>
      {/* 中间：连接器列表 */}
      <div className="flex w-72 shrink-0 flex-col border-r border-border/60">
        <div className="flex items-center gap-2 border-b border-border/60 px-3 py-3">
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="搜索连接器"
              className="h-9 rounded-lg bg-muted/40 pl-8"
            />
          </div>
          <Button size="icon" variant="ghost" className="h-9 w-9 shrink-0" title="添加连接器" onClick={openCreate}>
            <Plus className="h-4 w-4" />
          </Button>
        </div>
        <div className="min-h-0 flex-1 space-y-3 overflow-y-auto p-2">
          {listQuery.isLoading ? (
            <div className="space-y-1.5 p-1">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-10 w-full rounded-lg" />
              ))}
            </div>
          ) : servers.length === 0 ? (
            <p className="px-2 py-6 text-center text-sm text-muted-foreground">
              {search ? '没有匹配的连接器' : '还没有连接器，点击右上 + 添加'}
            </p>
          ) : (
            <>
              {teamServers.length > 0 && (
                <div>
                  <p className="flex items-center gap-1.5 px-2 py-1.5 text-xs font-medium text-muted-foreground">
                    <Users className="h-3 w-3" /> 团队共享连接器
                  </p>
                  {teamServers.map(renderServerItem)}
                </div>
              )}
              {personalServers.length > 0 && (
                <div>
                  <p className="flex items-center gap-1.5 px-2 py-1.5 text-xs font-medium text-muted-foreground">
                    <Boxes className="h-3 w-3" /> 个人连接器
                  </p>
                  {personalServers.map(renderServerItem)}
                </div>
              )}
            </>
          )}
        </div>
      </div>

      {/* 右侧：连接器详情 */}
      <div className="min-w-0 flex-1 overflow-y-auto">
        {!selected ? (
          <div className="flex h-full flex-col items-center justify-center gap-2 text-sm text-muted-foreground">
            <Plug className="h-6 w-6" />
            选择左侧连接器查看详情
          </div>
        ) : (
          <div className="mx-auto w-full max-w-3xl px-8 py-8">
            <div className="flex items-start justify-between gap-4">
              <div className="flex min-w-0 items-center gap-3">
                <Avatar className="h-10 w-10 shrink-0">
                  <AvatarImage src={selected.avatar || ''} alt={selected.name || ''} />
                  <AvatarFallback>{selected.name?.charAt(0).toUpperCase() || 'M'}</AvatarFallback>
                </Avatar>
                <div className="min-w-0">
                  <h1 className="truncate text-xl font-semibold tracking-tight">{selected.name}</h1>
                  <Badge
                    variant={selected.status === 1 ? 'default' : 'destructive'}
                    className="mt-1 text-xs"
                  >
                    {selected.status === 1 ? '正常' : '异常'}
                  </Badge>
                </div>
              </div>
              <div className="flex shrink-0 items-center gap-1">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => refreshMutation.mutate(selected.ID)}
                  disabled={refreshMutation.isPending}
                >
                  <RefreshCw
                    className={'mr-2 h-4 w-4 ' + (refreshMutation.isPending ? 'animate-spin' : '')}
                  />
                  刷新
                </Button>
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button variant="ghost" size="icon" className="h-8 w-8">
                      <MoreHorizontal className="h-4 w-4" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuItem onClick={() => openEdit(selected)}>
                      <Pencil className="mr-2 h-4 w-4" /> 编辑
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      className="text-destructive focus:text-destructive"
                      onClick={() => setDeleteTarget(selected)}
                    >
                      <Trash2 className="mr-2 h-4 w-4" /> 删除
                    </DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </div>
            </div>

            {/* 元信息 */}
            <div className="mt-5 grid grid-cols-2 gap-x-10 gap-y-4 border-b border-border/60 pb-5 sm:grid-cols-3">
              <div>
                <p className="text-xs text-muted-foreground">功能类型</p>
                <p className="truncate text-sm">{selected.type || '—'}</p>
              </div>
              <div>
                <p className="text-xs text-muted-foreground">连接方式</p>
                <p className="text-sm">
                  {selected.connectionType === 'sse' ? 'SSE' : 'Streamable HTTP'}
                </p>
              </div>
              <div>
                <p className="text-xs text-muted-foreground">被引用</p>
                <p className="text-sm">{selected.usageCount ?? 0} 次</p>
              </div>
              <div>
                <p className="text-xs text-muted-foreground">可见范围</p>
                <p className="flex items-center gap-1 text-sm">
                  {selected.visibilityScope === 'private' ? (
                    <>
                      <Boxes className="h-3.5 w-3.5" /> 个人
                    </>
                  ) : (
                    <>
                      <Users className="h-3.5 w-3.5" /> 团队共享
                    </>
                  )}
                </p>
              </div>
              <div className="col-span-2 sm:col-span-3">
                <p className="text-xs text-muted-foreground">服务地址</p>
                <code className="break-all text-xs">{selected.endpointUrl || '—'}</code>
              </div>
            </div>

            {/* 描述 */}
            <div className="border-b border-border/60 py-5">
              <p className="mb-1 text-xs text-muted-foreground">描述</p>
              <p className="text-sm leading-relaxed text-foreground">
                {selected.description || '暂无描述'}
              </p>
            </div>

            {/* 工具列表 */}
            <div className="py-5">
              <div className="mb-3 flex items-center gap-1.5">
                <Wrench className="h-4 w-4 text-muted-foreground" />
                <h3 className="text-sm font-semibold">可用工具（{tools.length}）</h3>
              </div>
              {tools.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                  暂无工具列表，点击右上「刷新」拉取该连接器提供的工具。
                </p>
              ) : (
                <div className="flex flex-wrap gap-1.5">
                  {tools.map((t, i) => (
                    <Badge key={`${t}-${i}`} variant="secondary" className="font-mono font-normal">
                      {t}
                    </Badge>
                  ))}
                </div>
              )}
            </div>
          </div>
        )}
      </div>

      {/* 复用现有 MCP 表单做增改 */}
      <ServerForm
        open={formOpen}
        onOpenChange={setFormOpen}
        mode={formMode}
        initialData={editing}
        mcpTypes={mcpTypesQuery.data || []}
        loading={submitMutation.isPending}
        onSubmit={(data) => submitMutation.mutate(data)}
      />

      {/* 删除确认 */}
      <AlertDialog open={!!deleteTarget} onOpenChange={(open) => !open && setDeleteTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除连接器</AlertDialogTitle>
            <AlertDialogDescription>
              确认删除连接器「{deleteTarget?.name}」？该操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={deleteMutation.isPending}
              onClick={() => deleteTarget && deleteMutation.mutate(deleteTarget.ID)}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}
