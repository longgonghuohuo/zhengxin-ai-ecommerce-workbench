/**
 * PublicChatInput - 公开对话输入组件
 * 用于匿名用户通过分享链接与 Agent 对话
 */
import React, { useRef, useEffect, useCallback, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { ArrowUp, Square } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { getErrorMessage } from '@/lib/http-error'
import { cn } from '@/lib/utils'
import { toast } from 'sonner'
import { createPublicSession, openPublicChatStream } from '../api/public-chat'
import type { AgentVariable, MessageResponse as AgentMessage } from '../types'
import { ReasoningModeSelector, type ReasoningMode } from './reasoning-mode-selector'
import { validateRequiredVariables } from './agent-variable-fill'

export interface PublicChatInputProps {
  agent: {
    name: string
    avatar?: string | null
    uuid: string
    reasoningSupported?: boolean | null
    reasoningEffortSupported?: boolean | null
    claudeEffortSupported?: boolean | null
  }
  sessionId: string
  /** 分享码（token），来自 URL ?code=。token 型分享建会话必须用它，不能用 agent.uuid */
  shareCode?: string
  /** 已通过校验的访问口令（口令型分享建会话时回传后端） */
  password?: string
  onSessionIdCreated?: (newSessionId: string) => void
  /** 新会话的第一轮对话完成后的回调 */
  onFirstReplyComplete?: () => void
  /** 流式消息状态变化回调，用于协调父级消息查询 */
  onStreamingChange?: (isStreaming: boolean) => void
  /** 开场变量定义：新会话首条消息前校验必填项 */
  variableDefs?: AgentVariable[]
  /** 开场变量填写值：新会话首条消息随请求下发，后端持久化到会话 */
  variableValues?: Record<string, string>
  /** 注册「直接发送文本」方法给父组件（提问面板/A2UI 按钮点选后直接发送） */
  onRegisterSend?: (sendText: (text: string) => void) => void
}

interface PublicMessageTool {
  id: string
  name: string
  displayName?: string
  arguments?: string
  output?: string
  status?: string
}

interface PublicMessageExtra extends Record<string, unknown> {
  currentToolCall?: {
    id?: string
    name?: string
    displayName?: string
    arguments?: string
    status?: string
    progress?: number
    progressMessage?: string
  }
  tools?: PublicMessageTool[]
  reasoningContent?: string
}

export function PublicChatInput({
  agent,
  sessionId,
  shareCode,
  password,
  onSessionIdCreated,
  onFirstReplyComplete,
  onStreamingChange,
  variableDefs,
  variableValues,
  onRegisterSend,
}: PublicChatInputProps) {
  const queryClient = useQueryClient()
  const textareaRef = useRef<HTMLTextAreaElement | null>(null)
  const containerRef = useRef<HTMLDivElement>(null)
  const scrollDebounceRef = useRef<NodeJS.Timeout | null>(null)

  // State management
  const [messageContent, setMessageContent] = useState<string>('')
  const [newSessionId, setNewSessionId] = useState<string>('')
  const [isStreamingActive, setIsStreamingActive] = useState(false)
  const [reasoningMode, setReasoningMode] = useState<ReasoningMode>('off')
  const tempNewSessionId = useRef('')
  // 取消生成：保存本轮流的 AbortController，点「停止」时 abort（公开链路后端 ctx 跟随请求，
  // 客户端中止即停止生成，无需额外取消端点）。
  const abortRef = useRef<AbortController | null>(null)

  const getMessageExtra = useCallback(
    (message: AgentMessage): PublicMessageExtra =>
      (message.extra as PublicMessageExtra | undefined) || {},
    []
  )

  const syncStreamingState = useCallback(
    (next: boolean) => {
      setIsStreamingActive(next)
      onStreamingChange?.(next)
    },
    [onStreamingChange]
  )

  // Function to scroll chat to bottom
  const scrollChatToBottom = useCallback((force: boolean = false) => {
    requestAnimationFrame(() => {
      const scrollViewport = document.querySelector(
        '.chat-message-list-scroll-area [data-radix-scroll-area-viewport]'
      )
      if (scrollViewport) {
        const autoScrollEnabled = scrollViewport.getAttribute('data-auto-scroll') !== 'false'
        if (autoScrollEnabled || force) {
          const scrollHeight = scrollViewport.scrollHeight
          const clientHeight = scrollViewport.clientHeight
          const targetScroll = scrollHeight - clientHeight
          scrollViewport.scrollTop = targetScroll
        }
        return
      }

      const chatContainer = document.querySelector('.chat-messages-container')
      if (chatContainer) {
        const { scrollHeight, clientHeight } = chatContainer
        chatContainer.scrollTop = scrollHeight - clientHeight
      }
    })
  }, [])

  // When newSessionId changes and it's not empty, notify parent
  useEffect(() => {
    if (newSessionId && !sessionId) {
      if (onSessionIdCreated) {
        onSessionIdCreated(newSessionId)
      }
    }
  }, [newSessionId, sessionId, onSessionIdCreated])

  // Handle message submission；overrideText = 提问面板/按钮点选直接发送的文本(不读输入框)
  const handleSendMessage = useCallback(async (overrideText?: unknown) => {
    const overrideContent = typeof overrideText === 'string' ? overrideText.trim() : ''
    const content = overrideContent || messageContent.trim()
    if (content === '') return

    let currentSessionId = sessionId || tempNewSessionId.current || newSessionId || ''
    // 是否为新会话（建会话前先记下，首条消息才携带开场变量）
    const isNewConversation = !currentSessionId

    // 开场变量：新会话首条消息先校验必填项
    if (isNewConversation && (variableDefs?.length ?? 0) > 0) {
      const missing = validateRequiredVariables(variableDefs, variableValues || {})
      if (missing) {
        toast.error(`请先填写开场信息：${missing}`)
        return
      }
    }

    syncStreamingState(true)

    if (!currentSessionId) {
      try {
        // token 型分享必须用 URL 中的 shareCode（token）建会话；agent.uuid 仅兜底
        const result = await createPublicSession(shareCode || agent.uuid, password)
        if (!result.sessionId) {
          throw new Error('创建公开会话失败')
        }
        currentSessionId = result.sessionId
        tempNewSessionId.current = result.sessionId
        setNewSessionId(result.sessionId)
        onSessionIdCreated?.(result.sessionId)
      } catch (error) {
        console.error('Failed to create public session:', error)
        syncStreamingState(false)
        toast.error(error instanceof Error ? error.message : '创建会话失败')
        return
      }
    }

    // Create optimistic messages
    const optimisticUserMessage: AgentMessage = {
      ID: Date.now(),
      CreatedAt: new Date().toISOString(),
      UpdatedAt: new Date().toISOString(),
      sessionID: currentSessionId,
      role: 'user',
      content: content,
    } as AgentMessage

    const messageId = Date.now() + 1
    const optimisticAssistantMessage: AgentMessage = {
      ID: messageId,
      CreatedAt: new Date().toISOString(),
      UpdatedAt: new Date().toISOString(),
      sessionID: currentSessionId,
      role: 'assistant',
      content: '正在思考中...',
      isStreaming: true,
    } as AgentMessage

    // Update the cache with optimistic messages
    await queryClient.cancelQueries({
      queryKey: ['publicChatMessages', currentSessionId],
    })

    queryClient.setQueryData(
      ['publicChatMessages', currentSessionId],
      (oldMessages: AgentMessage[] | undefined): AgentMessage[] => {
        const currentMessages = oldMessages ?? []
        return [...currentMessages, optimisticUserMessage, optimisticAssistantMessage]
      }
    )

    // Clear the message content（直接发送文本时不动输入框草稿）
    if (!overrideContent) setMessageContent('')

    setTimeout(() => {
      scrollChatToBottom(true)
    }, 100)

    // Set up the streaming request
    const assistantMessageId = optimisticAssistantMessage.ID
    const abortController = new AbortController()
    abortRef.current = abortController
    try {
      // SSE 连接收口在 api/public-chat.ts(URL/endUserID/请求细节)，组件只按事件驱动缓存与 UI
      const chatStream = await openPublicChatStream(
        {
          sessionID: currentSessionId,
          content,
          reasoningMode:
            agent.reasoningEffortSupported || agent.claudeEffortSupported
              ? reasoningMode
              : undefined,
          // 开场变量：仅新会话首条消息携带，避免空值覆盖会话里已存的值
          variables:
            isNewConversation && variableValues && Object.keys(variableValues).length > 0
              ? variableValues
              : undefined,
        },
        abortController.signal
      )

      // Process the server-sent events with custom SSE parser
      for await (const chunk of chatStream) {
        if (!chunk) continue
        const event = chunk.event ? chunk.event.trim() : 'message'
        const data = chunk.data || ''
        const eventId = chunk.id ? chunk.id.trim() : ''

        if (eventId && !sessionId && tempNewSessionId.current !== eventId) {
          tempNewSessionId.current = eventId
          setNewSessionId(eventId)
          onSessionIdCreated?.(eventId)

          queryClient.setQueryData(
            ['publicChatMessages', currentSessionId],
            (old: AgentMessage[] | undefined): AgentMessage[] => {
              if (!old) return []
              return old.map((msg) => ({
                ...msg,
                sessionID: eventId,
              }))
            }
          )

          if (!currentSessionId) {
            const messages = queryClient.getQueryData<AgentMessage[]>([
              'publicChatMessages',
              currentSessionId,
            ])

            if (messages && messages.length > 0) {
              const updatedMessages = messages.map((msg) => ({
                ...msg,
                sessionID: eventId,
              }))
              queryClient.setQueryData(['publicChatMessages', eventId], updatedMessages)
            }
          }
        } else if (eventId) {
          tempNewSessionId.current = eventId
        }

        // Handle different event types
        switch (event) {
          case 'session_info': {
            try {
              if (!data.trim()) break
              const sessionInfo = JSON.parse(data)
              if (sessionInfo && sessionInfo.id) {
                setNewSessionId(sessionInfo.id)
                tempNewSessionId.current = sessionInfo.id

                if (onSessionIdCreated) {
                  onSessionIdCreated(sessionInfo.id)
                }

                // Update messages with new session ID
                queryClient.setQueryData(
                  ['publicChatMessages', currentSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] => {
                    if (!old) return []
                    return old.map((msg) => ({
                      ...msg,
                      sessionID: sessionInfo.id,
                    }))
                  }
                )

                // Move messages to new session if needed
                if (!currentSessionId && sessionInfo.id) {
                  const messages = queryClient.getQueryData<AgentMessage[]>([
                    'publicChatMessages',
                    currentSessionId,
                  ])
                  if (messages && messages.length > 0) {
                    const updatedMessages = messages.map((msg) => ({
                      ...msg,
                      sessionID: sessionInfo.id,
                    }))
                    queryClient.setQueryData(
                      ['publicChatMessages', sessionInfo.id],
                      updatedMessages
                    )
                  }
                }
              }
            } catch (error) {
              console.error('Error processing session_info:', error)
            }
            break
          }

          case 'message':
          case 'data': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              let messageContent = ''

              if (data.trim()) {
                try {
                  const parsedData = typeof data === 'string' ? JSON.parse(data) : data
                  if (parsedData.content !== undefined) {
                    messageContent =
                      typeof parsedData.content === 'string'
                        ? parsedData.content
                        : JSON.stringify(parsedData.content)
                  } else if (parsedData.raw && parsedData.raw.output) {
                    messageContent = parsedData.raw.output
                  } else if (parsedData.output) {
                    messageContent = parsedData.output
                  } else if (event === 'data') {
                    messageContent = data
                  }
                } catch {
                  if (event === 'data') {
                    messageContent = data
                  }
                }
              }

              // Update message content
              const updateMessageContent = (old: AgentMessage[] | undefined): AgentMessage[] => {
                if (!old) return []
                return old.map((msg) => {
                  if (msg.ID === assistantMessageId) {
                    return {
                      ...msg,
                      content:
                        (msg.content === '正在思考中...' ? '' : msg.content) + messageContent,
                      isStreaming: true,
                    }
                  }
                  return msg
                })
              }

              // Update the target session
              queryClient.setQueryData(
                ['publicChatMessages', targetSessionId],
                updateMessageContent
              )

              // Also update the original empty session if we moved to a new one
              if (targetSessionId && currentSessionId !== targetSessionId) {
                queryClient.setQueryData(
                  ['publicChatMessages', currentSessionId],
                  updateMessageContent
                )
              }

              // Scroll to bottom during streaming with debounce
              if (scrollDebounceRef.current) {
                clearTimeout(scrollDebounceRef.current)
              }
              scrollDebounceRef.current = setTimeout(() => {
                scrollChatToBottom()
              }, 100)
            } catch (error) {
              console.error('Error processing message/data:', error)
            }
            break
          }

          case 'tool_start': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              if (!data.trim()) break

              const parsedData = JSON.parse(data)
              const toolName = parsedData?.name || ''
              const toolId = parsedData?.id || ''
              const toolArguments = parsedData?.arguments || ''

              const toolDisplayName = toolName.startsWith('knowledge') ? '知识库工具' : toolName

              queryClient.setQueryData(
                ['publicChatMessages', targetSessionId],
                (old: AgentMessage[] | undefined): AgentMessage[] => {
                  if (!old) return []
                  return old.map((msg) => {
                    if (msg.ID === assistantMessageId) {
                      const messageExtra = getMessageExtra(msg)
                      return {
                        ...msg,
                        role: 'tool',
                        isToolLoadingPlaceholder: true,
                        isStreaming: true,
                        extra: {
                          ...messageExtra,
                          currentToolCall: {
                            id: toolId,
                            name: toolName,
                            displayName: toolDisplayName,
                            arguments: toolArguments,
                            status: 'start',
                          },
                        },
                      }
                    }
                    return msg
                  })
                }
              )
            } catch (error) {
              console.error('Error processing tool start:', error)
            }
            break
          }

          case 'tool_end': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              if (!data.trim()) break

              const parsedData = JSON.parse(data)
              const toolName = parsedData?.name || ''
              const toolId = parsedData?.id || ''
              const toolOutput = parsedData?.output || ''

              const toolDisplayName = toolName.startsWith('knowledge') ? '知识库工具' : toolName

              queryClient.setQueryData(
                ['publicChatMessages', targetSessionId],
                (old: AgentMessage[] | undefined): AgentMessage[] => {
                  if (!old) return []
                  return old.map((msg) => {
                    if (msg.ID === assistantMessageId) {
                      const messageExtra = getMessageExtra(msg)
                      return {
                        ...msg,
                        isToolLoadingPlaceholder: true,
                        extra: {
                          ...messageExtra,
                          currentToolCall: undefined,
                          tools: [
                            ...(messageExtra.tools || []),
                            {
                              id: toolId,
                              name: toolName,
                              displayName: toolDisplayName,
                              arguments: messageExtra.currentToolCall?.arguments || '',
                              output: toolOutput,
                              status: 'complete',
                            },
                          ],
                        },
                      }
                    }
                    return msg
                  })
                }
              )
            } catch (error) {
              console.error('Error processing tool end:', error)
            }
            break
          }

          case 'tool_output': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              if (!data.trim()) break

              const parsedData = JSON.parse(data)
              const outputContent = parsedData?.output || data

              queryClient.setQueryData(
                ['publicChatMessages', targetSessionId],
                (old: AgentMessage[] | undefined): AgentMessage[] => {
                  if (!old) return []
                  return old.map((msg) => {
                    if (msg.ID === assistantMessageId) {
                      return {
                        ...msg,
                        content: (msg.content || '') + outputContent,
                        isStreaming: true,
                      }
                    }
                    return msg
                  })
                }
              )
            } catch (error) {
              console.error('Error processing tool output:', error)
            }
            break
          }

          case 'tool_error': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              if (!data.trim()) break

              const parsedData = JSON.parse(data)
              const errorMessage = parsedData?.error || '工具调用失败'

              queryClient.setQueryData(
                ['publicChatMessages', targetSessionId],
                (old: AgentMessage[] | undefined): AgentMessage[] => {
                  if (!old) return []
                  return old.map((msg) => {
                    if (msg.ID === assistantMessageId) {
                      const messageExtra = getMessageExtra(msg)
                      return {
                        ...msg,
                        content: (msg.content || '') + `\n\n${errorMessage}`,
                        isStreaming: true,
                        extra: {
                          ...messageExtra,
                          currentToolCall: undefined,
                        },
                      }
                    }
                    return msg
                  })
                }
              )

              toast.warning(errorMessage)
            } catch (error) {
              console.error('Error processing tool error:', error)
            }
            break
          }

          case 'final_message': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              let finalContent = ''

              if (data.trim()) {
                try {
                  const parsedData = JSON.parse(data)
                  if (parsedData.raw && parsedData.raw.output) {
                    finalContent = parsedData.raw.output
                  } else if (parsedData.content !== undefined) {
                    finalContent = parsedData.content
                  } else {
                    finalContent = data
                  }
                } catch {
                  finalContent = data
                }
              }
              queryClient.setQueryData(
                ['publicChatMessages', targetSessionId],
                (old: AgentMessage[] | undefined): AgentMessage[] => {
                  if (!old) return []
                  return old.map((msg) => {
                    if (msg.ID === assistantMessageId) {
                      return {
                        ...msg,
                        content: finalContent || msg.content,
                        isStreaming: false,
                        isToolLoadingPlaceholder: false,
                      }
                    }
                    return msg
                  })
                }
              )
            } catch (error) {
              console.error('Error processing final message:', error)
            }
            break
          }

          case 'reasoning': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              if (!data.trim()) break

              const parsedData = JSON.parse(data)
              const reasoningContent = parsedData?.content || ''

              if (reasoningContent) {
                queryClient.setQueryData(
                  ['publicChatMessages', targetSessionId],
                  (old: AgentMessage[] | undefined): AgentMessage[] => {
                    if (!old) return []
                    return old.map((msg) => {
                      if (msg.ID === assistantMessageId) {
                        const messageExtra = getMessageExtra(msg)
                        const newReasoningContent =
                          (messageExtra.reasoningContent || '') + reasoningContent
                        return {
                          ...msg,
                          extra: {
                            ...messageExtra,
                            reasoningContent: newReasoningContent,
                          },
                          isStreaming: true,
                        }
                      }
                      return msg
                    })
                  }
                )
              }
            } catch (error) {
              console.error('Error processing reasoning content:', error)
            }
            break
          }

          case 'error': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              let errorMessage = 'Unknown error'

              if (data.trim()) {
                try {
                  const parsedError = JSON.parse(data)
                  // 后端 SSEMessage 字段是 error，优先取 error，避免真实报错被吞成 "Unknown error"
                  errorMessage = parsedError?.error || parsedError?.message || 'Unknown error'
                } catch {
                  errorMessage = data || 'Unknown error'
                }
              }
              errorMessage = getErrorMessage(errorMessage, '消息处理失败')

              queryClient.setQueryData(
                ['publicChatMessages', targetSessionId],
                (old: AgentMessage[] | undefined): AgentMessage[] => {
                  if (!old) return []
                  return old.map((msg) => {
                    if (msg.ID === assistantMessageId) {
                      return {
                        ...msg,
                        content: errorMessage,
                        isStreaming: false,
                        isError: true,
                      }
                    }
                    return msg
                  })
                }
              )

              toast.error(errorMessage)
            } catch (error) {
              console.error('Error processing error event:', error)
            }
            break
          }

          case 'end': {
            syncStreamingState(false)
            const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId

            // Check if this is a new session (first message) and call onFirstReplyComplete
            const isNewSession = (tempNewSessionId.current || newSessionId) && !sessionId
            if (isNewSession && onFirstReplyComplete) {
              // Delay slightly to allow backend to generate title
              setTimeout(() => {
                onFirstReplyComplete()
              }, 1500)
            }

            // Mark messages as done streaming
            const markStreamingDone = (old: AgentMessage[] | undefined): AgentMessage[] => {
              if (!old) return []
              return old.map((msg) => ({
                ...msg,
                isToolLoadingPlaceholder: false,
                isStreaming: false,
              }))
            }

            // Update the target session
            queryClient.setQueryData(['publicChatMessages', targetSessionId], markStreamingDone)

            // Also update the original empty session if we moved to a new one
            if (targetSessionId && currentSessionId !== targetSessionId) {
              queryClient.setQueryData(['publicChatMessages', currentSessionId], markStreamingDone)
            }
            break
          }

          case 'tool_progress': {
            try {
              const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
              if (!data.trim()) break

              const parsedData = JSON.parse(data)
              const progress = parsedData?.progress || 0
              const message = parsedData?.message || '处理中...'

              queryClient.setQueryData(
                ['publicChatMessages', targetSessionId],
                (old: AgentMessage[] | undefined): AgentMessage[] => {
                  if (!old) return []
                  return old.map((msg) => {
                    if (msg.ID === assistantMessageId) {
                      const messageExtra = getMessageExtra(msg)
                      return {
                        ...msg,
                        isStreaming: true,
                        extra: {
                          ...messageExtra,
                          currentToolCall: {
                            ...messageExtra.currentToolCall,
                            progress: progress,
                            progressMessage: message,
                          },
                        },
                      }
                    }
                    return msg
                  })
                }
              )
            } catch (error) {
              console.error('Error processing tool progress:', error)
            }
            break
          }
        }
      }
    } catch (error) {
      const targetSessionId = tempNewSessionId.current || newSessionId || currentSessionId
      // 用户主动「停止生成」：中止属正常，保留已流式出的部分内容、只收尾流式态，不报错。
      const aborted = error instanceof DOMException && error.name === 'AbortError'
      const errorMessage = getErrorMessage(error, '消息处理失败')
      queryClient.setQueryData(
        ['publicChatMessages', targetSessionId],
        (old: AgentMessage[] | undefined): AgentMessage[] => {
          if (!old) return []
          return old.map((msg) => {
            if (msg.ID === assistantMessageId) {
              if (aborted) {
                return {
                  ...msg,
                  content:
                    msg.content && msg.content !== '正在思考中...' ? msg.content : '(已停止)',
                  isStreaming: false,
                  isToolLoadingPlaceholder: false,
                }
              }
              return {
                ...msg,
                content: errorMessage,
                isStreaming: false,
                isError: true,
              }
            }
            return msg
          })
        }
      )
      if (!aborted) {
        console.error('Error in stream processing:', error)
        toast.error(errorMessage)
      }
    } finally {
      abortRef.current = null
      syncStreamingState(false)
    }
  }, [
    agent.uuid,
    agent.reasoningEffortSupported,
    agent.claudeEffortSupported,
    shareCode,
    password,
    messageContent,
    newSessionId,
    onFirstReplyComplete,
    onSessionIdCreated,
    queryClient,
    reasoningMode,
    scrollChatToBottom,
    sessionId,
    getMessageExtra,
    syncStreamingState,
    variableDefs,
    variableValues,
  ])

  // 停止生成：中止本轮流（catch 里按 AbortError 收尾，保留已出内容）
  const handleStop = useCallback(() => {
    abortRef.current?.abort()
  }, [])

  // Handle keyboard shortcuts
  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault()
        handleSendMessage()
      }
    },
    [handleSendMessage]
  )

  // 注册「直接发送文本」方法给父组件（提问面板点选后直接作为回复发送）
  useEffect(() => {
    onRegisterSend?.((text: string) => {
      void handleSendMessage(text)
    })
  }, [onRegisterSend, handleSendMessage])

  // Auto-resize textarea
  useEffect(() => {
    const textarea = textareaRef.current
    if (textarea) {
      textarea.style.height = 'auto'
      const newHeight = Math.min(textarea.scrollHeight, 360)
      textarea.style.height = `${newHeight}px`
    }
  }, [messageContent])

  useEffect(() => {
    if (!agent.reasoningEffortSupported && !agent.claudeEffortSupported) {
      setReasoningMode('off')
    }
  }, [agent.reasoningEffortSupported, agent.claudeEffortSupported])

  // Cleanup debounce timer on unmount
  useEffect(() => {
    return () => {
      if (scrollDebounceRef.current) {
        clearTimeout(scrollDebounceRef.current)
      }
      onStreamingChange?.(false)
    }
  }, [onStreamingChange])

  // 对齐内部对话输入体验(ShadcnChatInput)：整块卡片容器 + 全宽文本框在上、
  // 右下角控件组(思考力度 + 发送/停止)在下；仅去掉选模型与匿名不适用的能力(@主体/技能/附件)。
  return (
    <div className="flex w-full justify-center">
      <div
        ref={containerRef}
        className={cn(
          'chat-input-container relative flex w-full max-w-5xl flex-col gap-2 rounded-2xl p-3 transition-all duration-300',
          'border border-border/50 bg-card/80 backdrop-blur-sm hover:border-border/70',
          'focus-within:shadow-lg'
        )}
      >
        {/* 第一行：全宽文本框 */}
        <Textarea
          ref={textareaRef}
          value={messageContent}
          onChange={(e) => setMessageContent(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="输入消息，按 Enter 发送..."
          className="min-h-[40px] max-h-[360px] w-full resize-none overflow-y-auto border-0 bg-transparent px-2 py-1.5 text-base shadow-none transition-all duration-200 focus:outline-none focus:ring-0 focus-within:ring-0 focus-visible:ring-0 placeholder:text-muted-foreground/60"
          rows={1}
          disabled={isStreamingActive}
        />

        {/* 右下角控件组：思考力度选择器 + 发送/停止 */}
        <div className="ml-auto flex flex-shrink-0 items-center gap-1.5">
          {agent.reasoningSupported && (
            <ReasoningModeSelector
              value={reasoningMode}
              onChange={setReasoningMode}
              reasoningSupported={agent.reasoningSupported}
              reasoningEffortSupported={agent.reasoningEffortSupported}
              claudeEffortSupported={agent.claudeEffortSupported}
              disabled={isStreamingActive}
            />
          )}

          {/* 生成中显示「停止」可中途取消；否则有输入时显示发送(对齐内部 ArrowUp/Square) */}
          {isStreamingActive ? (
            <Button
              size="icon"
              className="h-9 w-9 shrink-0 rounded-xl shadow-none transition-transform hover:scale-105 active:scale-95"
              onClick={handleStop}
              title="停止生成"
            >
              <Square className="h-3.5 w-3.5 fill-current" />
              <span className="sr-only">停止生成</span>
            </Button>
          ) : (
            <Button
              size="icon"
              className="h-9 w-9 shrink-0 rounded-xl shadow-none transition-transform hover:scale-105 active:scale-95"
              onClick={() => handleSendMessage()}
              disabled={messageContent.trim() === ''}
              title="发送"
            >
              <ArrowUp className="h-4 w-4" />
              <span className="sr-only">发送消息</span>
            </Button>
          )}
        </div>
      </div>
    </div>
  )
}
