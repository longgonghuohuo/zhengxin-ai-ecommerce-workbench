/**
 * ChatPanel - 通用聊天面板组件
 * 可用于正常聊天和调试预览两种模式
 */
import { useState, useRef, useEffect, useCallback } from 'react'
import { useQuery } from '@tanstack/react-query'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  ArrowUp,
  RefreshCw,
  Bot,
  User,
  Loader2,
  AlertCircle,
  Square,
  Image as ImageIcon,
  Box,
  ArrowRightLeft,
} from 'lucide-react'
import ReactMarkdown from 'react-markdown'
import { useChatSSE, type Message } from '../hooks/use-chat-sse'
import { ChatUIView } from './chat-ui-view'
import { AgentVariableFill, validateRequiredVariables } from './agent-variable-fill'
import { getAgentById } from '../api'
import type { AgentVariable } from '../types'

interface ChatPanelProps {
  agentUUID?: string
  agentName?: string
  isDebug?: boolean
  isDisabled?: boolean
  disabledMessage?: string
  onSessionCreated?: (sessionId: string) => void
  className?: string
  headerTitle?: string
  showResetButton?: boolean
}

export function ChatPanel({
  agentUUID,
  agentName,
  isDebug = false,
  isDisabled = false,
  disabledMessage = '请先保存后再进行调试',
  onSessionCreated,
  className,
  headerTitle = '调试与预览',
  showResetButton = true,
}: ChatPanelProps) {
  const [inputValue, setInputValue] = useState('')
  const scrollRef = useRef<HTMLDivElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  // 开场变量：读取 agent 的变量定义，新对话开始前展示填写表单
  const { data: panelAgentData } = useQuery({
    queryKey: ['agent', agentUUID],
    queryFn: () => getAgentById(agentUUID as string),
    enabled: !!agentUUID && !isDisabled,
    staleTime: 1000 * 60 * 5,
  })
  const variableDefs: AgentVariable[] = panelAgentData?.variables || []
  const [variableValues, setVariableValues] = useState<Record<string, string>>({})

  const {
    messages,
    isLoading,
    error,
    sendMessage,
    stopGeneration,
    resetChat,
  } = useChatSSE({
    agentUUID: agentUUID || '',
    isDebug,
    onSessionCreated,
  })

  // 滚动到底部
  const scrollToBottom = useCallback(() => {
    if (scrollRef.current) {
      const scrollContainer = scrollRef.current.querySelector('[data-radix-scroll-area-viewport]')
      if (scrollContainer) {
        scrollContainer.scrollTop = scrollContainer.scrollHeight
      }
    }
  }, [])

  useEffect(() => {
    scrollToBottom()
  }, [messages, scrollToBottom])

  // 发送消息
  const handleSendMessage = async () => {
    if (!inputValue.trim() || isLoading || isDisabled || !agentUUID) return
    // 新对话且配置了开场变量：先校验必填项
    if (messages.length === 0 && variableDefs.length > 0) {
      const missing = validateRequiredVariables(variableDefs, variableValues)
      if (missing) {
        toast.error(`请先填写开场信息：${missing}`)
        return
      }
    }
    const content = inputValue.trim()
    setInputValue('')
    await sendMessage(content, { variables: variableValues })
  }

  // 处理键盘事件
  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSendMessage()
    }
  }

  // 自动调整 textarea 高度
  const adjustTextareaHeight = () => {
    if (textareaRef.current) {
      textareaRef.current.style.height = 'auto'
      textareaRef.current.style.height = `${Math.min(textareaRef.current.scrollHeight, 120)}px`
    }
  }

  return (
    <div className={cn('h-full flex min-h-0 flex-col border-l bg-muted/40', className)}>
      {/* 头部 */}
      <div className="flex shrink-0 items-center justify-between border-b border-border/50 bg-background px-4 py-3">
        <h3 className="font-semibold">{headerTitle}</h3>
        {showResetButton && (
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8 text-muted-foreground hover:text-foreground"
            onClick={resetChat}
            disabled={messages.length === 0 && !isLoading}
            title="重置会话"
          >
            <RefreshCw className="h-4 w-4" />
          </Button>
        )}
      </div>

      {/* 消息区域：Radix viewport 内层是 display:table 的包裹 div，不给高度的话
          内容容器的 min-h-full 解析不出来，空态无法垂直居中 */}
      <ScrollArea
        className="flex-1 min-h-0 [&_[data-slot=scroll-area-viewport]>div]:h-full"
        ref={scrollRef}
      >
        <div className="mx-auto flex min-h-full w-full max-w-2xl flex-col p-4">
          {error && (
            <div className="mb-4 rounded-lg border border-destructive/20 bg-destructive/10 p-3">
              <div className="flex items-center gap-2 text-sm text-destructive">
                <AlertCircle className="h-4 w-4 shrink-0" />
                <span>{error}</span>
              </div>
            </div>
          )}

          {/* 空状态 */}
          {messages.length === 0 && (
            <div className="flex flex-1 flex-col items-center justify-center text-center">
              <div className="mb-4 flex size-12 items-center justify-center rounded-full border border-border/70 bg-background shadow-xs">
                <Bot className="h-5 w-5 text-muted-foreground" />
              </div>
              <p className="text-sm text-muted-foreground">
                {isDisabled ? disabledMessage : '输入消息，测试这个 Agent 的回复'}
              </p>
              {/* 开场变量填写表单 */}
              {!isDisabled && variableDefs.length > 0 && (
                <AgentVariableFill
                  variables={variableDefs}
                  values={variableValues}
                  onChange={setVariableValues}
                  className="mt-4 w-full max-w-md"
                />
              )}
            </div>
          )}

          {/* 消息列表 */}
          <div className="space-y-4">
            {messages.map((message) => (
              <MessageItem
                key={message.id}
                message={message}
                onAction={(action) => {
                  if (!isLoading && !isDisabled && agentUUID) {
                    void sendMessage(action, { variables: variableValues })
                  }
                }}
              />
            ))}
          </div>
        </div>
      </ScrollArea>

      {/* 输入区域：圆角卡片 + 无边框 textarea + 有文字才显示发送(类对话中心) */}
      <div className="shrink-0 p-4">
        <div className="mx-auto w-full max-w-2xl">
          <div className="flex items-end gap-2 rounded-2xl border border-border bg-background px-3 py-2 shadow-sm transition-colors focus-within:border-foreground/20">
            <Textarea
              ref={textareaRef}
              value={inputValue}
              onChange={(e) => {
                setInputValue(e.target.value)
                adjustTextareaHeight()
              }}
              placeholder={`和 ${agentName || 'Bot'} 聊天…`}
              onKeyDown={handleKeyDown}
              disabled={isLoading || isDisabled}
              className="max-h-[120px] min-h-[36px] flex-1 resize-none border-0 bg-transparent px-1 py-1.5 text-sm shadow-none focus-visible:ring-0"
              rows={1}
            />
            {isLoading ? (
              <Button
                size="icon"
                variant="ghost"
                className="h-8 w-8 shrink-0 text-muted-foreground"
                onClick={stopGeneration}
                title="停止"
              >
                <Square className="h-3.5 w-3.5" />
              </Button>
            ) : (
              inputValue.trim() && (
                <Button
                  size="icon"
                  className="h-8 w-8 shrink-0 rounded-lg"
                  onClick={handleSendMessage}
                  disabled={isDisabled || !agentUUID}
                  title="发送"
                >
                  <ArrowUp className="h-4 w-4" />
                </Button>
              )
            )}
          </div>
        </div>
      </div>
    </div>
  )
}

const parseSkillNameFromArgs = (argumentsText?: string): string | undefined => {
  if (!argumentsText) return undefined
  try {
    const parsed = JSON.parse(argumentsText)
    const candidates = [
      parsed?.name,
      parsed?.skillName,
      parsed?.arguments?.name,
      parsed?.input?.name,
      parsed?.params?.name,
      parsed?.args?.name,
    ]
    for (const candidate of candidates) {
      if (typeof candidate === 'string' && candidate.trim()) {
        return candidate.trim()
      }
    }
  } catch {
    return undefined
  }
  return undefined
}

const formatToolDisplayName = (tool: {
  name?: string
  displayName?: string
  toolType?: string
  skillName?: string
  arguments?: string
}) => {
  const normalizedName = (tool.name || '').toLowerCase()
  const skillName = tool.skillName || parseSkillNameFromArgs(tool.arguments)
  const toolType =
    tool.toolType ||
    (normalizedName === 'skill_executor' || normalizedName.startsWith('skill_')
      ? 'skill'
      : normalizedName.includes('knowledge')
        ? 'knowledge_base'
        : normalizedName.includes('mcp')
          ? 'mcp'
          : normalizedName.includes('image') || normalizedName.includes('generate')
            ? 'image_generator'
            : 'other')

  if (toolType === 'skill') {
    return skillName ? `Skills · ${skillName}` : 'Skills 工具'
  }
  if (toolType === 'knowledge_base') {
    return '知识库工具'
  }
  if (toolType === 'mcp') {
    return 'MCP 工具'
  }
  if (toolType === 'image_generator') {
    return '图片生成工具'
  }
  return tool.displayName || tool.name || '未知工具'
}

// 消息项组件
function MessageItem({
  message,
  onAction,
}: {
  message: Message
  onAction?: (action: string) => void
}) {
  const isUser = message.role === 'user'
  const isToolLoading = message.isToolLoadingPlaceholder
  const tools = message.extra?.tools || []
  const currentToolCall = message.extra?.currentToolCall

  // 生成式 UI(A2UI)：ui 消息走 ChatUIView 渲染
  if (message.isUI) {
    return (
      <div className="flex w-full justify-start px-2">
        <ChatUIView ui={message.ui} onAction={onAction} />
      </div>
    )
  }

  // 多 agent：交接系统提示（轻量分隔样式）
  if (message.isTransferNotice) {
    return (
      <div className="flex w-full items-center justify-center gap-2 py-1">
        <div className="flex items-center gap-1.5 rounded-full border bg-muted/60 px-3 py-1 text-xs text-muted-foreground">
          <ArrowRightLeft className="h-3 w-3" />
          <span>{message.content}</span>
        </div>
      </div>
    )
  }

  return (
    <div className={cn('flex w-full mb-4 px-2', isUser ? 'justify-end' : 'justify-start')}>
      <div className={cn('flex gap-3 max-w-[80%]', isUser ? 'flex-row-reverse' : 'flex-row')}>
        {/* 头像 */}
        <div
          className={cn(
            'h-8 w-8 rounded-full flex items-center justify-center shrink-0',
            isUser ? 'bg-primary text-primary-foreground' : 'bg-white dark:bg-muted border shadow-sm'
          )}
        >
          {isUser ? <User className="h-4 w-4" /> : <Bot className="h-4 w-4" />}
        </div>

        {/* 消息内容 */}
        <div className="flex flex-col gap-2 flex-1 min-w-0">
          {/* 多 agent：当前作答 agent 标签 */}
          {!isUser && message.agentName && (
            <span className="inline-flex w-fit items-center gap-1 rounded-md bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary">
              <Bot className="h-3 w-3" />
              {message.agentName}
            </span>
          )}
          {/* 工具调用状态 */}
          {(isToolLoading || tools.length > 0) && (
            <div className="space-y-1">
              {currentToolCall && (
                <div className="flex items-center gap-2 text-muted-foreground text-sm">
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  <span>正在使用 {formatToolDisplayName(currentToolCall)}...</span>
                  {currentToolCall.progress !== undefined && (
                    <span className="text-xs">({currentToolCall.progress}%)</span>
                  )}
                </div>
              )}
              {tools.map((tool) => (
                <div key={tool.id} className="flex items-center gap-2 text-muted-foreground text-xs">
                  <Box className="h-3.5 w-3.5" />
                  <span>使用了 {formatToolDisplayName(tool)}</span>
                </div>
              ))}
            </div>
          )}

          {/* 消息气泡 */}
          {(message.content || message.isStreaming) && (
            <div
              className={cn(
                'rounded-lg px-4 py-3 shadow-sm w-fit',
                isUser
                  ? 'bg-primary text-primary-foreground max-w-[400px]'
                  : 'bg-white dark:bg-muted border max-w-[400px]'
              )}
            >
            {!isUser ? (
              <div className="prose prose-sm max-w-none dark:prose-invert">
                {message.content ? (
                  <ReactMarkdown
                    components={{
                      p: ({ children }) => (
                        <p className="mb-2 last:mb-0 leading-relaxed">{children}</p>
                      ),
                      pre: ({ children }) => (
                        <pre className="bg-muted p-2 rounded text-xs overflow-x-auto">
                          {children}
                        </pre>
                      ),
                      code: ({ children, className }) => {
                        const isInline = !className
                        return isInline ? (
                          <code className="bg-muted px-1 py-0.5 rounded text-xs">{children}</code>
                        ) : (
                          <code>{children}</code>
                        )
                      },
                    }}
                  >
                    {message.content}
                  </ReactMarkdown>
                ) : message.isStreaming ? (
                  <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />
                ) : null}

                {/* 显示工具生成的图片 */}
                {message.images && message.images.length > 0 && (
                  <div className="mt-2 flex flex-wrap gap-2">
                    {message.images.map((img, idx) => (
                      <div key={idx} className="relative group">
                        <img
                          src={img}
                          alt={`Generated ${idx + 1}`}
                          className="max-w-[200px] rounded-lg border cursor-pointer hover:opacity-90 transition-opacity"
                          onClick={() => window.open(img, '_blank')}
                        />
                        <div className="absolute top-1 right-1 opacity-0 group-hover:opacity-100 transition-opacity">
                          <ImageIcon className="h-4 w-4 text-white drop-shadow" />
                        </div>
                      </div>
                    ))}
                  </div>
                )}

                {/* 显示推理内容 */}
                {message.extra?.reasoningContent && (
                  <details className="mt-2 text-xs">
                    <summary className="cursor-pointer text-muted-foreground hover:text-foreground">
                      查看推理过程
                    </summary>
                    <pre className="mt-1 p-2 bg-muted rounded whitespace-pre-wrap">
                      {message.extra.reasoningContent}
                    </pre>
                  </details>
                )}
              </div>
            ) : (
              <p className="text-sm whitespace-pre-wrap leading-relaxed">{message.content}</p>
            )}
          </div>
        )}
        </div>
      </div>
    </div>
  )
}
