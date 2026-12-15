/**
 * 独立聊天内容组件
 * 支持两种模式：内部模式（已登录用户）和公开模式（匿名用户）
 */
import { useState, useEffect, useCallback, useMemo, useRef } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Bot, Loader2 } from 'lucide-react'

import { ChatMessageList, type UIAgentMessage } from './chat-message-list'
import { ShadcnChatInput } from './shadcn-chat-input'
import { PublicChatInput } from './public-chat-input'
import { AgentVariableFill } from './agent-variable-fill'
import { AgentQuestionPanel } from './agent-question-panel'
import { extractQuestionFromUI } from './chat-ui-view'

// Internal APIs
import { getAgentById, getAgentSessionBySessionID } from '../api'
import { fetchChatMessages } from '../utils/message-history-query'
import type { AgentResponse, AgentVariable, MessageResponse as AgentMessage } from '../types'
import { getAllModels } from '@/plugins/model-manager/api/model-new'
import type { AllModelInfo } from '@/plugins/model-manager/types'

// Public APIs
import { getPublicAgentInfo, getPublicMessages } from '../api/public-chat'

// 统一的 Agent 信息类型
interface AgentInfo {
  ID: number
  uuid: string
  name: string
  avatar?: string | null
  description?: string | null
  // 生图模型(mm_model DB ID)：非空 → 输入框显示 @主体/图片模式入口
  imageGenLLMID?: string | number | null
  llmID?: string | number | null
  llm?: {
    reasoning?: boolean | null
    reasoningEffortSupported?: boolean | null
    claudeEffortSupported?: boolean | null
  } | null
}

export interface StandaloneChatContentProps {
  /** Agent UUID */
  agentUUID: string
  /** 模式: internal = 内部已登录用户, public = 公开匿名用户 */
  mode: 'internal' | 'public'
  /** 公开模式：分享码（token），来自 URL ?code=，用于建会话 */
  shareCode?: string
  /** 公开模式：已通过校验的访问口令 */
  password?: string
  /** 初始 session ID (可选) */
  initialSessionId?: string | null
  /** 调试会话（编辑页调试与预览）：后端建 is_debug 会话，不入会话列表/不入记忆，也不改 document.title */
  isDebug?: boolean
  /** session 创建后的回调 */
  onSessionCreated?: (sessionId: string) => void
  /** 第一轮对话完成后的回调 (用于刷新对话列表) */
  onFirstReplyComplete?: () => void
  /** 空闲时收为紧凑胶囊，聚焦或有草稿时展开完整编辑器 */
  focusExpandableComposer?: boolean
  /** 在聊天右侧显示按用户消息数量生成的定位进度 */
  showUserMessageNavigator?: boolean
}

export function StandaloneChatContent({
  agentUUID,
  mode,
  shareCode,
  password,
  initialSessionId,
  isDebug,
  onSessionCreated,
  onFirstReplyComplete,
  focusExpandableComposer,
  showUserMessageNavigator,
}: StandaloneChatContentProps) {
  const queryClient = useQueryClient()
  const [sessionId, setSessionId] = useState<string>(initialSessionId || '')
  const [agentInfo, setAgentInfo] = useState<AgentInfo | null>(null)
  const [isInternalStreaming, setIsInternalStreaming] = useState(false)
  const [isPublicStreaming, setIsPublicStreaming] = useState(false)
  // 开场变量填写值：新对话欢迎区填写，随首条消息提交并持久化到会话
  const [variableValues, setVariableValues] = useState<Record<string, string>>({})

  // 获取 Agent 信息 - 内部模式
  const {
    data: internalAgentData,
    isLoading: isLoadingInternalAgent,
    error: internalAgentError,
  } = useQuery({
    queryKey: ['agent', agentUUID],
    queryFn: () => getAgentById(agentUUID),
    enabled: mode === 'internal' && !!agentUUID,
    staleTime: 1000 * 60 * 5,
  })

  // 获取 Agent 信息 - 公开模式
  const {
    data: publicAgentData,
    isLoading: isLoadingPublicAgent,
    error: publicAgentError,
  } = useQuery({
    queryKey: ['publicAgentInfo', agentUUID],
    queryFn: () => getPublicAgentInfo(agentUUID),
    enabled: mode === 'public' && !!agentUUID,
    staleTime: 1000 * 60 * 5,
  })

  // 获取消息历史（内部模式）
  useQuery<AgentMessage[]>({
    queryKey: ['chatMessages', sessionId],
    queryFn: () => fetchChatMessages(queryClient, sessionId),
    enabled: mode === 'internal' && !!sessionId && !isInternalStreaming,
    staleTime: 0,
  })

  // 独立对话也要读取会话级模型 override，否则重新打开后会丢失用户手动切换的模型。
  const { data: internalSessionData } = useQuery({
    queryKey: ['agentSession', sessionId],
    queryFn: () => getAgentSessionBySessionID({ sessionID: sessionId }),
    enabled: mode === 'internal' && !!sessionId,
  })

  // 把 Agent 配置的模型作为新会话的默认展示与实际生效模型。
  const { data: internalModels = [] } = useQuery<AllModelInfo[]>({
    queryKey: ['all-models', 'llm'],
    queryFn: () => getAllModels('llm'),
    enabled: mode === 'internal',
    staleTime: 5 * 60 * 1000,
  })

  // 获取消息历史（公开模式）
  useQuery<AgentMessage[]>({
    queryKey: ['publicChatMessages', sessionId],
    queryFn: () => getPublicMessages(sessionId),
    enabled: mode === 'public' && !!sessionId && !isPublicStreaming,
    staleTime: 0,
  })

  // 统一处理 Agent 数据
  useEffect(() => {
    if (mode === 'internal' && internalAgentData) {
      const agent = internalAgentData as AgentResponse
      setAgentInfo({
        ID: agent.ID || 0,
        uuid: agent.uuid || agentUUID,
        name: agent.name || 'AI 助手',
        avatar: agent.avatar,
        description: null,
        llmID: agent.llmID,
        llm: agent.llm,
      })
    } else if (mode === 'public' && publicAgentData) {
      setAgentInfo({
        ID: 0, // 公开模式不需要 ID
        uuid: publicAgentData.uuid || agentUUID,
        name: publicAgentData.name || 'AI 助手',
        avatar: publicAgentData.avatar,
        description: publicAgentData.description,
        llm: publicAgentData.llm,
      })
    }
  }, [mode, internalAgentData, publicAgentData, agentUUID])

  // 同步外部传入的 sessionId
  useEffect(() => {
    setSessionId(initialSessionId ?? '')
  }, [initialSessionId])

  // 浏览器标签标题：用 agent 名区分多个独立窗口（调试面板内嵌时不抢标题）
  useEffect(() => {
    if (agentInfo?.name && !isDebug) {
      document.title = `${agentInfo.name} · 对话`
    }
  }, [agentInfo?.name, isDebug])

  // 输入框注册「直接发送文本」方法：A2UI button / 重新生成 复用
  const sendTextRef = useRef<((text: string) => void) | null>(null)
  // 选中即引用(Claude Reply 式)：仅 internal 模式(ShadcnChatInput)支持
  const quoteTextRef = useRef<((text: string) => void) | null>(null)
  const handleUIAction = useCallback((action: string) => {
    sendTextRef.current?.(action)
  }, [])

  // 处理 session ID 创建回调
  const handleSessionIdCreated = useCallback(
    (newSessionId: string) => {
      setSessionId(newSessionId)
      onSessionCreated?.(newSessionId)
    },
    [onSessionCreated]
  )

  // 订阅消息数据变化，用于判断是否显示欢迎界面
  const messagesQueryKey =
    mode === 'public' ? ['publicChatMessages', sessionId] : ['chatMessages', sessionId]

  const { data: messages = [] } = useQuery<AgentMessage[]>({
    queryKey: messagesQueryKey,
    queryFn: async () => [],
    enabled: false, // 不自动获取，只订阅缓存变化
  })

  const hasMessages = messages.length > 0

  // AI 提问面板(Claude 式)：最后一条「用户尚未回复」的 question ui 消息 → 输入框上方等宽渲染
  const [dismissedQuestionKey, setDismissedQuestionKey] = useState<string | number | null>(null)
  useEffect(() => setDismissedQuestionKey(null), [sessionId])
  const activeQuestion = useMemo(() => {
    const msgs = (messages as unknown as UIAgentMessage[]) || []
    for (let i = msgs.length - 1; i >= 0; i--) {
      const m = msgs[i]
      if (m.role === 'user') return null
      if (m.isUI) {
        const q = extractQuestionFromUI(m.ui)
        if (q) return { key: (m.ID ?? i) as string | number, q }
      }
    }
    return null
  }, [messages])

  // 开场变量定义（内部/公开模式各自的 agent 数据源）
  const variableDefs: AgentVariable[] =
    (mode === 'internal'
      ? (internalAgentData as AgentResponse | undefined)?.variables
      : publicAgentData?.variables) || []

  // 加载状态
  const isLoading = mode === 'internal' ? isLoadingInternalAgent : isLoadingPublicAgent
  const error = mode === 'internal' ? internalAgentError : publicAgentError
  const configuredModelId = Number(agentInfo?.llmID)
  const defaultModel =
    Number.isFinite(configuredModelId) && configuredModelId > 0
      ? (internalModels.find((model) => model.id === configuredModelId) ?? null)
      : null

  if (isLoading) {
    return (
      <div className="flex-1 flex items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
      </div>
    )
  }

  // 错误状态
  if (error) {
    return (
      <div className="flex-1 flex items-center justify-center">
        <div className="text-center text-destructive">
          <p>加载 Agent 信息失败</p>
          <p className="text-sm text-muted-foreground mt-2">
            {error instanceof Error ? error.message : '请稍后重试'}
          </p>
        </div>
      </div>
    )
  }

  // 等待 agentInfo 初始化
  if (!agentInfo) {
    return (
      <div className="flex-1 flex items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
      </div>
    )
  }

  return (
    <div className="flex flex-col h-full overflow-hidden">
      {/* 消息列表 - 固定高度容器，内部滚动 */}
      <div className="flex-1 min-h-0 overflow-hidden">
        {/* 当有消息或有 sessionId 时显示 ChatMessageList */}
        {hasMessages || sessionId ? (
          <ChatMessageList
            sessionId={sessionId}
            agent={{
              ID: agentInfo.ID,
              name: agentInfo.name,
            }}
            showAvatar={false}
            queryKey={
              mode === 'public' ? ['publicChatMessages', sessionId] : ['chatMessages', sessionId]
            }
            allowDelete={mode !== 'public'}
            showUserMessageNavigator={showUserMessageNavigator}
            onUIAction={handleUIAction}
            onQuoteText={mode === 'internal' ? (t) => quoteTextRef.current?.(t) : undefined}
          />
        ) : (
          // 空状态 - 新对话欢迎界面
          <div className="flex-1 flex items-center justify-center h-full overflow-y-auto">
            <div className="text-center p-8 w-full max-w-md">
              <div className="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mx-auto mb-4">
                {agentInfo.avatar ? (
                  <span className="text-3xl">{agentInfo.avatar}</span>
                ) : (
                  <Bot className="h-8 w-8 text-primary" />
                )}
              </div>
              <h2 className="text-xl font-semibold mb-2">{agentInfo.name}</h2>
              <p className="text-muted-foreground">{agentInfo.description || '开始一段新对话吧'}</p>
              {/* 开场变量填写表单：填写后随首条消息提交 */}
              {variableDefs.length > 0 && (
                <AgentVariableFill
                  variables={variableDefs}
                  values={variableValues}
                  onChange={setVariableValues}
                  className="mt-6"
                />
              )}
            </div>
          </div>
        )}
      </div>

      {/* 输入框 */}
      <div
        className={
          focusExpandableComposer
            ? 'shrink-0 bg-transparent py-2'
            : 'shrink-0 border-t bg-background py-2'
        }
      >
        <div className="mx-auto w-full max-w-5xl px-4 sm:px-6">
          {/* 流式进行中不显示提问面板：等本轮完全结束才浮出，避免思考没完用户就点选导致新旧两轮并发 */}
          {activeQuestion &&
            activeQuestion.key !== dismissedQuestionKey &&
            !(mode === 'internal' ? isInternalStreaming : isPublicStreaming) && (
              <AgentQuestionPanel
                question={activeQuestion.q}
                onSubmit={(t) => sendTextRef.current?.(t)}
                onDismiss={() => setDismissedQuestionKey(activeQuestion.key)}
                className="mb-2"
              />
            )}
          {mode === 'internal' ? (
            <ShadcnChatInput
              agent={{
                ID: agentInfo.ID,
                name: agentInfo.name,
                avatar: agentInfo.avatar,
                uuid: agentInfo.uuid,
                reasoningSupported: agentInfo.llm?.reasoning,
                reasoningEffortSupported: agentInfo.llm?.reasoningEffortSupported,
                claudeEffortSupported: agentInfo.llm?.claudeEffortSupported,
                imageGenLLMID: agentInfo.imageGenLLMID,
              }}
              sessionId={sessionId}
              defaultModel={defaultModel}
              sessionModelId={internalSessionData?.llmID ?? undefined}
              isDebug={isDebug}
              onSessionIdCreated={handleSessionIdCreated}
              onFirstReplyComplete={onFirstReplyComplete}
              onStreamingChange={setIsInternalStreaming}
              onRegisterSend={(fn) => (sendTextRef.current = fn)}
              onRegisterQuoteText={(fn) => (quoteTextRef.current = fn)}
              variableDefs={variableDefs}
              variableValues={variableValues}
              focusExpandable={focusExpandableComposer}
            />
          ) : (
            <PublicChatInput
              agent={{
                name: agentInfo.name,
                avatar: agentInfo.avatar,
                uuid: agentInfo.uuid,
                reasoningSupported: agentInfo.llm?.reasoning,
                reasoningEffortSupported: agentInfo.llm?.reasoningEffortSupported,
                claudeEffortSupported: agentInfo.llm?.claudeEffortSupported,
              }}
              sessionId={sessionId}
              shareCode={shareCode ?? agentUUID}
              password={password}
              onSessionIdCreated={handleSessionIdCreated}
              onFirstReplyComplete={onFirstReplyComplete}
              onStreamingChange={setIsPublicStreaming}
              onRegisterSend={(fn) => (sendTextRef.current = fn)}
              variableDefs={variableDefs}
              variableValues={variableValues}
            />
          )}
        </div>
      </div>
    </div>
  )
}
