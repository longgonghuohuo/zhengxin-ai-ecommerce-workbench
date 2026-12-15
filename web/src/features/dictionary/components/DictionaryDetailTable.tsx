import React from 'react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { PlusIcon, PencilIcon, TrashIcon } from 'lucide-react'
import { PaginationWrapper } from '@/components/common/PaginationWrapper'
import { formatDate } from '@/lib/utils'
import type { NuwaDictionaryDetail } from '../types'

interface DictionaryDetailTableProps {
  details: NuwaDictionaryDetail[]
  total: number
  page: number
  pageSize: number
  isLoading?: boolean
  selectedDictionaryId: number
  onPageChange: (page: number) => void
  onAdd: () => void
  onEdit: (detail: NuwaDictionaryDetail) => void
  onDelete: (detail: NuwaDictionaryDetail) => void
}

export function DictionaryDetailTable({
  details,
  total,
  page,
  pageSize,
  isLoading = false,
  selectedDictionaryId,
  onPageChange,
  onAdd,
  onEdit,
  onDelete,
}: DictionaryDetailTableProps) {
  // 格式化布尔值显示
  const formatBoolean = (value: boolean) => {
    return value ? '启用' : '停用'
  }

  if (!selectedDictionaryId) {
    return (
      <div className="flex-1 bg-white dark:bg-foreground rounded-lg border">
        <div className="flex items-center justify-center h-64">
          <div className="text-center text-muted-foreground">
            <div className="text-lg mb-2">请选择字典</div>
            <div className="text-sm">从左侧列表中选择一个字典来查看详情</div>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="flex-1 bg-white dark:bg-foreground rounded-lg border">
      <div className="p-4 border-b">
        <div className="flex justify-between items-center">
          <span className="text-lg font-bold">字典详细内容</span>
          <Button onClick={onAdd}>
            <PlusIcon className="h-4 w-4 mr-2" />
            新增字典项
          </Button>
        </div>
      </div>

      <div className="p-4">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-[180px]">创建时间</TableHead>
              <TableHead>展示值</TableHead>
              <TableHead>字典值</TableHead>
              <TableHead>扩展值</TableHead>
              <TableHead className="w-[120px]">启用状态</TableHead>
              <TableHead className="w-[120px]">排序标记</TableHead>
              <TableHead className="w-[160px]">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              Array(5)
                .fill(0)
                .map((_, i) => (
                  <TableRow key={i}>
                    <TableCell>
                      <div className="h-4 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-4 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-4 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-4 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-4 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-4 bg-muted animate-pulse rounded" />
                    </TableCell>
                    <TableCell>
                      <div className="h-8 bg-muted animate-pulse rounded" />
                    </TableCell>
                  </TableRow>
                ))
            ) : details.length > 0 ? (
              details.map((detail) => (
                <TableRow key={detail.ID}>
                  <TableCell>{detail.createdAt ? formatDate(detail.createdAt) : '-'}</TableCell>
                  <TableCell>{detail.label}</TableCell>
                  <TableCell className="font-mono">{detail.value}</TableCell>
                  <TableCell>{detail.extend || '-'}</TableCell>
                  <TableCell>
                    <Badge variant={detail.status ? 'default' : 'secondary'}>
                      {formatBoolean(detail.status)}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-center">{detail.sort}</TableCell>
                  <TableCell>
                    <div className="flex gap-2">
                      <Button variant="outline" size="sm" onClick={() => onEdit(detail)}>
                        <PencilIcon className="h-4 w-4 mr-1" />
                        编辑
                      </Button>
                      <Button variant="destructive" size="sm" onClick={() => onDelete(detail)}>
                        <TrashIcon className="h-4 w-4 mr-1" />
                        删除
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))
            ) : (
              <TableRow>
                <TableCell colSpan={7} className="h-24 text-center">
                  暂无字典项数据
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>

        {/* 分页 */}
        <PaginationWrapper
          page={page}
          pageSize={pageSize}
          total={total}
          onPageChange={onPageChange}
          className="mt-4"
        />
      </div>
    </div>
  )
}
