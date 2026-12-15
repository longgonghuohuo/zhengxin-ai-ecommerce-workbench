import React, { useState, useEffect, useCallback } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Card, CardContent } from '@/components/ui/card'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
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
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { useToast } from '@/hooks/use-toast'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Trash2, Check, Search, X, RefreshCw, ChevronDown, ChevronUp } from 'lucide-react'
import { PageHeader } from '@/components/ui/page-header'
import { CustomPagination } from '@/components/ui/custom-pagination'
import { Collapsible, CollapsibleContent } from '@/components/ui/collapsible'
import { Label } from '@/components/ui/label'
import { deleteSSEMessageByIds, getSSEMessageList, markAsRead } from '../api/sse-message'
import type { SSEMessage, SSEMessageSearch } from '../types/sse-message'
import { formatDate } from '@/utils/format'
import { useSSEStore } from '../store/sse-store'

interface MessageListProps {
  className?: string
}

export const MessageList: React.FC<MessageListProps> = ({ className }) => {
  const { toast } = useToast()

  // State
  const [filterType, setFilterType] = useState<'all' | 'isRead' | 'unread'>('all')
  const [searchTitle, setSearchTitle] = useState<string>('')
  const [activeTab, setActiveTab] = useState<string>('all')
  const [page, setPage] = useState<number>(1)
  const [pageSize, setPageSize] = useState<number>(10)
  const [tableData, setTableData] = useState<SSEMessage[]>([])
  const [total, setTotal] = useState<number>(0)
  const [loading, setLoading] = useState<boolean>(false)
  const [selectedMessages, setSelectedMessages] = useState<SSEMessage[]>([])
  const [showDeleteDialog, setShowDeleteDialog] = useState<boolean>(false)
  const unreadCounts = {
    all: 0,
    activity: 0,
  }
  const [selectedMessageForDetail, setSelectedMessageForDetail] = useState<SSEMessage | null>(null)
  const [showMessageDialog, setShowMessageDialog] = useState<boolean>(false)
  const [showSearchFilters, setShowSearchFilters] = useState<boolean>(false)

  const addSSEEventListener = useSSEStore((state) => state.addEventListener)

  // 获取表格数据
  const fetchTableData = useCallback(async () => {
    setLoading(true)
    try {
      const params: Partial<SSEMessageSearch> = {
        page,
        pageSize,
        isRead: filterType === 'all' ? null : filterType === 'isRead',
        title: searchTitle || undefined,
        type: activeTab === 'all' ? null : (activeTab as SSEMessageSearch['type']),
      }

      const response = await getSSEMessageList(params)

      setTableData(response.list || [])
      setTotal(response.total || 0)
      setPage(response.page || 1)
      setPageSize(response.pageSize || 10)
    } catch (error) {
      console.error('获取消息列表失败:', error)
      toast({
        title: '错误',
        description: '获取消息列表失败',
        variant: 'destructive',
      })
    } finally {
      setLoading(false)
    }
  }, [page, pageSize, filterType, searchTitle, activeTab, toast])

  // 订阅全局SSE通知，避免页面重复建连
  useEffect(() => {
    const unsubscribe = addSSEEventListener('notification', (data) => {
      const detail =
        typeof data === 'object' && data !== null
          ? (data as { message?: string; title?: string })
          : undefined
      toast({
        title: '新消息提醒',
        description: detail?.message || detail?.title || '收到新消息',
      })
      fetchTableData()
    })

    return unsubscribe
  }, [addSSEEventListener, fetchTableData, toast])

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
      setSelectedMessages([...tableData])
    } else {
      setSelectedMessages([])
    }
  }

  // 标记已读
  const handleMarkAsRead = async () => {
    if (selectedMessages.length === 0) {
      toast({
        title: '提示',
        description: '请选择要标记的消息',
        variant: 'destructive',
      })
      return
    }

    try {
      for (const message of selectedMessages) {
        if (!message.isRead) {
          await markAsRead({ ID: message.ID!, isRead: true })
        }
      }

      setSelectedMessages([])
      toast({
        title: '成功',
        description: '标记已读成功',
      })
      fetchTableData()
    } catch (error) {
      console.error('标记已读失败:', error)
      toast({
        title: '错误',
        description: '标记已读失败',
        variant: 'destructive',
      })
    }
  }

  // 删除选中消息
  const handleDeleteSelected = async () => {
    try {
      const ids = selectedMessages.map((message) => message.ID!).filter((id) => id !== undefined)
      await deleteSSEMessageByIds({ IDs: ids })

      setSelectedMessages([])
      setShowDeleteDialog(false)
      toast({
        title: '成功',
        description: '删除成功',
      })

      // 如果当前页没有数据了，回到上一页
      if (tableData.length === ids.length && page > 1) {
        setPage(page - 1)
      } else {
        fetchTableData()
      }
    } catch (error) {
      console.error('删除失败:', error)
      toast({
        title: '错误',
        description: '删除失败',
        variant: 'destructive',
      })
    }
  }

  // 读取消息
  const handleReadMessage = async (message: SSEMessage) => {
    try {
      // 标记为已读
      if (!message.isRead) {
        await markAsRead({ ID: message.ID!, isRead: true })
        fetchTableData() // 重新加载数据以更新UI
      }

      // 显示消息详情弹窗
      setSelectedMessageForDetail(message)
      setShowMessageDialog(true)
    } catch (error) {
      console.error('处理消息失败:', error)
      toast({
        title: '错误',
        description: '处理消息失败',
        variant: 'destructive',
      })
    }
  }

  const handlePageChange = (newPage: number) => {
    setPage(newPage)
  }

  const handlePageSizeChange = (newPageSize: number) => {
    setPageSize(newPageSize)
    setPage(1)
  }

  // 搜索条件变化时重置页面
  useEffect(() => {
    setPage(1)
  }, [filterType, activeTab, searchTitle])

  // 页面或页面大小变化时获取数据
  useEffect(() => {
    fetchTableData()
  }, [fetchTableData])

  return (
    <div className={`space-y-6 ${className || ''}`}>
      {/* 页面标题和操作 */}
      <PageHeader title="站内消息" description="管理站内消息，包括查看、标记已读、删除等功能">
        <Button variant="outline" onClick={fetchTableData}>
          <RefreshCw className="mr-2 h-4 w-4" />
          刷新
        </Button>
      </PageHeader>

      <Card>
        <CardContent className="pt-6">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-lg font-medium">站内消息</h3>
            <Button variant="outline" onClick={() => setShowSearchFilters(!showSearchFilters)}>
              <Search className="mr-2 h-4 w-4" />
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
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                  {/* 消息状态 */}
                  <div className="space-y-2">
                    <Label>消息状态</Label>
                    <Select
                      value={filterType}
                      onValueChange={(value: 'all' | 'isRead' | 'unread') => setFilterType(value)}
                    >
                      <SelectTrigger>
                        <SelectValue placeholder="全部消息" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="all">全部消息</SelectItem>
                        <SelectItem value="isRead">已读消息</SelectItem>
                        <SelectItem value="unread">未读消息</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>

                  {/* 标题搜索 */}
                  <div className="space-y-2">
                    <Label>标题搜索</Label>
                    <div className="relative">
                      <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground h-4 w-4" />
                      <Input
                        placeholder="请输入标题名称"
                        className="pl-10"
                        value={searchTitle}
                        onChange={(e) => setSearchTitle(e.target.value)}
                      />
                      {searchTitle && (
                        <Button
                          variant="ghost"
                          size="sm"
                          className="absolute right-1 top-1 h-8 w-8 p-0"
                          onClick={() => setSearchTitle('')}
                        >
                          <X className="h-4 w-4" />
                        </Button>
                      )}
                    </div>
                  </div>

                  {/* 消息类型 */}
                  <div className="space-y-2">
                    <Label>消息类型</Label>
                    <Select value={activeTab} onValueChange={setActiveTab}>
                      <SelectTrigger>
                        <SelectValue placeholder="全部类型" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="all">
                          全部类型
                          {unreadCounts.all > 0 && (
                            <Badge variant="destructive" className="ml-2">
                              {unreadCounts.all}
                            </Badge>
                          )}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              </div>
            </CollapsibleContent>
          </Collapsible>

          {/* 操作按钮 */}
          <div className="flex items-center space-x-2 mb-4">
            <AlertDialog open={showDeleteDialog} onOpenChange={setShowDeleteDialog}>
              <AlertDialogTrigger asChild>
                <Button variant="destructive" disabled={selectedMessages.length === 0}>
                  <Trash2 className="w-4 h-4 mr-2" />
                  删除
                </Button>
              </AlertDialogTrigger>
              <AlertDialogContent>
                <AlertDialogHeader>
                  <AlertDialogTitle>确认删除</AlertDialogTitle>
                  <AlertDialogDescription>
                    确定要删除选中的 {selectedMessages.length} 条消息吗？此操作无法撤销。
                  </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>取消</AlertDialogCancel>
                  <AlertDialogAction onClick={handleDeleteSelected}>删除</AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>

            <Button
              variant="outline"
              disabled={selectedMessages.length === 0}
              onClick={handleMarkAsRead}
            >
              <Check className="w-4 h-4 mr-2" />
              标记已读
            </Button>
          </div>

          {/* 表格 */}
          <div className="border rounded-lg overflow-hidden">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-12">
                    <Checkbox
                      checked={selectedMessages.length === tableData.length && tableData.length > 0}
                      onCheckedChange={handleSelectAll}
                    />
                  </TableHead>
                  <TableHead>标题</TableHead>
                  <TableHead className="w-[200px] text-right">时间</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {loading ? (
                  <TableRow>
                    <TableCell colSpan={3} className="text-center py-8">
                      加载中...
                    </TableCell>
                  </TableRow>
                ) : tableData.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={3} className="text-center py-8 text-muted-foreground">
                      暂无消息
                    </TableCell>
                  </TableRow>
                ) : (
                  tableData.map((message) => (
                    <TableRow key={message.ID}>
                      <TableCell>
                        <Checkbox
                          checked={selectedMessages.some((m) => m.ID === message.ID)}
                          onCheckedChange={(checked) =>
                            handleMessageSelect(message, checked as boolean)
                          }
                        />
                      </TableCell>
                      <TableCell>
                        <button
                          className={`text-left hover:underline ${
                            !message.isRead ? 'font-bold text-foreground' : 'text-muted-foreground'
                          }`}
                          onClick={() => handleReadMessage(message)}
                        >
                          {message.title}
                        </button>
                      </TableCell>
                      <TableCell className="text-right text-muted-foreground">
                        {formatDate(message.UpdatedAt || message.CreatedAt)}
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
              current={page}
              pageSize={pageSize}
              total={total}
              onChange={(newPage: number, newPageSize: number) => {
                handlePageChange(newPage)
                if (newPageSize !== pageSize) {
                  handlePageSizeChange(newPageSize)
                }
              }}
            />
          )}
        </CardContent>
      </Card>

      {/* 消息详情弹窗 */}
      <Dialog open={showMessageDialog} onOpenChange={setShowMessageDialog}>
        <DialogContent className="max-w-4xl max-h-[80vh] overflow-hidden">
          <DialogHeader className="pb-4">
            <DialogTitle className="text-xl font-semibold">
              {selectedMessageForDetail?.title}
            </DialogTitle>
            {selectedMessageForDetail && (
              <div className="text-sm text-muted-foreground">
                {formatDate(
                  selectedMessageForDetail.UpdatedAt || selectedMessageForDetail.CreatedAt
                )}
              </div>
            )}
          </DialogHeader>
          {selectedMessageForDetail && (
            <div className="overflow-y-auto flex-1">
              <div className="prose prose-sm max-w-none dark:prose-invert">
                <div dangerouslySetInnerHTML={{ __html: selectedMessageForDetail.content }} />
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}

export default MessageList
