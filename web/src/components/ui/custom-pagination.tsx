import * as React from 'react'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { cn } from '@/lib/utils'

interface CustomPaginationProps {
  current: number
  pageSize: number
  total: number
  onChange: (page: number, pageSize: number) => void
  disabled?: boolean
  className?: string
  showSizeChanger?: boolean
  showSummary?: boolean
  showPrevNext?: boolean
  pageSizeOptions?: number[]
}

export function CustomPagination({
  current,
  pageSize,
  total,
  onChange,
  disabled = false,
  className,
  showSizeChanger = true,
  showSummary = true,
  showPrevNext = true,
  pageSizeOptions = [10, 20, 30, 50, 100],
}: CustomPaginationProps) {
  const totalPages = Math.ceil(total / pageSize)
  const [isMobile, setIsMobile] = React.useState(false)

  React.useEffect(() => {
    const checkIsMobile = () => {
      setIsMobile(window.innerWidth < 640)
    }

    checkIsMobile()
    window.addEventListener('resize', checkIsMobile)

    return () => window.removeEventListener('resize', checkIsMobile)
  }, [])

  const handlePageChange = (page: number) => {
    if (page >= 1 && page <= totalPages && page !== current) {
      onChange(page, pageSize)
    }
  }

  const handlePageSizeChange = (newPageSize: string) => {
    const size = parseInt(newPageSize, 10)
    onChange(1, size)
  }

  const renderPageNumbers = () => {
    const pages = []
    const maxVisible = isMobile ? 3 : 5

    if (totalPages <= maxVisible + 1) {
      // 如果总页数较少，直接显示所有页码
      for (let i = 1; i <= totalPages; i++) {
        pages.push(
          <Button
            key={i}
            variant={i === current ? 'default' : 'outline'}
            size="sm"
            onClick={() => handlePageChange(i)}
            disabled={disabled}
            className="h-8 w-8 p-0"
          >
            {i}
          </Button>
        )
      }
    } else if (isMobile) {
      // 移动端简化显示：1, 2, 3, ...最终值
      for (let i = 1; i <= Math.min(3, totalPages); i++) {
        pages.push(
          <Button
            key={i}
            variant={i === current ? 'default' : 'outline'}
            size="sm"
            onClick={() => handlePageChange(i)}
            disabled={disabled}
            className="h-8 w-8 p-0"
          >
            {i}
          </Button>
        )
      }

      if (totalPages > 3) {
        pages.push(
          <span key="ellipsis" className="px-1 text-muted-foreground">
            ...
          </span>
        )

        pages.push(
          <Button
            key={totalPages}
            variant={totalPages === current ? 'default' : 'outline'}
            size="sm"
            onClick={() => handlePageChange(totalPages)}
            disabled={disabled}
            className="h-8 w-8 p-0"
          >
            {totalPages}
          </Button>
        )
      }
    } else {
      // 桌面端原有逻辑
      let start = Math.max(1, current - Math.floor(maxVisible / 2))
      const end = Math.min(totalPages, start + maxVisible - 1)

      if (end - start + 1 < maxVisible) {
        start = Math.max(1, end - maxVisible + 1)
      }

      if (start > 1) {
        pages.push(
          <Button
            key={1}
            variant="outline"
            size="sm"
            onClick={() => handlePageChange(1)}
            disabled={disabled}
            className="h-8 w-8 p-0"
          >
            1
          </Button>
        )
        if (start > 2) {
          pages.push(
            <span key="ellipsis-start" className="px-1 text-muted-foreground">
              ...
            </span>
          )
        }
      }

      for (let i = start; i <= end; i++) {
        pages.push(
          <Button
            key={i}
            variant={i === current ? 'default' : 'outline'}
            size="sm"
            onClick={() => handlePageChange(i)}
            disabled={disabled}
            className="h-8 w-8 p-0"
          >
            {i}
          </Button>
        )
      }

      if (end < totalPages) {
        if (end < totalPages - 1) {
          pages.push(
            <span key="ellipsis-end" className="px-1 text-muted-foreground">
              ...
            </span>
          )
        }
        pages.push(
          <Button
            key={totalPages}
            variant="outline"
            size="sm"
            onClick={() => handlePageChange(totalPages)}
            disabled={disabled}
            className="h-8 w-8 p-0"
          >
            {totalPages}
          </Button>
        )
      }
    }

    return pages
  }

  return (
    <div
      className={cn(
        'flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between',
        className
      )}
    >
      {showSummary && (
        <div className={cn('text-sm text-muted-foreground', isMobile && 'text-center')}>
          共 {total} 条记录，第 {current} 页，共 {totalPages} 页
        </div>
      )}

      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:gap-2">
        {showSizeChanger && (
          <div className={cn('flex items-center gap-2', isMobile && 'justify-center')}>
            <span className="text-sm text-muted-foreground">每页</span>
            <Select
              value={pageSize.toString()}
              onValueChange={handlePageSizeChange}
              disabled={disabled}
            >
              <SelectTrigger className="h-8 w-[70px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {pageSizeOptions.map((size) => (
                  <SelectItem key={size} value={size.toString()}>
                    {size}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <span className="text-sm text-muted-foreground">条</span>
          </div>
        )}

        <div className={cn('flex items-center gap-1', isMobile && 'justify-center')}>
          {showPrevNext && (
            <Button
              variant="outline"
              size="sm"
              onClick={() => handlePageChange(current - 1)}
              disabled={current <= 1 || disabled}
              className="h-8 w-8 p-0"
            >
              <ChevronLeft className="h-4 w-4" />
            </Button>
          )}

          <div
            className={cn(
              'flex items-center gap-1',
              isMobile && 'max-w-[calc(100vw-8rem)] overflow-x-auto pb-1'
            )}
          >
            {renderPageNumbers()}
          </div>

          {showPrevNext && (
            <Button
              variant="outline"
              size="sm"
              onClick={() => handlePageChange(current + 1)}
              disabled={current >= totalPages || disabled}
              className="h-8 w-8 p-0"
            >
              <ChevronRight className="h-4 w-4" />
            </Button>
          )}
        </div>
      </div>
    </div>
  )
}
