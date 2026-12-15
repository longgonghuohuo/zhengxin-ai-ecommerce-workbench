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
import { Search, RotateCcw, Trash2, Eye, Plus, Edit } from 'lucide-react'
import { toast } from 'sonner'
import { SystemParamForm } from '../components/SystemParamForm'
import { SystemParamDetail } from '../components/SystemParamDetail'
import {
  useSystemParamList,
  useCreateSystemParam,
  useUpdateSystemParam,
  useDeleteSystemParam,
  useDeleteSystemParamByIds,
} from '../hooks/useSystemParamQuery'
import type {
  SystemParam,
  SystemParamSearchParams,
  CreateSystemParamRequest,
  UpdateSystemParamRequest,
} from '../types'

export function SystemParamsPage() {
  // 搜索参数状态
  const [searchParams, setSearchParams] = useState<SystemParamSearchParams>({
    page: 1,
    pageSize: 10,
  })

  // 搜索表单状态
  const [searchForm, setSearchForm] = useState({
    name: '',
    key: '',
  })

  // 选中的参数
  const [selectedParams, setSelectedParams] = useState<number[]>([])

  // 表单对话框状态
  const [formDialogOpen, setFormDialogOpen] = useState(false)
  const [isEdit, setIsEdit] = useState(false)
  const [currentParam, setCurrentParam] = useState<SystemParam | null>(null)

  // 详情对话框状态
  const [detailDialogOpen, setDetailDialogOpen] = useState(false)
  const [selectedParamId, setSelectedParamId] = useState<number | null>(null)

  // 删除确认对话框状态
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<{
    type: 'single' | 'batch'
    id?: number
    ids?: number[]
  } | null>(null)

  // 获取系统参数列表
  const { data: response, isLoading } = useSystemParamList(searchParams)
  const systemParams = response?.list || []
  const total = response?.total || 0

  // 操作mutations
  const createParamMutation = useCreateSystemParam()
  const updateParamMutation = useUpdateSystemParam()
  const deleteParamMutation = useDeleteSystemParam()
  const deleteParamsByIdsMutation = useDeleteSystemParamByIds()

  // 处理搜索
  const handleSearch = () => {
    setSearchParams((prev) => ({
      ...prev,
      page: 1,
      name: searchForm.name || undefined,
      key: searchForm.key || undefined,
    }))
  }

  // 重置搜索
  const handleReset = () => {
    setSearchForm({
      name: '',
      key: '',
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

  // 新增参数
  const handleAddParam = () => {
    setCurrentParam(null)
    setIsEdit(false)
    setFormDialogOpen(true)
  }

  // 编辑参数
  const handleEditParam = (param: SystemParam) => {
    setCurrentParam(param)
    setIsEdit(true)
    setFormDialogOpen(true)
  }

  // 查看详情
  const handleViewDetail = (param: SystemParam) => {
    setSelectedParamId(param.ID)
    setDetailDialogOpen(true)
  }

  // 删除单条参数
  const handleDeleteParam = (param: SystemParam) => {
    setDeleteTarget({
      type: 'single',
      id: param.ID,
    })
    setDeleteDialogOpen(true)
  }

  // 批量删除
  const handleBatchDelete = () => {
    if (selectedParams.length === 0) {
      toast.warning('请选择要删除的参数')
      return
    }
    setDeleteTarget({
      type: 'batch',
      ids: selectedParams,
    })
    setDeleteDialogOpen(true)
  }

  // 提交表单
  const handleFormSubmit = async (data: CreateSystemParamRequest | UpdateSystemParamRequest) => {
    try {
      if (isEdit) {
        await updateParamMutation.mutateAsync(data as UpdateSystemParamRequest)
      } else {
        await createParamMutation.mutateAsync(data as CreateSystemParamRequest)
      }
      setFormDialogOpen(false)
      setCurrentParam(null)
    } catch (error) {
      // 错误已在mutation中处理
    }
  }

  // 确认删除
  const confirmDelete = async () => {
    if (!deleteTarget) return

    try {
      if (deleteTarget.type === 'single' && deleteTarget.id) {
        await deleteParamMutation.mutateAsync({ ID: deleteTarget.id })
      } else if (deleteTarget.type === 'batch' && deleteTarget.ids) {
        await deleteParamsByIdsMutation.mutateAsync({ IDs: deleteTarget.ids })
        setSelectedParams([])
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
      setSelectedParams(systemParams.map((param: SystemParam) => param.ID))
    } else {
      setSelectedParams([])
    }
  }

  // 单选处理
  const handleSelectParam = (paramId: number, checked: boolean) => {
    if (checked) {
      setSelectedParams((prev) => [...prev, paramId])
    } else {
      setSelectedParams((prev) => prev.filter((id) => id !== paramId))
    }
  }

  // 格式化日期
  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    })
  }

  return (
    <div className="space-y-6">
      {/* 页面标题 */}
      <PageHeader title="参数管理" description="管理系统配置参数，支持前后端统一调用" />

      {/* 系统参数数据表格 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>参数列表</CardTitle>
            <div className="flex items-center gap-2">
              <Badge variant="outline">共 {total} 个参数</Badge>
              {isLoading && <Badge variant="secondary">加载中...</Badge>}
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {/* 搜索工具栏 */}
          <div className="flex items-center justify-between space-y-2 py-4">
            <div className="flex flex-1 items-center space-x-2">
              <Input
                placeholder="搜索参数名称..."
                value={searchForm.name}
                onChange={(e) => setSearchForm((prev) => ({ ...prev, name: e.target.value }))}
                className="h-8 w-[150px] lg:w-[200px]"
              />
              <Input
                placeholder="搜索参数键..."
                value={searchForm.key}
                onChange={(e) => setSearchForm((prev) => ({ ...prev, key: e.target.value }))}
                className="h-8 w-[150px] lg:w-[200px]"
              />
              <Button variant="outline" size="sm" onClick={handleSearch}>
                <Search className="h-4 w-4 mr-2" />
                搜索
              </Button>
              <Button variant="outline" size="sm" onClick={handleReset}>
                <RotateCcw className="h-4 w-4 mr-2" />
                重置
              </Button>
            </div>
            <div className="flex items-center gap-2">
              <Button
                variant="destructive"
                size="sm"
                onClick={handleBatchDelete}
                disabled={selectedParams.length === 0}
              >
                <Trash2 className="mr-2 h-4 w-4" />
                批量删除 ({selectedParams.length})
              </Button>
              <Button onClick={handleAddParam}>
                <Plus className="mr-2 h-4 w-4" />
                新增参数
              </Button>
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
                        selectedParams.length === systemParams.length && systemParams.length > 0
                      }
                      onCheckedChange={handleSelectAll}
                    />
                  </TableHead>
                  <TableHead>参数名称</TableHead>
                  <TableHead>参数键</TableHead>
                  <TableHead>参数值</TableHead>
                  <TableHead>参数说明</TableHead>
                  <TableHead>创建时间</TableHead>
                  <TableHead className="text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {isLoading ? (
                  <TableRow>
                    <TableCell colSpan={7} className="h-24 text-center">
                      加载中...
                    </TableCell>
                  </TableRow>
                ) : systemParams.length > 0 ? (
                  systemParams.map((param: SystemParam) => (
                    <TableRow key={param.ID}>
                      <TableCell>
                        <Checkbox
                          checked={selectedParams.includes(param.ID)}
                          onCheckedChange={(checked) =>
                            handleSelectParam(param.ID, checked as boolean)
                          }
                        />
                      </TableCell>
                      <TableCell className="font-medium">{param.name}</TableCell>
                      <TableCell>
                        <Badge variant="outline" className="font-mono text-xs">
                          {param.key}
                        </Badge>
                      </TableCell>
                      <TableCell className="max-w-xs">
                        <div className="truncate" title={param.value}>
                          {param.value.length > 50
                            ? `${param.value.substring(0, 50)}...`
                            : param.value}
                        </div>
                      </TableCell>
                      <TableCell className="max-w-xs">
                        <div className="truncate" title={param.desc || ''}>
                          {param.desc || '-'}
                        </div>
                      </TableCell>
                      <TableCell className="text-sm">{formatDate(param.CreatedAt)}</TableCell>
                      <TableCell className="text-right">
                        <div className="flex justify-end gap-2">
                          <Button variant="ghost" size="sm" onClick={() => handleViewDetail(param)}>
                            <Eye className="h-4 w-4" />
                          </Button>
                          <Button variant="ghost" size="sm" onClick={() => handleEditParam(param)}>
                            <Edit className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleDeleteParam(param)}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell colSpan={7} className="h-24 text-center">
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
            <select
              value={searchParams.pageSize.toString()}
              onChange={(e) => handlePageSizeChange(e.target.value)}
              className="h-8 w-20 rounded border border-input bg-background px-2 text-sm"
            >
              <option value="10">10</option>
              <option value="20">20</option>
              <option value="50">50</option>
              <option value="100">100</option>
            </select>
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

      {/* 表单对话框 */}
      <SystemParamForm
        open={formDialogOpen}
        onOpenChange={setFormDialogOpen}
        onSubmit={handleFormSubmit}
        initialData={currentParam}
        isEdit={isEdit}
      />

      {/* 详情对话框 */}
      <SystemParamDetail
        paramId={selectedParamId}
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
                ? '确定要删除这个系统参数吗？此操作不可撤销。'
                : `确定要删除选中的 ${deleteTarget?.ids?.length || 0} 个系统参数吗？此操作不可撤销。`}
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
