/**
 * useChatSSE - 统一的 SSE 聊天消息处理 Hook
 * 用于处理 Agent 聊天的 SSE 事件流
 */
import { useState, useRef, useCallback } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { getErrorMessage, parseFailedResponse } from '@/lib/http-error'
import type { ChatMessagePart, ChatRequest } from '../types'
import type { MessageResponse as AgentMessage } from '../api'
import { createSSEStream } from '../components/chat-utils'
import { getAgentApiBaseUrl, getAgentAuthHeaders } from '../api/chat'
import useArtifactStore from '../store/use-artifact-store'

type ToolType = 'knowledge_base' | 'skill' | 'mcp' | 'image_generator' | 'other'

interface ToolMeta {
  toolType: ToolType
  displayName: string
  skillName?: string
}

const parseMaybeJSON = (value: unknown): any => {
  if (!value) return undefined
  if (typeof value === 'object') return value
  if (typeof value !== 'string') return undefined
  try {
    return JSON.parse(value)
  } catch {
    return undefined
  }
}

const extractSkillNameFromArgs = (args: unknown): string | undefined => {
  const parsed = parseMaybeJSON(args)
  if (!parsed || typeof parsed !== 'object') return undefined

  const candidates = [
    (parsed as any).name,
    (parsed as any).skillName,
    (parsed as any).arguments?.name,
    (parsed as any).arguments?.skillName,
    (parsed as any).input?.name,
    (parsed as any).input?.skillName,
    (parsed as any).params?.name,
    (parsed as any).params?.skillName,
    (parsed as any).args?.name,
    (parsed as any).args?.skillName,
  ]

  for (const candidate of candidates) {
    if (typeof candidate === 'string' && candidate.trim()) {
      return candidate.trim()
    }
  }

  return undefined
}

const getToolMeta = (toolNameRaw: string, args?: unknown): ToolMeta => {
  const toolName = (toolNameRaw || '').toLowerCase()

  if (toolName.includes('knowledge')) {
    return {
      toolType: 'knowledge_base',
      displayName: '知识库工具',
    }
  }

  if (toolName === 'skill_executor' || toolName.startsWith('skill_') || toolName === 'skill') {
    const skillName = extractSkillNameFromArgs(args)
    return {
      toolType: 'skill',
      displayName: skillName ? `Skills · ${skillName}` : 'Skills 工具',
      skillName,
    }
  }

  if (toolName.includes('mcp')) {
    return {
      toolType: 'mcp',
      displayName: 'MCP 工具',
    }
  }

  if (toolName.includes('image') || toolName.includes('generate')) {
    return {
      toolType: 'image_generator',
      displayName: '图片生成工具',
    }
  }

  return {
    toolType: 'other',
    displayName: toolNameRaw || '未知工具',
  }
}

// 去掉后端子 agent 名称的「-<8位UUID>」后缀，得到更友好的展示名
export const prettyAgentName = (name?: string): string => {
  if (!name) return ''
  return name.replace(/-[0-9a-fA-F]{8}$/, '').trim() || name
}

export interface Message {
  id: string | number
  role: 'user' | 'assistant' | 'tool' | 'system'
  content: string
  timestamp: Date
  isStreaming?: boolean
  isError?: boolean
  isToolLoadingPlaceholder?: boolean
  /** 多 agent：本条消息由哪个 agent 作答 (agent_active 记录) */
  agentName?: string
  /** 多 agent：交接系统提示 (agent_transfer 生成) */
  isTransferNotice?: boolean
  transfer?: { from: string; to: string }
  /** 生成式 UI(A2UI)：本条为 render_ui 产出的 UI 消息，走 ChatUIView 渲染 */
  isUI?: boolean
  /** 生成式 UI(A2UI)：解析后的 UI-JSON 组件树（解析失败兜底为原始字符串） */
  ui?: unknown
  images?: string[]
  extra?: {
    tools?: Array<{
      id: string
      name: string
      displayName?: string
      toolType?: ToolType
      skillName?: string
      arguments?: string
      output?: string
      status?: string
    }>
    currentToolCall?: {
      id: string
      name: string
      displayName?: string
      toolType?: ToolType
      skillName?: string
      arguments?: string
      status?: string
      progress?: number
      progressMessage?: string
    }
    reasoningContent?: string
    [key: string]: any
  }
}

export interface UseChatSSEOptions {
  agentUUID: string
  isDebug?: boolean
  onSessionCreated?: (sessionId: string) => void
  onMessageStart?: () => void
  onMessageEnd?: () => void
}

export interface UseChatSSEReturn {
  messages: Message[]
  isLoading: boolean
  sessionId: string
  error: string | null
  sendMessage: (
    content: string | ChatMessagePart[],
    opts?: { variables?: Record<string, string> }
  ) => Promise<void>
  stopGeneration: () => void
  resetChat: () => void
}

export function useChatSSE(options: UseChatSSEOptions): UseChatSSEReturn {
  const { agentUUID, isDebug = false, onSessionCreated, onMessageStart, onMessageEnd } = options
  const queryClient = useQueryClient()

  const [messages, setMessages] = useState<Message[]>([])
  const [isLoading, setIsLoading] = useState(false)
  const [sessionId, setSessionId] = useState('')
  const [error, setError] = useState<string | null>(null)

  const abortControllerRef = useRef<AbortController | null>(null)
  const tempSessionIdRef = useRef('')

  // 停止生成
  const stopGeneration = useCallback(() => {
    if (abortControllerRef.current) {
      abortControllerRef.current.abort()
      abortControllerRef.current = null
      setIsLoading(false)
      setMessages((prev) =>
        prev.map((msg) => (msg.isStreaming ? { ...msg, isStreaming: false } : msg))
      )
      onMessageEnd?.()
    }
  }, [onMessageEnd])

  // 重置会话
  const resetChat = useCallback(() => {
    stopGeneration()
    setMessages([])
    setSessionId('')
    setError(null)
    tempSessionIdRef.current = ''
  }, [stopGeneration])

  // 发送消息；opts.variables = 开场变量值，仅新会话首条消息随请求下发（后端持久化到会话）
  const sendMessage = useCallback(async (
    content: string | ChatMessagePart[],
    opts?: { variables?: Record<string, string> }
  ) => {
    if (isLoading) return

    // 构建消息内容
    const messageContent: ChatMessagePart[] = typeof content === 'string'
      ? [{ type: 'text', text: content }]
      : content

    const textContent = messageContent
      .filter((part) => part.type === 'text')
      .map((part) => part.text || '')
      .join('')

    if (!textContent.trim()) return

    setError(null)
    setIsLoading(true)
    onMessageStart?.()

    // 添加用户消息
    const userMessageId = Date.now().toString()
    const userMessage: Message = {
      id: userMessageId,
      role: 'user',
      content: textContent,
      timestamp: new Date(),
    }

    // 创建 assistant 消息占位
    const assistantMessageId = (Date.now() + 1).toString()
    const assistantMessage: Message = {
      id: assistantMessageId,
      role: 'assistant',
      content: '',
      timestamp: new Date(),
      isStreaming: true,
    }

    setMessages((prev) => [...prev, userMessage, assistantMessage])

    // 构建请求
    const currentSessionId = sessionId || tempSessionIdRef.current
    const payload: ChatRequest = {
      sessionID: currentSessionId || undefined,
      content: messageContent,
      agentUUID,
      isNew: !currentSessionId,
      isDebug,
      // 开场变量：只在新会话首条消息带上，避免空值覆盖会话里已存的值
      variables:
        !currentSessionId && opts?.variables && Object.keys(opts.variables).length > 0
          ? opts.variables
          : undefined,
    }

    // 创建 AbortController
    abortControllerRef.current = new AbortController()

    try {
      const apiUrl = `${getAgentApiBaseUrl()}/agent/chat`
      const authHeaders = await getAgentAuthHeaders()

      const response = await fetch(apiUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Accept: 'text/event-stream',
          ...authHeaders,
        },
        body: JSON.stringify(payload),
        signal: abortControllerRef.current.signal,
      })

      if (!response.ok) {
        throw await parseFailedResponse(response)
      }

      if (!response.body) {
        throw new Error('Response body is null')
      }

      // 处理 SSE 事件流
      for await (const chunk of createSSEStream({ readableStream: response.body })) {
        if (!chunk) continue

        const event = chunk.event ? chunk.event.trim() : 'message'
        const data = chunk.data || ''
        const eventId = chunk.id ? chunk.id.trim() : ''

        if (eventId) {
          tempSessionIdRef.current = eventId
        }

        switch (event) {
          case 'session_info': {
            try {
              if (!data.trim()) break
              const sessionInfo = JSON.parse(data)
              if (sessionInfo?.id) {
                setSessionId(sessionInfo.id)
                tempSessionIdRef.current = sessionInfo.id
                onSessionCreated?.(sessionInfo.id)
              }
            } catch (e) {
              console.error('Error processing session_info:', e)
            }
            break
          }

          case 'message':
          case 'data': {
            try {
              let messageContent = ''
              if (data.trim()) {
                try {
                  const parsedData = typeof data === 'string' ? JSON.parse(data) : data
                  if (parsedData.content !== undefined) {
                    messageContent = typeof parsedData.content === 'string'
                      ? parsedData.content
                      : JSON.stringify(parsedData.content)
                  } else if (parsedData.raw?.output) {
                    messageContent = parsedData.raw.output
                  } else if (parsedData.output) {
                    messageContent = parsedData.output
                  } else if (event === 'data') {
                    messageContent = data
                  }
                } catch (e) {
                  if (event === 'data') {
                    messageContent = data
                  }
                }
              }

              if (messageContent) {
                setMessages((prev) =>
                  prev.map((msg) =>
                    msg.id === assistantMessageId
                      ? {
                          ...msg,
                          content: msg.content === '' ? messageContent : msg.content + messageContent,
                          role: 'assistant',
                          isToolLoadingPlaceholder: false,
                        }
                      : msg
                  )
                )
              }
            } catch (e) {
              console.error('Error processing message/data:', e)
            }
            break
          }

          case 'tool_start': {
            try {
              if (!data.trim()) break
              const parsedData = JSON.parse(data)
              const toolName = parsedData?.name || ''
              const toolId = parsedData?.id || ''
              const toolArguments = parsedData?.arguments || ''
              const toolMeta = getToolMeta(toolName, toolArguments)

              // AI 开始操作浏览器：右侧面板自动切到实时画面(左聊右看，类 Claude/Manus)
              if (typeof toolName === 'string' && toolName.startsWith('browser_')) {
                void useArtifactStore.getState().openBrowserLive()
              }

              setMessages((prev) =>
                prev.map((msg) =>
                  msg.id === assistantMessageId
                    ? {
                        ...msg,
                        role: 'tool',
                        isToolLoadingPlaceholder: true,
                        extra: {
                          ...msg.extra,
                          currentToolCall: {
                            id: toolId,
                            name: toolName,
                            displayName: toolMeta.displayName,
                            toolType: toolMeta.toolType,
                            skillName: toolMeta.skillName,
                            arguments: toolArguments,
                            status: 'start',
                          },
                        },
                      }
                    : msg
                )
              )
            } catch (e) {
              console.error('Error processing tool_start:', e)
            }
            break
          }

          case 'tool_end': {
            try {
              if (!data.trim()) break
              const parsedData = JSON.parse(data)
              const toolName = parsedData?.name || ''
              const toolId = parsedData?.id || ''
              const toolOutput = parsedData?.output || ''

              setMessages((prev) =>
                prev.map((msg) => {
                  if (msg.id !== assistantMessageId) return msg

                  const currentToolCall = msg.extra?.currentToolCall
                  const toolArguments = currentToolCall?.arguments || ''
                  const toolMeta = getToolMeta(toolName, toolArguments)

                  return {
                    ...msg,
                    isToolLoadingPlaceholder: true,
                    extra: {
                      ...msg.extra,
                      currentToolCall: undefined,
                      tools: [
                        ...(msg.extra?.tools || []),
                        {
                          id: toolId,
                          name: toolName,
                          displayName: toolMeta.displayName,
                          toolType: toolMeta.toolType,
                          skillName: toolMeta.skillName,
                          arguments: toolArguments,
                          output: toolOutput,
                          status: 'complete',
                        },
                      ],
                    },
                  }
                })
              )
            } catch (e) {
              console.error('Error processing tool_end:', e)
            }
            break
          }

          case 'tool_output': {
            try {
              if (!data.trim()) break
              const parsedData = JSON.parse(data)

              // 处理图片输出
              if (parsedData?.images?.length) {
                setMessages((prev) =>
                  prev.map((msg) =>
                    msg.id === assistantMessageId
                      ? {
                          ...msg,
                          images: [...(msg.images || []), ...parsedData.images],
                        }
                      : msg
                  )
                )
              }

              // 处理文本输出
              const outputContent = parsedData?.output
              if (outputContent) {
                setMessages((prev) =>
                  prev.map((msg) =>
                    msg.id === assistantMessageId
                      ? {
                          ...msg,
                          content: (msg.content || '') + outputContent,
                        }
                      : msg
                  )
                )
              }
            } catch (e) {
              console.error('Error processing tool_output:', e)
            }
            break
          }

          case 'tool_error': {
            try {
              if (!data.trim()) break
              const parsedData = JSON.parse(data)
              const errorMessage = parsedData?.error || '工具调用失败'

              setMessages((prev) =>
                prev.map((msg) =>
                  msg.id === assistantMessageId
                    ? {
                        ...msg,
                        content: (msg.content || '') + `\n\n⚠️ ${errorMessage}`,
                        extra: {
                          ...msg.extra,
                          currentToolCall: undefined,
                        },
                      }
                    : msg
                )
              )

              toast.warning(errorMessage)
            } catch (e) {
              console.error('Error processing tool_error:', e)
            }
            break
          }

          case 'tool_progress': {
            try {
              if (!data.trim()) break
              const parsedData = JSON.parse(data)
              const progress = parsedData?.progress || 0
              const message = parsedData?.message || '处理中...'

              setMessages((prev) =>
                prev.map((msg) =>
                  msg.id === assistantMessageId
                    ? {
                        ...msg,
                        extra: {
                          ...msg.extra,
                          currentToolCall: {
                            ...msg.extra?.currentToolCall,
                            id: msg.extra?.currentToolCall?.id || '',
                            name: msg.extra?.currentToolCall?.name || '',
                            toolType: msg.extra?.currentToolCall?.toolType,
                            skillName: msg.extra?.currentToolCall?.skillName,
                            progress,
                            progressMessage: message,
                          },
                        },
                      }
                    : msg
                )
              )
            } catch (e) {
              console.error('Error processing tool_progress:', e)
            }
            break
          }

          case 'reasoning': {
            try {
              if (!data.trim()) break
              const parsedData = JSON.parse(data)
              const reasoningContent = parsedData?.content || ''

              if (reasoningContent) {
                setMessages((prev) =>
                  prev.map((msg) =>
                    msg.id === assistantMessageId
                      ? {
                          ...msg,
                          extra: {
                            ...msg.extra,
                            reasoningContent: (msg.extra?.reasoningContent || '') + reasoningContent,
                          },
                        }
                      : msg
                  )
                )
              }
            } catch (e) {
              console.error('Error processing reasoning:', e)
            }
            break
          }

          case 'final_message': {
            try {
              let finalContent = ''
              if (data.trim()) {
                try {
                  const parsedData = JSON.parse(data)
                  if (parsedData.raw?.output) {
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

              setMessages((prev) =>
                prev.map((msg) =>
                  msg.id === assistantMessageId
                    ? {
                        ...msg,
                        content: finalContent || msg.content,
                        role: 'assistant',
                        isStreaming: false,
                        isToolLoadingPlaceholder: false,
                      }
                    : msg
                )
              )
            } catch (e) {
              console.error('Error processing final_message:', e)
            }
            break
          }

          // 多 agent：当前发言 agent 变化，给当前流式 assistant 气泡打上 agent 标签
          case 'agent_active': {
            try {
              if (!data.trim()) break
              const parsedData = JSON.parse(data)
              const activeAgent = prettyAgentName(parsedData?.agent || '')
              if (!activeAgent) break

              setMessages((prev) =>
                prev.map((msg) =>
                  msg.id === assistantMessageId
                    ? { ...msg, agentName: activeAgent }
                    : msg
                )
              )
            } catch (e) {
              console.error('Error processing agent_active:', e)
            }
            break
          }

          // 生成式 UI(A2UI)：render_ui 工具下发 UI-JSON，插入一条 ui 消息走 ChatUIView 渲染
          case 'ui': {
            try {
              const raw = data?.trim()
              if (!raw) break
              // 后端直接把 UI-JSON 字符串作为 payload；解析失败兜底原样透传字符串
              let ui: unknown = raw
              try {
                ui = JSON.parse(raw)
              } catch {
                ui = raw
              }

              const uiMessage: Message = {
                id: `ui-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
                role: 'assistant',
                content: '',
                timestamp: new Date(),
                isUI: true,
                ui,
              }

              // 在当前流式 assistant 消息之前插入 ui 消息，保持时序
              setMessages((prev) => {
                const idx = prev.findIndex((msg) => msg.id === assistantMessageId)
                if (idx === -1) return [...prev, uiMessage]
                const next = [...prev]
                next.splice(idx, 0, uiMessage)
                return next
              })
            } catch (e) {
              console.error('Error processing ui:', e)
            }
            break
          }

          // 多 agent：交接到专家，插入一条轻量系统提示
          case 'agent_transfer': {
            try {
              if (!data.trim()) break
              const parsedData = JSON.parse(data)
              const from = prettyAgentName(parsedData?.from || '')
              const to = prettyAgentName(parsedData?.to || '')
              if (!to) break

              const noticeMessage: Message = {
                id: `transfer-${Date.now()}-${to}`,
                role: 'system',
                content: `已交接给 ${to}`,
                timestamp: new Date(),
                isTransferNotice: true,
                transfer: { from, to },
              }

              // 在当前流式 assistant 消息之前插入交接提示
              setMessages((prev) => {
                const idx = prev.findIndex((msg) => msg.id === assistantMessageId)
                if (idx === -1) return [...prev, noticeMessage]
                const next = [...prev]
                next.splice(idx, 0, noticeMessage)
                return next
              })
            } catch (e) {
              console.error('Error processing agent_transfer:', e)
            }
            break
          }

          case 'error': {
            try {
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
              errorMessage = getErrorMessage(errorMessage, '发生错误')

              setError(errorMessage)
              setMessages((prev) =>
                prev.map((msg) =>
                  msg.id === assistantMessageId
                    ? {
                        ...msg,
                        content: errorMessage,
                        isStreaming: false,
                        isError: true,
                      }
                    : msg
                )
              )

              toast.error(errorMessage)
            } catch (e) {
              console.error('Error processing error event:', e)
            }
            break
          }

          case 'end': {
            setMessages((prev) =>
              prev.map((msg) => ({
                ...msg,
                isToolLoadingPlaceholder: false,
                isStreaming: false,
              }))
            )
            break
          }
        }
      }
    } catch (e: any) {
      if (e.name === 'AbortError') {
        // 客户端主动中止，属正常，不处理
      } else {
        console.error('Error in stream processing:', e)
        const errorMsg = getErrorMessage(e, '发生错误')
        setError(errorMsg)
        setMessages((prev) =>
          prev.map((msg) =>
            msg.id === assistantMessageId
              ? {
                  ...msg,
                  content: msg.content || errorMsg,
                  isStreaming: false,
                  isError: true,
                }
              : msg
          )
        )
      }
    } finally {
      setIsLoading(false)
      abortControllerRef.current = null
      onMessageEnd?.()
    }
  }, [agentUUID, isDebug, isLoading, sessionId, onSessionCreated, onMessageStart, onMessageEnd])

  return {
    messages,
    isLoading,
    sessionId,
    error,
    sendMessage,
    stopGeneration,
    resetChat,
  }
}
