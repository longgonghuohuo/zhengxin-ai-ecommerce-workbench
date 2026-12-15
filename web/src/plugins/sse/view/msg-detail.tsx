import React, { useState, useEffect, useCallback } from 'react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/hooks/use-toast'
import { useParams } from 'react-router-dom'
import { findSSEMessage } from '../api/sse-message'
import type { SSEMessage } from '../types/sse-message'
import { formatDate } from '@/utils/format'

// 富文本显示组件 - 支持链接新窗口打开
const RichTextView: React.FC<{ content: string }> = ({ content }) => {
  // 将文本内容转换为带链接的HTML
  const formatContentWithLinks = (text: string) => {
    const urlRegex = /(https?:\/\/[^\s]+)/g
    return text
      .replace(/\n/g, '<br>')
      .replace(
        urlRegex,
        '<a href="$1" target="_blank" rel="noopener noreferrer" class="text-primary hover:underline">$1</a>'
      )
  }

  return (
    <div
      className="prose prose-sm max-w-none dark:prose-invert"
      dangerouslySetInnerHTML={{ __html: formatContentWithLinks(content) }}
    />
  )
}

interface MessageDetailProps {
  className?: string
}

export const MessageDetail: React.FC<MessageDetailProps> = ({ className }) => {
  const { id } = useParams<{ id: string }>()
  const { toast } = useToast()
  const [messageData, setMessageData] = useState<SSEMessage | null>(null)
  const [loading, setLoading] = useState<boolean>(false)

  // 获取消息详情
  const getMessageDetail = useCallback(async () => {
    if (!id) {
      toast({
        title: '错误',
        description: '消息ID不存在',
        variant: 'destructive',
      })
      return
    }

    setLoading(true)
    try {
      const response = await findSSEMessage({ ID: parseInt(id) })
      console.log('获取到的消息数据:', response)
      setMessageData(response as unknown as SSEMessage)
    } catch (error) {
      console.error('获取消息详情失败:', error)
      toast({
        title: '错误',
        description: '获取消息详情失败',
        variant: 'destructive',
      })
    } finally {
      setLoading(false)
    }
  }, [id, toast])

  useEffect(() => {
    getMessageDetail()
  }, [getMessageDetail])

  if (loading) {
    return (
      <div className={`min-h-screen bg-secondary p-4 sm:p-6 lg:p-8 ${className || ''}`}>
        <Card className="max-w-4xl mx-auto">
          <CardHeader className="text-center border-b">
            <Skeleton className="h-8 w-3/4 mx-auto" />
            <Skeleton className="h-4 w-1/4 mx-auto mt-2" />
          </CardHeader>
          <CardContent className="p-6">
            <div className="space-y-4">
              <Skeleton className="h-4 w-full" />
              <Skeleton className="h-4 w-full" />
              <Skeleton className="h-4 w-3/4" />
              <Skeleton className="h-32 w-full" />
            </div>
          </CardContent>
        </Card>
      </div>
    )
  }

  if (!messageData?.title) {
    return (
      <div
        className={`min-h-screen bg-secondary flex items-center justify-center p-4 ${className || ''}`}
      >
        <Card className="w-full max-w-md">
          <CardContent className="pt-6">
            <div className="text-center">
              <h3 className="text-lg font-semibold text-muted-foreground">消息不存在</h3>
              <p className="text-sm text-muted-foreground mt-2">
                该消息可能已被删除或您没有访问权限
              </p>
            </div>
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className={`min-h-screen bg-secondary p-4 sm:p-6 lg:p-8 ${className || ''}`}>
      <Card className="max-w-4xl mx-auto shadow-sm">
        {/* 消息头部 */}
        <CardHeader className="text-center border-b bg-white">
          <CardTitle className="text-3xl font-bold text-foreground">{messageData.title}</CardTitle>
          <CardDescription className="text-sm text-muted-foreground">
            {formatDate(messageData.UpdatedAt || messageData.CreatedAt)}
          </CardDescription>
        </CardHeader>

        {/* 消息内容 */}
        <CardContent className="p-8 bg-white">
          <RichTextView content={messageData.content} />
        </CardContent>
      </Card>
    </div>
  )
}

export default MessageDetail
