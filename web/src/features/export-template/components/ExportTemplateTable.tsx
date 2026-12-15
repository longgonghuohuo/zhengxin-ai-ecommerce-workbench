import React, { useState, useEffect } from 'react'
import { format } from 'date-fns'
import { toast } from 'sonner'
import {
  Search,
  Plus,
  Edit,
  Trash2,
  Copy,
  Code,
  Download,
  FileText,
  MoreHorizontal,
  Calendar,
  HelpCircle,
} from 'lucide-react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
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
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'

import type { ExportTemplate, ExportTemplateSearchInfo } from '../types'
import { useExportTemplate } from '../hooks/useExportTemplate'
import { ExportTemplateForm } from './ExportTemplateForm'
import { CodeViewer } from './CodeViewer'

interface ExportTemplateTableProps {
  onRefresh?: () => void
}

export function ExportTemplateTable({ onRefresh }: ExportTemplateTableProps) {
  const {
    loading,
    tableData,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    fetchTemplateList,
    createTemplate,
    updateTemplate,
    deleteTemplate,
    batchDeleteTemplates,
    findTemplate,
    handleExportExcel,
    handleExportTemplate,
  } = useExportTemplate()

  const [searchInfo, setSearchInfo] = useState<ExportTemplateSearchInfo>({})
  const [selectedRows, setSelectedRows] = useState<number[]>([])
  const [formVisible, setFormVisible] = useState(false)
  const [codeVisible, setCodeVisible] = useState(false)
  const [editingTemplate, setEditingTemplate] = useState<ExportTemplate | undefined>()
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deletingId, setDeletingId] = useState<number | null>(null)
  const [batchDeleteDialogOpen, setBatchDeleteDialogOpen] = useState(false)
  const [selectedTemplateId, setSelectedTemplateId] = useState<string>('')

  // 初始化数据
  useEffect(() => {
    fetchTemplateList(searchInfo)
  }, [fetchTemplateList, page, pageSize])

  // 搜索
  const handleSearch = () => {
    setPage(1)
    fetchTemplateList(searchInfo)
  }

  // 重置搜索
  const handleReset = () => {
    setSearchInfo({})
    setPage(1)
    fetchTemplateList({})
  }

  // 分页变化
  const handlePageChange = (newPage: number) => {
    setPage(newPage)
  }

  const handlePageSizeChange = (newPageSize: number) => {
    setPageSize(newPageSize)
    setPage(1)
  }

  // 选择行
  const handleSelectRow = (id: number, checked: boolean) => {
    if (checked) {
      setSelectedRows([...selectedRows, id])
    } else {
      setSelectedRows(selectedRows.filter((rowId) => rowId !== id))
    }
  }

  // 全选
  const handleSelectAll = (checked: boolean) => {
    if (checked) {
      setSelectedRows(tableData.map((item) => item.ID!))
    } else {
      setSelectedRows([])
    }
  }

  // 新增
  const handleCreate = () => {
    setEditingTemplate(undefined)
    setFormVisible(true)
  }

  // 编辑
  const handleEdit = async (id: number) => {
    const template = await findTemplate(id)
    if (template) {
      setEditingTemplate(template)
      setFormVisible(true)
    }
  }

  // 复制
  const handleCopy = async (id: number) => {
    const template = await findTemplate(id)
    if (template) {
      const copyData = {
        ...template,
        templateID: template.templateID + '_copy',
        name: template.name + '_copy',
      }
      delete copyData.ID
      delete copyData.CreatedAt
      delete copyData.UpdatedAt
      delete copyData.DeletedAt
      setEditingTemplate(copyData)
      setFormVisible(true)
    }
  }

  // 删除
  const handleDelete = (id: number) => {
    setDeletingId(id)
    setDeleteDialogOpen(true)
  }

  const confirmDelete = async () => {
    if (deletingId) {
      const success = await deleteTemplate(deletingId)
      if (success) {
        fetchTemplateList(searchInfo)
        if (tableData.length === 1 && page > 1) {
          setPage(page - 1)
        }
      }
    }
    setDeleteDialogOpen(false)
    setDeletingId(null)
  }

  // 批量删除
  const handleBatchDelete = () => {
    if (selectedRows.length === 0) {
      toast.warning('请选择要删除的数据')
      return
    }
    setBatchDeleteDialogOpen(true)
  }

  const confirmBatchDelete = async () => {
    const success = await batchDeleteTemplates(selectedRows)
    if (success) {
      fetchTemplateList(searchInfo)
      if (tableData.length === selectedRows.length && page > 1) {
        setPage(page - 1)
      }
      setSelectedRows([])
    }
    setBatchDeleteDialogOpen(false)
  }

  // 查看代码
  const handleShowCode = (templateID: string) => {
    setSelectedTemplateId(templateID)
    setCodeVisible(true)
  }

  // 表单提交
  const handleFormSubmit = async (data: any) => {
    let success = false
    if (editingTemplate?.ID) {
      success = await updateTemplate({ ...data, ID: editingTemplate.ID })
    } else {
      success = await createTemplate(data)
    }

    if (success) {
      fetchTemplateList(searchInfo)
      setFormVisible(false)
      setEditingTemplate(undefined)
      onRefresh?.()
    }

    return success
  }

  // 表单取消
  const handleFormCancel = () => {
    setFormVisible(false)
    setEditingTemplate(undefined)
  }

  return (
    <div className="space-y-6">
      {/* 搜索区域 */}
      <Card>
        <CardHeader>
          <CardTitle>搜索条件</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            <div className="space-y-2">
              <Label htmlFor="name">模板名称</Label>
              <Input
                id="name"
                placeholder="搜索条件"
                value={searchInfo.name || ''}
                onChange={(e) => setSearchInfo({ ...searchInfo, name: e.target.value })}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="tableName">表名称</Label>
              <Input
                id="tableName"
                placeholder="搜索条件"
                value={searchInfo.tableName || ''}
                onChange={(e) => setSearchInfo({ ...searchInfo, tableName: e.target.value })}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="templateID">模板标识</Label>
              <Input
                id="templateID"
                placeholder="搜索条件"
                value={searchInfo.templateID || ''}
                onChange={(e) => setSearchInfo({ ...searchInfo, templateID: e.target.value })}
              />
            </div>
            <div className="space-y-2">
              <Label className="flex items-center gap-2">
                创建日期
                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger>
                      <HelpCircle className="h-4 w-4" />
                    </TooltipTrigger>
                    <TooltipContent>
                      <p>搜索范围是开始日期（包含）至结束日期（不包含）</p>
                    </TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              </Label>
              <div className="flex gap-2">
                <Input
                  type="datetime-local"
                  value={
                    searchInfo.startCreatedAt
                      ? format(searchInfo.startCreatedAt, "yyyy-MM-dd'T'HH:mm")
                      : ''
                  }
                  onChange={(e) =>
                    setSearchInfo({
                      ...searchInfo,
                      startCreatedAt: e.target.value ? new Date(e.target.value) : undefined,
                    })
                  }
                />
                <Input
                  type="datetime-local"
                  value={
                    searchInfo.endCreatedAt
                      ? format(searchInfo.endCreatedAt, "yyyy-MM-dd'T'HH:mm")
                      : ''
                  }
                  onChange={(e) =>
                    setSearchInfo({
                      ...searchInfo,
                      endCreatedAt: e.target.value ? new Date(e.target.value) : undefined,
                    })
                  }
                />
              </div>
            </div>
          </div>
          <div className="flex gap-2 mt-4">
            <Button onClick={handleSearch}>
              <Search className="h-4 w-4 mr-2" />
              查询
            </Button>
            <Button variant="outline" onClick={handleReset}>
              重置
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 表格区域 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>导出模板列表</CardTitle>
            <div className="flex gap-2">
              <Button onClick={handleCreate}>
                <Plus className="h-4 w-4 mr-2" />
                新增
              </Button>
              <Button
                variant="destructive"
                disabled={selectedRows.length === 0}
                onClick={handleBatchDelete}
              >
                <Trash2 className="h-4 w-4 mr-2" />
                删除
              </Button>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <div className="rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-12">
                    <Checkbox
                      checked={tableData.length > 0 && selectedRows.length === tableData.length}
                      onCheckedChange={handleSelectAll}
                    />
                  </TableHead>
                  <TableHead>日期</TableHead>
                  <TableHead>数据库</TableHead>
                  <TableHead>模板标识</TableHead>
                  <TableHead>模板名称</TableHead>
                  <TableHead>表名称</TableHead>
                  <TableHead>模板信息</TableHead>
                  <TableHead className="w-32">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {loading ? (
                  <TableRow>
                    <TableCell colSpan={8} className="text-center py-8">
                      加载中...
                    </TableCell>
                  </TableRow>
                ) : tableData.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={8} className="text-center py-8">
                      暂无数据
                    </TableCell>
                  </TableRow>
                ) : (
                  tableData.map((item) => (
                    <TableRow key={item.ID}>
                      <TableCell>
                        <Checkbox
                          checked={selectedRows.includes(item.ID!)}
                          onCheckedChange={(checked) =>
                            handleSelectRow(item.ID!, checked as boolean)
                          }
                        />
                      </TableCell>
                      <TableCell>
                        {item.CreatedAt
                          ? format(new Date(item.CreatedAt), 'yyyy-MM-dd HH:mm')
                          : '-'}
                      </TableCell>
                      <TableCell>
                        <Badge variant="secondary">{item.dbName || 'GVA库'}</Badge>
                      </TableCell>
                      <TableCell className="font-mono text-sm">{item.templateID}</TableCell>
                      <TableCell>{item.name}</TableCell>
                      <TableCell>{item.tableName}</TableCell>
                      <TableCell className="max-w-xs">
                        <div className="truncate" title={item.templateInfo}>
                          {item.templateInfo}
                        </div>
                      </TableCell>
                      <TableCell>
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" size="sm">
                              <MoreHorizontal className="h-4 w-4" />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuItem onClick={() => handleCopy(item.ID!)}>
                              <Copy className="h-4 w-4 mr-2" />
                              复制
                            </DropdownMenuItem>
                            <DropdownMenuItem onClick={() => handleShowCode(item.templateID)}>
                              <Code className="h-4 w-4 mr-2" />
                              代码
                            </DropdownMenuItem>
                            <DropdownMenuItem onClick={() => handleEdit(item.ID!)}>
                              <Edit className="h-4 w-4 mr-2" />
                              编辑
                            </DropdownMenuItem>
                            <DropdownMenuItem onClick={() => handleExportExcel(item.templateID)}>
                              <Download className="h-4 w-4 mr-2" />
                              导出Excel
                            </DropdownMenuItem>
                            <DropdownMenuItem onClick={() => handleExportTemplate(item.templateID)}>
                              <FileText className="h-4 w-4 mr-2" />
                              导出模板
                            </DropdownMenuItem>
                            <Separator />
                            <DropdownMenuItem
                              onClick={() => handleDelete(item.ID!)}
                              className="text-destructive"
                            >
                              <Trash2 className="h-4 w-4 mr-2" />
                              删除
                            </DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          {/* 分页 */}
          {total > 0 && (
            <div className="flex items-center justify-between mt-4">
              <div className="text-sm text-muted-foreground">
                共 {total} 条记录，第 {page} 页，每页 {pageSize} 条
              </div>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page <= 1}
                  onClick={() => handlePageChange(page - 1)}
                >
                  上一页
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page * pageSize >= total}
                  onClick={() => handlePageChange(page + 1)}
                >
                  下一页
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 表单对话框 */}
      <Dialog open={formVisible} onOpenChange={setFormVisible}>
        <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>{editingTemplate?.ID ? '编辑模板' : '新增模板'}</DialogTitle>
            <DialogDescription>
              {editingTemplate?.ID ? '修改导出模板信息' : '创建新的导出模板'}
            </DialogDescription>
          </DialogHeader>
          <ExportTemplateForm
            initialData={editingTemplate}
            onSubmit={handleFormSubmit}
            onCancel={handleFormCancel}
          />
        </DialogContent>
      </Dialog>

      {/* 代码查看对话框 */}
      <Dialog open={codeVisible} onOpenChange={setCodeVisible}>
        <DialogContent className="max-w-4xl max-h-[90vh]">
          <DialogHeader>
            <DialogTitle>模板代码</DialogTitle>
            <DialogDescription>查看模板 {selectedTemplateId} 的使用代码</DialogDescription>
          </DialogHeader>
          <CodeViewer templateId={selectedTemplateId} />
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>确定要删除这个模板吗？此操作不可撤销。</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={confirmDelete}>删除</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* 批量删除确认对话框 */}
      <AlertDialog open={batchDeleteDialogOpen} onOpenChange={setBatchDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认批量删除</AlertDialogTitle>
            <AlertDialogDescription>
              确定要删除选中的 {selectedRows.length} 个模板吗？此操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction onClick={confirmBatchDelete}>删除</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
