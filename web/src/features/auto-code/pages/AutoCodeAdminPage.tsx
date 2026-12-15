import React, { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { PageHeader } from '@/components/ui/page-header'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Plus, RotateCcw, Trash2, Code, Settings } from 'lucide-react'
import { toast } from 'sonner'
import { format } from 'date-fns'
import { zhCN } from 'date-fns/locale'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'

import { getSysHistory, rollback, delSysHistory, addFunc, butler } from '../api/autoCode'
import type { SysHistoryItem, AutoFuncForm, RollbackForm } from '../types/autoCode'

// 分页组件
interface PaginationProps {
  current: number
  pageSize: number
  total: number
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}

const Pagination: React.FC<PaginationProps> = ({
  current,
  pageSize,
  total,
  onPageChange,
  onPageSizeChange,
}) => {
  const totalPages = Math.ceil(total / pageSize)
  const startItem = (current - 1) * pageSize + 1
  const endItem = Math.min(current * pageSize, total)

  return (
    <div className="flex items-center justify-between px-2">
      <div className="flex items-center space-x-2">
        <p className="text-sm text-muted-foreground">
          显示 {startItem} 到 {endItem} 条，共 {total} 条
        </p>
        <Select
          value={pageSize.toString()}
          onValueChange={(value) => onPageSizeChange(Number(value))}
        >
          <SelectTrigger className="h-8 w-[70px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent side="top">
            {[10, 30, 50, 100].map((size) => (
              <SelectItem key={size} value={size.toString()}>
                {size}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <div className="flex items-center space-x-2">
        <Button
          variant="outline"
          size="sm"
          onClick={() => onPageChange(current - 1)}
          disabled={current <= 1}
        >
          上一页
        </Button>
        <div className="flex items-center space-x-1">
          {Array.from({ length: totalPages }, (_, i) => i + 1)
            .filter((page) => {
              return (
                page === 1 || page === totalPages || (page >= current - 2 && page <= current + 2)
              )
            })
            .map((page, index, array) => {
              const showEllipsis = index > 0 && array[index - 1] !== page - 1
              return (
                <React.Fragment key={page}>
                  {showEllipsis && <span className="px-2">...</span>}
                  <Button
                    variant={current === page ? 'default' : 'outline'}
                    size="sm"
                    onClick={() => onPageChange(page)}
                  >
                    {page}
                  </Button>
                </React.Fragment>
              )
            })}
        </div>
        <Button
          variant="outline"
          size="sm"
          onClick={() => onPageChange(current + 1)}
          disabled={current >= totalPages}
        >
          下一页
        </Button>
      </div>
    </div>
  )
}

export const AutoCodeAdminPage: React.FC = () => {
  const navigate = useNavigate()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  // 状态管理
  const [tableData, setTableData] = useState<SysHistoryItem[]>([])
  const [loading, setLoading] = useState(false)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [total, setTotal] = useState(0)

  // 回滚对话框状态
  const [rollbackDialog, setRollbackDialog] = useState(false)
  const [rollbackForm, setRollbackForm] = useState<RollbackForm>({
    id: 0,
    deleteApi: true,
    deleteMenu: true,
    deleteTable: false,
  })
  const [rollbackTitle, setRollbackTitle] = useState('')

  // 添加方法抽屉状态
  const [funcDrawer, setFuncDrawer] = useState(false)
  const [aiLoading, setAiLoading] = useState(false)
  const [activeInfo, setActiveInfo] = useState('')
  const [autoFunc, setAutoFunc] = useState<AutoFuncForm>({
    package: '',
    funcName: '',
    structName: '',
    packageName: '',
    description: '',
    abbreviation: '',
    humpPackageName: '',
    businessDB: '',
    method: '',
    funcDesc: '',
    isAuth: false,
    router: '',
    isAi: false,
    prompt: '',
    apiFunc: '',
    serverFunc: '',
    jsFunc: '',
  })

  // 获取表格数据
  const getTableData = async () => {
    setLoading(true)
    try {
      const response = await getSysHistory({
        page,
        pageSize,
      })

      if (response) {
        setTableData(response.list || [])
        setTotal(response.total || 0)
        setPage(response.page || 1)
        setPageSize(response.pageSize || 10)
      }
    } catch (error) {
      toast.error('获取数据失败')
      console.error('获取数据失败:', error)
    } finally {
      setLoading(false)
    }
  }

  // 初始化数据
  useEffect(() => {
    getTableData()
  }, [page, pageSize])

  // 格式化日期
  const formatDate = (dateString: string) => {
    try {
      return format(new Date(dateString), 'yyyy-MM-dd HH:mm:ss', {
        locale: zhCN,
      })
    } catch {
      return dateString
    }
  }

  // 首字母大写
  const toUpperCase = (str: string) => {
    return str.charAt(0).toUpperCase() + str.slice(1)
  }

  // 删除记录
  const deleteRow = async (row: SysHistoryItem) => {
    try {
      await delSysHistory({ id: row.ID })
      toast.success('删除成功')
      getTableData()
    } catch (error) {
      toast.error('删除失败')
      console.error('删除失败:', error)
    }
  }

  // 打开回滚对话框
  const openRollbackDialog = (row: SysHistoryItem) => {
    setRollbackTitle(`回滚：${row.structName}`)
    setRollbackForm({
      id: row.ID,
      deleteApi: true,
      deleteMenu: true,
      deleteTable: false,
    })
    setRollbackDialog(true)
  }

  // 关闭回滚对话框
  const closeRollbackDialog = () => {
    setRollbackDialog(false)
    setRollbackForm({
      id: 0,
      deleteApi: true,
      deleteMenu: true,
      deleteTable: false,
    })
  }

  // 确认回滚
  const confirmRollback = async () => {
    try {
      await rollback(rollbackForm)
      toast.success('回滚成功')
      closeRollbackDialog()
      getTableData()
    } catch (error) {
      toast.error('回滚失败')
      console.error('回滚失败:', error)
    }
  }

  // 删除表确认
  const handleDeleteTableChange = async (checked: boolean) => {
    if (checked) {
      // 第一次确认
      const confirmed = await confirm({
        title: '危险操作确认',
        description: '此操作将删除自动创建的文件和api（会删除表！！！）, 是否继续?',
        variant: 'destructive',
        confirmText: '继续',
        cancelText: '取消',
      })

      if (confirmed) {
        // 第二次确认
        const doubleConfirmed = await confirm({
          title: '最终确认',
          description: '此操作将删除自动创建的文件和api（会删除表！！！）, 请继续确认！！！',
          variant: 'destructive',
          confirmText: '确认删除',
          cancelText: '取消',
        })

        if (doubleConfirmed) {
          setRollbackForm({ ...rollbackForm, deleteTable: true })
        }
      }
    } else {
      setRollbackForm({ ...rollbackForm, deleteTable: false })
    }
  }

  // 添加方法按钮
  const addFuncBtn = (row: SysHistoryItem) => {
    try {
      const req = JSON.parse(row.request)
      setActiveInfo(row.request)
      setAutoFunc({
        package: req.package || '',
        structName: req.structName || '',
        packageName: req.packageName || '',
        description: req.description || '',
        abbreviation: req.abbreviation || '',
        humpPackageName: req.humpPackageName || '',
        businessDB: req.businessDB || '',
        method: '',
        funcName: '',
        router: '',
        funcDesc: '',
        isAuth: false,
        isAi: false,
        prompt: '',
        apiFunc: '',
        serverFunc: '',
        jsFunc: '',
      })
      setFuncDrawer(true)
    } catch (error) {
      toast.error('解析请求数据失败')
      console.error('解析请求数据失败:', error)
    }
  }

  // 关闭方法抽屉
  const closeFuncDrawer = () => {
    setFuncDrawer(false)
  }

  // 运行方法生成
  const runFunc = async () => {
    // 首字母自动转换为大写
    const funcName = toUpperCase(autoFunc.funcName)
    setAutoFunc({ ...autoFunc, funcName })

    if (!funcName) {
      toast.error('请输入方法名')
      return
    }
    if (!autoFunc.method) {
      toast.error('请选择方法')
      return
    }
    if (!autoFunc.router) {
      toast.error('请输入路由')
      return
    }
    if (!autoFunc.funcDesc) {
      toast.error('请输入方法介绍')
      return
    }

    if (autoFunc.isAi) {
      if (!autoFunc.apiFunc || !autoFunc.serverFunc || !autoFunc.jsFunc) {
        toast.error('请先使用AI帮写完成基础代码，如果生成失败请重新调用')
        return
      }
    }

    try {
      await addFunc({ ...autoFunc, funcName })
      toast.success('增加方法成功')
      closeFuncDrawer()
    } catch (error) {
      toast.error('增加方法失败')
      console.error('增加方法失败:', error)
    }
  }

  // AI帮写
  const aiAddFunc = async () => {
    if (!autoFunc.prompt) {
      toast.error('请输入提示信息')
      return
    }

    setAiLoading(true)
    setAutoFunc({
      ...autoFunc,
      apiFunc: '',
      serverFunc: '',
      jsFunc: '',
    })

    try {
      // 先获取预览数据
      const res = await addFunc({ ...autoFunc, isPreview: true })

      // 调用AI助手
      const aiRes = await butler({
        structInfo: activeInfo,
        template: JSON.stringify(res),
        prompt: autoFunc.prompt,
        command: 'addFunc',
      })

      if (aiRes && Array.isArray(aiRes) && aiRes.length > 0) {
        try {
          // 直接使用返回的数组数据，取第一个方法作为默认值
          const methodData = aiRes[0]

          setAutoFunc({
            ...autoFunc,
            apiFunc: methodData.api || methodData.apiFunc || '',
            serverFunc: methodData.server || methodData.serverFunc || '',
            jsFunc: methodData.js || methodData.jsFunc || '',
            method: methodData.method || autoFunc.method,
            funcName: methodData.funcName || autoFunc.funcName,
            router: methodData.router ? methodData.router.split('/').pop() || '' : autoFunc.router,
            funcDesc: autoFunc.prompt,
          })
        } catch (error) {
          console.error('解析AI数据失败:', error)
          toast.error('小淼忙碌，请重新调用')
        }
      }
    } catch (error) {
      toast.error('AI帮写失败')
      console.error('AI帮写失败:', error)
    } finally {
      setAiLoading(false)
    }
  }

  // 自动补全
  const autoComplete = async () => {
    console.log('=== 开始自动补全 ===')
    console.log('当前 funcDesc:', autoFunc.funcDesc)

    if (!autoFunc.funcDesc) {
      toast.error('请输入方法介绍')
      return
    }

    setAiLoading(true)
    try {
      console.log('调用 butler API...')
      const aiRes = await butler({
        prompt: autoFunc.funcDesc,
        command: 'autoCompleteFunc',
      })

      console.log('butler API 完整响应:', aiRes)
      console.log('typeof aiRes:', typeof aiRes)
      console.log('aiRes.length:', aiRes?.length)

      if (aiRes) {
        try {
          console.log('开始解析数据...')
          // aiRes 是一个 JSON 字符串，需要解析
          const aiData = typeof aiRes === 'string' ? JSON.parse(aiRes) : aiRes
          console.log('解析后的数据:', aiData)
          console.log('Array.isArray(aiData):', Array.isArray(aiData))

          if (Array.isArray(aiData) && aiData.length > 0) {
            const methodData = aiData[0]
            console.log('选中的方法数据:', methodData)

            const newState = {
              ...autoFunc,
              method: methodData.method || autoFunc.method,
              funcName: methodData.funcName || autoFunc.funcName,
              router: methodData.router || autoFunc.router,
              prompt: autoFunc.funcDesc,
            }

            console.log('即将设置的新状态:', newState)
            setAutoFunc(newState)
          } else {
            console.log('解析后的数据不是数组或为空:', aiData)
          }
        } catch (error) {
          console.error('处理补全数据失败:', error)
          toast.error('小淼开小差了，请重新调用')
        }
      } else {
        console.log('API 返回数据为空:', aiRes)
      }
    } catch (error) {
      toast.error('自动补全失败')
      console.error('自动补全失败:', error)
    } finally {
      setAiLoading(false)
    }
  }

  // 跳转到代码生成页面
  const goAutoCode = (row?: SysHistoryItem, isAdd?: number) => {
    if (row) {
      navigate(`/systemTools/autoCodeEdit/${row.ID}${isAdd ? '?isAdd=1' : ''}`)
    } else {
      navigate('/systemTools/autoCodeEdit')
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader title="代码生成管理" description="管理代码生成历史记录，支持回滚、复用和添加方法">
        <Button onClick={() => goAutoCode()}>
          <Plus className="mr-2 h-4 w-4" />
          新增
        </Button>
      </PageHeader>

      <Card>
        <CardHeader>
          <CardTitle>历史记录</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-[60px]">ID</TableHead>
                <TableHead className="w-[180px]">日期</TableHead>
                <TableHead>结构体名</TableHead>
                <TableHead>结构体描述</TableHead>
                <TableHead>表名称</TableHead>
                <TableHead>回滚标记</TableHead>
                <TableHead className="w-[300px]">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={7} className="text-center py-8">
                    加载中...
                  </TableCell>
                </TableRow>
              ) : tableData.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={7} className="text-center py-8">
                    暂无数据
                  </TableCell>
                </TableRow>
              ) : (
                tableData.map((row) => (
                  <TableRow key={row.ID}>
                    <TableCell>{row.ID}</TableCell>
                    <TableCell>{formatDate(row.CreatedAt)}</TableCell>
                    <TableCell>{row.structName}</TableCell>
                    <TableCell>{row.description}</TableCell>
                    <TableCell>{row.tableName}</TableCell>
                    <TableCell>
                      <Badge variant={row.flag === 1 ? 'destructive' : 'default'}>
                        {row.flag === 1 ? '已回滚' : '未回滚'}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <div className="flex items-center space-x-2">
                        <Button
                          variant="outline"
                          size="sm"
                          disabled={row.flag === 1}
                          onClick={() => addFuncBtn(row)}
                        >
                          <Code className="mr-1 h-3 w-3" />
                          增加方法
                        </Button>
                        <Button variant="outline" size="sm" onClick={() => goAutoCode(row, 1)}>
                          增加字段
                        </Button>
                        <Button
                          variant="outline"
                          size="sm"
                          disabled={row.flag === 1}
                          onClick={() => openRollbackDialog(row)}
                        >
                          <RotateCcw className="mr-1 h-3 w-3" />
                          回滚
                        </Button>
                        <Button variant="outline" size="sm" onClick={() => goAutoCode(row)}>
                          复用
                        </Button>
                        <AlertDialog>
                          <AlertDialogTrigger asChild>
                            <Button variant="outline" size="sm">
                              <Trash2 className="mr-1 h-3 w-3" />
                              删除
                            </Button>
                          </AlertDialogTrigger>
                          <AlertDialogContent>
                            <AlertDialogHeader>
                              <AlertDialogTitle>确认删除</AlertDialogTitle>
                              <AlertDialogDescription>
                                此操作将删除本历史记录，是否继续？
                              </AlertDialogDescription>
                            </AlertDialogHeader>
                            <AlertDialogFooter>
                              <AlertDialogCancel>取消</AlertDialogCancel>
                              <AlertDialogAction onClick={() => deleteRow(row)}>
                                确定
                              </AlertDialogAction>
                            </AlertDialogFooter>
                          </AlertDialogContent>
                        </AlertDialog>
                      </div>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>

          {total > 0 && (
            <div className="mt-4">
              <Pagination
                current={page}
                pageSize={pageSize}
                total={total}
                onPageChange={setPage}
                onPageSizeChange={setPageSize}
              />
            </div>
          )}
        </CardContent>
      </Card>

      {/* 回滚对话框 */}
      <Dialog open={rollbackDialog} onOpenChange={setRollbackDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{rollbackTitle}</DialogTitle>
            <DialogDescription>选择要回滚的项目，此操作不可逆</DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="flex items-center space-x-2">
              <Checkbox
                id="deleteApi"
                checked={rollbackForm.deleteApi}
                onCheckedChange={(checked) =>
                  setRollbackForm({
                    ...rollbackForm,
                    deleteApi: checked as boolean,
                  })
                }
              />
              <Label htmlFor="deleteApi">删除接口</Label>
            </div>
            <div className="flex items-center space-x-2">
              <Checkbox
                id="deleteMenu"
                checked={rollbackForm.deleteMenu}
                onCheckedChange={(checked) =>
                  setRollbackForm({
                    ...rollbackForm,
                    deleteMenu: checked as boolean,
                  })
                }
              />
              <Label htmlFor="deleteMenu">删除菜单</Label>
            </div>
            <div className="flex items-center space-x-2">
              <Checkbox
                id="deleteTable"
                checked={rollbackForm.deleteTable}
                onCheckedChange={handleDeleteTableChange}
              />
              <Label htmlFor="deleteTable">删除表</Label>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={closeRollbackDialog}>
              取消
            </Button>
            <AlertDialog>
              <AlertDialogTrigger asChild>
                <Button>确定</Button>
              </AlertDialogTrigger>
              <AlertDialogContent>
                <AlertDialogHeader>
                  <AlertDialogTitle>确认回滚</AlertDialogTitle>
                  <AlertDialogDescription>
                    此操作将回滚生成文件和勾选项目，是否继续？
                  </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>取消</AlertDialogCancel>
                  <AlertDialogAction onClick={confirmRollback}>确定</AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 添加方法侧边栏 */}
      <Sheet open={funcDrawer} onOpenChange={setFuncDrawer}>
        <SheetContent side="right" className="w-full sm:w-[800px] sm:max-w-[80vw]">
          <SheetHeader>
            <SheetTitle>操作栏</SheetTitle>
            <SheetDescription>为现有结构体添加新的方法</SheetDescription>
          </SheetHeader>

          <div className="overflow-y-auto flex-1 px-6 py-4">
            <div className="space-y-6">
              {/* 基础信息 */}
              <div className="grid grid-cols-3 gap-4">
                <div>
                  <Label htmlFor="package">包名</Label>
                  <Input id="package" value={autoFunc.package} disabled placeholder="请输入包名" />
                </div>
                <div>
                  <Label htmlFor="structName">结构体名</Label>
                  <Input
                    id="structName"
                    value={autoFunc.structName}
                    disabled
                    placeholder="请输入结构体名"
                  />
                </div>
                <div>
                  <Label htmlFor="packageName">前端文件名</Label>
                  <Input
                    id="packageName"
                    value={autoFunc.packageName}
                    disabled
                    placeholder="请输入文件名"
                  />
                </div>
              </div>

              <div className="grid grid-cols-3 gap-4">
                <div>
                  <Label htmlFor="humpPackageName">后端文件名</Label>
                  <Input
                    id="humpPackageName"
                    value={autoFunc.humpPackageName}
                    disabled
                    placeholder="请输入文件名"
                  />
                </div>
                <div>
                  <Label htmlFor="description">描述</Label>
                  <Input
                    id="description"
                    value={autoFunc.description}
                    disabled
                    placeholder="请输入描述"
                  />
                </div>
                <div>
                  <Label htmlFor="abbreviation">缩写</Label>
                  <Input
                    id="abbreviation"
                    value={autoFunc.abbreviation}
                    disabled
                    placeholder="请输入缩写"
                  />
                </div>
              </div>

              {/* AI填充开关 */}
              <div className="flex items-center space-x-2">
                <Switch
                  id="isAi"
                  checked={autoFunc.isAi}
                  onCheckedChange={(checked) => setAutoFunc({ ...autoFunc, isAi: checked })}
                />
                <Label htmlFor="isAi">是否AI填充</Label>
                <span className="text-sm text-red-600">
                  当前ai帮写存在不稳定因素，生成代码后请注意手动调整部分内容
                </span>
              </div>

              {/* AI帮写区域 */}
              {autoFunc.isAi && (
                <div className="space-y-4">
                  <div>
                    <Label htmlFor="prompt">AI帮写</Label>
                    <div className="relative">
                      <Textarea
                        id="prompt"
                        value={autoFunc.prompt}
                        onChange={(e) => setAutoFunc({ ...autoFunc, prompt: e.target.value })}
                        placeholder="AI帮写功能，输入提示信息，自动生成代码"
                        rows={5}
                      />
                      <Button
                        className="absolute right-2 bottom-2"
                        size="sm"
                        onClick={aiAddFunc}
                        disabled={aiLoading}
                      >
                        <Settings className="mr-1 h-3 w-3" />
                        帮写
                      </Button>
                    </div>
                  </div>

                  <div>
                    <Label htmlFor="apiFunc">Api方法</Label>
                    <Textarea
                      id="apiFunc"
                      value={autoFunc.apiFunc}
                      onChange={(e) => setAutoFunc({ ...autoFunc, apiFunc: e.target.value })}
                      rows={10}
                      className="font-mono"
                    />
                  </div>

                  <div>
                    <Label htmlFor="serverFunc">Server方法</Label>
                    <Textarea
                      id="serverFunc"
                      value={autoFunc.serverFunc}
                      onChange={(e) => setAutoFunc({ ...autoFunc, serverFunc: e.target.value })}
                      rows={10}
                      className="font-mono"
                    />
                  </div>

                  <div>
                    <Label htmlFor="jsFunc">前端JSAPI方法</Label>
                    <Textarea
                      id="jsFunc"
                      value={autoFunc.jsFunc}
                      onChange={(e) => setAutoFunc({ ...autoFunc, jsFunc: e.target.value })}
                      rows={10}
                      className="font-mono"
                    />
                  </div>
                </div>
              )}

              {/* 方法配置 */}
              <div>
                <Label htmlFor="funcDesc">方法介绍</Label>
                <div className="flex space-x-2">
                  <Input
                    id="funcDesc"
                    value={autoFunc.funcDesc}
                    onChange={(e) => setAutoFunc({ ...autoFunc, funcDesc: e.target.value })}
                    placeholder="请输入方法介绍"
                    className="flex-1"
                  />
                  <Button onClick={autoComplete} disabled={aiLoading}>
                    <Settings className="mr-1 h-3 w-3" />
                    补全
                  </Button>
                </div>
              </div>

              <div>
                <Label htmlFor="funcName">方法名</Label>
                <Input
                  id="funcName"
                  value={autoFunc.funcName}
                  onChange={(e) => setAutoFunc({ ...autoFunc, funcName: e.target.value })}
                  onBlur={(e) =>
                    setAutoFunc({
                      ...autoFunc,
                      funcName: toUpperCase(e.target.value),
                    })
                  }
                  placeholder="请输入方法名"
                />
              </div>

              <div>
                <Label htmlFor="method">方法</Label>
                <Select
                  value={autoFunc.method}
                  onValueChange={(value) => setAutoFunc({ ...autoFunc, method: value })}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="请选择方法" />
                  </SelectTrigger>
                  <SelectContent>
                    {['GET', 'POST', 'PUT', 'DELETE'].map((method) => (
                      <SelectItem key={method} value={method}>
                        {method}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="flex items-center space-x-2">
                <Switch
                  id="isAuth"
                  checked={autoFunc.isAuth}
                  onCheckedChange={(checked) => setAutoFunc({ ...autoFunc, isAuth: checked })}
                />
                <Label htmlFor="isAuth">是否鉴权</Label>
              </div>

              <div>
                <Label htmlFor="router">路由path</Label>
                <Input
                  id="router"
                  value={autoFunc.router}
                  onChange={(e) => {
                    const value = e.target.value.replace(/\//g, '')
                    setAutoFunc({ ...autoFunc, router: value })
                  }}
                  placeholder="路由path"
                />
                <div className="text-sm text-muted-foreground mt-1">
                  API路径: [{autoFunc.method}] /{autoFunc.abbreviation}/{autoFunc.router}
                </div>
              </div>
            </div>
          </div>

          <SheetFooter>
            <Button variant="outline" onClick={closeFuncDrawer} disabled={aiLoading}>
              取消
            </Button>
            <Button onClick={runFunc} disabled={aiLoading}>
              生成
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>

      {/* 确认对话框 */}
      <ConfirmDialog />
    </div>
  )
}
