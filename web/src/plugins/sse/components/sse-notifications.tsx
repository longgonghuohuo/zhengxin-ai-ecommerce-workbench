import React from 'react'
import { Bell } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import { useSSENotifications } from '../hooks/use-sse'
import { formatDistanceToNow } from 'date-fns'
import { zhCN } from 'date-fns/locale'
import { findSSEMessage } from '../api/sse-message'
import type { SSEMessage, SSENotification } from '../types/sse-message'
import { formatDate } from '@/utils/format'

// HTML 转义：消息内容来自后端富文本入口，直接注入会有 XSS 风险，必须先转义再做链接化
const escapeHtml = (s: string) =>
  s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')

// 只放行站内相对路径（单个 / 开头），拒绝 scheme(javascript: 等)与协议相对 //，防御服务端脏数据
const isSafeInternalLink = (link: string) => /^\/(?!\/)/.test(link)

// 将纯文本内容转换为带链接的HTML（先转义，再换行转<br>、URL转可点击链接）
const formatContentWithLinks = (content: string) => {
  const urlRegex = /(https?:\/\/[^\s<]+)/g
  return escapeHtml(content)
    .replace(/\n/g, '<br>')
    .replace(
      urlRegex,
      '<a href="$1" target="_blank" rel="noopener noreferrer" class="text-primary hover:underline">$1</a>'
    )
}

interface SSENotificationsProps {
  className?: string
}

export function SSENotifications({ className }: SSENotificationsProps) {
  const navigate = useNavigate()
  const { notifications, unreadCount, markNotificationAsRead, clearAllNotifications } =
    useSSENotifications()

  const [selectedMessage, setSelectedMessage] = React.useState<SSEMessage | null>(null)
  const [showMessageDialog, setShowMessageDialog] = React.useState<boolean>(false)
  const handleNotificationClick = async (notification: SSENotification) => {
    if (!notification.read) {
      markNotificationAsRead(parseInt(notification.id))
    }

    // 带跳转链接的通知（如生图/生视频完成）直接进入原任务，不再弹详情框
    if (notification.link && isSafeInternalLink(notification.link)) {
      navigate(notification.link)
      return
    }

    // 获取消息详情并显示弹窗
    try {
      const messageData = await findSSEMessage({ ID: parseInt(notification.id) })
      setSelectedMessage(messageData as unknown as SSEMessage)
      setShowMessageDialog(true)
    } catch (error) {
      console.error('获取消息详情失败:', error)
    }
  }

  const formatTime = (timeString: string) => {
    try {
      const date = new Date(timeString)
      return formatDistanceToNow(date, {
        addSuffix: true,
        locale: zhCN,
      })
    } catch {
      return '刚刚'
    }
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" className={cn('relative', className)}>
          <Bell className="h-4 w-4" />
          {unreadCount > 0 && (
            <Badge
              variant="destructive"
              className="absolute -top-1 -right-1 h-5 w-5 flex items-center justify-center p-0 text-xs"
            >
              {unreadCount > 99 ? '99+' : unreadCount}
            </Badge>
          )}
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent className="w-80" align="end">
        <DropdownMenuLabel className="flex items-center justify-between">
          <span>站内消息</span>
          {notifications.length > 0 && (
            <Button
              variant="ghost"
              size="sm"
              onClick={clearAllNotifications}
              className="h-auto p-1 text-xs"
            >
              清空
            </Button>
          )}
        </DropdownMenuLabel>
        <DropdownMenuSeparator />

        {notifications.length === 0 ? (
          <div className="p-4 text-center text-sm text-muted-foreground">暂无消息</div>
        ) : (
          <ScrollArea className="h-80">
            {notifications.map((notification) => (
              <DropdownMenuItem
                key={notification.id}
                className={cn(
                  'flex flex-col items-start p-3 cursor-pointer border-b border-border/50 last:border-b-0',
                  !notification.read && 'bg-muted/50'
                )}
                onClick={() => handleNotificationClick(notification)}
              >
                <div className="flex items-start justify-between w-full">
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center justify-between">
                      <span
                        className={cn(
                          'font-medium text-sm truncate',
                          !notification.read && 'text-primary'
                        )}
                      >
                        {notification.title}
                      </span>
                      {!notification.read && (
                        <div className="w-2 h-2 bg-primary rounded-full ml-2 flex-shrink-0" />
                      )}
                    </div>
                    {notification.content && (
                      <p className="text-xs text-muted-foreground mt-1 line-clamp-2">
                        {notification.content}
                      </p>
                    )}
                    <div className="flex items-center justify-between mt-2">
                      <span className="text-xs text-muted-foreground">
                        {formatTime(notification.time)}
                      </span>
                      {notification.type && notification.type !== 'info' && (
                        <Badge
                          variant={notification.type === 'error' ? 'destructive' : 'secondary'}
                          className="text-xs px-1 py-0 h-4"
                        >
                          {notification.type}
                        </Badge>
                      )}
                    </div>
                  </div>
                </div>
              </DropdownMenuItem>
            ))}
          </ScrollArea>
        )}

        {notifications.length > 0 && (
          <>
            <DropdownMenuSeparator />
            <div className="p-2">
              <Button
                variant="ghost"
                size="sm"
                className="w-full text-xs"
                onClick={() => {
                  // 跳转到消息列表页面
                  navigate('/sse/messages')
                }}
              >
                查看所有消息
              </Button>
            </div>
          </>
        )}
      </DropdownMenuContent>

      {/* 消息详情弹窗 */}
      <Dialog open={showMessageDialog} onOpenChange={setShowMessageDialog}>
        <DialogContent className="max-w-4xl max-h-[80vh] overflow-hidden">
          <DialogHeader className="pb-4">
            <DialogTitle className="text-xl font-semibold">{selectedMessage?.title}</DialogTitle>
            {selectedMessage && (
              <div className="text-sm text-muted-foreground">
                {formatDate(selectedMessage.UpdatedAt || selectedMessage.CreatedAt)}
              </div>
            )}
          </DialogHeader>
          {selectedMessage && (
            <div className="overflow-y-auto flex-1">
              <div className="prose prose-sm max-w-none dark:prose-invert">
                <div
                  dangerouslySetInnerHTML={{
                    __html: formatContentWithLinks(selectedMessage.content),
                  }}
                />
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </DropdownMenu>
  )
}
