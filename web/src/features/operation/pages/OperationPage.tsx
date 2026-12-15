import React, { useState } from 'react'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Input } from '@/components/ui/input'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Checkbox } from '@/components/ui/checkbox'
import { Search, RotateCcw, Trash2, Eye, Clock, User } from 'lucide-react'
import { toast } from 'sonner'
import { formatDate } from '@/utils/format'
import { OperationRecordDetail } from '../components/OperationRecordDetail'
import {
  useOperationRecordList,
  useDeleteOperationRecord,
  useDeleteOperationRecordByIds,
} from '../hooks/useOperationQuery'
import type { OperationRecord, OperationRecordSearchParams } from '../types'

export function OperationPage() {
  // 搜索参数状态
  const [searchParams, setSearchParams] = useState<OperationRecordSearchParams>({
    page: 1,
    pageSize: 10,
  })

  // 搜索表单状态
  const [searchForm, setSearchForm] = useState({
    method: 'all',
    path: '',
    status: 'all',
  })

  // 选中的记录
  const [selectedRecords, setSelectedRecords] = useState<number[]>([])

  // 详情对话框状态
  const [detailDialogOpen, setDetailDialogOpen] = useState(false)
  const [selectedRecordId, setSelectedRecordId] = useState<number | null>(null)
  const [selectedRecord, setSelectedRecord] = useState<OperationRecord | null>(null)

  // 删除确认对话框状态
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<{
    type: 'single' | 'batch'
    id?: number
    ids?: number[]
  } | null>(null)

  // 获取操作记录列表
  const { data: response, isLoading, refetch } = useOperationRecordList(searchParams)
  const operationRecords = response?.list || []
  const total = response?.total || 0

  // 删除操作
  const deleteRecordMutation = useDeleteOperationRecord()
  const deleteRecordsByIdsMutation = useDeleteOperationRecordByIds()

  // 处理搜索
  const handleSearch = () => {
    setSearchParams((prev) => ({
      ...prev,
      page: 1,
      method: searchForm.method === 'all' ? undefined : searchForm.method || undefined,
      path: searchForm.path || undefined,
      status:
        searchForm.status === 'all'
          ? undefined
          : searchForm.status
            ? parseInt(searchForm.status)
            : undefined,
    }))
  }

  // 重置搜索
  const handleReset = () => {
    setSearchForm({
      method: 'all',
      path: '',
      status: 'all',
    })
    setSearchParams({
      page: 1,
      pageSize: 10,
    })
  }

  // 分页处理
  const handlePageChange = (newPage: number) => {
    setSearchParams((prev) => ({ ...prev, page: newPage }))
  }

  const handlePageSizeChange = (newPageSize: string) => {
    setSearchParams((prev) => ({
      ...prev,
      page: 1,
      pageSize: parseInt(newPageSize),
    }))
  }

  // 查看详情
  const handleViewDetail = (record: OperationRecord) => {
    console.log('handleViewDetail called with record:', record)
    setSelectedRecordId(record.ID)
    setSelectedRecord(record)
    setDetailDialogOpen(true)
  }

  // 删除单条记录
  const handleDeleteRecord = (record: OperationRecord) => {
    setDeleteTarget({
      type: 'single',
      id: record.ID,
    })
    setDeleteDialogOpen(true)
  }

  // 批量删除
  const handleBatchDelete = () => {
    if (selectedRecords.length === 0) {
      toast.warning('请选择要删除的记录')
      return
    }
    setDeleteTarget({
      type: 'batch',
      ids: selectedRecords,
    })
    setDeleteDialogOpen(true)
  }

  // 确认删除
  const confirmDelete = async () => {
    if (!deleteTarget) return

    try {
      if (deleteTarget.type === 'single' && deleteTarget.id) {
        await deleteRecordMutation.mutateAsync({ ID: deleteTarget.id })
      } else if (deleteTarget.type === 'batch' && deleteTarget.ids) {
        await deleteRecordsByIdsMutation.mutateAsync({ ids: deleteTarget.ids })
        setSelectedRecords([])
      }
      setDeleteDialogOpen(false)
      setDeleteTarget(null)
    } catch (error) {
      // 错误已在mutation中处理
    }
  }

  // 全选处理
  const handleSelectAll = (checked: boolean) => {
    if (checked) {
      setSelectedRecords(operationRecords.map((record: OperationRecord) => record.ID))
    } else {
      setSelectedRecords([])
    }
  }

  // 单选处理
  const handleSelectRecord = (recordId: number, checked: boolean) => {
    if (checked) {
      setSelectedRecords((prev) => [...prev, recordId])
    } else {
      setSelectedRecords((prev) => prev.filter((id) => id !== recordId))
    }
  }

  // 格式化延迟时间
  const formatLatency = (latency: string) => {
    if (!latency) return '-'
    const ms = parseInt(latency) / 1000000
    if (ms < 1000) {
      return `${ms.toFixed(2)}ms`
    } else {
      return `${(ms / 1000).toFixed(2)}s`
    }
  }

  // 获取状态标签
  const getStatusBadge = (status: number) => {
    if (status >= 200 && status < 300) {
      return (
        <Badge variant="default" className="bg-green-100 text-green-800">
          {status}
        </Badge>
      )
    } else if (status >= 300 && status < 400) {
      return <Badge variant="secondary">{status}</Badge>
    } else if (status >= 400 && status < 500) {
      return <Badge variant="destructive">{status}</Badge>
    } else if (status >= 500) {
      return <Badge variant="destructive">{status}</Badge>
    }
    return <Badge variant="outline">{status}</Badge>
  }

  // 获取方法标签
  const getMethodBadge = (method: string) => {
    const variants: Record<string, any> = {
      GET: 'default',
      POST: 'default',
      PUT: 'secondary',
      DELETE: 'destructive',
      PATCH: 'outline',
    }
    return <Badge variant={variants[method] || 'outline'}>{method}</Badge>
  }

  return (
    <div className="space-y-6">
      {/* 页面标题 */}
      <PageHeader title="操作历史" description="查看系统操作记录，监控API调用和用户行为" />

      {/* 操作记录数据表格 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>操作记录列表</CardTitle>
            <div className="flex items-center gap-2">
              <Badge variant="outline">共 {total} 条记录</Badge>
              {isLoading && <Badge variant="secondary">加载中...</Badge>}
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {/* 搜索工具栏 */}
          <div className="py-4">
            <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
              <div className="flex flex-wrap items-center gap-2">
                <Input
                  placeholder="搜索请求路径..."
                  value={searchForm.path}
                  onChange={(e) => setSearchForm((prev) => ({ ...prev, path: e.target.value }))}
                  className="h-8 w-[150px] lg:w-[250px]"
                />
                <Select
                  value={searchForm.method}
                  onValueChange={(value) => setSearchForm((prev) => ({ ...prev, method: value }))}
                >
                  <SelectTrigger className="h-8 w-[100px]">
                    <SelectValue placeholder="方法" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部</SelectItem>
                    <SelectItem value="GET">GET</SelectItem>
                    <SelectItem value="POST">POST</SelectItem>
                    <SelectItem value="PUT">PUT</SelectItem>
                    <SelectItem value="DELETE">DELETE</SelectItem>
                    <SelectItem value="PATCH">PATCH</SelectItem>
                  </SelectContent>
                </Select>
                <Select
                  value={searchForm.status}
                  onValueChange={(value) => setSearchForm((prev) => ({ ...prev, status: value }))}
                >
                  <SelectTrigger className="h-8 w-[100px]">
                    <SelectValue placeholder="状态码" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部</SelectItem>
                    <SelectItem value="200">200</SelectItem>
                    <SelectItem value="201">201</SelectItem>
                    <SelectItem value="400">400</SelectItem>
                    <SelectItem value="401">401</SelectItem>
                    <SelectItem value="403">403</SelectItem>
                    <SelectItem value="404">404</SelectItem>
                    <SelectItem value="500">500</SelectItem>
                  </SelectContent>
                </Select>
                <Button variant="outline" size="sm" onClick={handleSearch}>
                  <Search className="h-4 w-4 mr-2" />
                  搜索
                </Button>
                <Button variant="outline" size="sm" onClick={handleReset}>
                  <RotateCcw className="h-4 w-4 mr-2" />
                  重置
                </Button>
              </div>
              <div className="flex items-center justify-end">
                <Button
                  variant="destructive"
                  size="sm"
                  onClick={handleBatchDelete}
                  disabled={selectedRecords.length === 0}
                >
                  <Trash2 className="mr-2 h-4 w-4" />
                  批量删除 ({selectedRecords.length})
                </Button>
              </div>
            </div>
          </div>

          {/* 数据表格 */}
          <div className="rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-12">
                    <Checkbox
                      checked={
                        selectedRecords.length === operationRecords.length &&
                        operationRecords.length > 0
                      }
                      onCheckedChange={handleSelectAll}
                    />
                  </TableHead>
                  <TableHead>操作人</TableHead>
                  <TableHead>日期</TableHead>
                  <TableHead>状态码</TableHead>
                  <TableHead>请求IP</TableHead>
                  <TableHead>请求方法</TableHead>
                  <TableHead>请求路径</TableHead>
                  <TableHead>响应时间</TableHead>
                  <TableHead className="text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {isLoading ? (
                  <TableRow>
                    <TableCell colSpan={9} className="h-24 text-center">
                      加载中...
                    </TableCell>
                  </TableRow>
                ) : operationRecords.length > 0 ? (
                  operationRecords.map((record: OperationRecord) => (
                    <TableRow key={record.ID}>
                      <TableCell>
                        <Checkbox
                          checked={selectedRecords.includes(record.ID)}
                          onCheckedChange={(checked) =>
                            handleSelectRecord(record.ID, checked as boolean)
                          }
                        />
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <User className="h-4 w-4 text-muted-foreground" />
                          <div>
                            <div className="font-medium">{record.user?.userName || '-'}</div>
                            <div className="text-sm text-muted-foreground">
                              {record.user?.nickName || '-'}
                            </div>
                          </div>
                        </div>
                      </TableCell>
                      <TableCell className="text-sm">{formatDate(record.CreatedAt)}</TableCell>
                      <TableCell>{getStatusBadge(record.status)}</TableCell>
                      <TableCell className="font-mono text-sm">{record.ip}</TableCell>
                      <TableCell>{getMethodBadge(record.method)}</TableCell>
                      <TableCell className="font-mono text-sm max-w-xs truncate">
                        {record.path}
                      </TableCell>
                      <TableCell className="text-sm">{formatLatency(record.latency)}</TableCell>
                      <TableCell className="text-right">
                        <div className="flex justify-end gap-2">
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleViewDetail(record)}
                          >
                            <Eye className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleDeleteRecord(record)}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell colSpan={9} className="h-24 text-center">
                      暂无数据
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      {/* 分页 */}
      {total > 0 && (
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <span className="text-sm text-muted-foreground">每页显示</span>
            <Select value={searchParams.pageSize.toString()} onValueChange={handlePageSizeChange}>
              <SelectTrigger className="w-20">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="10">10</SelectItem>
                <SelectItem value="20">20</SelectItem>
                <SelectItem value="50">50</SelectItem>
                <SelectItem value="100">100</SelectItem>
              </SelectContent>
            </Select>
            <span className="text-sm text-muted-foreground">条</span>
          </div>

          <div className="flex items-center space-x-2">
            <Button
              variant="outline"
              size="sm"
              onClick={() => handlePageChange(searchParams.page - 1)}
              disabled={searchParams.page <= 1}
            >
              上一页
            </Button>
            <span className="text-sm">
              第 {searchParams.page} 页，共 {Math.ceil(total / searchParams.pageSize)} 页
            </span>
            <Button
              variant="outline"
              size="sm"
              onClick={() => handlePageChange(searchParams.page + 1)}
              disabled={searchParams.page >= Math.ceil(total / searchParams.pageSize)}
            >
              下一页
            </Button>
          </div>
        </div>
      )}

      {/* 详情对话框 */}
      <OperationRecordDetail
        recordId={selectedRecordId}
        record={selectedRecord}
        open={detailDialogOpen}
        onOpenChange={setDetailDialogOpen}
      />

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              {deleteTarget?.type === 'single'
                ? '确定要删除这条操作记录吗？此操作不可撤销。'
                : `确定要删除选中的 ${deleteTarget?.ids?.length || 0} 条操作记录吗？此操作不可撤销。`}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={confirmDelete}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              确认删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
