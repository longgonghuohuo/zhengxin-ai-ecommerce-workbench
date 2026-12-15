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
import { Checkbox } from '@/components/ui/checkbox'
import { PencilIcon, TrashIcon, ArrowUpIcon, ArrowDownIcon } from 'lucide-react'
import { formatDate } from '@/utils/format'
import type { NuwaApi } from '../types/api'

interface ApiTableProps {
  apis: NuwaApi[]
  selectedApis: NuwaApi[]
  isLoading?: boolean
  onEdit: (api: NuwaApi) => void
  onDelete: (api: NuwaApi) => void
  onSelectionChange: (apis: NuwaApi[]) => void
  onSort?: (field: string, order: 'asc' | 'desc') => void
  sortField?: string
  sortOrder?: 'asc' | 'desc'
}

export function ApiTable({
  apis,
  selectedApis,
  isLoading = false,
  onEdit,
  onDelete,
  onSelectionChange,
  onSort,
  sortField,
  sortOrder,
}: ApiTableProps) {
  // 获取HTTP方法的颜色
  const getMethodColor = (method: string) => {
    switch (method) {
      case 'GET':
        return 'default'
      case 'POST':
        return 'default'
      case 'PUT':
        return 'secondary'
      case 'DELETE':
        return 'destructive'
      default:
        return 'outline'
    }
  }

  // 获取HTTP方法的标签
  const getMethodLabel = (method: string) => {
    switch (method) {
      case 'GET':
        return '查看'
      case 'POST':
        return '创建'
      case 'PUT':
        return '更新'
      case 'DELETE':
        return '删除'
      default:
        return method
    }
  }

  // 处理全选
  const handleSelectAll = (checked: boolean) => {
    if (checked) {
      onSelectionChange(apis)
    } else {
      onSelectionChange([])
    }
  }

  // 处理单选
  const handleSelectOne = (api: NuwaApi, checked: boolean) => {
    if (checked) {
      onSelectionChange([...selectedApis, api])
    } else {
      onSelectionChange(selectedApis.filter((item) => item.ID !== api.ID))
    }
  }

  // 处理排序
  const handleSort = (field: string) => {
    if (!onSort) return

    let newOrder: 'asc' | 'desc' = 'asc'
    if (sortField === field && sortOrder === 'asc') {
      newOrder = 'desc'
    }

    onSort(field, newOrder)
  }

  // 渲染排序图标
  const renderSortIcon = (field: string) => {
    if (sortField !== field) return null

    return sortOrder === 'asc' ? (
      <ArrowUpIcon className="h-4 w-4 ml-1" />
    ) : (
      <ArrowDownIcon className="h-4 w-4 ml-1" />
    )
  }

  const isAllSelected = apis.length > 0 && selectedApis.length === apis.length
  const isIndeterminate = selectedApis.length > 0 && selectedApis.length < apis.length

  if (isLoading) {
    return (
      <div className="w-full space-y-4">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-12">
                <div className="h-4 w-4 bg-muted animate-pulse rounded" />
              </TableHead>
              <TableHead>ID</TableHead>
              <TableHead>API路径</TableHead>
              <TableHead>API分组</TableHead>
              <TableHead>API简介</TableHead>
              <TableHead>请求方法</TableHead>
              <TableHead>创建时间</TableHead>
              <TableHead className="w-32">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {Array(5)
              .fill(0)
              .map((_, i) => (
                <TableRow key={i}>
                  <TableCell>
                    <div className="h-4 w-4 bg-muted animate-pulse rounded" />
                  </TableCell>
                  <TableCell>
                    <div className="h-4 w-12 bg-muted animate-pulse rounded" />
                  </TableCell>
                  <TableCell>
                    <div className="h-4 w-32 bg-muted animate-pulse rounded" />
                  </TableCell>
                  <TableCell>
                    <div className="h-4 w-24 bg-muted animate-pulse rounded" />
                  </TableCell>
                  <TableCell>
                    <div className="h-4 w-40 bg-muted animate-pulse rounded" />
                  </TableCell>
                  <TableCell>
                    <div className="h-6 w-16 bg-muted animate-pulse rounded" />
                  </TableCell>
                  <TableCell>
                    <div className="h-4 w-32 bg-muted animate-pulse rounded" />
                  </TableCell>
                  <TableCell>
                    <div className="flex gap-2">
                      <div className="h-8 w-16 bg-muted animate-pulse rounded" />
                      <div className="h-8 w-16 bg-muted animate-pulse rounded" />
                    </div>
                  </TableCell>
                </TableRow>
              ))}
          </TableBody>
        </Table>
      </div>
    )
  }

  return (
    <div className="w-full">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-12">
              <Checkbox
                checked={isAllSelected}
                onCheckedChange={handleSelectAll}
                aria-label="全选"
                {...(isIndeterminate && { 'data-state': 'indeterminate' })}
              />
            </TableHead>
            <TableHead className="cursor-pointer select-none" onClick={() => handleSort('ID')}>
              <div className="flex items-center">
                ID
                {renderSortIcon('ID')}
              </div>
            </TableHead>
            <TableHead className="cursor-pointer select-none" onClick={() => handleSort('path')}>
              <div className="flex items-center">
                API路径
                {renderSortIcon('path')}
              </div>
            </TableHead>
            <TableHead
              className="cursor-pointer select-none"
              onClick={() => handleSort('apiGroup')}
            >
              <div className="flex items-center">
                API分组
                {renderSortIcon('apiGroup')}
              </div>
            </TableHead>
            <TableHead
              className="cursor-pointer select-none"
              onClick={() => handleSort('description')}
            >
              <div className="flex items-center">
                API简介
                {renderSortIcon('description')}
              </div>
            </TableHead>
            <TableHead className="cursor-pointer select-none" onClick={() => handleSort('method')}>
              <div className="flex items-center">
                请求方法
                {renderSortIcon('method')}
              </div>
            </TableHead>
            <TableHead
              className="cursor-pointer select-none"
              onClick={() => handleSort('CreatedAt')}
            >
              <div className="flex items-center">
                创建时间
                {renderSortIcon('CreatedAt')}
              </div>
            </TableHead>
            <TableHead className="w-32">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {apis.length > 0 ? (
            apis.map((api) => (
              <TableRow key={api.ID}>
                <TableCell>
                  <Checkbox
                    checked={selectedApis.some((item) => item.ID === api.ID)}
                    onCheckedChange={(checked) => handleSelectOne(api, checked as boolean)}
                    aria-label={`选择API ${api.ID}`}
                  />
                </TableCell>
                <TableCell className="font-mono text-sm">{api.ID}</TableCell>
                <TableCell className="font-mono text-sm">{api.path}</TableCell>
                <TableCell>
                  <Badge variant="outline">{api.apiGroup}</Badge>
                </TableCell>
                <TableCell className="max-w-xs truncate">{api.description}</TableCell>
                <TableCell>
                  <div className="flex items-center gap-2">
                    <Badge variant={getMethodColor(api.method)}>{api.method}</Badge>
                    <span className="text-sm text-muted-foreground">
                      {getMethodLabel(api.method)}
                    </span>
                  </div>
                </TableCell>
                <TableCell className="text-sm text-muted-foreground">
                  {formatDate(api.CreatedAt)}
                </TableCell>
                <TableCell>
                  <div className="flex gap-2">
                    <Button variant="outline" size="sm" onClick={() => onEdit(api)}>
                      <PencilIcon className="h-4 w-4 mr-1" />
                      编辑
                    </Button>
                    <Button variant="destructive" size="sm" onClick={() => onDelete(api)}>
                      <TrashIcon className="h-4 w-4 mr-1" />
                      删除
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))
          ) : (
            <TableRow>
              <TableCell colSpan={8} className="h-24 text-center">
                暂无API数据
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  )
}
