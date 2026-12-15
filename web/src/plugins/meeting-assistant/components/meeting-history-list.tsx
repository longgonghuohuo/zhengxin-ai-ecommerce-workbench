import { useState } from 'react'
import dayjs from 'dayjs'
import { AlertCircle, AudioLines, ChevronLeft, ChevronRight, Loader2, Plus, Search, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { useDebounce } from '@/hooks/use-debounce'
import { cn } from '@/lib/utils'
import { useDeleteMeetingMinutes, useMeetingMinutesList } from '../hooks'
import { MEETING_STATUS_META, type MeetingMinutes, type MeetingMinutesStatus } from '../types'

const PAGE_SIZE = 20

const isActiveStatus = (s: MeetingMinutesStatus) => s === 'transcribing' || s === 'generating'
const isFailedStatus = (s: MeetingMinutesStatus) => s === 'transcribe_failed' || s === 'generate_failed'

interface MeetingHistoryListProps {
  selectedId: number | null
  onSelect: (id: number) => void
  onCreateNew: () => void
  /** 删除成功后回调（页面用于清掉被删记录的选中态） */
  onDeleted?: (id: number) => void
}

/** 左栏：会议历史列表（搜索 + 分页 + 删除确认） */
export const MeetingHistoryList = ({
  selectedId,
  onSelect,
  onCreateNew,
  onDeleted,
}: MeetingHistoryListProps) => {
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const debouncedKeyword = useDebounce(keyword.trim(), 300)

  const { data, isLoading, isError, error, refetch } = useMeetingMinutesList({
    page,
    pageSize: PAGE_SIZE,
    keyword: debouncedKeyword || undefined,
  })
  const deleteMutation = useDeleteMeetingMinutes()

  const list = data?.list ?? []
  const total = data?.total ?? 0
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))
  const hasKeyword = Boolean(debouncedKeyword)
  const showSearch = hasKeyword || total > 0 || isLoading || isError

  const handleDelete = async (record: MeetingMinutes) => {
    const ok = await confirm({
      title: '确认删除会议记录',
      description: `删除「${record.title || '未命名会议'}」后不可恢复，确定继续？`,
      variant: 'destructive',
    })
    if (!ok) return
    try {
      await deleteMutation.mutateAsync({ id: record.ID })
      onDeleted?.(record.ID)
    } catch (e) {
      // 失败 toast 已由 mutation onError 弹出，这里留痕即可
      console.warn('[meeting-assistant] 删除会议记录失败:', e)
    }
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="space-y-2 border-b p-3">
        <Button className="w-full" size="sm" onClick={onCreateNew}>
          <Plus className="mr-1.5 h-4 w-4" />
          新建会议纪要
        </Button>
        {showSearch && (
          <div className="relative">
            <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={keyword}
              onChange={(e) => {
                setKeyword(e.target.value)
                setPage(1)
              }}
              placeholder="搜索会议标题"
              className="h-8 pl-8 text-sm"
            />
          </div>
        )}
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto p-2">
        {isLoading ? (
          <div className="space-y-2 p-1">
            {Array.from({ length: 6 }).map((_, i) => (
              <Skeleton key={i} className="h-14 w-full rounded-md" />
            ))}
          </div>
        ) : isError ? (
          <div className="py-12 text-center">
            <AlertCircle className="mx-auto h-6 w-6 text-destructive/60" />
            <p className="mt-2 text-sm font-medium">加载失败</p>
            <p className="mt-1 px-2 text-xs text-muted-foreground">
              {error instanceof Error ? error.message : '请稍后重试'}
            </p>
            <Button variant="outline" size="sm" className="mt-3" onClick={() => refetch()}>
              重试
            </Button>
          </div>
        ) : total === 0 && !hasKeyword ? (
          <div className="flex flex-col items-center gap-2 px-3 py-14 text-center">
            <AudioLines className="h-8 w-8 text-muted-foreground/50" />
            <p className="text-sm font-medium">还没有会议记录</p>
            <p className="text-xs leading-relaxed text-muted-foreground">
              粘贴转写稿、上传文稿或现场录音，即可生成第一份结构化纪要
            </p>
          </div>
        ) : total === 0 ? (
          <div className="py-12 text-center">
            <p className="text-sm text-muted-foreground">没有匹配的会议</p>
            <Button
              variant="ghost"
              size="sm"
              className="mt-2"
              onClick={() => {
                setKeyword('')
                setPage(1)
              }}
            >
              清空搜索
            </Button>
          </div>
        ) : (
          <ul className="space-y-1">
            {list.map((record) => {
              const selected = record.ID === selectedId
              const meta = MEETING_STATUS_META[record.status]
              return (
                <li key={record.ID} className="group relative">
                  <button
                    type="button"
                    onClick={() => onSelect(record.ID)}
                    className={cn(
                      'w-full rounded-md px-2.5 py-2 text-left transition-colors',
                      selected ? 'bg-muted' : 'hover:bg-muted/50'
                    )}
                  >
                    <span className="line-clamp-1 pr-6 text-sm font-medium">
                      {record.title || '未命名会议'}
                    </span>
                    <span className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
                      <span
                        className={cn(
                          'inline-flex items-center gap-1',
                          isFailedStatus(record.status) && 'text-destructive'
                        )}
                      >
                        {isActiveStatus(record.status) && (
                          <Loader2 className="h-3 w-3 animate-spin" />
                        )}
                        {meta?.label ?? record.status}
                      </span>
                      <span aria-hidden>·</span>
                      <span>{dayjs(record.CreatedAt).format('MM-DD HH:mm')}</span>
                    </span>
                  </button>
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label="删除"
                    className="absolute right-1 top-1.5 h-7 w-7 text-muted-foreground opacity-0 transition-opacity hover:text-destructive group-hover:opacity-100"
                    disabled={deleteMutation.isPending}
                    onClick={() => handleDelete(record)}
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </Button>
                </li>
              )
            })}
          </ul>
        )}
      </div>

      {totalPages > 1 && (
        <div className="flex items-center justify-between border-t px-3 py-1.5 text-xs text-muted-foreground">
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7"
            aria-label="上一页"
            disabled={page <= 1}
            onClick={() => setPage((p) => Math.max(1, p - 1))}
          >
            <ChevronLeft className="h-4 w-4" />
          </Button>
          <span>
            {page} / {totalPages} 页
          </span>
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7"
            aria-label="下一页"
            disabled={page >= totalPages}
            onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
          >
            <ChevronRight className="h-4 w-4" />
          </Button>
        </div>
      )}

      <ConfirmDialog />
    </div>
  )
}
