/**
 * SharedChatPage - 分享对话只读页面
 *
 * 用于展示分享的对话内容，只读，不支持继续对话
 * URL: /agent/shared?token={token}
 *
 * 布局参考 Claude 分享页（保留本产品配色）：
 *   顶部条(标题 + 「由 xx 分享」) → 免责声明 banner → 居中消息列(用户右气泡/助手纯文本) → 底部「向 Nuwa 提问」CTA
 */
import { useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Bot, Info } from 'lucide-react'
import { useEffect } from 'react'
import { toast } from 'sonner'
import { Skeleton } from '@/components/ui/skeleton'
import { getSharedSession, type SharedMessage } from '../api/public-chat'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { BRAND } from '@/config/brand'

// 提取消息文本内容
function extractMessageContent(message: SharedMessage): string {
  if (!message.content || message.content.length === 0) {
    return ''
  }
  return message.content
    .filter((part) => part.type === 'text' && part.text)
    .map((part) => part.text)
    .join('')
}

// 单条消息：用户=右侧浅灰气泡；助手=纯文本(无头像、占满列宽，类 Claude 分享页)
function MessageItem({ message }: { message: SharedMessage }) {
  const content = extractMessageContent(message)

  // 工具消息 / 空消息不展示
  if (message.role === 'tool' || !content) {
    return null
  }

  if (message.role === 'user') {
    return (
      <div className="flex justify-end py-3">
        <div className="max-w-[85%] rounded-2xl rounded-tr-md bg-muted px-4 py-2.5">
          <p className="whitespace-pre-wrap text-[15px] leading-relaxed text-foreground">
            {content}
          </p>
        </div>
      </div>
    )
  }

  return (
    <div className="py-4">
      {/* 分享页只展示最终回答，不展示思考过程 */}
      <div className="prose prose-sm dark:prose-invert max-w-none break-words">
        <ReactMarkdown remarkPlugins={[remarkGfm]}>{content}</ReactMarkdown>
      </div>
    </div>
  )
}

// 错误状态
function ErrorState({ message }: { message: string }) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-background">
      <div className="max-w-md p-8 text-center">
        <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-destructive/10">
          <Bot className="h-8 w-8 text-destructive" />
        </div>
        <h2 className="mb-2 text-xl font-semibold">无法加载对话</h2>
        <p className="text-muted-foreground">{message}</p>
      </div>
    </div>
  )
}

export function SharedChatPage() {
  const [searchParams] = useSearchParams()
  const token = searchParams.get('token')

  const {
    data: sessionData,
    isLoading,
    error,
  } = useQuery({
    queryKey: ['sharedSession', token],
    queryFn: () => getSharedSession(token!),
    enabled: !!token,
    staleTime: 1000 * 60 * 5,
  })

  // 浏览器标签标题：用对话标题
  useEffect(() => {
    if (sessionData) {
      document.title = sessionData.title?.trim() || `与 ${sessionData.agent.name} 的对话`
    }
  }, [sessionData])

  if (!token) {
    return <ErrorState message="缺少分享令牌参数" />
  }

  if (isLoading) {
    // 骨架贴合分享只读页布局（顶部条 + 免责 banner + 几条消息）
    return (
      <div className="min-h-screen bg-background">
        <header className="sticky top-0 z-10 flex items-center justify-between border-b border-border/50 bg-background/90 px-4 py-3 backdrop-blur sm:px-6">
          <Skeleton className="h-4 w-40" />
          <Skeleton className="h-6 w-24 rounded-full" />
        </header>
        <main className="mx-auto w-full max-w-3xl px-4 pt-6">
          <Skeleton className="mb-6 h-14 w-full rounded-xl" />
          <div className="space-y-6">
            <div className="flex items-start gap-3">
              <Skeleton className="size-8 shrink-0 rounded-full" />
              <div className="flex-1 space-y-2">
                <Skeleton className="h-4 w-3/4" />
                <Skeleton className="h-4 w-1/2" />
              </div>
            </div>
            <div className="flex justify-end">
              <Skeleton className="h-12 w-2/3 rounded-2xl" />
            </div>
            <div className="flex items-start gap-3">
              <Skeleton className="size-8 shrink-0 rounded-full" />
              <div className="flex-1 space-y-2">
                <Skeleton className="h-4 w-5/6" />
                <Skeleton className="h-4 w-2/3" />
              </div>
            </div>
          </div>
        </main>
      </div>
    )
  }

  if (error || !sessionData) {
    return <ErrorState message="对话不存在或无法访问" />
  }

  const { messages, title, sharedBy } = sessionData

  return (
    <div className="min-h-screen bg-background">
      {/* 顶部条：左标题，右「由 xx 分享」 */}
      <header className="sticky top-0 z-10 flex items-center justify-between border-b border-border/50 bg-background/90 px-4 py-3 backdrop-blur sm:px-6">
        <h1 className="truncate text-sm font-medium text-foreground">
          {title || '分享的对话'}
        </h1>
        <span className="shrink-0 rounded-full bg-muted px-3 py-1 text-xs text-muted-foreground">
          {sharedBy ? `由 ${sharedBy} 分享` : '已分享'}
        </span>
      </header>

      {/* 内容列 */}
      <main className="mx-auto w-full max-w-3xl px-4 pb-32 pt-6">
        {/* 免责声明 banner */}
        <div className="mb-4 flex items-start justify-between gap-4 rounded-xl bg-muted/60 px-4 py-3 text-xs leading-relaxed text-muted-foreground">
          <div className="flex items-start gap-2">
            <Info className="mt-0.5 h-4 w-4 shrink-0" />
            <span>
              这是 {sharedBy || '用户'} 与 {BRAND.name} 的一段对话副本。内容可能包含未经核实或不当的信息，不代表平台观点；快照可能不含此处未显示的附件与数据。
            </span>
          </div>
          <button
            type="button"
            className="shrink-0 underline-offset-2 hover:underline"
            onClick={() => toast.success('已收到反馈')}
          >
            举报
          </button>
        </div>

        {messages.length === 0 ? (
          <div className="py-20 text-center text-muted-foreground">暂无消息</div>
        ) : (
          <div className="divide-y divide-transparent">
            {messages.map((message, index) => (
              <MessageItem key={message.messageID || index} message={message} />
            ))}
          </div>
        )}
      </main>

      {/* 底部 CTA：向 品牌名 提问（类 Claude「Ask Claude your own question」） */}
      <div className="pointer-events-none fixed inset-x-0 bottom-0 flex justify-center bg-gradient-to-t from-background via-background/80 to-transparent pb-6 pt-10">
        <a
          href="/agent/conversations"
          className="pointer-events-auto rounded-full bg-primary px-6 py-3 text-sm font-medium text-primary-foreground shadow-lg transition-transform hover:scale-[1.02] active:scale-95"
        >
          向 {BRAND.name} 提问
        </a>
      </div>
    </div>
  )
}
