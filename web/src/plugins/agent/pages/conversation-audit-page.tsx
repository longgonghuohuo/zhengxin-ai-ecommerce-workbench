import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { DateRange } from 'react-day-picker'
import { startOfDay, endOfDay } from 'date-fns'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent } from '@/components/ui/card'
import { DatePickerWithRange } from '@/components/ui/date-range-picker'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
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
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { copyText } from '@/lib/clipboard'
import {
  Copy,
  Globe,
  MessageSquare,
  RefreshCw,
  Search,
  Share2,
  Shield,
  ShieldOff,
  UserRound,
} from 'lucide-react'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'
import { useAuthStore } from '@/store/auth.store'
import { getOrganizationalMember } from '@/plugins/organizational/api/member'
import {
  createSessionShare,
  getAgentList,
  getSessionAuditDetail,
  getSessionAuditList,
  revokeSessionShare,
} from '../api'
import { AuditFilterPicker, type AuditFilterOption } from '../components/audit-filter-picker'
import { AuditMessageBody } from '../components/audit-message-body'

type AuditScope = 'all' | 'internal' | 'external'

function errorMessage(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback
}

// 对外匿名会话的发起者展示为「匿名访客 {endUserID 前 8 位}」
function creatorLabel(item: {
  isAnonymous?: boolean
  endUserID?: string
  creatorName?: string
  createdBy?: number | null
}): string {
  if (item.isAnonymous) {
    const id = item.endUserID ? item.endUserID.slice(0, 8) : ''
    return id ? `匿名访客 ${id}` : '匿名访客'
  }
  return item.creatorName || `用户 #${item.createdBy || '-'}`
}

export default function ConversationAuditPage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(30)
  const [keyword, setKeyword] = useState('')
  const [searchKeyword, setSearchKeyword] = useState('')
  const [scope, setScope] = useState<AuditScope>('all')
  // 成员 / Agent 走独立的精确筛选，不与关键词搜索混用
  const [memberID, setMemberID] = useState<string>('')
  const [agentUUID, setAgentUUID] = useState<string>('')
  const [dateRange, setDateRange] = useState<DateRange | undefined>(undefined)
  const [selectedSessionId, setSelectedSessionId] = useState<string | null>(null)
  // 会话详情改为右侧 Sheet 侧边栏：点击列表行才打开，不再默认选中第一条
  const [detailOpen, setDetailOpen] = useState(false)

  const startCreatedAt = dateRange?.from ? startOfDay(dateRange.from).toISOString() : undefined
  const endCreatedAt = dateRange?.to ? endOfDay(dateRange.to).toISOString() : undefined

  // 当前组织成员（筛选「发起成员」用）：当前组织取 auth store 的 user.org_id，与后端 JWT 同源
  const orgID = useAuthStore((s) => s.user?.org_id)
  const orgMemberQuery = useQuery({
    queryKey: ['auditOrgMembers', orgID],
    queryFn: () => getOrganizationalMember({ ID: orgID!, page: 1, pageSize: 500 }),
    enabled: !!orgID,
    staleTime: 5 * 60 * 1000,
  })

  const memberOptions = useMemo<AuditFilterOption[]>(() => {
    const seen = new Set<number>()
    const list: AuditFilterOption[] = []
    for (const member of orgMemberQuery.data?.list ?? []) {
      // 成员被软删时后端 Preload 返回 null，跳过避免解引用崩溃
      if (!member.user || seen.has(member.user_id)) continue
      seen.add(member.user_id)
      list.push({
        value: String(member.user_id),
        label: member.user.nickName || member.user.userName || `用户 #${member.user_id}`,
        avatar: member.user.headerImg || undefined,
      })
    }
    return list
  }, [orgMemberQuery.data])

  // 可见 Agent（筛选「来源 Agent」用）
  const agentListQuery = useQuery({
    queryKey: ['auditAgentOptions'],
    queryFn: () => getAgentList({ page: 1, pageSize: 500 }),
    staleTime: 5 * 60 * 1000,
  })

  const agentOptions = useMemo<AuditFilterOption[]>(
    () =>
      (agentListQuery.data?.list ?? [])
        .filter((agent) => !!agent.uuid)
        .map((agent) => ({
          value: agent.uuid as string,
          label: agent.name || '未命名 Agent',
          avatar: agent.avatar || '🤖',
        })),
    [agentListQuery.data]
  )

  // 对外匿名会话没有内部发起成员，切到该 Tab 时成员筛选失效
  const memberFilterDisabled = scope === 'external'
  const effectiveMemberID = memberFilterDisabled ? '' : memberID

  const auditListQuery = useQuery({
    queryKey: [
      'sessionAuditList',
      page,
      pageSize,
      searchKeyword,
      scope,
      effectiveMemberID,
      agentUUID,
      startCreatedAt,
      endCreatedAt,
    ],
    queryFn: () =>
      getSessionAuditList({
        page,
        pageSize,
        keyword: searchKeyword || undefined,
        scope: scope === 'all' ? '' : scope,
        userID: effectiveMemberID ? Number(effectiveMemberID) : undefined,
        agentUUID: agentUUID || undefined,
        startCreatedAt,
        endCreatedAt,
      }),
  })

  const openDetail = (sessionID: string) => {
    setSelectedSessionId(sessionID)
    setDetailOpen(true)
  }

  const auditDetailQuery = useQuery({
    queryKey: ['sessionAuditDetail', selectedSessionId],
    queryFn: () => getSessionAuditDetail(selectedSessionId!),
    enabled: !!selectedSessionId,
  })

  const createShareMutation = useMutation({
    mutationFn: (sessionID: string) => createSessionShare({ sessionID }),
    onSuccess: async (share) => {
      await queryClient.invalidateQueries({ queryKey: ['sessionAuditDetail', selectedSessionId] })
      if (await copyText(share.shareURL)) {
        toast.success('分享链接已复制')
      } else {
        toast.success('分享已创建')
      }
    },
    onError: (error: unknown) => {
      toast.error(errorMessage(error, '创建分享失败'))
    },
  })

  const revokeShareMutation = useMutation({
    mutationFn: revokeSessionShare,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['sessionAuditDetail', selectedSessionId] })
      toast.success('分享已撤销')
    },
    onError: (error: unknown) => {
      toast.error(errorMessage(error, '撤销分享失败'))
    },
  })

  const total = auditListQuery.data?.total || 0
  const detail = auditDetailQuery.data
  const auditListErrorMessage =
    auditListQuery.error instanceof Error ? auditListQuery.error.message : ''
  const auditDetailErrorMessage =
    auditDetailQuery.error instanceof Error ? auditDetailQuery.error.message : ''
  const permissionDenied = !!auditListErrorMessage && /权限/.test(auditListErrorMessage)

  // 一屏高度锚定（详见 AGENTS.md「一屏页面布局」）：父级 MainLayout 是 min-h-svh 非定高，
  // h-full 解析不出会被撑开；按真实 chrome 反推（base 80 / md 112），padding 由父级 <main> 提供。
  return (
    <div className="flex h-[calc(100dvh-80px)] flex-col gap-6 overflow-hidden md:h-[calc(100dvh-112px)]">
      <PageHeader
        className="shrink-0"
        title="会话审计"
        description="审计组织成员的内部对话与对外匿名访客的对话，并治理分享记录"
      />

      <Card className="flex min-h-0 flex-1 flex-col overflow-hidden py-0">
        <CardContent className="flex min-h-0 flex-1 flex-col gap-4 p-4 sm:p-6">
          {/* 对话范围切换：内部成员对话 vs 对外匿名访客 */}
          <Tabs
            value={scope}
            onValueChange={(value) => {
              const next = value as AuditScope
              setScope(next)
              // 对外匿名会话没有内部发起成员，切过去时清掉成员筛选，避免留一个失效的已选项
              if (next === 'external') {
                setMemberID('')
              }
              setPage(1)
            }}
            className="shrink-0"
          >
            <TabsList>
              <TabsTrigger value="all">全部</TabsTrigger>
              <TabsTrigger value="internal">内部对话</TabsTrigger>
              <TabsTrigger value="external">对外匿名</TabsTrigger>
            </TabsList>
          </Tabs>

          {/* 搜索筛选 */}
          <div className="flex shrink-0 flex-col gap-3 rounded-xl border border-border/60 bg-muted/20 p-3 lg:flex-row lg:items-center lg:justify-between">
            <div className="flex flex-col gap-3 sm:flex-row sm:flex-nowrap sm:items-center">
              <div className="relative w-full sm:max-w-[260px]">
                <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  value={keyword}
                  onChange={(event) => setKeyword(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === 'Enter') {
                      setPage(1)
                      setSearchKeyword(keyword.trim())
                    }
                  }}
                  placeholder="搜索会话标题"
                  className="bg-background pl-9"
                />
              </div>
              <AuditFilterPicker
                className="w-full sm:w-[190px]"
                options={memberOptions}
                value={memberID}
                onValueChange={(value) => {
                  setMemberID(value)
                  setPage(1)
                }}
                placeholder="全部成员"
                searchPlaceholder="搜索成员昵称…"
                emptyText="当前组织暂无成员"
                loading={orgMemberQuery.isLoading}
                disabled={memberFilterDisabled}
              />
              <AuditFilterPicker
                className="w-full sm:w-[190px]"
                options={agentOptions}
                value={agentUUID}
                onValueChange={(value) => {
                  setAgentUUID(value)
                  setPage(1)
                }}
                placeholder="全部 Agent"
                searchPlaceholder="搜索 Agent 名称…"
                emptyText="暂无可选 Agent"
                loading={agentListQuery.isLoading}
              />
              <DatePickerWithRange
                className="w-full sm:w-auto"
                date={dateRange}
                onDateChange={(range) => {
                  setDateRange(range)
                  setPage(1)
                }}
              />
            </div>
            <div className="flex items-center gap-2">
              <span className="mr-1 text-sm text-muted-foreground">共 {total} 条</span>
              <Button
                variant="outline"
                onClick={() => {
                  setPage(1)
                  setSearchKeyword(keyword.trim())
                }}
              >
                查询
              </Button>
              <Button
                variant="outline"
                onClick={() => {
                  setKeyword('')
                  setSearchKeyword('')
                  setMemberID('')
                  setAgentUUID('')
                  setDateRange(undefined)
                  setPage(1)
                  void queryClient.invalidateQueries({ queryKey: ['sessionAuditList'] })
                }}
              >
                <RefreshCw className="mr-2 h-4 w-4" />
                刷新
              </Button>
            </div>
          </div>

          {/* 表格 / 无会话审计权限友好态 */}
          {permissionDenied ? (
            <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-3 rounded-xl border border-border/70 bg-muted/10 p-10 text-center">
              <div className="flex size-12 items-center justify-center rounded-full bg-muted text-muted-foreground">
                <ShieldOff className="h-6 w-6" />
              </div>
              <div>
                <p className="text-sm font-medium">没有会话审计权限</p>
                <p className="mx-auto mt-1 max-w-xs text-xs leading-relaxed text-muted-foreground">
                  你当前的角色无法查看会话审计。请联系管理员为你开通「会话审计」权限后再试。
                </p>
              </div>
            </div>
          ) : (
          <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border/70 bg-background">
            <div className="flex-1 overflow-auto">
            <Table>
              <TableHeader className="sticky top-0 z-10 bg-background [&_th]:bg-background">
                <TableRow className="bg-muted/20 hover:bg-muted/20">
                  <TableHead className="min-w-[220px] whitespace-nowrap">会话标题</TableHead>
                  <TableHead className="min-w-[160px] whitespace-nowrap">来源 Agent</TableHead>
                  <TableHead className="whitespace-nowrap">发起成员</TableHead>
                  <TableHead className="whitespace-nowrap text-center">消息数</TableHead>
                  <TableHead className="whitespace-nowrap text-center">分享数</TableHead>
                  <TableHead className="whitespace-nowrap">最近更新</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {auditListQuery.isLoading &&
                  Array.from({ length: 6 }).map((_, index) => (
                    <TableRow key={`skeleton-${index}`}>
                      <TableCell colSpan={6} className="py-4">
                        <Skeleton className="h-6 w-full" />
                      </TableCell>
                    </TableRow>
                  ))}
                {(auditListQuery.data?.list || []).map((item) => (
                  <TableRow
                    key={item.sessionID}
                    className="cursor-pointer"
                    data-state={selectedSessionId === item.sessionID ? 'selected' : undefined}
                    onClick={() => openDetail(item.sessionID)}
                  >
                      <TableCell className="min-w-[220px]">
                        <div className="flex items-center gap-2">
                          <span
                            className={cn(
                              'size-1.5 shrink-0 rounded-full',
                              item.isAnonymous ? 'bg-amber-500' : 'bg-emerald-500'
                            )}
                          />
                          <span className="truncate font-medium">
                            {item.title || `${item.agentName || '未命名 Agent'} 对话`}
                          </span>
                          {item.isPinned && <Badge variant="secondary">已固定</Badge>}
                          {item.isDebug && <Badge variant="outline">调试</Badge>}
                        </div>
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2 text-sm">
                          <span className="text-base leading-none">{item.agentAvatar || '🤖'}</span>
                          <span className="truncate">{item.agentName || '未知 Agent'}</span>
                        </div>
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2 text-sm">
                          {item.isAnonymous ? (
                            <Globe className="h-4 w-4 text-muted-foreground" />
                          ) : (
                            <UserRound className="h-4 w-4 text-muted-foreground" />
                          )}
                          <span>{creatorLabel(item)}</span>
                          {item.isAnonymous && (
                            <Badge variant="outline" className="text-xs">
                              对外
                            </Badge>
                          )}
                        </div>
                      </TableCell>
                      <TableCell className="text-center">{item.messageCount}</TableCell>
                      <TableCell className="text-center">{item.shareCount}</TableCell>
                      <TableCell className="text-muted-foreground">{item.updatedAt}</TableCell>
                    </TableRow>
                  ))}
                  {!auditListQuery.isLoading && (auditListQuery.data?.list || []).length === 0 && (
                    <TableRow>
                      <TableCell colSpan={6} className="py-12 text-center text-muted-foreground">
                        {auditListErrorMessage || '暂无可审计会话'}
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </div>
          </div>
          )}

          {total > 0 && (
            <div className="shrink-0 rounded-xl border border-border/60 bg-muted/20 px-4 py-3">
              <CustomPagination
                current={page}
                pageSize={pageSize}
                total={total}
                onChange={(nextPage, nextSize) => {
                  setPage(nextPage)
                  if (nextSize !== pageSize) {
                    setPageSize(nextSize)
                  }
                }}
              />
            </div>
          )}
        </CardContent>
      </Card>

      <Sheet open={detailOpen} onOpenChange={setDetailOpen}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-[640px]">
          <SheetHeader className="shrink-0 space-y-0 border-b px-6 py-3.5 pr-12">
            <div className="flex items-center justify-between gap-3">
              <div className="min-w-0">
                <p className="text-[11px] leading-none text-muted-foreground">对话 ID</p>
                <div className="mt-1 flex items-center gap-1.5">
                  <SheetTitle className="truncate font-mono text-xs font-normal">
                    {detail?.sessionID || selectedSessionId || '—'}
                  </SheetTitle>
                  {(detail?.sessionID || selectedSessionId) && (
                    <button
                      type="button"
                      title="复制对话 ID"
                      className="shrink-0 rounded p-0.5 text-muted-foreground transition-colors hover:text-foreground"
                      onClick={async () => {
                        const id = detail?.sessionID || selectedSessionId || ''
                        if (await copyText(id)) {
                          toast.success('已复制对话 ID')
                        } else {
                          toast.error('复制失败')
                        }
                      }}
                    >
                      <Copy className="h-3.5 w-3.5" />
                    </button>
                  )}
                </div>
              </div>
              {detail && (
                <Badge variant="secondary" className="shrink-0 gap-1">
                  <span className="leading-none">{detail.agentAvatar || '🤖'}</span>
                  <span className="max-w-[140px] truncate">{detail.agentName || '未知 Agent'}</span>
                </Badge>
              )}
            </div>
            <SheetDescription className="sr-only">会话详情与对话记录</SheetDescription>
          </SheetHeader>

          {auditDetailErrorMessage ? (
            <div className="flex-1 px-6 py-16 text-center text-sm text-muted-foreground">
              {auditDetailErrorMessage}
            </div>
          ) : !detail ? (
            <div className="flex-1 px-6 py-16 text-center text-muted-foreground">
              加载会话详情中…
            </div>
          ) : (
            <div className="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-4">
              <div className="flex flex-wrap gap-2">
                <Badge variant="secondary">
                  {detail.agentAvatar || '🤖'} {detail.agentName || '未知 Agent'}
                </Badge>
                <Badge variant="outline">{creatorLabel(detail)}</Badge>
                {detail.isAnonymous && <Badge variant="outline">对外匿名</Badge>}
                {detail.isPinned && <Badge>已固定</Badge>}
                {detail.isDebug && <Badge variant="outline">调试会话</Badge>}
              </div>

              <div className="rounded-lg border p-3 text-xs text-muted-foreground">
                <span>创建于 {detail.createdAt}</span>
                <span className="mx-2">·</span>
                <span>更新于 {detail.updatedAt}</span>
              </div>

              <div>
                <div className="mb-3 flex items-center gap-2">
                  <MessageSquare className="h-4 w-4" />
                  <h3 className="font-medium">对话记录</h3>
                </div>
                {/* 类 Dify 日志详情：用户右侧气泡、助手左侧带头像 */}
                <div className="space-y-4 rounded-lg border bg-muted/15 p-4">
                  {detail.messages.map((message) => {
                    const isUser = message.role === 'user'
                    const isTool = message.role === 'tool'
                    return (
                      <div
                        key={message.messageID}
                        className={cn('flex gap-2.5', isUser ? 'justify-end' : 'justify-start')}
                      >
                        {!isUser && (
                          <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-background text-sm shadow-sm">
                            {isTool ? '🔧' : detail.agentAvatar || '🤖'}
                          </span>
                        )}
                        <div
                          className={cn(
                            'max-w-[80%] whitespace-pre-wrap rounded-2xl px-3.5 py-2.5 text-sm leading-relaxed',
                            isUser
                              ? 'bg-primary text-primary-foreground'
                              : 'border bg-background text-foreground'
                          )}
                        >
                          <AuditMessageBody message={message} />
                          {message.reasoningContent && !isUser && (
                            <div className="mt-2 whitespace-pre-wrap border-t pt-2 text-xs text-muted-foreground">
                              {message.reasoningContent}
                            </div>
                          )}
                        </div>
                      </div>
                    )
                  })}
                  {detail.messages.length === 0 && (
                    <div className="py-8 text-center text-sm text-muted-foreground">
                      暂无对话记录
                    </div>
                  )}
                </div>
              </div>

              <div>
                <div className="mb-3 flex items-center gap-2">
                  <Shield className="h-4 w-4" />
                  <h3 className="font-medium">分享记录</h3>
                </div>
                <div className="space-y-3">
                  {detail.shares.map((share) => {
                    const revoked = Boolean(share.revokedAt)
                    return (
                      <div key={share.id} className="rounded-lg border p-4">
                        <div className="flex flex-wrap items-center justify-between gap-3">
                          <div className="space-y-1">
                            <div className="flex items-center gap-2">
                              <span className="font-medium">{share.shareType || 'live'}</span>
                              {revoked ? (
                                <Badge
                                  variant="outline"
                                  className="border-destructive/40 text-destructive"
                                >
                                  已撤销
                                </Badge>
                              ) : (
                                <Badge variant="secondary">有效</Badge>
                              )}
                            </div>
                            <div className="text-xs text-muted-foreground">
                              创建于 {share.createdAt}
                              {share.expiresAt ? ` · 到期 ${share.expiresAt}` : ''}
                            </div>
                            <div className="text-xs text-muted-foreground">
                              浏览 {share.viewCount} 次
                              {share.lastViewedAt ? ` · 最近查看 ${share.lastViewedAt}` : ''}
                            </div>
                          </div>
                          <div className="flex items-center gap-2">
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={async () => {
                                if (await copyText(share.shareURL)) {
                                  toast.success('分享链接已复制')
                                } else {
                                  toast.error('复制失败，请手动复制')
                                }
                              }}
                            >
                              <Copy className="mr-2 h-4 w-4" />
                              复制
                            </Button>
                            <Button
                              variant="outline"
                              size="sm"
                              disabled={revoked || revokeShareMutation.isPending}
                              onClick={() => revokeShareMutation.mutate({ id: share.id })}
                            >
                              <ShieldOff className="mr-2 h-4 w-4" />
                              撤销
                            </Button>
                          </div>
                        </div>
                      </div>
                    )
                  })}
                  {detail.shares.length === 0 && (
                    <div className="rounded-lg border border-dashed py-8 text-center text-sm text-muted-foreground">
                      该会话暂无分享记录
                    </div>
                  )}
                </div>
              </div>
            </div>
          )}

          <SheetFooter className="shrink-0 border-t px-6 py-3">
            <Button
              className="w-full"
              disabled={!selectedSessionId || createShareMutation.isPending}
              onClick={() => {
                if (selectedSessionId) {
                  createShareMutation.mutate(selectedSessionId)
                }
              }}
            >
              <Share2 className="mr-2 h-4 w-4" />
              创建分享
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </div>
  )
}
