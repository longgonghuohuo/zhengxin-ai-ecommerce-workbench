import { useDeferredValue, useState, type MouseEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { MessageSquareQuote, Pencil, Plus, Search, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { deleteKnowledgeBase, getKnowledgeBaseList } from '../api'
import type { KnowledgeBaseResponse } from '../types'

const formatAbsoluteDate = (value?: string) => {
  if (!value) {
    return '未知时间'
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '未知时间'
  }

  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const formatRelativeDate = (value?: string) => {
  if (!value) {
    return '未知时间'
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '未知时间'
  }

  const diffMinutes = Math.round((date.getTime() - Date.now()) / (1000 * 60))
  const absoluteMinutes = Math.abs(diffMinutes)

  if (absoluteMinutes < 1) {
    return '刚刚'
  }

  if (absoluteMinutes < 60) {
    return `${absoluteMinutes} 分钟${diffMinutes >= 0 ? '后' : '前'}`
  }

  const diffHours = Math.round(diffMinutes / 60)
  const absoluteHours = Math.abs(diffHours)
  if (absoluteHours < 24) {
    return `${absoluteHours} 小时${diffHours >= 0 ? '后' : '前'}`
  }

  const diffDays = Math.round(diffHours / 24)
  const absoluteDays = Math.abs(diffDays)
  if (absoluteDays < 30) {
    return `${absoluteDays} 天${diffDays >= 0 ? '后' : '前'}`
  }

  return formatAbsoluteDate(value)
}

const parseTags = (value?: string) =>
  value
    ? value
        .split(',')
        .map((tag) => tag.trim())
        .filter(Boolean)
    : []

/**
 * QA 知识库列表（Claude Projects 风）：
 * 与文档知识库列表同一套设计语言——quiet 卡片、hover 显现操作、空态三分。
 */
export function QaKnowledgeBaseList() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const [searchInput, setSearchInput] = useState('')
  const deferredSearchInput = useDeferredValue(searchInput.trim())

  const { data, isLoading } = useQuery({
    queryKey: ['qa-knowledge-base-list', deferredSearchInput],
    queryFn: () =>
      getKnowledgeBaseList({
        page: 1,
        pageSize: 100,
        name: deferredSearchInput || undefined,
        contentType: 'qa',
      }),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteKnowledgeBase,
    onSuccess: async () => {
      toast.success('QA知识库删除成功')
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['qa-knowledge-base-list'] }),
        queryClient.invalidateQueries({ queryKey: ['knowledge-base-tag-options'] }),
      ])
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : 'QA知识库删除失败')
    },
  })

  const handleDelete = async (event: MouseEvent, knowledgeBase: KnowledgeBaseResponse) => {
    event.stopPropagation()

    const confirmed = await confirm({
      title: '确认删除 QA 知识库',
      description: `确定删除“${knowledgeBase.name}”吗？该知识库下的问答会一并删除。`,
      confirmText: '确认删除',
      cancelText: '取消',
      variant: 'destructive',
    })

    if (!confirmed) {
      return
    }

    deleteMutation.mutate(knowledgeBase.ID)
  }

  const knowledgeBases = data?.list || []
  const total = data?.total || 0
  const hasActiveFilters = Boolean(deferredSearchInput)
  const isFirstRun = !isLoading && total === 0 && !hasActiveFilters
  const isFilteredEmpty = !isLoading && knowledgeBases.length === 0 && hasActiveFilters

  return (
    <div className="w-full">
      <header className="flex flex-wrap items-end justify-between gap-4 pb-8 pt-6">
        <div>
          <h1 className="font-serif text-3xl font-semibold tracking-tight text-foreground">
            QA 知识库
          </h1>
          <p className="mt-2 text-sm text-muted-foreground">
            {total > 0 ? `共 ${total} 个知识库` : '维护标准问、相似问与答案'}
          </p>
        </div>

        {!isFirstRun && (
          <Button onClick={() => navigate('/knowledge/qa/create')}>
            <Plus className="mr-2 h-4 w-4" />
            新建 QA 知识库
          </Button>
        )}
      </header>

      {isFirstRun ? (
        <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-24 text-center">
          <MessageSquareQuote className="h-8 w-8 text-muted-foreground/50" strokeWidth={1.5} />
          <h2 className="mt-5 font-serif text-xl font-semibold tracking-tight text-foreground">
            创建第一个 QA 知识库
          </h2>
          <p className="mt-2 max-w-sm text-sm leading-6 text-muted-foreground">
            录入标准问与答案，或通过 CSV 批量导入，支持相似问召回。
          </p>
          <Button className="mt-7" onClick={() => navigate('/knowledge/qa/create')}>
            <Plus className="mr-2 h-4 w-4" />
            新建 QA 知识库
          </Button>
        </div>
      ) : (
        <>
          <div className="flex flex-wrap items-center gap-2 pb-6">
            <div className="relative w-full max-w-xs">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={searchInput}
                onChange={(event) => setSearchInput(event.target.value)}
                placeholder="搜索 QA 知识库"
                className="h-9 border-border/60 bg-card pl-9 shadow-none"
              />
            </div>
          </div>

          {isLoading ? (
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
              {Array.from({ length: 6 }).map((_, index) => (
                <div key={index} className="rounded-xl border border-border/60 bg-card p-5">
                  <Skeleton className="h-6 w-2/3" />
                  <Skeleton className="mt-3 h-4 w-full" />
                  <Skeleton className="mt-1.5 h-4 w-4/5" />
                  <Skeleton className="mt-5 h-3.5 w-1/2" />
                </div>
              ))}
            </div>
          ) : isFilteredEmpty ? (
            <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-16 text-center">
              <p className="text-sm text-muted-foreground">没有匹配的 QA 知识库</p>
              <Button variant="ghost" size="sm" className="mt-3" onClick={() => setSearchInput('')}>
                清除搜索
              </Button>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
              {knowledgeBases.map((knowledgeBase) => {
                const tags = parseTags(knowledgeBase.tags)

                return (
                  <div
                    key={knowledgeBase.ID}
                    className="group relative flex cursor-pointer flex-col rounded-xl border border-border/60 bg-card p-5 transition-colors hover:border-border hover:bg-muted/40"
                    onClick={() => navigate(`/knowledge/qa/detail?kbId=${knowledgeBase.ID}`)}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <h3 className="line-clamp-1 font-serif text-lg font-semibold tracking-tight text-foreground">
                        {knowledgeBase.name || '未命名知识库'}
                      </h3>
                      <div className="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100">
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-7 text-muted-foreground hover:text-foreground"
                          title="编辑"
                          onClick={(event) => {
                            event.stopPropagation()
                            navigate(`/knowledge/qa/edit?kbId=${knowledgeBase.ID}`)
                          }}
                        >
                          <Pencil className="h-3.5 w-3.5" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-7 text-muted-foreground hover:text-destructive"
                          title="删除"
                          onClick={(event) => {
                            void handleDelete(event, knowledgeBase)
                          }}
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </Button>
                      </div>
                    </div>

                    <p className="mt-1.5 line-clamp-2 min-h-[44px] text-sm leading-6 text-muted-foreground">
                      {knowledgeBase.description || '暂无描述'}
                    </p>

                    {tags.length > 0 && (
                      <div className="mt-3 flex flex-wrap gap-1.5">
                        {tags.slice(0, 3).map((tag) => (
                          <span
                            key={tag}
                            className="rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground"
                          >
                            {tag}
                          </span>
                        ))}
                        {tags.length > 3 && (
                          <span className="rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground">
                            +{tags.length - 3}
                          </span>
                        )}
                      </div>
                    )}

                    <div className="mt-4 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-xs text-muted-foreground">
                      <span title={formatAbsoluteDate(knowledgeBase.UpdatedAt)}>
                        更新于 {formatRelativeDate(knowledgeBase.UpdatedAt)}
                      </span>
                      {knowledgeBase.status === 0 && (
                        <>
                          <span>·</span>
                          <span>已禁用</span>
                        </>
                      )}
                      {knowledgeBase.visibilityScope === 'private' && (
                        <>
                          <span>·</span>
                          <span>仅自己可见</span>
                        </>
                      )}
                    </div>
                  </div>
                )
              })}
            </div>
          )}
        </>
      )}

      <ConfirmDialog />
    </div>
  )
}
