import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import {
  Activity,
  ArrowLeft,
  Copy,
  Loader2,
  Lock,
  Pencil,
  RefreshCw,
  Trash2,
  Users,
  Wrench,
} from 'lucide-react'
import { toast } from 'sonner'
import { copyText } from '@/lib/clipboard'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import { Skeleton } from '@/components/ui/skeleton'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { skillToneStyle } from '../../lib/skill-tone'
import { cn } from '@/lib/utils'
import {
  useMcpServerDetail,
  useMcpTypes,
  useUpdateMcpServer,
  useDeleteMcpServer,
  useRefreshMcpServer,
} from '../hooks'
import { ServerForm } from '../components'
import type { McpServer } from '../types'

interface ParsedTool {
  name?: string
  description?: string
  parameters?: unknown
}

/** toolsList 可能是数组 / JSON 字符串 / 空，统一解析成工具数组 */
const parseTools = (server?: McpServer | null): ParsedTool[] => {
  const raw = server?.toolsList ?? server?.tools
  if (Array.isArray(raw)) return raw
  if (typeof raw === 'string' && raw.trim()) {
    try {
      const parsed = JSON.parse(raw)
      return Array.isArray(parsed) ? parsed : []
    } catch {
      return []
    }
  }
  return []
}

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

const getConnectionTypeName = (type?: string) =>
  type === 'sse' ? 'SSE' : type === 'streamableHttp' ? '流式HTTP' : type || '—'

export function McpServerDetailPage() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const id = Number(searchParams.get('id'))
  const [formOpen, setFormOpen] = useState(false)

  const { data: server, isLoading, error } = useMcpServerDetail(id, Number.isFinite(id) && id > 0)
  const { data: typesData } = useMcpTypes()
  const updateMutation = useUpdateMcpServer()
  const deleteMutation = useDeleteMcpServer()
  const refreshMutation = useRefreshMcpServer()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const tools = parseTools(server)

  const handleRefresh = () => {
    if (!server) return
    refreshMutation.mutate(server.ID)
  }

  const handleDelete = async () => {
    if (!server) return
    const confirmed = await confirm({
      title: '确认删除服务器',
      description: `确定要删除「${server.name}」吗？此操作不可撤销。`,
      variant: 'destructive',
      confirmText: '确认删除',
      cancelText: '取消',
    })
    if (confirmed) {
      deleteMutation.mutate(server.ID, {
        onSuccess: () => navigate('/agent/mcp'),
      })
    }
  }

  const handleFormSubmit = async (data: any) => {
    try {
      await updateMutation.mutateAsync(data)
      setFormOpen(false)
      toast.success('服务器更新成功')
    } catch (err) {
      console.error('操作失败:', err)
      toast.error('操作失败，请稍后重试')
    }
  }

  const handleCopyUrl = async () => {
    if (!server?.endpointUrl) return
    if (await copyText(server.endpointUrl)) {
      toast.success('已复制访问地址')
    } else {
      toast.error('复制失败，请手动复制')
    }
  }

  if (!Number.isFinite(id) || id <= 0 || error) {
    return (
      <div className="flex min-h-dvh w-full flex-col items-center justify-center gap-4 bg-background py-24">
        <p className="text-sm text-muted-foreground">服务器不存在或已被删除</p>
        <Button variant="outline" onClick={() => navigate('/agent/mcp')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          返回 MCP 服务
        </Button>
      </div>
    )
  }

  // 详情可见性=管理权限：团队共享连接器对非创建者只开放「名片」（后端已裁掉连接配置/工具清单，此处兜底直链）
  if (server && server.canManage === false) {
    return (
      <div className="flex min-h-dvh w-full flex-col items-center justify-center gap-4 bg-background py-24">
        <div className="text-center">
          <p className="font-medium">{server.name}</p>
          <p className="mt-1 max-w-md text-sm text-muted-foreground">
            {server.description?.trim() || '团队共享连接器'}
          </p>
        </div>
        <p className="text-sm text-muted-foreground">该连接器为团队共享，仅创建者可查看详情</p>
        <Button variant="outline" onClick={() => navigate('/agent/mcp')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          返回 MCP 服务
        </Button>
      </div>
    )
  }

  // blank 脱壳整页：无 MainLayout 内边距，自带 padding + min-h-dvh
  return (
    <div className="min-h-dvh w-full space-y-5 bg-background px-6 py-5 md:px-8">
      <button
        type="button"
        onClick={() => navigate('/agent/mcp')}
        className="flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
      >
        <ArrowLeft className="h-4 w-4" />
        MCP 服务
      </button>

      {isLoading || !server ? (
        <div className="space-y-5">
          <div className="flex items-start gap-4">
            <Skeleton className="h-16 w-16 rounded-2xl" />
            <div className="flex-1 space-y-3">
              <Skeleton className="h-7 w-64" />
              <Skeleton className="h-4 w-96" />
              <Skeleton className="h-4 w-48" />
            </div>
          </div>
          <Skeleton className="h-[420px] w-full rounded-2xl" />
        </div>
      ) : (
        <>
          {/* Hero */}
          <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
            <div className="flex min-w-0 items-start gap-4">
              {server.avatar ? (
                <Avatar className="h-16 w-16 shrink-0 rounded-2xl">
                  <AvatarImage src={server.avatar} alt={server.name} />
                  <AvatarFallback
                    className="rounded-2xl text-2xl font-semibold"
                    style={skillToneStyle(server.name)}
                  >
                    {(server.name || 'S').charAt(0).toUpperCase()}
                  </AvatarFallback>
                </Avatar>
              ) : (
                <div
                  className="flex h-16 w-16 shrink-0 items-center justify-center rounded-2xl text-2xl font-semibold"
                  style={skillToneStyle(server.name)}
                >
                  {(server.name || 'S').charAt(0).toUpperCase()}
                </div>
              )}
              <div className="min-w-0 space-y-1.5">
                <div className="flex flex-wrap items-center gap-2.5">
                  <h1 className="truncate text-2xl font-semibold tracking-tight">{server.name}</h1>
                  <span className="inline-flex items-center gap-1.5 text-sm">
                    <span
                      className={cn(
                        'h-2 w-2 rounded-full',
                        server.status === 1 ? 'bg-primary' : 'bg-destructive'
                      )}
                    />
                    <span
                      className={server.status === 1 ? 'text-muted-foreground' : 'text-destructive'}
                    >
                      {server.status === 1 ? '正常' : '异常'}
                    </span>
                  </span>
                </div>
                <div className="flex flex-wrap items-center gap-1.5">
                  {server.visibilityScope === 'private' ? (
                    <Badge
                      variant="outline"
                      className="gap-1 border-border/70 font-normal text-muted-foreground"
                    >
                      <Lock className="h-3 w-3" />
                      个人
                    </Badge>
                  ) : (
                    <Badge className="gap-1 border-transparent bg-primary/10 font-normal text-primary hover:bg-primary/10">
                      <Users className="h-3 w-3" />
                      团队共享
                    </Badge>
                  )}
                  <Badge variant="secondary" className="font-normal">
                    {getConnectionTypeName(server.connectionType)}
                  </Badge>
                  {server.type ? (
                    <Badge
                      variant="outline"
                      className="border-border/70 font-normal text-muted-foreground"
                    >
                      {server.type}
                    </Badge>
                  ) : null}
                </div>
                <p className="max-w-3xl text-sm leading-6 text-muted-foreground">
                  {server.description?.trim() || '暂无描述'}
                </p>
                <div className="flex flex-wrap items-center gap-x-4 gap-y-1 pt-0.5 text-xs text-muted-foreground">
                  <span className="flex items-center gap-1">
                    <Wrench className="h-3.5 w-3.5" />
                    {tools.length} 个工具
                  </span>
                  <span className="flex items-center gap-1">
                    <Activity className="h-3.5 w-3.5" />
                    被引用 {server.usageCount || 0}
                  </span>
                  <span>更新于 {formatDateTime(server.UpdatedAt)}</span>
                </div>
              </div>
            </div>

            <div className="flex shrink-0 items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={refreshMutation.isPending}
                onClick={handleRefresh}
              >
                <RefreshCw
                  className={cn('mr-2 h-4 w-4', refreshMutation.isPending && 'animate-spin')}
                />
                刷新工具
              </Button>
              <Button size="sm" onClick={() => setFormOpen(true)}>
                <Pencil className="mr-2 h-4 w-4" />
                编辑
              </Button>
            </div>
          </div>

          {/* 主体：左工具列表 + 右信息栏 */}
          <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_300px]">
            <div className="min-w-0 rounded-2xl border border-border/70 bg-background p-5">
              <div className="flex items-center justify-between">
                <p className="text-sm font-medium">工具列表</p>
                <span className="text-xs text-muted-foreground">
                  {server.toolsListUpdatedAt
                    ? `更新于 ${formatDateTime(server.toolsListUpdatedAt)}`
                    : null}
                </span>
              </div>
              {tools.length === 0 ? (
                <p className="mt-4 text-sm text-muted-foreground">
                  暂无工具信息，点击右上角「刷新工具」从服务器拉取。
                </p>
              ) : (
                <div className="mt-4 space-y-3">
                  {tools.map((tool, index) => (
                    <div
                      key={index}
                      className="rounded-xl border border-border/60 bg-muted/20 p-4"
                    >
                      <div className="flex items-start justify-between gap-3">
                        <div className="min-w-0">
                          <div className="flex items-center gap-2">
                            <span className="font-mono text-sm font-medium">
                              {tool.name || `工具 ${index + 1}`}
                            </span>
                          </div>
                          {tool.description ? (
                            <p className="mt-1.5 text-sm leading-6 text-muted-foreground">
                              {tool.description}
                            </p>
                          ) : null}
                        </div>
                        <Badge
                          variant="outline"
                          className="shrink-0 border-border/60 font-normal text-muted-foreground"
                        >
                          #{index + 1}
                        </Badge>
                      </div>
                      {tool.parameters ? (
                        <details className="group/params mt-3">
                          <summary className="cursor-pointer select-none text-xs text-muted-foreground transition-colors hover:text-foreground">
                            参数 Schema
                          </summary>
                          <pre className="mt-2 max-h-64 overflow-auto rounded-lg border border-border/60 bg-background p-3 text-xs leading-5">
                            {JSON.stringify(tool.parameters, null, 2)}
                          </pre>
                        </details>
                      ) : null}
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="space-y-4">
              <div className="rounded-2xl border border-border/70 bg-background p-4">
                <p className="text-sm font-medium">连接配置</p>
                <div className="mt-3 space-y-3 text-xs">
                  <div>
                    <p className="text-muted-foreground">连接类型</p>
                    <p className="mt-1 text-sm text-foreground">
                      {getConnectionTypeName(server.connectionType)}
                    </p>
                  </div>
                  <div>
                    <div className="flex items-center justify-between">
                      <p className="text-muted-foreground">访问地址</p>
                      <button
                        type="button"
                        onClick={handleCopyUrl}
                        className="flex items-center gap-1 text-muted-foreground transition-colors hover:text-foreground"
                      >
                        <Copy className="h-3 w-3" />
                        复制
                      </button>
                    </div>
                    <code className="mt-1 block break-all rounded-lg border border-border/60 bg-muted/30 px-2.5 py-2 text-xs leading-5">
                      {server.endpointUrl || '—'}
                    </code>
                  </div>
                </div>
              </div>

              <div className="rounded-2xl border border-border/70 bg-background p-4">
                <p className="text-sm font-medium">使用方式</p>
                <ul className="mt-2 space-y-2 text-xs leading-5 text-muted-foreground">
                  <li>在「智能体编辑 · MCP」中挂载后，智能体即可调用该服务器提供的工具。</li>
                  <li>会话输入框「+」菜单可临时为当前会话开启连接器。</li>
                </ul>
              </div>

              <div className="rounded-2xl border border-border/70 bg-background p-4 text-xs text-muted-foreground">
                <div className="flex justify-between py-1">
                  <span>ID</span>
                  <span className="text-foreground">{server.ID}</span>
                </div>
                <Separator className="my-1" />
                <div className="flex justify-between py-1">
                  <span>创建时间</span>
                  <span className="text-foreground">{formatDateTime(server.CreatedAt)}</span>
                </div>
                <Separator className="my-1" />
                <div className="flex justify-between py-1">
                  <span>更新时间</span>
                  <span className="text-foreground">{formatDateTime(server.UpdatedAt)}</span>
                </div>
              </div>

              <button
                type="button"
                onClick={handleDelete}
                className="flex w-full items-center justify-center gap-2 rounded-2xl border border-border/70 px-4 py-2.5 text-sm text-destructive transition-colors hover:border-destructive/40 hover:bg-destructive/5"
              >
                {deleteMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Trash2 className="h-4 w-4" />
                )}
                删除服务器
              </button>
            </div>
          </div>

          <ServerForm
            open={formOpen}
            onOpenChange={setFormOpen}
            mode="edit"
            initialData={server}
            mcpTypes={typesData || []}
            onSubmit={handleFormSubmit}
            loading={updateMutation.isPending}
          />
        </>
      )}

      <ConfirmDialog />
    </div>
  )
}

export default McpServerDetailPage
