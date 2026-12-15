import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Copy, ExternalLink, RefreshCw, Search, ShieldOff, Share2 } from 'lucide-react'
import { PageHeader } from '@/components/ui/page-header'
import { Card, CardContent } from '@/components/ui/card'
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
import { copyText } from '@/lib/clipboard'
import { getMySessionShareList, revokeMySessionShare } from '../api'

const getShareStatus = (share: {
  revokedAt?: string
  expiresAt?: string
}): { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' } => {
  if (share.revokedAt) {
    return { label: '已撤销', variant: 'outline' }
  }

  if (share.expiresAt) {
    const expiresAt = new Date(share.expiresAt)
    if (!Number.isNaN(expiresAt.getTime()) && expiresAt.getTime() < Date.now()) {
      return { label: '已过期', variant: 'secondary' }
    }
  }

  return { label: '有效', variant: 'default' }
}

export default function SessionSharePage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(30)
  const [keyword, setKeyword] = useState('')
  const [searchKeyword, setSearchKeyword] = useState('')

  const shareListQuery = useQuery({
    queryKey: ['mySessionShareList', page, pageSize, searchKeyword],
    queryFn: () =>
      getMySessionShareList({
        page,
        pageSize,
        keyword: searchKeyword || undefined,
      }),
  })

  const revokeMutation = useMutation({
    mutationFn: revokeMySessionShare,
    onSuccess: async () => {
      toast.success('分享已撤销')
      await queryClient.invalidateQueries({ queryKey: ['mySessionShareList'] })
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '撤销失败')
    },
  })

  const total = shareListQuery.data?.total || 0
  const shareList = shareListQuery.data?.list || []
  const emptyMessage =
    shareListQuery.error instanceof Error ? shareListQuery.error.message : '暂无分享记录'

  const handleCopy = async (shareURL: string) => {
    if (await copyText(shareURL)) {
      toast.success('分享链接已复制')
    } else {
      toast.error('复制失败，请手动复制')
    }
  }

  // 一屏高度锚定（详见 AGENTS.md「一屏页面布局」）：父级 MainLayout 是 min-h-svh 非定高，
  // h-full 解析不出会被撑开；按真实 chrome 反推（base 80 / md 112），padding 由父级 <main> 提供。
  return (
    <div className="flex h-[calc(100dvh-80px)] flex-col gap-6 overflow-hidden md:h-[calc(100dvh-112px)]">
      <PageHeader
        className="shrink-0"
        title="分享记录"
        description="管理我创建的对话分享链接，随时复制、打开或撤销。"
      />

      <Card className="flex min-h-0 flex-1 flex-col overflow-hidden py-0">
        <CardContent className="flex min-h-0 flex-1 flex-col gap-4 p-4 sm:p-6">
          {/* 搜索筛选 */}
          <div className="flex shrink-0 flex-col gap-3 rounded-xl border border-border/60 bg-muted/20 p-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="relative w-full sm:max-w-sm">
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
                placeholder="搜索会话标题或 Agent"
                className="bg-background pl-9"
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
                  setPage(1)
                  void queryClient.invalidateQueries({ queryKey: ['mySessionShareList'] })
                }}
              >
                <RefreshCw className="mr-2 h-4 w-4" />
                刷新
              </Button>
            </div>
          </div>

          {/* 表格 */}
          <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border/70 bg-background">
            <div className="flex-1 overflow-auto">
            <Table>
              <TableHeader className="sticky top-0 z-10 bg-background [&_th]:bg-background">
                <TableRow className="bg-muted/20 hover:bg-muted/20">
                  <TableHead className="min-w-[260px] whitespace-nowrap">会话标题</TableHead>
                  <TableHead className="min-w-[160px] whitespace-nowrap">来源 Agent</TableHead>
                  <TableHead className="whitespace-nowrap">分享状态</TableHead>
                  <TableHead className="whitespace-nowrap text-center">访问次数</TableHead>
                  <TableHead className="whitespace-nowrap">创建时间</TableHead>
                  <TableHead className="whitespace-nowrap text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {shareListQuery.isLoading &&
                  Array.from({ length: 6 }).map((_, index) => (
                    <TableRow key={`skeleton-${index}`}>
                      <TableCell colSpan={6} className="py-4">
                        <Skeleton className="h-6 w-full" />
                      </TableCell>
                    </TableRow>
                  ))}
                {shareList.map((share) => {
                  const status = getShareStatus(share)
                  return (
                    <TableRow key={share.id}>
                      <TableCell className="min-w-[260px]">
                        <div className="max-w-[340px] space-y-1">
                          <div className="truncate font-medium">
                            {share.title || `${share.agentName || '未命名 Agent'} 对话`}
                          </div>
                          <div className="line-clamp-1 break-all text-xs text-muted-foreground">
                            {share.shareURL}
                          </div>
                        </div>
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2 text-sm">
                          <span className="text-base leading-none">{share.agentAvatar || '🤖'}</span>
                          <span className="truncate">{share.agentName || '未知 Agent'}</span>
                        </div>
                      </TableCell>
                      <TableCell>
                        <div className="space-y-1">
                          <Badge variant={status.variant}>{status.label}</Badge>
                          <div className="text-xs text-muted-foreground">
                            {share.expiresAt ? `到期：${share.expiresAt}` : '长期有效'}
                          </div>
                          {share.lastViewedAt && (
                            <div className="text-xs text-muted-foreground">
                              最近访问：{share.lastViewedAt}
                            </div>
                          )}
                        </div>
                      </TableCell>
                      <TableCell className="text-center">{share.viewCount}</TableCell>
                      <TableCell className="text-muted-foreground">{share.createdAt}</TableCell>
                      <TableCell>
                        <div className="flex items-center justify-end gap-1">
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-8 w-8"
                            title="复制链接"
                            onClick={() => void handleCopy(share.shareURL)}
                          >
                            <Copy className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-8 w-8"
                            title="打开链接"
                            onClick={() =>
                              window.open(share.shareURL, '_blank', 'noopener,noreferrer')
                            }
                          >
                            <ExternalLink className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-8 w-8 text-muted-foreground hover:text-destructive"
                            title="撤销分享"
                            disabled={Boolean(share.revokedAt) || revokeMutation.isPending}
                            onClick={() => revokeMutation.mutate({ id: share.id })}
                          >
                            <ShieldOff className="h-4 w-4" />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  )
                })}
                {!shareListQuery.isLoading && shareList.length === 0 && (
                  <TableRow>
                    <TableCell colSpan={6} className="py-14 text-center text-muted-foreground">
                      <div className="flex flex-col items-center gap-3">
                        <Share2 className="h-8 w-8 text-muted-foreground/60" />
                        <span>{emptyMessage}</span>
                      </div>
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </div>
          </div>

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
    </div>
  )
}
