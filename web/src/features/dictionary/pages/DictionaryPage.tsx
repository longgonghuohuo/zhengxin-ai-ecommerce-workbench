import React, { useState, useEffect } from 'react'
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
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Plus, InfoIcon, Search, RotateCcw, Edit, Trash2, BookOpen, Hash } from 'lucide-react'
import { DictionaryForm } from '../components/DictionaryForm'
import { DictionaryDetailForm } from '../components/DictionaryDetailForm'
import { toast } from 'sonner'
import * as dictionaryService from '../api'
import type {
  DictionaryResponse,
  DictionaryDetailResponse,
  CreateDictionaryRequest,
  UpdateDictionaryRequest,
  CreateDictionaryDetailRequest,
  UpdateDictionaryDetailRequest,
  // 兼容类型
  NuwaDictionary,
  NuwaDictionaryDetail,
} from '../types'

export function DictionaryPage() {
  // 字典列表状态
  const [dictionaryList, setDictionaryList] = useState<DictionaryResponse[]>([])
  const [loading, setLoading] = useState(false)
  const [selectedDictionaryId, setSelectedDictionaryId] = useState<number | null>(null)

  // 字典详情列表状态
  const [dictionaryDetailList, setDictionaryDetailList] = useState<DictionaryDetailResponse[]>([])
  const [detailLoading, setDetailLoading] = useState(false)
  const [detailPage, setDetailPage] = useState(1)
  const [detailPageSize, setDetailPageSize] = useState(10)
  const [detailTotal, setDetailTotal] = useState(0)

  // 弹窗状态
  const [dictionaryDialogOpen, setDictionaryDialogOpen] = useState(false)
  const [detailDialogOpen, setDetailDialogOpen] = useState(false)
  const [isDictionaryEdit, setIsDictionaryEdit] = useState(false)
  const [isDetailEdit, setIsDetailEdit] = useState(false)
  const [currentDictionary, setCurrentDictionary] = useState<DictionaryResponse | null>(null)
  const [currentDictionaryDetail, setCurrentDictionaryDetail] =
    useState<DictionaryDetailResponse | null>(null)

  // 删除确认状态
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<{
    type: 'dictionary' | 'detail'
    id: number
    name: string
  } | null>(null)

  // 获取字典列表
  const fetchDictionaryList = async () => {
    try {
      setLoading(true)
      const dictionaryList = await dictionaryService.getDictionaryList()

      if (Array.isArray(dictionaryList)) {
        setDictionaryList(dictionaryList)
        if (dictionaryList.length > 0 && !selectedDictionaryId) {
          setSelectedDictionaryId(dictionaryList[0].ID)
        }
      } else {
        console.log('API响应:', dictionaryList)
        toast.error('获取字典列表失败：数据格式错误')
      }
    } catch (error) {
      console.error('获取字典列表失败:', error)
      toast.error('获取字典列表失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  // 获取字典详情列表
  const fetchDictionaryDetailList = async (params: {
    page: number
    pageSize: number
    sysDictionaryID: number
  }) => {
    try {
      setDetailLoading(true)
      const result = await dictionaryService.getDictionaryDetailList(params)

      if (result && result.list) {
        setDictionaryDetailList(result.list)
        setDetailTotal(result.total || 0)
        setDetailPage(result.page || 1)
        setDetailPageSize(result.pageSize || 10)
      } else {
        console.log('字典详情API响应:', result)
        toast.error('获取字典详情列表失败')
      }
    } catch (error) {
      console.error('获取字典详情列表失败:', error)
      toast.error('获取字典详情列表失败，请稍后重试')
    } finally {
      setDetailLoading(false)
    }
  }

  // 初始化数据
  useEffect(() => {
    fetchDictionaryList()
  }, [])

  // 当选中字典变化时，加载字典详情
  useEffect(() => {
    if (selectedDictionaryId) {
      fetchDictionaryDetailList({
        page: 1,
        pageSize: detailPageSize,
        sysDictionaryID: selectedDictionaryId,
      })
    }
  }, [selectedDictionaryId, detailPageSize])

  // 类型转换函数
  const convertToNuwaDictionary = (dict: DictionaryResponse): NuwaDictionary => {
    return {
      ID: dict.ID,
      name: dict.name,
      type: dict.type,
      status: dict.status,
      desc: dict.desc,
      createdAt: dict.CreatedAt,
      updatedAt: dict.UpdatedAt,
      sysDictionaryDetails: dict.sysDictionaryDetails?.map((detail) => ({
        ID: detail.ID,
        label: detail.label,
        value: detail.value,
        extend: detail.extend,
        status: detail.status,
        sort: detail.sort,
        sysDictionaryID: detail.sysDictionaryID,
        createdAt: detail.CreatedAt,
        updatedAt: detail.UpdatedAt,
      })),
    }
  }

  const convertToNuwaDictionaryDetail = (
    detail: DictionaryDetailResponse
  ): NuwaDictionaryDetail => {
    return {
      ID: detail.ID,
      label: detail.label,
      value: detail.value,
      extend: detail.extend,
      status: detail.status,
      sort: detail.sort,
      sysDictionaryID: detail.sysDictionaryID,
      createdAt: detail.CreatedAt,
      updatedAt: detail.UpdatedAt,
    }
  }

  // 处理字典选择
  const handleDictionarySelect = (dictionary: DictionaryResponse) => {
    setSelectedDictionaryId(dictionary.ID)
  }

  // 新增字典
  const handleAddDictionary = () => {
    setCurrentDictionary(null)
    setIsDictionaryEdit(false)
    setDictionaryDialogOpen(true)
  }

  // 编辑字典
  const handleEditDictionary = async (dictionary: DictionaryResponse) => {
    try {
      const dictionaryData = await dictionaryService.getDictionary(dictionary.ID)
      setCurrentDictionary(dictionaryData)
      setIsDictionaryEdit(true)
      setDictionaryDialogOpen(true)
    } catch (error) {
      console.error('获取字典详情失败:', error)
      toast.error('获取字典详情失败')
    }
  }

  // 删除字典
  const handleDeleteDictionary = (dictionary: DictionaryResponse) => {
    setDeleteTarget({
      type: 'dictionary',
      id: dictionary.ID,
      name: dictionary.name,
    })
    setDeleteDialogOpen(true)
  }

  // 新增字典详情
  const handleAddDictionaryDetail = () => {
    setCurrentDictionaryDetail(null)
    setIsDetailEdit(false)
    setDetailDialogOpen(true)
  }

  // 编辑字典详情
  const handleEditDictionaryDetail = async (detail: DictionaryDetailResponse) => {
    try {
      const detailData = await dictionaryService.getDictionaryDetail(detail.ID)
      setCurrentDictionaryDetail(detailData)
      setIsDetailEdit(true)
      setDetailDialogOpen(true)
    } catch (error) {
      console.error('获取字典详情失败:', error)
      toast.error('获取字典详情失败')
    }
  }

  // 删除字典详情
  const handleDeleteDictionaryDetail = (detail: DictionaryDetailResponse) => {
    setDeleteTarget({
      type: 'detail',
      id: detail.ID,
      name: detail.label,
    })
    setDeleteDialogOpen(true)
  }

  // 分页变化
  const handleDetailPageChange = (newPage: number) => {
    if (selectedDictionaryId) {
      fetchDictionaryDetailList({
        page: newPage,
        pageSize: detailPageSize,
        sysDictionaryID: selectedDictionaryId,
      })
    }
  }

  // 提交字典表单
  const handleDictionarySubmit = async (
    data: CreateDictionaryRequest | UpdateDictionaryRequest
  ) => {
    try {
      setLoading(true)

      if (isDictionaryEdit && 'ID' in data) {
        await dictionaryService.updateDictionary(data as UpdateDictionaryRequest)
        toast.success('更新字典成功')
      } else {
        await dictionaryService.createDictionary(data as CreateDictionaryRequest)
        toast.success('添加字典成功')
      }

      setDictionaryDialogOpen(false)
      setCurrentDictionary(null)
      fetchDictionaryList()
    } catch (error) {
      console.error('操作失败:', error)
      toast.error(isDictionaryEdit ? '更新字典失败' : '添加字典失败')
    } finally {
      setLoading(false)
    }
  }

  // 提交字典详情表单
  const handleDetailSubmit = async (
    data: CreateDictionaryDetailRequest | UpdateDictionaryDetailRequest
  ) => {
    try {
      setDetailLoading(true)

      if (isDetailEdit && 'ID' in data) {
        await dictionaryService.updateDictionaryDetail(data as UpdateDictionaryDetailRequest)
        toast.success('更新字典项成功')
      } else {
        await dictionaryService.createDictionaryDetail(data as CreateDictionaryDetailRequest)
        toast.success('添加字典项成功')
      }

      setDetailDialogOpen(false)
      setCurrentDictionaryDetail(null)
      // 重新加载当前页数据
      if (selectedDictionaryId) {
        fetchDictionaryDetailList({
          page: detailPage,
          pageSize: detailPageSize,
          sysDictionaryID: selectedDictionaryId,
        })
      }
    } catch (error) {
      console.error('操作失败:', error)
      toast.error(isDetailEdit ? '更新字典项失败' : '添加字典项失败')
    } finally {
      setDetailLoading(false)
    }
  }

  // 确认删除
  const handleConfirmDelete = async () => {
    if (!deleteTarget) return

    try {
      if (deleteTarget.type === 'dictionary') {
        setLoading(true)
        await dictionaryService.deleteDictionary(deleteTarget.id)
        toast.success('删除字典成功')
        fetchDictionaryList()
      } else {
        setDetailLoading(true)
        await dictionaryService.deleteDictionaryDetail(deleteTarget.id)
        toast.success('删除字典项成功')

        // 重新加载当前页数据
        if (selectedDictionaryId) {
          fetchDictionaryDetailList({
            page: detailPage,
            pageSize: detailPageSize,
            sysDictionaryID: selectedDictionaryId,
          })
        }
      }
    } catch (error) {
      console.error('删除失败:', error)
      toast.error('删除失败，请稍后重试')
    } finally {
      setLoading(false)
      setDetailLoading(false)
      setDeleteDialogOpen(false)
      setDeleteTarget(null)
    }
  }

  // 获取统计数据
  const getStats = () => {
    const total = dictionaryList.length
    const activeCount = dictionaryList.filter((dict) => dict.status).length
    const detailCount = dictionaryDetailList.length

    return { total, activeCount, detailCount }
  }

  const stats = getStats()

  return (
    <div className="space-y-6">
      {/* 页面标题 */}
      <PageHeader title="字典管理" description="管理系统字典数据，配置下拉选项和枚举值" />

      {/* 统计卡片 */}
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">字典总数</CardTitle>
            <BookOpen className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.total}</div>
            <p className="text-xs text-muted-foreground">系统字典总数量</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">启用字典</CardTitle>
            <BookOpen className="h-4 w-4 text-green-600" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-green-600">{stats.activeCount}</div>
            <p className="text-xs text-muted-foreground">当前启用的字典</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">字典项数</CardTitle>
            <Hash className="h-4 w-4 text-primary" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-primary">{stats.detailCount}</div>
            <p className="text-xs text-muted-foreground">当前字典的项目数</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">选中字典</CardTitle>
            <BookOpen className="h-4 w-4 text-primary" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-primary">
              {selectedDictionaryId ? '已选择' : '未选择'}
            </div>
            <p className="text-xs text-muted-foreground">当前操作的字典</p>
          </CardContent>
        </Card>
      </div>

      {/* 提示信息 */}
      <Alert>
        <InfoIcon className="h-4 w-4" />
        <AlertDescription>
          获取字典且缓存方法已在前端utils/dictionary 已经封装完成 不必自己书写
          使用方法查看文件内注释
        </AlertDescription>
      </Alert>

      {/* 主要内容区域 */}
      <div className="grid gap-4 grid-cols-1 md:grid-cols-[400px_1fr]">
        {/* 左侧字典列表 */}
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <CardTitle>字典列表</CardTitle>
              <Button onClick={handleAddDictionary} size="sm">
                <Plus className="mr-2 h-4 w-4" />
                新增字典
              </Button>
            </div>
          </CardHeader>
          <CardContent>
            <div className="max-h-[calc(100vh-400px)] overflow-y-auto space-y-2">
              {loading ? (
                <div className="text-center py-8">加载中...</div>
              ) : dictionaryList.length > 0 ? (
                dictionaryList.map((dictionary) => (
                  <div
                    key={dictionary.ID}
                    className={`p-3 rounded-lg border cursor-pointer transition-colors ${
                      selectedDictionaryId === dictionary.ID
                        ? 'bg-primary/10 border-primary'
                        : 'hover:bg-muted'
                    }`}
                    onClick={() => handleDictionarySelect(dictionary)}
                  >
                    <div className="flex items-center justify-between">
                      <div>
                        <div className="font-medium">{dictionary.name}</div>
                        <div className="text-sm text-muted-foreground">{dictionary.type}</div>
                      </div>
                      <div className="flex items-center gap-2">
                        <Badge variant={dictionary.status ? 'default' : 'secondary'}>
                          {dictionary.status ? '启用' : '禁用'}
                        </Badge>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={(e) => {
                            e.stopPropagation()
                            handleEditDictionary(dictionary)
                          }}
                        >
                          <Edit className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={(e) => {
                            e.stopPropagation()
                            handleDeleteDictionary(dictionary)
                          }}
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                  </div>
                ))
              ) : (
                <div className="text-center py-8 text-muted-foreground">暂无字典数据</div>
              )}
            </div>
          </CardContent>
        </Card>

        {/* 右侧字典详情 */}
        <Card>
          <CardHeader>
            <div className="flex items-center justify-between">
              <CardTitle>字典项列表</CardTitle>
              {selectedDictionaryId && (
                <Button onClick={handleAddDictionaryDetail} size="sm">
                  <Plus className="mr-2 h-4 w-4" />
                  新增字典项
                </Button>
              )}
            </div>
          </CardHeader>
          <CardContent>
            {!selectedDictionaryId ? (
              <div className="text-center py-8 text-muted-foreground">请先选择一个字典</div>
            ) : (
              <div className="space-y-4">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>展示值</TableHead>
                      <TableHead>字典值</TableHead>
                      <TableHead>状态</TableHead>
                      <TableHead>排序</TableHead>
                      <TableHead className="text-right">操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {detailLoading ? (
                      <TableRow>
                        <TableCell colSpan={5} className="h-24 text-center">
                          加载中...
                        </TableCell>
                      </TableRow>
                    ) : dictionaryDetailList.length > 0 ? (
                      dictionaryDetailList.map((detail) => (
                        <TableRow key={detail.ID}>
                          <TableCell className="font-medium">{detail.label}</TableCell>
                          <TableCell>{detail.value}</TableCell>
                          <TableCell>
                            <Badge variant={detail.status ? 'default' : 'secondary'}>
                              {detail.status ? '启用' : '禁用'}
                            </Badge>
                          </TableCell>
                          <TableCell>{detail.sort}</TableCell>
                          <TableCell className="text-right">
                            <div className="flex justify-end gap-2">
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => handleEditDictionaryDetail(detail)}
                              >
                                <Edit className="h-4 w-4" />
                              </Button>
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => handleDeleteDictionaryDetail(detail)}
                              >
                                <Trash2 className="h-4 w-4" />
                              </Button>
                            </div>
                          </TableCell>
                        </TableRow>
                      ))
                    ) : (
                      <TableRow>
                        <TableCell colSpan={5} className="h-24 text-center">
                          暂无字典项数据
                        </TableCell>
                      </TableRow>
                    )}
                  </TableBody>
                </Table>

                {/* 分页 */}
                {detailTotal > 0 && (
                  <div className="flex items-center justify-between">
                    <div className="text-sm text-muted-foreground">
                      共 {detailTotal} 条记录，第 {detailPage} 页，每页 {detailPageSize} 条
                    </div>
                    <div className="flex items-center space-x-2">
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleDetailPageChange(detailPage - 1)}
                        disabled={detailPage <= 1}
                      >
                        上一页
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => handleDetailPageChange(detailPage + 1)}
                        disabled={detailPage >= Math.ceil(detailTotal / detailPageSize)}
                      >
                        下一页
                      </Button>
                    </div>
                  </div>
                )}
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* 字典表单对话框 */}
      <Dialog open={dictionaryDialogOpen} onOpenChange={setDictionaryDialogOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{isDictionaryEdit ? '修改字典' : '添加字典'}</DialogTitle>
            <DialogDescription>
              {isDictionaryEdit
                ? '修改字典信息，字典ID创建后不可修改'
                : '创建新的系统字典，请填写完整的字典信息'}
            </DialogDescription>
          </DialogHeader>

          <DictionaryForm
            dictionary={currentDictionary ? convertToNuwaDictionary(currentDictionary) : undefined}
            isLoading={loading}
            isEdit={isDictionaryEdit}
            onSubmit={handleDictionarySubmit}
            onCancel={() => setDictionaryDialogOpen(false)}
          />
        </DialogContent>
      </Dialog>

      {/* 字典详情表单对话框 */}
      <Dialog open={detailDialogOpen} onOpenChange={setDetailDialogOpen}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{isDetailEdit ? '修改字典项' : '添加字典项'}</DialogTitle>
            <DialogDescription>
              {isDetailEdit ? '修改字典项信息' : '为当前字典添加新的字典项'}
            </DialogDescription>
          </DialogHeader>

          <DictionaryDetailForm
            detail={
              currentDictionaryDetail
                ? convertToNuwaDictionaryDetail(currentDictionaryDetail)
                : undefined
            }
            sysDictionaryID={selectedDictionaryId || 0}
            isLoading={detailLoading}
            isEdit={isDetailEdit}
            onSubmit={handleDetailSubmit}
            onCancel={() => setDetailDialogOpen(false)}
          />
        </DialogContent>
      </Dialog>

      {/* 删除确认对话框 */}
      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              {deleteTarget?.type === 'dictionary'
                ? `确定要删除字典 "${deleteTarget.name}" 吗？删除字典会同时删除其下所有字典项，此操作不可撤销。`
                : `确定要删除字典项 "${deleteTarget?.name}" 吗？此操作不可撤销。`}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleConfirmDelete}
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
