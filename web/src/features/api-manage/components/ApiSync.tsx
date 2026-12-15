import React, { useState, useEffect } from 'react'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { Check, ChevronsUpDown } from 'lucide-react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { Plus, EyeOff, Eye, AlertCircle, Trash2, RefreshCw } from 'lucide-react'
import { toast } from 'sonner'
import * as apiService from '../api'
import type { NuwaApi, ApiSyncData, MethodOption, ApiGroupOption } from '../types/api'

interface ApiSyncProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ApiSync({ open, onOpenChange }: ApiSyncProps) {
  const [syncData, setSyncData] = useState<ApiSyncData | null>(null)
  const [loading, setLoading] = useState(false)
  const [groupOptions, setGroupOptions] = useState<ApiGroupOption[]>([])
  const [openGroups, setOpenGroups] = useState<Record<string, boolean>>({})

  // HTTP方法选项
  const methodOptions: MethodOption[] = [
    { value: 'POST', label: '创建', type: 'success' },
    { value: 'GET', label: '查看', type: '' },
    { value: 'PUT', label: '更新', type: 'warning' },
    { value: 'DELETE', label: '删除', type: 'danger' },
  ]

  // 获取同步数据
  const fetchSyncData = async () => {
    try {
      setLoading(true)
      // axios拦截器已自动解包，直接使用返回的数据
      const syncData = await apiService.syncApi()

      if (syncData) {
        // 为新API设置默认分组
        const groups = await apiService.getApiGroups()

        if (groups && Array.isArray(groups)) {
          setGroupOptions(groups.map((group: string) => ({ label: group, value: group })))

          // 为新API设置默认分组
          if (syncData.newApis && Array.isArray(syncData.newApis)) {
            syncData.newApis.forEach((api: any) => {
              const pathSegments = api.path.split('/')
              if (pathSegments.length > 1) {
                // 这里需要根据实际的API响应调整逻辑
                api.apiGroup = api.apiGroup || ''
              }
            })
          }
        }

        setSyncData(syncData)
        toast.success('获取同步数据成功')
      } else {
        toast.error('获取同步数据失败：响应数据格式错误')
      }
    } catch (error) {
      console.error('获取同步数据失败:', error)
      toast.error('获取同步数据失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 当对话框打开时获取同步数据
  useEffect(() => {
    if (open) {
      fetchSyncData()
    }
  }, [open])

  // 获取HTTP方法的标签
  const getMethodLabel = (method: string) => {
    const option = methodOptions.find((opt) => opt.value === method)
    return option ? option.label : method
  }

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

  // 获取API的唯一键
  const getApiKey = (api: NuwaApi) => `${api.path}-${api.method}`

  // 设置combobox打开状态
  const setGroupOpen = (apiKey: string, open: boolean) => {
    setOpenGroups((prev) => ({ ...prev, [apiKey]: open }))
  }

  // 处理API分组变化
  const handleApiGroupChange = (api: NuwaApi, newGroup: string) => {
    if (!syncData) return

    const updatedNewApis = syncData.newApis.map((item) =>
      item.path === api.path && item.method === api.method ? { ...item, apiGroup: newGroup } : item
    )

    setSyncData({
      ...syncData,
      newApis: updatedNewApis,
    })
  }

  // 处理API描述变化
  const handleApiDescriptionChange = (api: NuwaApi, newDescription: string) => {
    if (!syncData) return

    const updatedNewApis = syncData.newApis.map((item) =>
      item.path === api.path && item.method === api.method
        ? { ...item, description: newDescription }
        : item
    )

    setSyncData({
      ...syncData,
      newApis: updatedNewApis,
    })
  }

  // 单条新增API
  const handleAddSingleApi = async (api: NuwaApi) => {
    if (!api.apiGroup) {
      toast.error('请先选择API分组')
      return
    }
    if (!api.description) {
      toast.error('请先填写API描述')
      return
    }

    try {
      const res = await apiService.createApi(api)
      // axios拦截器已经处理了响应，直接使用res作为ApiResponse
      toast.success('新增API成功')
      if (syncData) {
        // 从新增列表中移除
        const updatedNewApis = syncData.newApis.filter(
          (item) => !(item.path === api.path && item.method === api.method)
        )
        setSyncData({
          ...syncData,
          newApis: updatedNewApis,
        })
      }
    } catch (error) {
      console.error('新增API失败:', error)
      toast.error('新增API失败，请稍后重试')
    }
  }

  // 忽略API
  const handleIgnoreApi = async (api: NuwaApi, flag: boolean) => {
    try {
      const res = await apiService.ignoreApi({
        path: api.path,
        method: api.method,
        flag,
      })

      const response = res as any
      if (response.code === 0) {
        toast.success(flag ? '忽略API成功' : '取消忽略API成功')

        if (syncData) {
          if (flag) {
            // 从新增列表移到忽略列表
            const updatedNewApis = syncData.newApis.filter(
              (item) => !(item.path === api.path && item.method === api.method)
            )
            setSyncData({
              ...syncData,
              newApis: updatedNewApis,
              ignoreApis: [...syncData.ignoreApis, api],
            })
          } else {
            // 从忽略列表移到新增列表
            const updatedIgnoreApis = syncData.ignoreApis.filter(
              (item) => !(item.path === api.path && item.method === api.method)
            )
            setSyncData({
              ...syncData,
              ignoreApis: updatedIgnoreApis,
              newApis: [...syncData.newApis, api],
            })
          }
        }
      } else {
        toast.error(response.msg || '操作失败')
      }
    } catch (error) {
      console.error('忽略API失败:', error)
      toast.error('操作失败，请稍后重试')
    }
  }

  // 确认同步
  const handleConfirmSync = async () => {
    if (!syncData) return

    // 检查是否有未填写的API
    const hasIncompleteApi = syncData.newApis.some((api) => !api.apiGroup || !api.description)

    if (hasIncompleteApi) {
      toast.error('存在API未分组或未填写描述')
      return
    }

    try {
      setLoading(true)
      const res = await apiService.enterSyncApi(syncData)
      const response = res as any
      if (response.code === 0) {
        toast.success('同步API成功')
        onOpenChange(false)
      } else {
        toast.error(response.msg || '同步API失败')
      }
    } catch (error) {
      console.error('同步API失败:', error)
      toast.error('同步API失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  if (!syncData) {
    return (
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent className="overflow-hidden">
          <SheetHeader>
            <SheetTitle>同步API</SheetTitle>
            <SheetDescription>正在获取同步数据...</SheetDescription>
          </SheetHeader>
          <div className="flex items-center justify-center py-8">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
          </div>
        </SheetContent>
      </Sheet>
    )
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="px-6 overflow-y-auto">
        <SheetHeader className="pb-6">
          <SheetTitle className="flex items-center gap-2">
            <RefreshCw className="h-5 w-5" />
            同步API
          </SheetTitle>
          <SheetDescription>
            同步API，不输入路由分组将不会被自动同步，如果API不需要参与鉴权，可以按忽略按钮进行忽略。
          </SheetDescription>
        </SheetHeader>

        <div className="space-y-8 pb-6">
          {/* 新增路由 */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-green-600">
                <Plus className="h-4 w-4" />
                新增路由 ({syncData.newApis.length})
              </CardTitle>
              <p className="text-sm text-muted-foreground">存在于当前路由中，但是不存在于API表</p>
            </CardHeader>
            <CardContent>
              {syncData.newApis.length > 0 ? (
                <div className="overflow-x-auto">
                  <Table className="min-w-[800px]">
                    <TableHeader>
                      <TableRow>
                        <TableHead className="w-[180px]">API路径</TableHead>
                        <TableHead className="w-[120px]">API分组</TableHead>
                        <TableHead className="w-[200px]">API简介</TableHead>
                        <TableHead className="w-[100px]">请求方法</TableHead>
                        <TableHead className="w-[160px]">操作</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {syncData.newApis.map((api) => (
                        <TableRow key={`${api.path}-${api.method}`}>
                          <TableCell className="font-mono text-sm max-w-[200px]">
                            <div className="break-all whitespace-pre-wrap leading-tight">
                              {api.path}
                            </div>
                          </TableCell>
                          <TableCell>
                            <Popover
                              open={openGroups[getApiKey(api)] || false}
                              onOpenChange={(open) => setGroupOpen(getApiKey(api), open)}
                            >
                              <PopoverTrigger asChild>
                                <Button
                                  variant="outline"
                                  role="combobox"
                                  aria-expanded={openGroups[getApiKey(api)] || false}
                                  className="w-full justify-between"
                                >
                                  {api.apiGroup || '请选择或输入分组'}
                                  <ChevronsUpDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
                                </Button>
                              </PopoverTrigger>
                              <PopoverContent className="w-full p-0">
                                <Command>
                                  <CommandInput
                                    placeholder="搜索或输入分组名称..."
                                    value={api.apiGroup || ''}
                                    onValueChange={(value) => handleApiGroupChange(api, value)}
                                  />
                                  <CommandList>
                                    <CommandEmpty>
                                      <div className="py-2 px-3 text-sm text-muted-foreground">
                                        按回车创建新分组: "{api.apiGroup}"
                                      </div>
                                    </CommandEmpty>
                                    <CommandGroup>
                                      {groupOptions.map((option) => (
                                        <CommandItem
                                          key={option.value}
                                          value={option.value}
                                          onSelect={(value) => {
                                            handleApiGroupChange(api, value)
                                            setGroupOpen(getApiKey(api), false)
                                          }}
                                        >
                                          <Check
                                            className={`mr-2 h-4 w-4 ${
                                              api.apiGroup === option.value
                                                ? 'opacity-100'
                                                : 'opacity-0'
                                            }`}
                                          />
                                          {option.label}
                                        </CommandItem>
                                      ))}
                                    </CommandGroup>
                                  </CommandList>
                                </Command>
                              </PopoverContent>
                            </Popover>
                          </TableCell>
                          <TableCell>
                            <Input
                              value={api.description}
                              onChange={(e) => handleApiDescriptionChange(api, e.target.value)}
                              placeholder="请输入API描述"
                              className="w-full min-w-[180px]"
                            />
                          </TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <Badge variant={getMethodColor(api.method)}>{api.method}</Badge>
                              <span className="text-xs text-muted-foreground">
                                {getMethodLabel(api.method)}
                              </span>
                            </div>
                          </TableCell>
                          <TableCell>
                            <div className="flex gap-2">
                              <Button
                                size="sm"
                                onClick={() => handleAddSingleApi(api)}
                                className="h-8"
                              >
                                <Plus className="h-3 w-3 mr-1" />
                                新增
                              </Button>
                              <Button
                                variant="outline"
                                size="sm"
                                onClick={() => handleIgnoreApi(api, true)}
                                className="h-8"
                              >
                                <EyeOff className="h-3 w-3 mr-1" />
                                忽略
                              </Button>
                            </div>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              ) : (
                <div className="text-center py-8 text-muted-foreground">
                  <Plus className="h-8 w-8 mx-auto mb-2 opacity-50" />
                  暂无新增API
                </div>
              )}
            </CardContent>
          </Card>

          {/* 已删除路由 */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-red-600">
                <Trash2 className="h-4 w-4" />
                已删除路由 ({syncData.deleteApis.length})
              </CardTitle>
              <p className="text-sm text-muted-foreground">
                已经不存在于当前项目的路由中，确定同步后会自动从APIs表删除
              </p>
            </CardHeader>
            <CardContent>
              {syncData.deleteApis.length > 0 ? (
                <div className="overflow-x-auto">
                  <Table className="min-w-[600px]">
                    <TableHeader>
                      <TableRow>
                        <TableHead className="w-[180px]">API路径</TableHead>
                        <TableHead className="w-[120px]">API分组</TableHead>
                        <TableHead className="w-[200px]">API简介</TableHead>
                        <TableHead className="w-[100px]">请求方法</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {syncData.deleteApis.map((api) => (
                        <TableRow key={`${api.path}-${api.method}`}>
                          <TableCell className="font-mono text-sm">{api.path}</TableCell>
                          <TableCell>
                            <Badge variant="outline">{api.apiGroup}</Badge>
                          </TableCell>
                          <TableCell>{api.description}</TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <Badge variant={getMethodColor(api.method)}>{api.method}</Badge>
                              <span className="text-xs text-muted-foreground">
                                {getMethodLabel(api.method)}
                              </span>
                            </div>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              ) : (
                <div className="text-center py-8 text-muted-foreground">
                  <Trash2 className="h-8 w-8 mx-auto mb-2 opacity-50" />
                  暂无删除API
                </div>
              )}
            </CardContent>
          </Card>

          {/* 忽略路由 */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-orange-600">
                <EyeOff className="h-4 w-4" />
                忽略路由 ({syncData.ignoreApis.length})
              </CardTitle>
              <p className="text-sm text-muted-foreground">
                忽略路由不参与API同步，常见为不需要进行鉴权行为的路由
              </p>
            </CardHeader>
            <CardContent>
              {syncData.ignoreApis.length > 0 ? (
                <div className="overflow-x-auto">
                  <Table className="min-w-[700px]">
                    <TableHeader>
                      <TableRow>
                        <TableHead className="w-[180px]">API路径</TableHead>
                        <TableHead className="w-[120px]">API分组</TableHead>
                        <TableHead className="w-[200px]">API简介</TableHead>
                        <TableHead className="w-[100px]">请求方法</TableHead>
                        <TableHead className="w-[100px]">操作</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {syncData.ignoreApis.map((api) => (
                        <TableRow key={`${api.path}-${api.method}`}>
                          <TableCell className="font-mono text-sm">{api.path}</TableCell>
                          <TableCell>
                            <Badge variant="outline">{api.apiGroup}</Badge>
                          </TableCell>
                          <TableCell>{api.description}</TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <Badge variant={getMethodColor(api.method)}>{api.method}</Badge>
                              <span className="text-xs text-muted-foreground">
                                {getMethodLabel(api.method)}
                              </span>
                            </div>
                          </TableCell>
                          <TableCell>
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => handleIgnoreApi(api, false)}
                              className="h-8"
                            >
                              <Eye className="h-3 w-3 mr-1" />
                              取消忽略
                            </Button>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              ) : (
                <div className="text-center py-8 text-muted-foreground">
                  <EyeOff className="h-8 w-8 mx-auto mb-2 opacity-50" />
                  暂无忽略API
                </div>
              )}
            </CardContent>
          </Card>
        </div>

        <Separator className="my-6" />

        {/* 底部操作按钮 */}
        <div className="flex justify-between items-center pb-6">
          <div className="flex items-center gap-2 text-sm text-muted-foreground">
            <AlertCircle className="h-4 w-4" />
            请确保所有新增API都已填写分组和描述
          </div>
          <div className="flex gap-3">
            <Button variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button onClick={handleConfirmSync} disabled={loading} className="min-w-[100px]">
              {loading ? (
                <>
                  <RefreshCw className="h-4 w-4 mr-2 animate-spin" />
                  同步中...
                </>
              ) : (
                <>
                  <RefreshCw className="h-4 w-4 mr-2" />
                  确定同步
                </>
              )}
            </Button>
          </div>
        </div>
      </SheetContent>
    </Sheet>
  )
}
