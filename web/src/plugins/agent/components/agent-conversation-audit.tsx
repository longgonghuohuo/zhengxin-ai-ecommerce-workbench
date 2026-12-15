/**
 * 智能体编辑页 · 对话审计（按当前 agent 过滤）
 * 复用会话审计接口(getSessionAuditList/Detail)，仅看本智能体的对话；右侧详情用聊天气泡（类 Dify 日志）。
 */
import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { Copy, Globe, RefreshCw, Search, ShieldAlert, UserRound } from 'lucide-react'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'
import { copyText } from '@/lib/clipboard'
import { getSessionAuditDetail, getSessionAuditList } from '../api'
import { AuditMessageBody } from './audit-message-body'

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

export function AgentConversationAudit({ agentUUID }: { agentUUID: string }) {
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(30)
  const [keyword, setKeyword] = useState('')
  const [searchKeyword, setSearchKeyword] = useState('')
  const [selectedSessionId, setSelectedSessionId] = useState<string | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)

  const listQuery = useQuery({
    queryKey: ['agentEditAudit', agentUUID, page, pageSize, searchKeyword],
    queryFn: () =>
      getSessionAuditList({
        page,
        pageSize,
        agentUUID,
        keyword: searchKeyword || undefined,
      }),
    enabled: !!agentUUID,
  })

  const detailQuery = useQuery({
    queryKey: ['sessionAuditDetail', selectedSessionId],
    queryFn: () => getSessionAuditDetail(selectedSessionId!),
    enabled: !!selectedSessionId,
  })

  const total = listQuery.data?.total || 0
  const detail = detailQuery.data
  const listError = listQuery.error instanceof Error ? listQuery.error.message : ''
  const detailError = detailQuery.error instanceof Error ? detailQuery.error.message : ''
  const permissionDenied = !!listError && /权限/.test(listError)

  const openDetail = (sessionID: string) => {
    setSelectedSessionId(sessionID)
    setDetailOpen(true)
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4 p-6">
      {/* 搜索 */}
      <div className="flex shrink-0 items-center gap-2">
        <div className="relative w-full max-w-sm">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                setPage(1)
                setSearchKeyword(keyword.trim())
              }
            }}
            placeholder="搜索会话标题或成员"
            className="pl-9"
          />
        </div>
        <span className="ml-1 whitespace-nowrap text-sm text-muted-foreground">共 {total} 条</span>
        <Button
          variant="outline"
          size="sm"
          className="ml-auto"
          onClick={() => {
            setKeyword('')
            setSearchKeyword('')
            setPage(1)
            void listQuery.refetch()
          }}
        >
          <RefreshCw className="mr-2 h-4 w-4" />
          刷新
        </Button>
      </div>

      {/* 无会话审计权限：友好态（不直接抛后端报错文案） */}
      {permissionDenied ? (
        <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-3 rounded-xl border bg-muted/10 p-10 text-center">
          <div className="flex size-12 items-center justify-center rounded-full bg-muted text-muted-foreground">
            <ShieldAlert className="h-6 w-6" />
          </div>
          <div>
            <p className="text-sm font-medium">没有会话审计权限</p>
            <p className="mx-auto mt-1 max-w-xs text-xs leading-relaxed text-muted-foreground">
              你当前的角色无法查看对话审计。请联系管理员为你开通「会话审计」权限后再试。
            </p>
          </div>
        </div>
      ) : (
      <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border bg-background">
        <div className="flex-1 overflow-auto">
          <Table>
            <TableHeader className="sticky top-0 z-10 bg-background [&_th]:bg-background">
              <TableRow className="bg-muted/20 hover:bg-muted/20">
                <TableHead className="min-w-[240px] whitespace-nowrap">会话标题</TableHead>
                <TableHead className="whitespace-nowrap">发起成员</TableHead>
                <TableHead className="whitespace-nowrap text-center">消息数</TableHead>
                <TableHead className="whitespace-nowrap">最近更新</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {listQuery.isLoading &&
                Array.from({ length: 6 }).map((_, i) => (
                  <TableRow key={`sk-${i}`}>
                    <TableCell colSpan={4} className="py-4">
                      <Skeleton className="h-6 w-full" />
                    </TableCell>
                  </TableRow>
                ))}
              {(listQuery.data?.list || []).map((item) => (
                <TableRow
                  key={item.sessionID}
                  className="cursor-pointer"
                  data-state={selectedSessionId === item.sessionID ? 'selected' : undefined}
                  onClick={() => openDetail(item.sessionID)}
                >
                  <TableCell className="min-w-[240px]">
                    <div className="flex items-center gap-2">
                      <span
                        className={cn(
                          'size-1.5 shrink-0 rounded-full',
                          item.isAnonymous ? 'bg-amber-500' : 'bg-emerald-500'
                        )}
                      />
                      <span className="truncate font-medium">{item.title || '未命名会话'}</span>
                      {item.isPinned && <Badge variant="secondary">已固定</Badge>}
                      {item.isDebug && <Badge variant="outline">调试</Badge>}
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
                  <TableCell className="text-muted-foreground">{item.updatedAt}</TableCell>
                </TableRow>
              ))}
              {!listQuery.isLoading && (listQuery.data?.list || []).length === 0 && (
                <TableRow>
                  <TableCell colSpan={4} className="py-12 text-center text-muted-foreground">
                    {listError || '该智能体暂无可审计会话'}
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </div>
      </div>
      )}

      {total > 0 && (
        <div className="shrink-0">
          <CustomPagination
            current={page}
            pageSize={pageSize}
            total={total}
            onChange={(nextPage, nextSize) => {
              setPage(nextPage)
              if (nextSize !== pageSize) setPageSize(nextSize)
            }}
          />
        </div>
      )}

      {/* 详情 Sheet：对话气泡（类 Dify 日志详情） */}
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
            <SheetDescription className="sr-only">会话对话记录</SheetDescription>
          </SheetHeader>

          {detailError ? (
            <div className="flex-1 px-6 py-16 text-center text-sm text-muted-foreground">
              {detailError}
            </div>
          ) : !detail ? (
            <div className="flex-1 px-6 py-16 text-center text-muted-foreground">加载会话详情中…</div>
          ) : (
            <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-4">
              <div className="rounded-lg border p-3 text-xs text-muted-foreground">
                <span>创建于 {detail.createdAt}</span>
                <span className="mx-2">·</span>
                <span>更新于 {detail.updatedAt}</span>
              </div>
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
                  <div className="py-8 text-center text-sm text-muted-foreground">暂无对话记录</div>
                )}
              </div>
            </div>
          )}
        </SheetContent>
      </Sheet>
    </div>
  )
}
