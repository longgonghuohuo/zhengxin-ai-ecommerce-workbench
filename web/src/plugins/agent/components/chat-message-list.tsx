import { type MessageResponse as AgentMessage, deleteAgentMessage } from '../api'
import { fetchChatMessages } from '../utils/message-history-query'
import type { MessageStep } from '../types'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { ScrollArea } from '@/components/ui/scroll-area'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import 'katex/dist/katex.min.css'
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuTrigger,
} from '@/components/ui/context-menu'
import { ArrowRightLeft, Loader2, Trash2 } from 'lucide-react'
import ArtifactView from './chat-artifact-view'
import { ToolCallOutputList, type ToolCallLike } from './tool-call-output'
import { Artifact } from '../types/artifacts'
import { ChatMessage } from './chat-message'
import { ChatUIView, extractQuestionFromUI } from './chat-ui-view'
import { ArtifactCard } from './artifact-card'
import { SelectionQuoteLayer } from './selection-quote'
import { useSearchParams } from 'react-router-dom'
import { prettyAgentName } from '../hooks/use-chat-sse'
import { UserMessageNavigator } from './user-message-navigator'

// Define a UI-specific message type extending AgentMessage
// Adjust based on actual AgentMessage definition and UI needs
export interface UIAgentMessage {
  ID: number | string // Allow string IDs for placeholders/temporary keys
  messageID?: string
  ChatSessionID: number // Keep consistent naming in UI type, map from session_id
  UserID: number
  AgentID: number
  ParentMessageID: number | null
  role: 'user' | 'assistant' | 'system' | 'tool' | 'summary'
  content: string
  multi_content?: {
    type: string
    text?: string
    name?: string
    image_url?: {
      url: string
      URL: string
    }
    audio_url?: {
      url: string
      URL: string
    }
    file_url?: {
      url: string
      URL: string
    }
    [key: string]: unknown
  }[]
  tokens: number | null
  model_name: string | null
  finish_reason: string | null
  // 执行时间线有序步骤（推理/工具按发生顺序）：历史接口返回；流式自建在 extra.steps。
  // 有 steps 时用 ThoughtTimeline 统一穿插渲染，替代分开的「推理链 + 工具 chips」。
  steps?: MessageStep[] | null
  extra: MessageExtra | null
  CreatedAt: string
  UpdatedAt: string
  DeletedAt?: string | null
  // UI specific fields
  isUser: boolean // Ensure this is always boolean
  timestamp: Date
  isToolLoadingPlaceholder: boolean
  toolInvocations?: { name: string }[] // Add this to hold invoked tool names
  isSearchingDocument?: boolean // Flag for active search UI
  searchedDocumentNames?: string[] | null // Names of the completed searches
  isLoading?: boolean
  isStreaming?: boolean
  // 多 agent：产生该消息的发言 agent 名（单 agent 历史为空）
  agentName?: string
  // 多 agent：该条为「主管→专家」交接标记消息（历史还原交接胶囊用）
  isTransferNotice?: boolean
  // 多 agent：交接 from/to（仅交接标记消息有值）
  transfer?: { from: string; to: string }
  // 生成式 UI(A2UI)：本条为 render_ui 产出的 UI 消息（走 ChatUIView 渲染，不走文本气泡）
  isUI?: boolean
  // 生成式 UI(A2UI)：UI-JSON 组件树（后端历史平铺 ui 字段；实时为已解析对象/兜底字符串）
  ui?: unknown
  // Artifact(Claude 式)：本条为 artifact 指针消息，渲染为可点击卡片打开右侧面板
  isArtifact?: boolean
  artifact?: {
    artifactId: string
    version?: number
    title?: string
    type?: string
    language?: string
  }
}

interface LegacyTool {
  id?: string | number
  name?: string
  content?: string
  output?: string
  arguments?: string
  toolType?: 'knowledge_base' | 'skill' | 'mcp' | 'image_generator' | 'other'
  skillName?: string
  [key: string]: unknown
}

interface MessageExtra {
  toolCalls?: {
    id: string
    type: string
    function?: { name: string; arguments: string }
    name?: string
    arguments?: string
    output?: string
    result?: string
  }[]
  tool_calls?:
    | {
        id: string
        type: string
        name?: string
        arguments?: string
        output?: string
      }
    | {
        id: string
        type: string
        name?: string
        arguments?: string
        output?: string
      }[]
  tools?: LegacyTool[]
  currentToolCall?: {
    id: string
    name: string
    arguments?: string
    displayName?: string
    toolType?: 'knowledge_base' | 'skill' | 'mcp' | 'image_generator' | 'other'
    skillName?: string
    status?: string
    progress?: number
    progressMessage?: string
  }
  processedDocumentNames?: string[] | null
  reasoningContent?: string
  // 流式自建的执行时间线步骤（reasoning/tool 按序），由 SSE 处理写入；优先于历史顶层 steps。
  steps?: MessageStep[]
  [key: string]: unknown
}

interface ChatMessageListProps {
  sessionId: string
  agent: {
    ID: number
    name: string
    initials?: string
    color?: string
    title?: string
  }
  showAvatar?: boolean
  queryKey?: string[] // 自定义查询键，用于公开对话等场景
  allowDelete?: boolean
  /** 生成式 UI(A2UI)：button 点击回调，由上层把 action 文本作为新用户消息发送 */
  onUIAction?: (action: string) => void
  /** 生图图卡「引用」：把该图 URL 带进输入框上方作引用图，下一条消息据此改图 */
  onQuoteImage?: (url: string, label?: string) => void
  /** 选中即引用(Claude Reply 式)：选中消息文字点「引用」，文本作为引用块带进输入框 */
  onQuoteText?: (text: string) => void
  /** 显示普通用户消息的右侧定位进度 */
  showUserMessageNavigator?: boolean
}
// Add ArtifactAutoUpdater component to handle live updates of artifacts
const ArtifactAutoUpdater = ({
  sessionId,
  currentArtifactId,
  currentArtifact,
  setCurrentArtifact,
  setArtifactsVisible,
}: {
  sessionId: string
  currentArtifactId: string
  currentArtifact: Artifact | null
  setCurrentArtifact: (artifact: Artifact) => void
  setArtifactsVisible: (visible: boolean) => void
}) => {
  const [isUpdating, setIsUpdating] = useState(false)
  const updateCountRef = useRef(0)
  const lastContentRef = useRef<string>('') // Track last content to prevent duplicate updates
  const noChangeCountRef = useRef(0) // Track consecutive no-change updates
  const intervalTimerRef = useRef<NodeJS.Timeout | null>(null)
  const lastUpdateTimeRef = useRef<number>(0) // Track last update time to prevent too frequent updates

  // Set up auto-updating for the artifact
  useEffect(() => {
    if (!currentArtifactId || !currentArtifact || !sessionId) return

    // Initialize last content reference
    lastContentRef.current = currentArtifact.content || ''
    noChangeCountRef.current = 0
    updateCountRef.current = 0
    lastUpdateTimeRef.current = Date.now()

    // Function to directly update the artifact content
    const updateArtifactFromDom = () => {
      try {
        // Skip if already updating to prevent recursive updates
        if (isUpdating) return

        // Rate limit updates - only update at most once per second
        const now = Date.now()
        if (now - lastUpdateTimeRef.current < 1000) {
          return
        }

        // Find textarea with our artifact ID
        const textarea = document.querySelector(
          `textarea[data-artifact-id="${currentArtifactId}"]`
        ) as HTMLTextAreaElement | null

        if (textarea) {
          const content = textarea.value

          // Skip empty content
          if (!content || content.trim() === '') return

          // Create a simple content hash to detect real changes
          const contentHash = String(content)
            .split('')
            .reduce((a, b) => {
              a = (a << 5) - a + b.charCodeAt(0)
              return a & a
            }, 0)
            .toString(36)

          const currentContentHash = String(lastContentRef.current)
            .split('')
            .reduce((a, b) => {
              a = (a << 5) - a + b.charCodeAt(0)
              return a & a
            }, 0)
            .toString(36)

          // Check if content has meaningfully changed
          if (content && contentHash !== currentContentHash && content !== lastContentRef.current) {
            // Content has changed - reset the no-change counter
            noChangeCountRef.current = 0

            // Update our reference to prevent duplicate updates
            lastContentRef.current = content
            lastUpdateTimeRef.current = now

            // Rate limit updates
            updateCountRef.current += 1
            if (updateCountRef.current > 20) {
              console.warn('Too many artifact updates, slowing down to prevent loops')
              // Don't return, but slow down by waiting longer
              return
            }

            setIsUpdating(true)

            // Update the artifact
            setCurrentArtifact({
              ...currentArtifact,
              content,
              lastUpdateTime: now,
            })

            // Reset updating state after a delay
            setTimeout(() => {
              setIsUpdating(false)
            }, 500) // Longer timeout to prevent rapid changes
          } else {
            // Content hasn't changed - increment the no-change counter
            noChangeCountRef.current += 1

            // If content hasn't changed after 3 consecutive checks (6+ seconds), stop the updates
            if (noChangeCountRef.current >= 3) {
              if (intervalTimerRef.current) {
                clearInterval(intervalTimerRef.current)
                intervalTimerRef.current = null
              }
            }
          }
        }
      } catch (error) {
        console.error('Error updating artifact:', error)
        setIsUpdating(false)
      }
    }

    // Set up interval for updates every 2 seconds
    intervalTimerRef.current = setInterval(updateArtifactFromDom, 2000)

    // Clean up
    return () => {
      if (intervalTimerRef.current) {
        clearInterval(intervalTimerRef.current)
        intervalTimerRef.current = null
      }
      // Reset update count when unmounting
      updateCountRef.current = 0
      noChangeCountRef.current = 0
      setIsUpdating(false)
    }
  }, [
    currentArtifactId,
    currentArtifact,
    setCurrentArtifact,
    isUpdating,
    sessionId,
    setArtifactsVisible,
  ])

  // This component doesn't render anything - it just manages the updates
  return null
}

// Define a type for the message structure coming from the API, including potential extra fields
type ApiAgentMessage = Partial<AgentMessage> & {
  extra?: MessageExtra | null
  SessionID?: string
  ChatSessionID?: number | string
  UserID?: number
  AgentID?: number
  ParentMessageID?: number | null
  tokens?: number | null
  model_name?: string | null
  finish_reason?: string | null
  steps?: MessageStep[] | null
  UpdatedAt?: string
  DeletedAt?: string | null
  isToolLoadingPlaceholder?: boolean
  isStreaming?: boolean
  isSearchingDocument?: boolean
  agentName?: string | null
  isTransferNotice?: boolean
  transfer?: { from: string; to: string } | null
  isUI?: boolean
  ui?: unknown
  isArtifact?: boolean
  artifact?: {
    artifactId: string
    version?: number
    title?: string
    type?: string
    language?: string
  }
}

// Helper function to convert tool_calls to tools format
function extractSkillNameFromArgs(argumentsText?: string): string | undefined {
  if (!argumentsText || typeof argumentsText !== 'string') return undefined
  try {
    const parsed = JSON.parse(argumentsText)
    const candidates = [
      parsed?.name,
      parsed?.skillName,
      parsed?.arguments?.name,
      parsed?.arguments?.skillName,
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

function detectToolType(
  toolName: string
): 'knowledge_base' | 'skill' | 'mcp' | 'image_generator' | 'other' {
  const normalized = String(toolName || '').toLowerCase()
  if (normalized.includes('knowledge')) return 'knowledge_base'
  if (normalized === 'skill_executor' || normalized.startsWith('skill_')) return 'skill'
  if (normalized.includes('mcp')) return 'mcp'
  if (normalized.includes('image') || normalized.includes('generate')) return 'image_generator'
  return 'other'
}

function convertToolCallsToTools(
  toolCalls: {
    id: string
    type: string
    function?: { name: string; arguments: string }
    name?: string
    arguments?: string
    output?: string
    result?: string
  }[]
): {
  id: string
  name: string
  content?: string
  output?: string
  arguments?: string
  toolType?: 'knowledge_base' | 'skill' | 'mcp' | 'image_generator' | 'other'
  skillName?: string
}[] {
  if (!toolCalls || !Array.isArray(toolCalls)) return []

  return toolCalls.map((toolCall) => {
    // Handle different tool call formats
    // Format 1: Standard OpenAI format with function.name and function.arguments
    if (toolCall.function) {
      const toolType = detectToolType(toolCall.function.name || 'Unknown Tool')
      const argumentsText = toolCall.function.arguments || ''
      return {
        id: toolCall.id,
        name: toolCall.function.name || 'Unknown Tool',
        content: toolCall.result || '',
        output: toolCall.result || '',
        arguments: argumentsText,
        toolType,
        skillName: toolType === 'skill' ? extractSkillNameFromArgs(argumentsText) : undefined,
      }
    }
    // Format 2: Knowledge tool format with direct name and arguments fields
    else if (toolCall.name) {
      const toolType = detectToolType(toolCall.name)
      const argumentsText = toolCall.arguments || ''
      return {
        id: toolCall.id,
        name: toolCall.name,
        content: toolCall.output || '',
        output: toolCall.output || '',
        arguments: argumentsText,
        toolType,
        skillName: toolType === 'skill' ? extractSkillNameFromArgs(argumentsText) : undefined,
      }
    }
    // Default fallback
    return {
      id: toolCall.id,
      name: 'Unknown Tool',
      content: '',
    }
  })
}

export function ChatMessageList({
  sessionId,
  showAvatar = false,
  queryKey: customQueryKey,
  allowDelete = true,
  onUIAction,
  onQuoteImage,
  onQuoteText,
  showUserMessageNavigator = false,
}: ChatMessageListProps) {
  const scrollAreaRef = useRef<HTMLDivElement>(null)
  const queryClient = useQueryClient()
  const [currentArtifact, setCurrentArtifact] = useState<Artifact | null>(null)
  const [artifactsVisible, setArtifactsVisible] = useState(false)
  const [messageStartTimes, setMessageStartTimes] = useState<Record<string | number, number>>({})
  // Add state to track auto-scrolling
  const [autoScroll, setAutoScroll] = useState(true)
  const isUserScrollingRef = useRef(false)
  const scrollTimeoutRef = useRef<NodeJS.Timeout | null>(null)
  const lastScrollTop = useRef<number>(0)
  const hasInitiallyScrolledRef = useRef(false) // Add this to track initial scroll

  // Local state for artifact preview
  const [showArtifactPreview, setShowArtifactPreview] = useState(false)

  // 检查URL查询参数中的isNew标志
  const [queryParams] = useSearchParams()
  const isNew = queryParams.get('isNew') === 'true'

  // 当没有sessionId且有isNew参数时，清空相关的查询缓存
  useEffect(() => {
    if (!sessionId && isNew) {
      // 只清「新对话」自己的空 key 缓冲。
      // 早先这里用 removeQueries(['chatMessages']) 前缀匹配，把所有会话的消息缓存一起删了——
      // 于是「A 正在流式 → 点新建对话 → 切回 A」时 A 的缓存已被抹掉，SSE 后续事件按消息 ID
      // 找不到目标气泡，回复永久丢失，页面一片空白。
      //
      // 并且：首轮正在飞的时候连空 key 也不能清。带 ?msg= 的深链(业务插件的一键跳转入口)会在
      // 挂载期就把首条消息发出去，乐观消息(含 isStreaming 的 assistant 气泡)此刻正躺在空 key 上。
      // 清掉它，后面「空 key → 新会话 key」的迁移就搬不到东西，新 key 只剩服务端历史(没有本轮
      // 气泡)，SSE delta 再按气泡 ID 去 map 全部落空 → 首轮回复整轮不显示，刷新一次才出来。
      const buffered = queryClient.getQueryData<AgentMessage[]>(['chatMessages', ''])
      const turnInFlight = Array.isArray(buffered) && buffered.some((m) => m.isStreaming)
      if (!turnInFlight) {
        queryClient.removeQueries({ queryKey: ['chatMessages', ''], exact: true })
        queryClient.removeQueries({ queryKey: ['messageStartTimes', ''], exact: true })
      }

      // 重置本地状态
      setMessageStartTimes({})
      setCurrentArtifact(null)
      setArtifactsVisible(false)
      setShowArtifactPreview(false)
    }
  }, [sessionId, isNew, queryClient])

  // Fetch message start times from the query cache
  const cachedStartTimes = useMemo(
    () =>
      queryClient.getQueryData<Record<string | number, number>>(['messageStartTimes', sessionId]) ||
      {},
    [queryClient, sessionId]
  )

  // When current artifact changes, update local preview state
  // BUT DON'T automatically show it if it's been manually closed
  useEffect(() => {
    if (currentArtifact && !showArtifactPreview) {
      setShowArtifactPreview(true)
    }
  }, [currentArtifact, showArtifactPreview])

  // Close artifacts panel when mounting this component or when sessionId changes
  useEffect(() => {
    setArtifactsVisible(false)
    setCurrentArtifact(null)
    setShowArtifactPreview(false)
  }, [sessionId])

  // Fetch messages using Tanstack Query
  // 使用自定义 queryKey 或默认的 chatMessages queryKey
  const effectiveQueryKey = useMemo(
    () => customQueryKey || ['chatMessages', sessionId],
    [customQueryKey, sessionId]
  )
  const { data: messagesData, error } = useQuery({
    queryKey: effectiveQueryKey,
    // 走统一 queryFn：流式中不拉服务端历史，避免把本轮乐观消息冲掉(切走再切回来变空白)
    queryFn: () => fetchChatMessages(queryClient, sessionId!),
    enabled: !!sessionId && !customQueryKey, // 如果有自定义 queryKey，则不使用默认的 queryFn（数据由外部管理）
    select: (data: AgentMessage[]) => {
      return data
    },
  })

  // 当没有sessionId且有isNew参数时，返回空的消息数组
  // isNew 只代表「进来时是新对话」，不代表现在没内容：首轮消息发出后，乐观消息就躺在空 key 上，
  // 此时若仍强制空态，用户发完消息看到的是一片空白(会话 id 到位、视图切到真实 key 才恢复)。
  const shouldShowEmptyState = !sessionId && isNew && !(messagesData && messagesData.length > 0)

  // Map the result of useQuery to the final UIAgentMessage structure
  const messages: UIAgentMessage[] = useMemo(
    () =>
      shouldShowEmptyState
        ? []
        : (messagesData as ApiAgentMessage[])?.map((apiMsg, index): UIAgentMessage => {
            const messageID = apiMsg.messageID
            const id = messageID ?? apiMsg.ID ?? `temp-message-${index}-${sessionId}`
            const createdAt = (apiMsg as AgentMessage).CreatedAt ?? new Date().toISOString()
            const timestamp = apiMsg.CreatedAt ? new Date(apiMsg.CreatedAt) : new Date()

            const role = (apiMsg as AgentMessage).role ?? 'assistant'

            if (
              (apiMsg.extra?.toolCalls && !apiMsg.extra.tools) ||
              (role === 'assistant' && apiMsg.extra?.tool_calls && !apiMsg.extra.tools)
            ) {
              if (apiMsg.extra.toolCalls) {
                apiMsg.extra.tools = convertToolCallsToTools(apiMsg.extra.toolCalls)
              } else if (apiMsg.extra.tool_calls) {
                apiMsg.extra.tools = convertToolCallsToTools(
                  Array.isArray(apiMsg.extra.tool_calls)
                    ? apiMsg.extra.tool_calls
                    : [apiMsg.extra.tool_calls]
                )
              }
            }

            let content = ''
            const multiContent = (apiMsg as AgentMessage).multi_content

            if (multiContent && Array.isArray(multiContent) && multiContent.length > 0) {
              content = multiContent
                .filter((item) => item.type === 'text' && item.text)
                .map((item) => item.text)
                .join('\n')
            } else {
              content = (apiMsg as AgentMessage).content || ''
            }

            let toolInvocations: { name: string }[] | undefined
            const toolCalls = apiMsg.extra?.toolCalls
            const legacyTools = apiMsg.extra?.tools
            if (
              role === 'assistant' &&
              toolCalls &&
              Array.isArray(toolCalls) &&
              toolCalls.length > 0
            ) {
              toolInvocations = toolCalls.map((call) => ({
                name: call.function?.name || 'Unknown Tool',
              }))
            } else if (
              role === 'assistant' &&
              legacyTools &&
              Array.isArray(legacyTools) &&
              legacyTools.length > 0
            ) {
              const uniqueToolNames = new Map<string | number, string>()
              legacyTools.forEach((tool: LegacyTool) => {
                const toolId = tool?.id
                const toolName = tool?.name

                if (
                  toolId != null &&
                  toolName &&
                  typeof toolName === 'string' &&
                  !uniqueToolNames.has(toolId)
                ) {
                  const cleanedName = toolName
                    .split('\n')[0]
                    .replace(/^[#\s]+/, '')
                    .trim()

                  if (cleanedName.length > 0) {
                    uniqueToolNames.set(toolId, cleanedName)
                  }
                }
              })

              if (uniqueToolNames.size > 0) {
                toolInvocations = Array.from(uniqueToolNames.values()).map((name) => ({ name }))
              }
            }

            const isSearchingDocument = apiMsg.isSearchingDocument ?? false
            const searchedDocumentNames = apiMsg.extra?.processedDocumentNames ?? null

            // 多 agent：历史还原。后端 history 顶层透传 agentName / isTransferNotice / transfer，
            // 这里映射成与 SSE 实时（use-chat-sse）一致的字段，确保回看对话也能渲染
            // 「↔ 已交接给 X」交接胶囊 + 每条助手消息的发言 agent 标签。
            const agentName = apiMsg.agentName ? prettyAgentName(apiMsg.agentName) : undefined
            const isTransferNotice = apiMsg.isTransferNotice ?? false
            const transfer = apiMsg.transfer
              ? {
                  from: prettyAgentName(apiMsg.transfer.from),
                  to: prettyAgentName(apiMsg.transfer.to),
                }
              : undefined

            // 生成式 UI(A2UI)：后端历史平铺 isUI/ui；实时缓存也写入这两个字段。
            const isUI = apiMsg.isUI ?? false
            const ui = apiMsg.ui

            // Artifact(Claude 式)：后端历史平铺 isArtifact/artifact；实时缓存也写入。
            const isArtifact = apiMsg.isArtifact ?? false
            const artifact = apiMsg.artifact ?? undefined

            // 执行时间线步骤：流式时由 SSE 自建在 extra.steps（实时穿插），优先；
            // 历史回看走后端落库的顶层 steps。有 steps 时 ChatMessage 用 ThoughtTimeline 统一渲染。
            const steps =
              (Array.isArray(apiMsg.extra?.steps) && apiMsg.extra?.steps) ||
              (Array.isArray(apiMsg.steps) ? apiMsg.steps : null)

            return {
              ID: id,
              messageID,
              ChatSessionID: Number(apiMsg.ChatSessionID ?? 0),
              UserID: apiMsg.UserID ?? 0,
              AgentID: apiMsg.AgentID ?? 0,
              ParentMessageID: apiMsg.ParentMessageID ?? null,
              role,
              content,
              multi_content: multiContent ?? [],
              tokens: apiMsg.tokens ?? null,
              model_name: apiMsg.model_name ?? null,
              finish_reason: apiMsg.finish_reason ?? null,
              steps,
              extra: apiMsg.extra ?? null,
              CreatedAt: createdAt,
              UpdatedAt: apiMsg.UpdatedAt ?? createdAt,
              DeletedAt: apiMsg.DeletedAt ?? null,
              isUser: role === 'user',
              timestamp,
              isToolLoadingPlaceholder: apiMsg.isToolLoadingPlaceholder ?? false,
              toolInvocations,
              isSearchingDocument,
              searchedDocumentNames,
              isStreaming: apiMsg.isStreaming ?? false,
              agentName,
              isTransferNotice,
              transfer,
              isUI,
              ui,
              isArtifact,
              artifact,
            }
          }) || [],
    [messagesData, sessionId, shouldShowEmptyState]
  )
  const userMessageIndexes = useMemo(
    () =>
      messages.reduce<number[]>((indexes, message, index) => {
        if (message.role === 'user' && !message.isUI) indexes.push(index)
        return indexes
      }, []),
    [messages]
  )

  const navigateToUserMessage = useCallback((messageIndex: number) => {
    const viewport = scrollAreaRef.current?.querySelector<HTMLElement>(
      '[data-radix-scroll-area-viewport]'
    )
    const target = scrollAreaRef.current?.querySelector<HTMLElement>(
      `[data-user-message-index="${messageIndex}"]`
    )
    if (!viewport || !target) return

    const viewportRect = viewport.getBoundingClientRect()
    const targetRect = target.getBoundingClientRect()
    const top =
      viewport.scrollTop + targetRect.top - viewportRect.top - viewport.clientHeight * 0.18
    const reduceMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
    viewport.scrollTo({ top: Math.max(0, top), behavior: reduceMotion ? 'auto' : 'smooth' })
  }, [])

  // 重新生成：定位最后一条「可重发」的 AI 消息，以及要重发的上一条用户消息（文本 + 落库 ID）
  const regenerateInfo = useMemo(() => {
    let lastUserText = ''
    let lastUserMessageID: string | null = null
    let lastAssistantId: string | number | null = null
    let lastAssistantMessageID: string | null = null
    for (const m of messages) {
      if (m.isUI || m.isArtifact || m.isTransferNotice || m.isToolLoadingPlaceholder) continue
      if (m.isUser) {
        if (m.content && m.content.trim()) {
          lastUserText = m.content
          lastUserMessageID = typeof m.messageID === 'string' ? m.messageID : null
        }
        continue
      }
      // AI 消息：记录最近一条非空、非流式的
      const hasText = m.content && m.content.trim() && m.content !== '正在思考中...'
      if (hasText && !m.isStreaming) {
        lastAssistantId = m.ID
        lastAssistantMessageID = typeof m.messageID === 'string' ? m.messageID : null
      }
    }
    return { lastUserText, lastUserMessageID, lastAssistantId, lastAssistantMessageID }
  }, [messages])

  // 是否有消息正在流式生成：跳动 sparkle 只属于生成中的那条，其他消息流式期间不显示静态收尾标
  const hasActiveStream = useMemo(() => messages.some((m) => m.isStreaming), [messages])

  // 重新生成：必须先把「上一条 AI 回答 + 上一条用户提问」从库里删掉，再以同样的用户文本重新发起，
  // 否则后端 GetHistory 会把旧回答和重复提问一起喂给模型（模型会发现"这题问过了"并复读旧答案，业务逻辑错误）。
  // 删除是软删(deleted_at)，需等服务端删完再重发，保证本轮历史干净、不重复。
  const handleRegenerate = useCallback(async () => {
    const { lastUserText, lastUserMessageID, lastAssistantMessageID } = regenerateInfo
    if (!onUIAction || !lastUserText) return
    try {
      if (lastAssistantMessageID) await deleteAgentMessage(lastAssistantMessageID)
      if (lastUserMessageID) await deleteAgentMessage(lastUserMessageID)
    } catch (error) {
      console.error('重新生成前清理旧消息失败:', error)
    }
    // 同步清掉本地缓存里这两条，避免重发时短暂出现重复
    queryClient.setQueryData(
      effectiveQueryKey,
      (oldData: ApiAgentMessage[] | undefined): ApiAgentMessage[] =>
        (oldData || []).filter(
          (m) => m.messageID !== lastAssistantMessageID && m.messageID !== lastUserMessageID
        )
    )
    onUIAction(lastUserText)
  }, [regenerateInfo, onUIAction, queryClient, effectiveQueryKey])

  // --- Mutations ---
  const deleteMessageMutation = useMutation({
    mutationFn: (variables: { messageID: string }) => deleteAgentMessage(variables.messageID),
    onSuccess: (_, variables) => {
      // Optimistically remove the message from the cached array
      queryClient.setQueryData(
        effectiveQueryKey,
        (oldData: ApiAgentMessage[] | undefined): ApiAgentMessage[] => {
          if (!oldData) return []
          // Filter the original API data structure
          return oldData.filter((msg) => msg.messageID !== variables.messageID)
        }
      )
      // Note: We might need to invalidate the query instead of just setting data
      // if the select/map logic is complex or relies on external factors.
      // queryClient.invalidateQueries({ queryKey: ["chatMessages", sessionId] });
    },
    onError: (error) => {
      console.error('Error deleting message:', error)
      // Add user feedback (e.g., toast notification)
    },
  })

  // Track when messages start streaming - merge with cached start times
  useEffect(() => {
    if (messagesData && Array.isArray(messagesData)) {
      const newStartTimes: Record<string | number, number> = {
        ...messageStartTimes,
        ...cachedStartTimes, // Include cached start times from query cache
      }
      let hasUpdates = false

      ;(messagesData as ApiAgentMessage[]).forEach((msg) => {
        const messageKey = msg.messageID ?? msg.ID
        // If this is a new streaming message and we haven't tracked its start time yet
        if (
          messageKey != null &&
          msg.isStreaming &&
          msg.role === 'assistant' &&
          !newStartTimes[messageKey]
        ) {
          newStartTimes[messageKey] = Date.now()
          hasUpdates = true
        }
      })

      if (hasUpdates) {
        setMessageStartTimes(newStartTimes)
      }
    }
  }, [messagesData, messageStartTimes, cachedStartTimes])

  // Add scrollToBottom function
  const scrollToBottom = useCallback(
    (force: boolean = false) => {
      if (!autoScroll && !force) {
        return
      }
      if (isUserScrollingRef.current && !force) {
        return
      }

      requestAnimationFrame(() => {
        const scrollElement = scrollAreaRef.current?.querySelector(
          '[data-radix-scroll-area-viewport]'
        )
        if (scrollElement) {
          const beforeScroll = scrollElement.scrollTop
          const { scrollHeight, clientHeight } = scrollElement

          // If force is true but we're far from bottom, still skip (unless it's a new message)
          if (force && beforeScroll < scrollHeight - clientHeight - 500) {
            return
          }

          // Correct calculation: scroll to bottom means scrollTop = scrollHeight - clientHeight
          const targetScroll = scrollHeight - clientHeight
          scrollElement.scrollTop = targetScroll
        }
      })
    },
    [autoScroll]
  )

  // Handle scroll events to detect user scrolling
  const handleScroll = useCallback(
    (e: React.UIEvent<HTMLDivElement>) => {
      const target = e.target as HTMLDivElement
      const { scrollTop, scrollHeight, clientHeight } = target
      const distanceFromBottom = scrollHeight - scrollTop - clientHeight

      // Use a very small threshold for "at bottom" to be precise
      const isAtBottom = distanceFromBottom < 5

      // Detect if user is scrolling
      const isScrolling = scrollTop !== lastScrollTop.current

      // Update auto-scroll state based on position
      if (isAtBottom && !isUserScrollingRef.current) {
        // Re-enable auto-scroll only if we're truly at bottom and not during user interaction
        if (!autoScroll) {
          setAutoScroll(true)
          target.setAttribute('data-auto-scroll', 'true')
        }
      } else if (!isAtBottom && isScrolling) {
        // Disable auto-scroll immediately if user scrolled away from bottom
        if (autoScroll) {
          setAutoScroll(false)
          target.setAttribute('data-auto-scroll', 'false')
        }
      }

      lastScrollTop.current = scrollTop
    },
    [autoScroll]
  )

  // Detect user interaction
  const handleUserInteraction = useCallback(() => {
    isUserScrollingRef.current = true

    // Clear the flag after a short delay
    if (scrollTimeoutRef.current) {
      clearTimeout(scrollTimeoutRef.current)
    }
    scrollTimeoutRef.current = setTimeout(() => {
      isUserScrollingRef.current = false
    }, 1000) // Increased to 1 second to give more time for scroll events
  }, [])

  // Scroll to bottom when messages change or when streaming
  useEffect(() => {
    if (messages.length === 0) return

    const getViewport = () =>
      scrollAreaRef.current?.querySelector(
        '[data-radix-scroll-area-viewport]'
      ) as HTMLElement | null

    // 初次进入会话：消息是异步加载的，等它们真正渲染出来后再「直接跳到最后一条」。
    // 这里绕过 scrollToBottom 的「距底>500px 就跳过」防抖守卫(那是给流式防打断用的)，
    // 否则长对话初次进入时滚动条在顶部、离底很远，会被守卫拦下而停在顶部。
    if (!hasInitiallyScrolledRef.current) {
      const jump = () => {
        const el = getViewport()
        if (el) el.scrollTop = el.scrollHeight - el.clientHeight
      }
      requestAnimationFrame(jump)
      // 兜底：代码块/表格/图片等较晚布局完成后再跳一次，确保停在最后一条
      setTimeout(jump, 120)
      hasInitiallyScrolledRef.current = true
      setAutoScroll(true)
      return
    }

    // 已完成初次定位：仅在流式且用户停留在底部附近时跟随滚动
    if (isUserScrollingRef.current) return

    const hasStreamingMessage = messages.some((msg) => msg.isStreaming)
    if (hasStreamingMessage && autoScroll) {
      const scrollElement = getViewport()
      if (scrollElement) {
        const { scrollTop, scrollHeight, clientHeight } = scrollElement
        const isNearBottom = scrollHeight - scrollTop - clientHeight < 150
        if (isNearBottom) {
          scrollToBottom()
        }
      } else {
        scrollToBottom()
      }
    }
  }, [messages, scrollToBottom, autoScroll])

  // Sync autoScroll state to data attribute
  useEffect(() => {
    const scrollElement = scrollAreaRef.current?.querySelector('[data-radix-scroll-area-viewport]')
    if (scrollElement) {
      scrollElement.setAttribute('data-auto-scroll', autoScroll.toString())
    }
  }, [autoScroll])

  // 切换会话时重置滚动状态：清掉「用户正在滚动」标记、重置「初次定位」标记，
  // 并恢复自动跟随。真正的初次「跳到最后一条」由上面的 messages effect 在消息加载后执行
  // （不能在这里用定时器滚动：消息是异步的，定时器到点时往往还没渲染，会滚错位置/停在顶部）。
  useEffect(() => {
    isUserScrollingRef.current = false
    hasInitiallyScrolledRef.current = false
    setAutoScroll(true)
  }, [sessionId])

  // Cleanup scroll timeout on unmount
  useEffect(() => {
    return () => {
      if (scrollTimeoutRef.current) {
        clearTimeout(scrollTimeoutRef.current)
      }
    }
  }, [])

  if (error) {
    console.error('Error fetching messages:', error)
    // 如果是新会话状态，不显示错误，而是显示空状态
    if (shouldShowEmptyState) {
      return <div className="flex-1 p-4 text-muted-foreground text-center">开始新的对话...</div>
    }
    return <div className="flex-1 p-4 text-destructive">Error loading messages.</div>
  }

  return (
    <div className="relative h-full flex flex-col overflow-hidden">
      {/* 选中即引用：选区落在消息列表内时浮出「引用」按钮 */}
      {onQuoteText && <SelectionQuoteLayer containerRef={scrollAreaRef} onQuote={onQuoteText} />}
      {/*
        Radix ScrollArea 的 viewport 内会包一层 `display:table` 的 div（内联样式），
        table 是 shrink-to-fit：宽度取内容的 max-content，于是里面 `max-w-5xl` 的消息列
        恒定撑到 1024px。视口比 1024 宽时看不出来，一旦右侧开了造物面板把对话区压窄，
        消息就横向溢出被裁掉、看着像"被造物面板遮住"。强制这层为 block 即可跟随视口宽度。
      */}
      <ScrollArea
        className="h-full bg-muted/10 chat-message-list-scroll-area w-full [&_[data-radix-scroll-area-viewport]>div]:block!"
        ref={scrollAreaRef}
        onScrollCapture={handleScroll}
        onWheelCapture={handleUserInteraction}
        onTouchMoveCapture={handleUserInteraction}
      >
        <div className="mx-auto flex min-h-full w-full max-w-5xl flex-col justify-end gap-4 px-4 pb-16 pt-4 sm:px-6">
          {messages.map((message: UIAgentMessage, messageIndex) => {
            // 生成式 UI(A2UI)：ui 消息走 ChatUIView 渲染，不走普通文本气泡。
            // question 提问不进消息流——由聊天页(ChatContent/StandaloneChatContent)
            // 在输入框正上方渲染 Claude 式提问面板，回答后自然消失。
            if (message.isUI) {
              if (extractQuestionFromUI(message.ui)) return null
              return (
                <div key={message.ID} className="flex w-full justify-start px-4">
                  <ChatUIView ui={message.ui} onAction={onUIAction} />
                </div>
              )
            }

            // Artifact(Claude 式)：渲染为可点击卡片，点击打开右侧版本面板。
            if (message.isArtifact && message.artifact) {
              return (
                <div key={message.ID} className="flex w-full justify-start px-4">
                  <ArtifactCard artifact={message.artifact} />
                </div>
              )
            }

            // 多 agent：交接标记消息渲染为居中胶囊「↔ 已交接给 X」，与 SSE 实时（chat-panel）一致。
            if (message.isTransferNotice) {
              const transferTo = message.transfer?.to
              return (
                <div
                  key={message.ID}
                  className="flex w-full items-center justify-center gap-2 py-1"
                >
                  <div className="flex items-center gap-1.5 rounded-full border bg-muted/60 px-3 py-1 text-xs text-muted-foreground">
                    <ArrowRightLeft className="h-3 w-3" />
                    <span>{transferTo ? `已交接给 ${transferTo}` : '已交接'}</span>
                  </div>
                </div>
              )
            }

            const hasDeletableId =
              allowDelete && typeof message.messageID === 'string' && message.messageID.length > 0
            const startTime = messageStartTimes[message.ID] || cachedStartTimes[message.ID]

            return (
              <ContextMenu key={message.ID}>
                <ContextMenuTrigger
                  disabled={message.isToolLoadingPlaceholder}
                  data-user-message-index={message.role === 'user' ? messageIndex : undefined}
                >
                  {/* 「正在使用工具...」占位只在没有 steps 时间线时兜底显示——
                      时间线里的工具步骤(名字+参数+转圈)已经是更好的多步骤演示，占位行是重复。 */}
                  {message.isToolLoadingPlaceholder &&
                  !(message.steps && message.steps.length > 0) ? (
                    <span className="flex items-center text-muted-foreground text-sm ml-2">
                      <Loader2 className="h-4 w-4 mr-2 inline-block animate-spin" />
                      正在使用工具...
                    </span>
                  ) : // 有 steps 时，工具与推理已由 ChatMessage 内的 ThoughtTimeline 统一穿插渲染，
                  // 这里不再单独渲染旧的工具产出列表（避免重复）。
                  message.steps && message.steps.length > 0 ? null : message.extra?.tools &&
                    message.extra.tools.length > 0 ? (
                    // 工具产出留痕：可折叠展示每个工具调用的产出(output，空则退而展示 arguments)；
                    // transfer_to_agent 由 ToolCallOutputList 内部过滤(交接已由交接胶囊体现)。
                    <ToolCallOutputList
                      tools={message.extra.tools as ToolCallLike[]}
                      className="ml-2 mb-2"
                    />
                  ) : message.extra?.tool_calls ? (
                    <ToolCallOutputList
                      tools={
                        (Array.isArray(message.extra.tool_calls)
                          ? message.extra.tool_calls
                          : [message.extra.tool_calls]) as ToolCallLike[]
                      }
                      className="ml-2 mb-2"
                    />
                  ) : null}
                  <ChatMessage
                    message={message}
                    sessionId={sessionId}
                    setArtifactsVisible={setArtifactsVisible}
                    setCurrentArtifact={setCurrentArtifact}
                    messageStartTime={startTime}
                    showAvatar={showAvatar}
                    hasActiveStream={hasActiveStream}
                    allowPluginActions={allowDelete}
                    onRegenerate={
                      onUIAction &&
                      message.ID === regenerateInfo.lastAssistantId &&
                      regenerateInfo.lastUserText
                        ? handleRegenerate
                        : undefined
                    }
                    onRegenerateImage={
                      onUIAction ? (prompt: string) => onUIAction(prompt) : undefined
                    }
                    onQuoteImage={onQuoteImage}
                  />
                </ContextMenuTrigger>
                {!message.isToolLoadingPlaceholder && hasDeletableId && (
                  <ContextMenuContent>
                    <ContextMenuItem
                      onClick={() => {
                        if (message.messageID) {
                          deleteMessageMutation.mutate({
                            messageID: message.messageID,
                          })
                        } else {
                          console.warn('Attempted to delete message without messageID:', message)
                        }
                      }}
                    >
                      <Trash2 className="h-4 w-4 mr-2" />
                      删除消息
                    </ContextMenuItem>
                  </ContextMenuContent>
                )}
              </ContextMenu>
            )
          })}
        </div>
      </ScrollArea>

      {showUserMessageNavigator && (
        <UserMessageNavigator
          messageIndexes={userMessageIndexes}
          onNavigate={navigateToUserMessage}
        />
      )}

      {/* Show the artifact view if an artifact is selected */}
      {showArtifactPreview && currentArtifact && (
        <ArtifactView
          artifact={currentArtifact}
          onClose={() => {
            setShowArtifactPreview(false)
            setCurrentArtifact(null)
          }}
        />
      )}

      {/* Add the auto-updater when artifacts are visible */}
      {(showArtifactPreview || artifactsVisible) && currentArtifact && (
        <ArtifactAutoUpdater
          sessionId={sessionId}
          currentArtifactId={currentArtifact.id}
          currentArtifact={currentArtifact}
          setCurrentArtifact={setCurrentArtifact}
          setArtifactsVisible={setArtifactsVisible}
        />
      )}
    </div>
  )
}
