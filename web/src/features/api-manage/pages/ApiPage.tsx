import { useState, useEffect } from 'react'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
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
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Plus,
  RefreshCw,
  ArrowLeftRight,
  Trash,
  Search,
  RotateCcw,
  MoreHorizontal,
  Edit,
} from 'lucide-react'
import { toast } from 'sonner'
import { ApiForm } from '../components/ApiForm'
import { ApiSync } from '../components/ApiSync'
import * as apiService from '../api'
import type {
  NuwaApi,
  NuwaApiRequest,
  ApiSearchForm,
  MethodOption,
  ApiGroupOption,
} from '../types/api'

/**
 * API管理页面
 */
export function ApiPage() {
  // 本地状态
  const [apiList, setApiList] = useState<NuwaApi[]>([])
  const [apiGroups, setApiGroups] = useState<string[]>([])
  const [loading, setLoading] = useState(false)
  const [total, setTotal] = useState(0)

  // 搜索和分页状态
  const [searchForm, setSearchForm] = useState<ApiSearchForm>({})
  const [page, setPage] = useState(1)
  const [pageSize] = useState(10)
  const [sortField, setSortField] = useState<string>('')
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('asc')

  // 对话框状态
  const [apiFormOpen, setApiFormOpen] = useState(false)
  const [syncOpen, setSyncOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)

  // 表单状态
  const [isEdit, setIsEdit] = useState(false)
  const [currentApi, setCurrentApi] = useState<NuwaApi | null>(null)
  const [deleteApiId, setDeleteApiId] = useState<number | null>(null)

  // HTTP方法选项
  const methodOptions: MethodOption[] = [
    { value: 'POST', label: '创建', type: 'success' },
    { value: 'GET', label: '查看', type: '' },
    { value: 'PUT', label: '更新', type: 'warning' },
    { value: 'DELETE', label: '删除', type: 'danger' },
  ]

  // API分组选项
  const groupOptions: ApiGroupOption[] = apiGroups.map((group: string) => ({
    label: group,
    value: group,
  }))

  // 获取API列表
  const fetchApiList = async () => {
    try {
      setLoading(true)
      const params = {
        page,
        pageSize,
        ...searchForm,
        ...(sortField && { orderKey: sortField, desc: sortOrder === 'desc' }),
      }

      // axios拦截器已自动解包，直接使用返回的数据
      const data = await apiService.getApiList(params)

      setApiList(data.list || [])
      setTotal(data.total || 0)
    } catch (error) {
      console.error('获取API列表失败:', error)
      toast.error('获取API列表失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 获取API分组
  const fetchApiGroups = async () => {
    try {
      // axios拦截器已自动解包，直接使用返回的数据
      const groups = await apiService.getApiGroups()
      setApiGroups(groups || [])
    } catch (error) {
      console.error('获取API分组失败:', error)
    }
  }

  // 搜索
  const handleSearch = () => {
    setPage(1)
    fetchApiList()
  }

  // 重置搜索
  const handleReset = () => {
    setSearchForm({})
    setSortField('')
    setSortOrder('asc')
    setPage(1)
    fetchApiList()
  }

  // 分页
  const handlePageChange = (newPage: number) => {
    setPage(newPage)
  }

  // 新增API
  const handleAddApi = () => {
    setCurrentApi(null)
    setIsEdit(false)
    setApiFormOpen(true)
  }

  // 编辑API
  const handleEditApi = async (api: NuwaApi) => {
    try {
      setLoading(true)
      // axios拦截器已自动解包，直接获取API信息
      const fullApiData = await apiService.getApiById(api.ID!)

      setCurrentApi(fullApiData)
      setIsEdit(true)
      setApiFormOpen(true)
    } catch (error) {
      console.error('获取API详情失败:', error)
      toast.error('获取API详情失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 删除API
  const handleDeleteApi = (api: NuwaApi) => {
    setDeleteApiId(api.ID)
    setDeleteDialogOpen(true)
  }

  // 确认删除
  const confirmDelete = async () => {
    try {
      if (!deleteApiId) return

      setLoading(true)
      await apiService.deleteApi({ ID: deleteApiId })

      toast.success('删除API成功')
      setDeleteDialogOpen(false)
      setDeleteApiId(null)
      fetchApiList() // 刷新数据
    } catch (error) {
      console.error('删除API失败:', error)
      toast.error('删除API失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 提交API表单
  const handleApiSubmit = async (data: NuwaApiRequest) => {
    try {
      setLoading(true)
      const success = false

      if (isEdit && currentApi) {
        // 更新API
        await apiService.updateApi({
          ...data,
          ID: currentApi.ID,
        })
      } else {
        // 新增API
        await apiService.createApi(data)
      }

      toast.success(isEdit ? '更新API成功' : '添加API成功')
      setApiFormOpen(false)
      setCurrentApi(null)
      fetchApiList() // 刷新数据
      fetchApiGroups() // 刷新分组
    } catch (error) {
      console.error(`${isEdit ? '更新' : '添加'}API失败:`, error)
      toast.error(`${isEdit ? '更新' : '添加'}API失败，请稍后重试`)
    } finally {
      setLoading(false)
    }
  }

  // 刷新缓存
  const handleFreshCache = async () => {
    try {
      setLoading(true)
      await apiService.freshCasbin()

      toast.success('刷新缓存成功')
    } catch (error) {
      console.error('刷新缓存失败:', error)
      toast.error('刷新缓存失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 同步API
  const handleSyncApi = () => {
    setSyncOpen(true)
  }

  // 获取方法标签样式
  const getMethodBadgeVariant = (method: string) => {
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

  // 初始化数据
  useEffect(() => {
    fetchApiList()
    fetchApiGroups()
  }, [])

  // 监听分页和搜索变化
  useEffect(() => {
    fetchApiList()
  }, [page, pageSize, sortField, sortOrder])

  return (
    <div className="space-y-6">
      {/* 页面标题和操作 */}
      <PageHeader title="API管理" description="管理系统API接口、权限控制和访问规则">
        <Button variant="outline" onClick={handleFreshCache} disabled={loading}>
          <RefreshCw className="mr-2 h-4 w-4" />
          刷新缓存
        </Button>
        <Button variant="outline" onClick={handleSyncApi}>
          <ArrowLeftRight className="mr-2 h-4 w-4" />
          同步API
        </Button>
        <Button onClick={handleAddApi}>
          <Plus className="mr-2 h-4 w-4" />
          新增API
        </Button>
      </PageHeader>

      {/* API数据表格 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>API列表</CardTitle>
            <div className="flex items-center gap-2">
              <Badge variant="outline">共 {total} 个API</Badge>
              {loading && <Badge variant="secondary">加载中...</Badge>}
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {/* 搜索工具栏 */}
          <div className="py-4">
            <div className="flex flex-col lg:flex-row lg:items-center gap-3">
              <div className="flex flex-col sm:flex-row gap-2">
                <Input
                  placeholder="搜索API路径..."
                  value={searchForm.path || ''}
                  onChange={(e) => setSearchForm({ ...searchForm, path: e.target.value })}
                  className="h-8 w-full sm:w-[200px]"
                />
                <Input
                  placeholder="搜索API描述..."
                  value={searchForm.description || ''}
                  onChange={(e) => setSearchForm({ ...searchForm, description: e.target.value })}
                  className="h-8 w-full sm:w-[200px]"
                />
              </div>
              <div className="flex gap-2">
                <Select
                  value={searchForm.apiGroup || 'all'}
                  onValueChange={(value) =>
                    setSearchForm({ ...searchForm, apiGroup: value === 'all' ? undefined : value })
                  }
                >
                  <SelectTrigger className="h-8 w-[120px]">
                    <SelectValue placeholder="分组" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部分组</SelectItem>
                    {groupOptions.map((option) => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select
                  value={searchForm.method || 'all'}
                  onValueChange={(value) =>
                    setSearchForm({ ...searchForm, method: value === 'all' ? undefined : value })
                  }
                >
                  <SelectTrigger className="h-8 w-[120px]">
                    <SelectValue placeholder="方法" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部方法</SelectItem>
                    {methodOptions.map((option) => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.value}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="flex gap-1">
                <Button variant="outline" size="sm" onClick={handleSearch} disabled={loading}>
                  <Search className="h-4 w-4 mr-2" />
                  搜索
                </Button>
                <Button variant="outline" size="sm" onClick={handleReset} disabled={loading}>
                  <RotateCcw className="h-4 w-4 mr-2" />
                  重置
                </Button>
              </div>
            </div>
          </div>

          {/* 数据表格 */}
          <div className="rounded-md border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>API路径</TableHead>
                  <TableHead>请求方法</TableHead>
                  <TableHead>API分组</TableHead>
                  <TableHead>描述</TableHead>
                  <TableHead>创建时间</TableHead>
                  <TableHead className="text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {loading ? (
                  <TableRow>
                    <TableCell colSpan={6} className="h-24 text-center">
                      加载中...
                    </TableCell>
                  </TableRow>
                ) : apiList.length ? (
                  apiList.map((api: NuwaApi) => (
                    <TableRow key={api.ID}>
                      <TableCell className="font-mono text-sm">{api.path}</TableCell>
                      <TableCell>
                        <Badge variant={getMethodBadgeVariant(api.method)}>{api.method}</Badge>
                      </TableCell>
                      <TableCell>
                        <Badge variant="outline">{api.apiGroup}</Badge>
                      </TableCell>
                      <TableCell className="max-w-[200px] truncate" title={api.description}>
                        {api.description || '-'}
                      </TableCell>
                      <TableCell>
                        {api.CreatedAt ? new Date(api.CreatedAt).toLocaleDateString() : '-'}
                      </TableCell>
                      <TableCell className="text-right">
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" className="h-8 w-8 p-0">
                              <span className="sr-only">打开菜单</span>
                              <MoreHorizontal className="h-4 w-4" />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuLabel>操作</DropdownMenuLabel>
                            <DropdownMenuItem onClick={() => handleEditApi(api)}>
                              <Edit className="mr-2 h-4 w-4" />
                              编辑
                            </DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                              onClick={() => handleDeleteApi(api)}
                              className="text-red-600"
                            >
                              <Trash className="mr-2 h-4 w-4" />
                              删除
                            </DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell colSpan={6} className="h-24 text-center">
                      暂无数据
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </div>

          {/* 分页 */}
          {total > 0 && (
            <div className="flex items-center justify-between space-x-2 py-4">
              <div className="text-sm text-muted-foreground">
                共 {total} 条记录，第 {page} 页，每页 {pageSize} 条
              </div>
              <div className="flex items-center space-x-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handlePageChange(page - 1)}
                  disabled={page <= 1 || loading}
                >
                  上一页
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handlePageChange(page + 1)}
                  disabled={page >= Math.ceil(total / pageSize) || loading}
                >
                  下一页
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* API表单对话框 */}
      <Dialog open={apiFormOpen} onOpenChange={setApiFormOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{isEdit ? '编辑API' : '新增API'}</DialogTitle>
            <DialogDescription>
              {isEdit
                ? `编辑API ${currentApi?.path} 的配置信息`
                : '创建新的API接口并配置相应的访问权限'}
            </DialogDescription>
          </DialogHeader>

          <ApiForm
            key={`api-form-${currentApi?.ID || 'new'}-${isEdit ? 'edit' : 'add'}`}
            api={currentApi || undefined}
            methodOptions={methodOptions}
            groupOptions={groupOptions}
            isLoading={loading}
            isEdit={isEdit}
            onSubmit={handleApiSubmit}
            onCancel={() => setApiFormOpen(false)}
          />
        </DialogContent>
      </Dialog>

      {/* API同步侧边栏 */}
      <Sheet open={syncOpen} onOpenChange={setSyncOpen}>
        <SheetContent>
          <SheetHeader>
            <SheetTitle>同步API</SheetTitle>
            <SheetDescription>从代码中自动发现新的API接口，并同步到系统中</SheetDescription>
          </SheetHeader>

          <ApiSync open={syncOpen} onOpenChange={setSyncOpen} />
        </SheetContent>
      </Sheet>

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除API</AlertDialogTitle>
            <AlertDialogDescription>
              此操作将永久删除该API，删除后无法恢复。请确认是否继续？
              <br />
              <span className="text-red-600">删除API可能会影响相关的权限配置。</span>
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={confirmDelete}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              disabled={loading}
            >
              确认删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
