import React from 'react'
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight } from 'lucide-react'

interface DataTablePaginationProps {
  /** 当前页码 */
  currentPage: number
  /** 每页条数 */
  pageSize: number
  /** 总条数 */
  total: number
  /** 页码变化回调 */
  onPageChange: (page: number, pageSize?: number) => void
  /** 每页条数变化回调 */
  onPageSizeChange?: (pageSize: number) => void
  /** 是否显示页码信息 */
  showInfo?: boolean
  /** 是否显示页码大小选择器 */
  showPageSizeSelector?: boolean
  /** 页码大小选项 */
  pageSizeOptions?: number[]
  /** 最大显示页码数 */
  maxVisiblePages?: number
  /** 自定义样式类名 */
  className?: string
}

export function DataTablePagination({
  currentPage,
  pageSize,
  total,
  onPageChange,
  onPageSizeChange,
  showInfo = true,
  showPageSizeSelector = true,
  pageSizeOptions = [10, 20, 30, 50, 100],
  maxVisiblePages = 5,
  className = '',
}: DataTablePaginationProps) {
  // 计算总页数
  const totalPages = Math.ceil(total / pageSize)

  // 计算显示信息
  const startItem = total === 0 ? 0 : (currentPage - 1) * pageSize + 1
  const endItem = Math.min(currentPage * pageSize, total)

  // 如果没有数据，显示基本信息
  if (total === 0) {
    return (
      <div className={`flex items-center justify-between space-x-6 lg:space-x-8 ${className}`}>
        <div className="text-sm text-muted-foreground">共 0 条记录</div>
      </div>
    )
  }

  // 生成分页页码
  const generatePaginationItems = () => {
    const items = []

    if (totalPages <= maxVisiblePages) {
      // 如果总页数小于等于最大显示页数，显示所有页码
      for (let i = 1; i <= totalPages; i++) {
        items.push(
          <PaginationItem key={i}>
            <PaginationLink
              onClick={() => onPageChange(i, pageSize)}
              isActive={currentPage === i}
              className="cursor-pointer"
            >
              {i}
            </PaginationLink>
          </PaginationItem>
        )
      }
    } else {
      // 复杂分页逻辑
      const startPage = Math.max(1, currentPage - Math.floor(maxVisiblePages / 2))
      const endPage = Math.min(totalPages, startPage + maxVisiblePages - 1)

      // 第一页
      if (startPage > 1) {
        items.push(
          <PaginationItem key={1}>
            <PaginationLink onClick={() => onPageChange(1, pageSize)} className="cursor-pointer">
              1
            </PaginationLink>
          </PaginationItem>
        )

        if (startPage > 2) {
          items.push(
            <PaginationItem key="ellipsis-start">
              <PaginationEllipsis />
            </PaginationItem>
          )
        }
      }

      // 中间页码
      for (let i = startPage; i <= endPage; i++) {
        items.push(
          <PaginationItem key={i}>
            <PaginationLink
              onClick={() => onPageChange(i, pageSize)}
              isActive={currentPage === i}
              className="cursor-pointer"
            >
              {i}
            </PaginationLink>
          </PaginationItem>
        )
      }

      // 最后一页
      if (endPage < totalPages) {
        if (endPage < totalPages - 1) {
          items.push(
            <PaginationItem key="ellipsis-end">
              <PaginationEllipsis />
            </PaginationItem>
          )
        }

        items.push(
          <PaginationItem key={totalPages}>
            <PaginationLink
              onClick={() => onPageChange(totalPages, pageSize)}
              className="cursor-pointer"
            >
              {totalPages}
            </PaginationLink>
          </PaginationItem>
        )
      }
    }

    return items
  }

  return (
    <div
      className={`flex flex-col sm:flex-row items-start sm:items-center justify-between space-y-4 sm:space-y-0 sm:space-x-6 lg:space-x-8 ${className}`}
    >
      {/* 左侧信息和页码大小选择器 */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center space-y-2 sm:space-y-0 sm:space-x-6 lg:space-x-8">
        {/* 分页信息 */}
        {showInfo && (
          <div className="text-sm text-muted-foreground whitespace-nowrap">
            显示第 {startItem}-{endItem} 条，共 {total} 条记录
          </div>
        )}

        {/* 页码大小选择器 */}
        {showPageSizeSelector && onPageSizeChange && (
          <div className="flex items-center space-x-2">
            <p className="text-sm font-medium whitespace-nowrap">每页显示</p>
            <Select
              value={`${pageSize}`}
              onValueChange={(value) => onPageSizeChange(Number(value))}
            >
              <SelectTrigger className="h-8 w-[70px]">
                <SelectValue placeholder={pageSize} />
              </SelectTrigger>
              <SelectContent side="top">
                {pageSizeOptions.map((option) => (
                  <SelectItem key={option} value={`${option}`}>
                    {option}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <p className="text-sm font-medium whitespace-nowrap">条</p>
          </div>
        )}
      </div>

      {/* 右侧分页控件 */}
      <div className="flex items-center space-x-2">
        {/* 快速跳转到第一页和最后一页的按钮 */}
        <div className="flex items-center space-x-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => onPageChange(1, pageSize)}
            disabled={currentPage <= 1}
            className="hidden sm:flex h-8 w-8 p-0"
          >
            <ChevronsLeft className="h-4 w-4" />
            <span className="sr-only">跳转到第一页</span>
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => onPageChange(currentPage - 1, pageSize)}
            disabled={currentPage <= 1}
            className="h-8 w-8 p-0"
          >
            <ChevronLeft className="h-4 w-4" />
            <span className="sr-only">上一页</span>
          </Button>
        </div>

        {/* 分页组件 */}
        {totalPages > 1 && (
          <Pagination>
            <PaginationContent>{generatePaginationItems()}</PaginationContent>
          </Pagination>
        )}

        {/* 下一页和最后一页 */}
        <div className="flex items-center space-x-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => onPageChange(currentPage + 1, pageSize)}
            disabled={currentPage >= totalPages}
            className="h-8 w-8 p-0"
          >
            <ChevronRight className="h-4 w-4" />
            <span className="sr-only">下一页</span>
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => onPageChange(totalPages, pageSize)}
            disabled={currentPage >= totalPages}
            className="hidden sm:flex h-8 w-8 p-0"
          >
            <ChevronsRight className="h-4 w-4" />
            <span className="sr-only">跳转到最后一页</span>
          </Button>
        </div>
      </div>
    </div>
  )
}
