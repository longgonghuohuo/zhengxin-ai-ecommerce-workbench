import React, { useState, useCallback } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  RefreshCw,
  Plus,
  Search,
  Filter,
  ChevronDown,
  ChevronUp,
  Trash2,
  Edit,
  Info,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Card, CardContent } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { PageHeader } from '@/components/ui/page-header'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { NuwaDatePicker } from '@/components/ui/nuwa-date-picker'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Collapsible, CollapsibleContent } from '@/components/ui/collapsible'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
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
import { cn } from '@/lib/utils'
import {
  createSSEMessage,
  deleteSSEMessageByIdsAsAdmin,
  deleteSSEMessageAsAdmin,
  updateSSEMessage,
  findSSEMessage,
  getSSEMessageListAll,
} from '../api/sse-message'
import type {
  SSEMessage,
  SSEMessageSearch,
  CreateSSEMessageRequest,
  UpdateSSEMessageRequest,
  MessageType,
  UserOption,
} from '../types/sse-message'
import { MESSAGE_TYPE_OPTIONS } from '../types/sse-message'

// 富文本编辑器组件 - 根据项目实际组件调整
const RichTextEditor: React.FC<{
  value?: string
  onChange?: (value: string) => void
  height?: string
}> = ({ value, onChange, height = '300px' }) => {
  return (
    <Input
      value={value}
      onChange={(e) => onChange?.(e.target.value)}
      placeholder="请输入消息内容"
      className="min-h-[300px] resize-y"
      style={{ height }}
    />
  )
}

// 富文本显示组件
const RichTextView: React.FC<{ value?: string }> = ({ value }) => {
  return (
    <div
      className="prose prose-sm max-w-none dark:prose-invert"
      dangerouslySetInnerHTML={{ __html: value || '' }}
    />
  )
}

interface SSEMessageManagementProps {
  className?: string
}

export const SSEMessageManagement: React.FC<SSEMessageManagementProps> = ({ className }) => {
  const queryClient = useQueryClient()

  // 状态管理
  const [searchForm, setSearchForm] = useState<Partial<SSEMessageSearch>>({
    page: 1,
    pageSize: 10,
    title: '',
    isRead: null,
    startCreatedAt: '',
    endCreatedAt: '',
    sort: '',
    order: '',
  })

  const [showSearchFilters, setShowSearchFilters] = useState(false)
  const [selectedMessages, setSelectedMessages] = useState<SSEMessage[]>([])

  // Modal states
  const [editSheetOpen, setEditSheetOpen] = useState<boolean>(false)
  const [detailSheetOpen, setDetailSheetOpen] = useState<boolean>(false)
  const [type, setType] = useState<'create' | 'update'>('create')
  const [showDeleteDialog, setShowDeleteDialog] = useState<boolean>(false)

  // Form data
  const [formData, setFormData] = useState<CreateSSEMessageRequest | UpdateSSEMessageRequest>({
    title: '',
    content: '',
    type: 'primary',
    recipientId: undefined,
  })
  const [detailData, setDetailData] = useState<SSEMessage>({} as SSEMessage)

  // User list
  const [userList, setUserList] = useState<UserOption[]>([])

  // 获取消息列表
  const {
    data: messagesData,
    isLoading: messagesLoading,
    error: messagesError,
  } = useQuery({
    queryKey: ['sse', 'messages', searchForm],
    queryFn: async () => {
      try {
        const params = {
          page: searchForm.page || 1,
          pageSize: searchForm.pageSize || 10,
          ...(searchForm.title && { title: searchForm.title }),
          ...(searchForm.isRead !== null && { isRead: searchForm.isRead }),
          ...(searchForm.startCreatedAt && { startCreatedAt: searchForm.startCreatedAt }),
          ...(searchForm.endCreatedAt && { endCreatedAt: searchForm.endCreatedAt }),
          ...(searchForm.sort && { sort: searchForm.sort }),
          ...(searchForm.order && { order: searchForm.order }),
        }
        const result = await getSSEMessageListAll(params)
        return result || { list: [], total: 0, page: 1, pageSize: 10 }
      } catch (error) {
        console.error('获取消息列表失败:', error)
        return { list: [], total: 0, page: 1, pageSize: 10 }
      }
    },
  })

  // 从 API 响应中提取数据
  const messages = messagesData?.list || []
  const total = messagesData?.total || 0

  // 获取用户列表
  const findUserList = async () => {
    try {
      const { getUserList } = await import('@/features/user/api/user-manage')
      const res = await getUserList({ page: 1, pageSize: 999 })

      if (res && res.list) {
        const userOptions = res.list.map((user) => ({
          label: `${user.nickName || user.userName} (${user.userName})`,
          value: user.ID,
        }))
        setUserList(userOptions)
      }
    } catch (error) {
      console.error('获取用户列表失败:', error)
    }
  }

  // 创建消息
  const createMutation = useMutation({
    mutationFn: createSSEMessage,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['sse', 'messages'] })
      toast.success('创建消息成功')
      setEditSheetOpen(false)
      resetFormData()
    },
    onError: (error) => {
      console.error('创建消息失败:', error)
      toast.error('创建消息失败')
    },
  })

  // 更新消息
  const updateMutation = useMutation({
    mutationFn: updateSSEMessage,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['sse', 'messages'] })
      toast.success('更新消息成功')
      setEditSheetOpen(false)
      resetFormData()
    },
    onError: (error) => {
      console.error('更新消息失败:', error)
      toast.error('更新消息失败')
    },
  })

  // 删除消息
  const deleteMutation = useMutation({
    mutationFn: deleteSSEMessageAsAdmin,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['sse', 'messages'] })
      toast.success('删除消息成功')
    },
    onError: (error) => {
      console.error('删除消息失败:', error)
      toast.error('删除消息失败')
    },
  })

  // 批量删除消息
  const batchDeleteMutation = useMutation({
    mutationFn: (ids: number[]) => deleteSSEMessageByIdsAsAdmin({ IDs: ids }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['sse', 'messages'] })
      toast.success('批量删除消息成功')
      setSelectedMessages([])
    },
    onError: (error) => {
      console.error('批量删除消息失败:', error)
      toast.error('批量删除消息失败')
    },
  })

  // 处理搜索
  const handleSearch = useCallback(() => {
    setSearchForm((prev) => ({ ...prev, page: 1 }))
    queryClient.invalidateQueries({ queryKey: ['sse', 'messages'] })
  }, [queryClient])

  // 处理实时搜索
  const handleRealTimeSearch = useCallback(
    (changes: Partial<SSEMessageSearch>) => {
      setSearchForm((prev) => ({ ...prev, ...changes, page: 1 }))
      const timeoutId = setTimeout(() => {
        queryClient.invalidateQueries({ queryKey: ['sse', 'messages'] })
      }, 300)
      return () => clearTimeout(timeoutId)
    },
    [queryClient]
  )

  // 处理重置搜索
  const handleResetSearch = useCallback(() => {
    setSearchForm({
      page: 1,
      pageSize: 10,
      title: '',
      isRead: null,
      startCreatedAt: '',
      endCreatedAt: '',
      sort: '',
      order: '',
    })
  }, [])

  // 处理分页变化
  const handlePageChange = (page: number) => {
    setSearchForm((prev) => ({ ...prev, page }))
  }

  // 处理页面大小变化
  const handlePageSizeChange = (pageSize: number) => {
    setSearchForm((prev) => ({ ...prev, pageSize, page: 1 }))
  }

  // 重置表单数据
  const resetFormData = () => {
    setFormData({
      title: '',
      content: '',
      type: 'primary',
      recipientId: undefined,
    })
  }

  // 处理消息选择
  const handleMessageSelect = (message: SSEMessage, checked: boolean) => {
    if (checked) {
      setSelectedMessages((prev) => [...prev, message])
    } else {
      setSelectedMessages((prev) => prev.filter((m) => m.ID !== message.ID))
    }
  }

  // 全选/取消全选
  const handleSelectAll = (checked: boolean) => {
    if (checked) {
      setSelectedMessages([...messages])
    } else {
      setSelectedMessages([])
    }
  }

  // 删除消息
  const handleDeleteMessage = (message: SSEMessage) => {
    deleteMutation.mutate({ ID: message.ID! })
  }

  // 批量删除
  const handleDeleteSelected = () => {
    const ids = selectedMessages.map((item) => item.ID!).filter((id) => id !== undefined)
    batchDeleteMutation.mutate(ids)
    setShowDeleteDialog(false)
  }

  // 打开新增对话框
  const handleOpenCreateDialog = () => {
    setType('create')
    resetFormData()
    setEditSheetOpen(true)
    findUserList()
  }

  // 更新消息
  const handleUpdateMessage = async (message: SSEMessage) => {
    try {
      const response = await findSSEMessage({ ID: message.ID! })
      setType('update')
      setFormData({
        ID: response.ID ?? message.ID!,
        title: response.title,
        content: response.content,
        type: response.type,
        recipientId: response.recipientId,
      })
      setEditSheetOpen(true)
      findUserList()
    } catch (error) {
      console.error('获取消息详情失败:', error)
      toast.error('获取消息详情失败')
    }
  }

  // 查看消息详情
  const handleViewDetail = async (message: SSEMessage) => {
    try {
      const response = await findSSEMessage({ ID: message.ID! })
      setDetailData(response)
      setDetailSheetOpen(true)
    } catch (error) {
      console.error('获取消息详情失败:', error)
      toast.error('获取消息详情失败')
    }
  }

  // 保存消息
  const handleSaveMessage = () => {
    if (!formData.title.trim()) {
      toast.error('请输入消息标题')
      return
    }

    if (!formData.content.trim()) {
      toast.error('请输入消息内容')
      return
    }

    if (type === 'create') {
      createMutation.mutate(formData as CreateSSEMessageRequest)
    } else {
      updateMutation.mutate(formData as UpdateSSEMessageRequest)
    }
  }

  // 错误处理
  if (messagesError) {
    return <div className="p-4 text-center text-red-600">加载消息数据失败，请刷新页面重试</div>
  }

  return (
    <div className={`space-y-6 ${className || ''}`}>
      {/* 页面标题和操作 */}
      <PageHeader
        title="站内消息管理"
        description="管理系统内部消息，包括消息创建、编辑、删除等功能"
      >
        <Button
          variant="outline"
          onClick={() => queryClient.invalidateQueries({ queryKey: ['sse', 'messages'] })}
        >
          <RefreshCw className="mr-2 h-4 w-4" />
          刷新
        </Button>
        <Button onClick={handleOpenCreateDialog}>
          <Plus className="mr-2 h-4 w-4" />
          新增消息
        </Button>
      </PageHeader>

      <Card>
        <CardContent className="pt-6">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-lg font-medium">站内消息</h3>
            <Button variant="outline" onClick={() => setShowSearchFilters(!showSearchFilters)}>
              <Filter className="mr-2 h-4 w-4" />
              搜索筛选
              {showSearchFilters ? (
                <ChevronUp className="ml-2 h-4 w-4" />
              ) : (
                <ChevronDown className="ml-2 h-4 w-4" />
              )}
            </Button>
          </div>

          {/* 可折叠的搜索筛选面板 */}
          <Collapsible open={showSearchFilters} onOpenChange={setShowSearchFilters}>
            <CollapsibleContent className="space-y-4 mb-6">
              <div className="p-4 border rounded-lg bg-muted/50">
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
                  {/* 开始日期 */}
                  <div className="space-y-2">
                    <Label>开始日期</Label>
                    <NuwaDatePicker
                      value={
                        searchForm.startCreatedAt ? new Date(searchForm.startCreatedAt) : undefined
                      }
                      onChange={(date) =>
                        setSearchForm((prev) => ({
                          ...prev,
                          startCreatedAt: date ? date.toISOString() : '',
                        }))
                      }
                      placeholder="选择开始日期"
                      showTime={true}
                    />
                  </div>

                  {/* 结束日期 */}
                  <div className="space-y-2">
                    <Label>结束日期</Label>
                    <NuwaDatePicker
                      value={
                        searchForm.endCreatedAt ? new Date(searchForm.endCreatedAt) : undefined
                      }
                      onChange={(date) =>
                        setSearchForm((prev) => ({
                          ...prev,
                          endCreatedAt: date ? date.toISOString() : '',
                        }))
                      }
                      placeholder="选择结束日期"
                      showTime={true}
                    />
                  </div>

                  {/* 消息标题 */}
                  <div className="space-y-2">
                    <Label>消息标题</Label>
                    <div className="relative">
                      <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground h-4 w-4" />
                      <Input
                        placeholder="搜索消息标题..."
                        className="pl-10"
                        value={searchForm.title || ''}
                        onChange={(e) => handleRealTimeSearch({ title: e.target.value })}
                        onKeyDown={(e) => e.key === 'Enter' && handleSearch()}
                      />
                    </div>
                  </div>

                  {/* 阅读状态 */}
                  <div className="space-y-2">
                    <Label>阅读状态</Label>
                    <Select
                      value={
                        searchForm.isRead === null ? 'all' : (searchForm.isRead ?? false).toString()
                      }
                      onValueChange={(value) =>
                        setSearchForm((prev) => ({
                          ...prev,
                          isRead: value === 'all' ? null : value === 'true',
                        }))
                      }
                    >
                      <SelectTrigger>
                        <SelectValue placeholder="选择阅读状态" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="all">全部状态</SelectItem>
                        <SelectItem value="false">未读</SelectItem>
                        <SelectItem value="true">已读</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>

                <div className="flex gap-2 mt-6">
                  <Button onClick={handleSearch}>
                    <Search className="mr-2 h-4 w-4" />
                    查询
                  </Button>
                  <Button variant="outline" onClick={handleResetSearch}>
                    <RefreshCw className="mr-2 h-4 w-4" />
                    重置筛选
                  </Button>
                  {selectedMessages.length > 0 && (
                    <Button
                      variant="destructive"
                      onClick={() => setShowDeleteDialog(true)}
                      disabled={batchDeleteMutation.isPending}
                    >
                      <Trash2 className="mr-2 h-4 w-4" />
                      删除选中 ({selectedMessages.length})
                    </Button>
                  )}
                </div>
              </div>
            </CollapsibleContent>
          </Collapsible>

          {/* 消息表格 */}
          <div className="border rounded-lg">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-12">
                    <Checkbox
                      checked={messages.length > 0 && selectedMessages.length === messages.length}
                      onCheckedChange={handleSelectAll}
                    />
                  </TableHead>
                  <TableHead>标题</TableHead>
                  <TableHead>类型</TableHead>
                  <TableHead>接收人</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead>创建时间</TableHead>
                  <TableHead className="w-32">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {messagesLoading ? (
                  <TableRow>
                    <TableCell colSpan={7} className="text-center py-8">
                      <div className="flex items-center justify-center">
                        <RefreshCw className="mr-2 h-4 w-4 animate-spin" />
                        加载中...
                      </div>
                    </TableCell>
                  </TableRow>
                ) : messages.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={7} className="text-center py-8 text-muted-foreground">
                      暂无消息数据
                    </TableCell>
                  </TableRow>
                ) : (
                  messages.map((message) => (
                    <TableRow key={message.ID}>
                      <TableCell>
                        <Checkbox
                          checked={selectedMessages.some((m) => m.ID === message.ID)}
                          onCheckedChange={(checked) => handleMessageSelect(message, !!checked)}
                        />
                      </TableCell>
                      <TableCell className="font-medium">{message.title}</TableCell>
                      <TableCell>
                        <span
                          className={cn(
                            'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                            message.type === 'primary' && 'bg-primary/10 text-primary',
                            message.type === 'success' && 'bg-green-100 text-green-800',
                            message.type === 'warning' && 'bg-yellow-100 text-yellow-800',
                            message.type === 'error' && 'bg-red-100 text-red-800',
                            message.type === 'info' && 'bg-secondary text-foreground'
                          )}
                        >
                          {MESSAGE_TYPE_OPTIONS.find((opt) => opt.value === message.type)?.label ||
                            message.type}
                        </span>
                      </TableCell>
                      <TableCell>
                        {message.Receiver?.nickName || message.Receiver?.username || '全员'}
                      </TableCell>
                      <TableCell>
                        <span
                          className={cn(
                            'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                            message.isRead
                              ? 'bg-green-100 text-green-800'
                              : 'bg-red-100 text-red-800'
                          )}
                        >
                          {message.isRead ? '已读' : '未读'}
                        </span>
                      </TableCell>
                      <TableCell>
                        {message.CreatedAt
                          ? new Date(message.CreatedAt).toLocaleString('zh-CN')
                          : '-'}
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleViewDetail(message)}
                          >
                            <Info className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleUpdateMessage(message)}
                          >
                            <Edit className="h-4 w-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleDeleteMessage(message)}
                            disabled={deleteMutation.isPending}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          {/* 分页 */}
          {total > 0 && (
            <CustomPagination
              current={searchForm.page || 1}
              pageSize={searchForm.pageSize || 10}
              total={total}
              onChange={(page: number, pageSize: number) => {
                handlePageChange(page)
                if (pageSize !== searchForm.pageSize) {
                  handlePageSizeChange(pageSize)
                }
              }}
            />
          )}
        </CardContent>
      </Card>

      {/* 编辑/新增 Sheet */}
      <Sheet open={editSheetOpen} onOpenChange={setEditSheetOpen}>
        <SheetContent className="sm:max-w-2xl">
          <SheetHeader>
            <SheetTitle>{type === 'create' ? '新增消息' : '编辑消息'}</SheetTitle>
            <SheetDescription>
              {type === 'create' ? '创建一条新的站内消息' : '修改消息信息'}
            </SheetDescription>
          </SheetHeader>

          <div className="space-y-6 py-6">
            {/* 消息标题 */}
            <div className="space-y-2">
              <Label htmlFor="title">消息标题 *</Label>
              <Input
                id="title"
                placeholder="请输入消息标题"
                value={formData.title}
                onChange={(e) => setFormData((prev) => ({ ...prev, title: e.target.value }))}
              />
            </div>

            {/* 消息类型 */}
            <div className="space-y-2">
              <Label>消息类型</Label>
              <Select
                value={formData.type}
                onValueChange={(value) =>
                  setFormData((prev) => ({ ...prev, type: value as MessageType }))
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder="选择消息类型" />
                </SelectTrigger>
                <SelectContent>
                  {MESSAGE_TYPE_OPTIONS.map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      {option.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {/* 接收人 */}
            <div className="space-y-2">
              <Label>接收人</Label>
              <Select
                value={formData.recipientId?.toString() || 'all'}
                onValueChange={(value) =>
                  setFormData((prev) => ({
                    ...prev,
                    recipientId: value === 'all' ? undefined : parseInt(value),
                  }))
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder="选择接收人（留空则全员接收）" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">全员接收</SelectItem>
                  {userList.map((user) => (
                    <SelectItem key={user.value} value={user.value.toString()}>
                      {user.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {/* 消息内容 */}
            <div className="space-y-2">
              <Label htmlFor="content">消息内容 *</Label>
              <RichTextEditor
                value={formData.content}
                onChange={(value) => setFormData((prev) => ({ ...prev, content: value }))}
                height="300px"
              />
            </div>
          </div>

          <SheetFooter>
            <Button variant="outline" onClick={() => setEditSheetOpen(false)}>
              取消
            </Button>
            <Button
              onClick={handleSaveMessage}
              disabled={createMutation.isPending || updateMutation.isPending}
            >
              {createMutation.isPending || updateMutation.isPending ? '保存中...' : '保存'}
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>

      {/* 详情 Sheet */}
      <Sheet open={detailSheetOpen} onOpenChange={setDetailSheetOpen}>
        <SheetContent className="sm:max-w-2xl">
          <SheetHeader>
            <SheetTitle>消息详情</SheetTitle>
            <SheetDescription>查看消息详细信息</SheetDescription>
          </SheetHeader>

          <div className="space-y-6 py-6">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <Label className="text-sm font-medium text-muted-foreground">消息标题</Label>
                <p className="mt-1">{detailData.title}</p>
              </div>
              <div>
                <Label className="text-sm font-medium text-muted-foreground">消息类型</Label>
                <p className="mt-1">
                  <span
                    className={cn(
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                      detailData.type === 'primary' && 'bg-primary/10 text-primary',
                      detailData.type === 'success' && 'bg-green-100 text-green-800',
                      detailData.type === 'warning' && 'bg-yellow-100 text-yellow-800',
                      detailData.type === 'error' && 'bg-red-100 text-red-800',
                      detailData.type === 'info' && 'bg-secondary text-foreground'
                    )}
                  >
                    {MESSAGE_TYPE_OPTIONS.find((opt) => opt.value === detailData.type)?.label ||
                      detailData.type}
                  </span>
                </p>
              </div>
              <div>
                <Label className="text-sm font-medium text-muted-foreground">接收人</Label>
                <p className="mt-1">
                  {detailData.Receiver?.nickName || detailData.Receiver?.username || '全员'}
                </p>
              </div>
              <div>
                <Label className="text-sm font-medium text-muted-foreground">状态</Label>
                <p className="mt-1">
                  <span
                    className={cn(
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                      detailData.isRead ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'
                    )}
                  >
                    {detailData.isRead ? '已读' : '未读'}
                  </span>
                </p>
              </div>
              <div>
                <Label className="text-sm font-medium text-muted-foreground">创建时间</Label>
                <p className="mt-1">
                  {detailData.CreatedAt
                    ? new Date(detailData.CreatedAt).toLocaleString('zh-CN')
                    : '-'}
                </p>
              </div>
              <div>
                <Label className="text-sm font-medium text-muted-foreground">更新时间</Label>
                <p className="mt-1">
                  {detailData.UpdatedAt
                    ? new Date(detailData.UpdatedAt).toLocaleString('zh-CN')
                    : '-'}
                </p>
              </div>
            </div>

            <div>
              <Label className="text-sm font-medium text-muted-foreground">消息内容</Label>
              <div className="mt-2 p-4 border rounded-lg bg-muted/50">
                <RichTextView value={detailData.content} />
              </div>
            </div>
          </div>
        </SheetContent>
      </Sheet>

      {/* 批量删除确认对话框 */}
      <AlertDialog open={showDeleteDialog} onOpenChange={setShowDeleteDialog}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>确认删除</AlertDialogTitle>
            <AlertDialogDescription>
              您确定要删除选中的 {selectedMessages.length} 条消息吗？此操作不可撤销。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleDeleteSelected}
              disabled={batchDeleteMutation.isPending}
            >
              {batchDeleteMutation.isPending ? '删除中...' : '确认删除'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

export default SSEMessageManagement
