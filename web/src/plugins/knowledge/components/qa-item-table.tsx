import { Eye, FileQuestion, Pencil, Plus, Search, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { QaItem } from '../types'

interface QaItemTableProps {
  items: QaItem[]
  total: number
  page: number
  pageSize: number
  keyword: string
  isLoading: boolean
  onKeywordChange: (keyword: string) => void
  onPageChange: (page: number) => void
  onView: (qaItemId: number) => void
  onEdit: (qaItemId: number) => void
  onDelete: (qaItemId: number) => void
  onCreate?: () => void
}

const formatDate = (value?: string) => {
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

/**
 * QA 问答表格（Claude 风）：quiet 边框卡、行操作 hover 才出现、空态三分。
 */
export function QaItemTable({
  items,
  total,
  page,
  pageSize,
  keyword,
  isLoading,
  onKeywordChange,
  onPageChange,
  onView,
  onEdit,
  onDelete,
  onCreate,
}: QaItemTableProps) {
  const pageCount = Math.max(1, Math.ceil(total / pageSize))
  const isFirstRun = !isLoading && items.length === 0 && !keyword.trim()
  const isFilteredEmpty = !isLoading && items.length === 0 && Boolean(keyword.trim())

  if (isFirstRun) {
    return (
      <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-20 text-center">
        <FileQuestion className="h-8 w-8 text-muted-foreground/50" strokeWidth={1.5} />
        <h3 className="mt-5 font-serif text-lg font-semibold tracking-tight text-foreground">
          录入第一条问答
        </h3>
        <p className="mt-2 max-w-sm text-sm leading-6 text-muted-foreground">
          维护标准问与答案，支持相似问召回；也可以通过 CSV 批量导入。
        </p>
        {onCreate && (
          <Button className="mt-6" onClick={onCreate}>
            <Plus className="mr-2 h-4 w-4" />
            新增问答
          </Button>
        )}
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="relative w-full max-w-xs">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={keyword}
            onChange={(event) => onKeywordChange(event.target.value)}
            className="h-9 border-border/60 bg-card pl-9 shadow-none"
            placeholder="搜索标准问或答案"
          />
        </div>
        <span className="text-xs text-muted-foreground">共 {total} 条问答</span>
      </div>

      {isFilteredEmpty ? (
        <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-border/70 px-6 py-14 text-center">
          <p className="text-sm text-muted-foreground">没有匹配「{keyword.trim()}」的问答</p>
          <Button variant="ghost" size="sm" className="mt-3" onClick={() => onKeywordChange('')}>
            清除搜索
          </Button>
        </div>
      ) : (
        <div className="overflow-hidden rounded-xl border border-border/60 bg-card">
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead>标准问</TableHead>
                <TableHead className="w-24">问题数</TableHead>
                <TableHead className="w-44">更新时间</TableHead>
                <TableHead className="w-32" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {isLoading
                ? Array.from({ length: 5 }).map((_, index) => (
                    <TableRow key={index}>
                      <TableCell>
                        <Skeleton className="h-5 w-56" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-5 w-12" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="h-5 w-32" />
                      </TableCell>
                      <TableCell>
                        <Skeleton className="ml-auto h-8 w-24" />
                      </TableCell>
                    </TableRow>
                  ))
                : items.map((item) => (
                    <TableRow
                      key={item.ID}
                      className="group cursor-pointer"
                      onClick={() => onView(item.ID)}
                    >
                      <TableCell>
                        <div className="font-medium text-foreground">{item.standardQuestion}</div>
                      </TableCell>
                      <TableCell className="text-sm text-muted-foreground">
                        {item.questionCount || 0}
                      </TableCell>
                      <TableCell className="whitespace-nowrap text-sm text-muted-foreground">
                        {formatDate(item.UpdatedAt)}
                      </TableCell>
                      <TableCell>
                        {/* 行操作按需呈现：hover 才出现 */}
                        <div
                          className="flex items-center justify-end gap-0.5 opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100"
                          onClick={(event) => event.stopPropagation()}
                        >
                          <Button
                            variant="ghost"
                            size="icon"
                            className="size-8 text-muted-foreground hover:text-foreground"
                            title="查看"
                            onClick={() => onView(item.ID)}
                          >
                            <Eye className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="size-8 text-muted-foreground hover:text-foreground"
                            title="编辑"
                            onClick={() => onEdit(item.ID)}
                          >
                            <Pencil className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="size-8 text-muted-foreground hover:text-destructive"
                            title="删除"
                            onClick={() => onDelete(item.ID)}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
            </TableBody>
          </Table>
        </div>
      )}

      {pageCount > 1 && !isFilteredEmpty && (
        <div className="flex items-center justify-center gap-4 pt-2 text-sm text-muted-foreground">
          <Button
            variant="ghost"
            size="sm"
            disabled={page <= 1}
            onClick={() => onPageChange(page - 1)}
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
            onClick={() => onPageChange(page + 1)}
          >
            下一页
          </Button>
        </div>
      )}
    </div>
  )
}
