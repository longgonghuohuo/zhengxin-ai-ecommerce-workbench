import { useDeferredValue, useState, useEffect, type MouseEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { BookOpen, Pencil, Plus, Search, SearchCheck, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { toast } from 'sonner'
import { deleteKnowledgeBase, getKnowledgeBaseList } from '../api'
import type { KnowledgeBaseResponse } from '../types'

const PAGE_SIZE = 12
const ALL_TAGS = '__all_tags__'

const parseTags = (tagsString?: string) => {
  if (!tagsString) {
    return []
  }

  return tagsString
    .split(',')
    .map((tag) => tag.trim())
    .filter(Boolean)
}

const formatAbsoluteDate = (dateString?: string) => {
  if (!dateString) {
    return '未知时间'
  }

  const date = new Date(dateString)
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

const formatRelativeDate = (dateString?: string) => {
  if (!dateString) {
    return '未知时间'
  }

  const date = new Date(dateString)
  if (Number.isNaN(date.getTime())) {
    return '未知时间'
  }

  const diff = date.getTime() - Date.now()
  const diffMinutes = Math.round(diff / (1000 * 60))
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

  return formatAbsoluteDate(dateString)
}

/**
 * 文档知识库列表（Claude Projects 风）：
 * 居中列 + 衬线标题 + quiet 卡片网格；操作 hover 才出现；空态三分。
 */
export function KnowledgeBaseList() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [searchInput, setSearchInput] = useState('')
  const deferredSearchInput = useDeferredValue(searchInput.trim())
  const [selectedTag, setSelectedTag] = useState(ALL_TAGS)
  const [page, setPage] = useState(1)
  const [confirmDelete, setConfirmDelete] = useState<{
    show: boolean
    id: number | null
    name: string
  }>({
    show: false,
    id: null,
    name: '',
  })

  const {
    data: knowledgeBaseData,
    isLoading,
    isFetching,
  } = useQuery({
    queryKey: ['knowledge-base-list', page, PAGE_SIZE, deferredSearchInput, selectedTag],
    queryFn: () =>
      getKnowledgeBaseList({
        page,
        pageSize: PAGE_SIZE,
        name: deferredSearchInput || undefined,
        tags: selectedTag === ALL_TAGS ? undefined : selectedTag,
        contentType: 'document',
      }),
  })

  const { data: tagSourceData } = useQuery({
    queryKey: ['knowledge-base-tag-options'],
    queryFn: async () => {
      const initialData = await getKnowledgeBaseList({
        page: 1,
        pageSize: 1,
        contentType: 'document',
      })

      if (!initialData.total || initialData.total <= 1) {
        return initialData
      }

      return getKnowledgeBaseList({
        page: 1,
        pageSize: initialData.total,
        contentType: 'document',
      })
    },
    staleTime: 5 * 60 * 1000,
  })

  const knowledgeBases = knowledgeBaseData?.list || []
  const total = knowledgeBaseData?.total || 0
  const pageSize = knowledgeBaseData?.pageSize || PAGE_SIZE
  const pageCount = Math.max(1, Math.ceil(total / pageSize))
  const tagOptions = Array.from(
    new Set((tagSourceData?.list || []).flatMap((kb) => parseTags(kb.tags)))
  ).sort((left, right) => left.localeCompare(right, 'zh-CN'))
  const hasActiveFilters = selectedTag !== ALL_TAGS || Boolean(deferredSearchInput)

  // 空态三分：首次进入(无数据无筛选)只留一个居中 CTA；筛选空保留工具栏；加载走骨架
  const isFirstRun = !isLoading && total === 0 && !hasActiveFilters
  const isFilteredEmpty = !isLoading && knowledgeBases.length === 0 && hasActiveFilters

  useEffect(() => {
    if (!tagSourceData) {
      return
    }

    if (selectedTag !== ALL_TAGS && !tagOptions.includes(selectedTag)) {
      setSelectedTag(ALL_TAGS)
    }
  }, [selectedTag, tagOptions, tagSourceData])

  const deleteKnowledgeBaseMutation = useMutation({
    mutationFn: deleteKnowledgeBase,
    onSuccess: async () => {
      toast.success('知识库删除成功')

      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['knowledge-base-list'] }),
        queryClient.invalidateQueries({ queryKey: ['knowledge-base-tag-options'] }),
      ])

      if (knowledgeBases.length === 1 && page > 1) {
        setPage((currentPage) => currentPage - 1)
      }
    },
    onError: (error: unknown) => {
      console.error('Failed to delete knowledge base:', error)
      toast.error(error instanceof Error ? error.message : '删除知识库失败')
    },
  })

  const handleCreateKnowledgeBase = () => {
    navigate('/knowledge/kb/create')
  }

  const handleViewKnowledgeBase = (id: number) => {
    navigate(`/knowledge/kb/detail?kbId=${id}`)
  }

  const handleEditKnowledgeBase = (event: MouseEvent, id: number) => {
    event.stopPropagation()
    navigate(`/knowledge/kb/edit?kbId=${id}`)
  }

  const openDeleteDialog = (event: MouseEvent, id: number, name: string) => {
    event.stopPropagation()
    setConfirmDelete({
      show: true,
      id,
      name,
    })
  }

  const closeDeleteDialog = () => {
    setConfirmDelete({
      show: false,
      id: null,
      name: '',
    })
  }

  const handleDelete = async () => {
    if (!confirmDelete.id) {
      return
    }

    try {
      await deleteKnowledgeBaseMutation.mutateAsync(confirmDelete.id)
      closeDeleteDialog()
    } catch {
      // 错误提示由 mutation 的 onError 统一处理
    }
  }

  const clearFilters = () => {
    setSearchInput('')
    setSelectedTag(ALL_TAGS)
    setPage(1)
  }

  return (
    <div className="w-full">
      <header className="flex flex-wrap items-end justify-between gap-4 pb-8 pt-6">
        <div>
          <h1 className="font-serif text-3xl font-semibold tracking-tight text-foreground">
            文档知识库
          </h1>
          <p className="mt-2 text-sm text-muted-foreground">
            {total > 0 ? `共 ${total} 个知识库` : '沉淀长文档、制度规范与产品资料'}
          </p>
        </div>

        {!isFirstRun && (
          <div className="flex items-center gap-2">
            <Button
              variant="ghost"
              className="text-muted-foreground hover:text-foreground"
              onClick={() => navigate('/knowledge/search')}
            >
              <SearchCheck className="mr-2 h-4 w-4" />
              全库搜索
            </Button>
            <Button onClick={handleCreateKnowledgeBase}>
              <Plus className="mr-2 h-4 w-4" />
              新建知识库
            </Button>
          </div>
        )}
      </header>

      {isFirstRun ? (
        <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-24 text-center">
          <BookOpen className="h-8 w-8 text-muted-foreground/50" strokeWidth={1.5} />
          <h2 className="mt-5 font-serif text-xl font-semibold tracking-tight text-foreground">
            创建第一个知识库
          </h2>
          <p className="mt-2 max-w-sm text-sm leading-6 text-muted-foreground">
            上传产品手册、FAQ、SOP 等文档，自动解析为可检索的知识块。
          </p>
          <Button className="mt-7" onClick={handleCreateKnowledgeBase}>
            <Plus className="mr-2 h-4 w-4" />
            新建知识库
          </Button>
        </div>
      ) : (
        <>
          <div className="flex flex-wrap items-center gap-2 pb-6">
            <div className="relative w-full max-w-xs">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={searchInput}
                onChange={(event) => {
                  setSearchInput(event.target.value)
                  setPage(1)
                }}
                placeholder="搜索知识库"
                className="h-9 border-border/60 bg-card pl-9 shadow-none"
              />
              {isFetching && !isLoading && (
                <div className="absolute right-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 animate-spin rounded-full border-2 border-border border-t-muted-foreground" />
              )}
            </div>

            {tagOptions.length > 0 && (
              <Select
                value={selectedTag}
                onValueChange={(value) => {
                  setSelectedTag(value)
                  setPage(1)
                }}
              >
                <SelectTrigger className="h-9 w-36 border-border/60 bg-card shadow-none">
                  <SelectValue placeholder="全部标签" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={ALL_TAGS}>全部标签</SelectItem>
                  {tagOptions.map((tag) => (
                    <SelectItem key={tag} value={tag}>
                      {tag}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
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
              <p className="text-sm text-muted-foreground">没有匹配的知识库</p>
              <Button variant="ghost" size="sm" className="mt-3" onClick={clearFilters}>
                清除筛选
              </Button>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
              {knowledgeBases.map((knowledgeBase) => (
                <KnowledgeBaseCard
                  key={knowledgeBase.ID}
                  knowledgeBase={knowledgeBase}
                  onView={handleViewKnowledgeBase}
                  onEdit={handleEditKnowledgeBase}
                  onDelete={openDeleteDialog}
                />
              ))}
            </div>
          )}

          {pageCount > 1 && (
            <div className="mt-10 flex items-center justify-center gap-4 text-sm text-muted-foreground">
              <Button
                variant="ghost"
                size="sm"
                disabled={page <= 1}
                onClick={() => setPage((currentPage) => currentPage - 1)}
              >
                上一页
              </Button>
              <span>
                {page} / {pageCount}
              </span>
              <Button
                variant="ghost"
                size="sm"
                disabled={page >= pageCount}
                onClick={() => setPage((currentPage) => currentPage + 1)}
              >
                下一页
              </Button>
            </div>
          )}
        </>
      )}

      <Dialog open={confirmDelete.show} onOpenChange={(open) => !open && closeDeleteDialog()}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认删除知识库</DialogTitle>
            <DialogDescription>
              您确定要删除知识库 “{confirmDelete.name}”
              吗？此操作不可恢复，知识库中的文档和知识点都会被永久删除。
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <DialogClose asChild>
              <Button variant="outline">取消</Button>
            </DialogClose>
            <Button
              variant="destructive"
              onClick={handleDelete}
              disabled={deleteKnowledgeBaseMutation.isPending}
            >
              确认删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

function KnowledgeBaseCard({
  knowledgeBase,
  onView,
  onEdit,
  onDelete,
}: {
  knowledgeBase: KnowledgeBaseResponse
  onView: (id: number) => void
  onEdit: (event: MouseEvent, id: number) => void
  onDelete: (event: MouseEvent, id: number, name: string) => void
}) {
  const tags = parseTags(knowledgeBase.tags)

  return (
    <div
      className="group relative flex cursor-pointer flex-col rounded-xl border border-border/60 bg-card p-5 transition-colors hover:border-border hover:bg-muted/40"
      onClick={() => onView(knowledgeBase.ID)}
    >
      <div className="flex items-start justify-between gap-2">
        <h3 className="line-clamp-1 font-serif text-lg font-semibold tracking-tight text-foreground">
          {knowledgeBase.name || '未命名知识库'}
        </h3>
        {/* 操作按需呈现：hover 才出现，避免常驻噪声 */}
        <div className="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity group-hover:opacity-100 focus-within:opacity-100">
          <Button
            variant="ghost"
            size="icon"
            className="size-7 text-muted-foreground hover:text-foreground"
            title="编辑"
            onClick={(event) => onEdit(event, knowledgeBase.ID)}
          >
            <Pencil className="h-3.5 w-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="size-7 text-muted-foreground hover:text-destructive"
            title="删除"
            onClick={(event) =>
              onDelete(event, knowledgeBase.ID, knowledgeBase.name || '未命名知识库')
            }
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
        <span>{knowledgeBase.documentCount || 0} 文档</span>
        <span>·</span>
        <span>{knowledgeBase.chunkCount || 0} 知识点</span>
        <span>·</span>
        <span title={formatAbsoluteDate(knowledgeBase.UpdatedAt)}>
          更新于 {formatRelativeDate(knowledgeBase.UpdatedAt)}
        </span>
        {/* 只标偏离默认的状态，启用/组织可见是常态不重复强调 */}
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
}
