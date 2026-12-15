/**
 * 公开对话 API
 * 用于匿名用户通过分享链接访问 Agent
 */
import service from '@/lib/axios'
import { parseFailedResponse } from '@/lib/http-error'
import { randomUUID } from '@/lib/uuid'
import { createSSEStream, type SSEEvent } from '../components/chat-utils'
import type {
  AgentVariable,
  ChatCallbacks,
  ChatSSEEvent,
  MessageResponse,
  MessageToolCall,
  SessionResponse,
} from '../types'
import { getAgentApiBaseUrl } from './chat'

// 获取或生成匿名用户 ID
const END_USER_ID_KEY = 'agent_end_user_id'
export function getEndUserID(): string {
  let endUserID = localStorage.getItem(END_USER_ID_KEY)
  if (!endUserID) {
    // 不裸调 crypto.randomUUID：http+局域网IP（非安全上下文）下它不存在，
    // 会让匿名访客（尤其移动端扫码/点链接进来的）第一条消息都发不出去。
    endUserID = randomUUID()
    localStorage.setItem(END_USER_ID_KEY, endUserID)
  }
  return endUserID
}

// 公开 Agent 信息
export interface PublicAgentInfo {
  uuid: string
  name: string
  avatar: string
  description?: string
  /** 分享码（token），与 URL ?code= 一致 */
  shareCode?: string
  /** 是否需要访问口令 */
  requiresPassword?: boolean
  /** 是否已通过口令校验（后端已放行，可跳过口令门） */
  unlocked?: boolean
  llm?: {
    displayName?: string | null
    reasoning?: boolean | null
    reasoningEffortSupported?: boolean | null
    claudeEffortSupported?: boolean | null
  } | null
  /** 开场变量定义：新会话前展示开场填写表单 */
  variables?: AgentVariable[] | null
}

// 公开会话
export interface PublicSession {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  DeletedAt?: string | null
  sessionID: string
  sessionId: string
  agentUUID?: string | null
  endUserID?: string | null
  title?: string | null
  isAnonymous?: boolean
  isPinned?: boolean | null
  createdAt: string
  updatedAt: string
}

export type PublicMessage = MessageResponse

type RawPublicSession = Partial<SessionResponse> & {
  sessionID?: string | null
  sessionId?: string | null
  createdAt?: string
  updatedAt?: string
  endUserID?: string | null
  isAnonymous?: boolean
}

type RawPublicMessage = Partial<MessageResponse> & {
  messageID?: string
  sessionID?: string
  sessionId?: string
  content?:
    | Array<{
        type: string
        text?: string
        [key: string]: unknown
      }>
    | string
    | null
  reasoningContent?: string | null
  toolCalls?: MessageToolCall[] | null
  CreatedAt?: string
  createdAt?: string
}

const normalizeToolCalls = (toolCalls?: MessageToolCall[] | null): MessageToolCall[] | null => {
  if (!Array.isArray(toolCalls) || toolCalls.length === 0) {
    return null
  }

  return toolCalls.map((toolCall) => ({
    ...toolCall,
    function:
      toolCall.function ||
      (toolCall.name
        ? {
            name: toolCall.name,
            arguments: toolCall.arguments || '',
          }
        : undefined),
  }))
}

const extractTextContent = (
  multiContent?: Array<{
    type: string
    text?: string
    [key: string]: unknown
  }> | null,
  fallbackContent?: string | null
): string => {
  if (Array.isArray(multiContent) && multiContent.length > 0) {
    return multiContent
      .filter((item) => item.type === 'text' && item.text)
      .map((item) => item.text)
      .join('\n')
  }

  return typeof fallbackContent === 'string' ? fallbackContent : ''
}

const normalizePublicSession = (session: RawPublicSession): PublicSession => {
  const sessionID = session.sessionID || session.sessionId || ''
  const createdAt = session.CreatedAt || session.createdAt || ''
  const updatedAt = session.UpdatedAt || session.updatedAt || createdAt

  return {
    ...session,
    ID: session.ID || 0,
    CreatedAt: createdAt,
    UpdatedAt: updatedAt,
    DeletedAt: session.DeletedAt || null,
    sessionID,
    sessionId: sessionID,
    createdAt,
    updatedAt,
    agentUUID: session.agentUUID || null,
    endUserID: session.endUserID || null,
    title: session.title || null,
    isAnonymous: Boolean(session.isAnonymous),
    isPinned: session.isPinned ?? false,
  }
}

const normalizePublicMessage = (message: RawPublicMessage): PublicMessage => {
  const multiContent = Array.isArray(message.content)
    ? message.content
    : Array.isArray(message.multi_content)
      ? message.multi_content
      : null
  const reasoningContent = message.reasoningContent ?? message.reasoning_content ?? null
  const toolCalls = normalizeToolCalls(message.toolCalls || message.tool_calls)
  const createdAt = message.CreatedAt || message.createdAt || ''
  const sessionID = message.sessionID || message.sessionId || ''

  return {
    ...message,
    messageID: message.messageID,
    sessionID,
    role: message.role || 'assistant',
    content: extractTextContent(
      multiContent,
      typeof message.content === 'string' ? message.content : null
    ),
    multi_content: multiContent,
    reasoningContent,
    reasoning_content: reasoningContent,
    toolCalls,
    tool_calls: toolCalls,
    CreatedAt: createdAt,
    extra: {
      ...(message.extra || {}),
      toolCalls,
      tool_calls: toolCalls,
      reasoningContent: reasoningContent ?? undefined,
    },
  }
}

// 分享会话响应
export interface SharedSessionResponse {
  sessionID: string
  title: string
  agent: {
    uuid: string
    name: string
    avatar: string
  }
  messages: SharedMessage[]
  createdAt: string
  /** 分享者昵称（用于「Shared by xxx」） */
  sharedBy?: string
}

// 分享消息
export interface SharedMessage {
  messageID: string
  sessionID: string
  role: 'user' | 'assistant' | 'tool'
  content: Array<{
    type: string
    text?: string
  }> | null
  reasoningContent?: string | null
  toolCalls?: MessageToolCall[] | null
  createdAt: string
}

// 获取公开 Agent 信息
export const getPublicAgentInfo = async (shareCode: string): Promise<PublicAgentInfo> => {
  return service.get('/agent/public/getAgentInfo', {
    params: { shareCode },
  })
}

// 创建公开会话（口令型分享需带上已校验的 password）
export const createPublicSession = async (
  shareCode: string,
  password?: string
): Promise<{ sessionId: string }> => {
  const endUserID = getEndUserID()
  const result: { sessionID: string } = await service.post('/agent/public/createSession', {
    shareCode,
    endUserID,
    ...(password ? { password } : {}),
  })
  // 后端返回 sessionID，前端统一使用 sessionId
  return { sessionId: result.sessionID }
}

// 校验分享访问口令：成功 resolve，失败抛错
export const verifyShareAccess = async (shareCode: string, password: string): Promise<void> => {
  await service.post('/agent/public/verifyAccess', { shareCode, password })
}

// 获取公开会话列表
export const getPublicSessions = async (shareCode: string): Promise<PublicSession[]> => {
  const endUserID = getEndUserID()
  const response = await service.get('/agent/public/getSessions', {
    params: { shareCode, endUserID },
  })
  return Array.isArray(response)
    ? response.map((item) => normalizePublicSession(item as RawPublicSession))
    : []
}

// 获取公开会话消息
export const getPublicMessages = async (sessionId: string): Promise<PublicMessage[]> => {
  const endUserID = getEndUserID()
  const response = await service.get('/agent/public/getMessages', {
    params: { sessionID: sessionId, endUserID }, // 后端期望 sessionID (大写)
  })
  return Array.isArray(response)
    ? response.map((item) => normalizePublicMessage(item as RawPublicMessage))
    : []
}

// 公开对话请求
export interface PublicChatRequest {
  sessionId: string
  content: string
  reasoningMode?: 'off' | 'standard' | 'deep' | 'low' | 'medium' | 'high' | 'xhigh' | 'max'
}

// 公开对话 SSE 流式请求（openPublicChatStream 用，字段与后端 /agent/public/chat 对齐）
export interface PublicChatStreamRequest {
  sessionID: string
  content: string
  reasoningMode?: 'off' | 'standard' | 'deep' | 'low' | 'medium' | 'high' | 'xhigh' | 'max'
  /** 开场变量：仅新会话首条消息携带，避免空值覆盖会话里已存的值 */
  variables?: Record<string, string>
}

/**
 * 打开 /agent/public/chat 的 SSE 流（免登录，组件不直连后端）：
 * 负责拼 URL、补 endUserID、发起请求并按 SSE 事件切分，返回逐事件的异步迭代器（{event,data,id}），
 * 事件如何落缓存/驱动 UI 由调用方处理。
 */
export const openPublicChatStream = async (
  req: PublicChatStreamRequest,
  signal?: AbortSignal
): Promise<AsyncGenerator<SSEEvent, void, unknown>> => {
  const baseURL = getAgentApiBaseUrl()
  const response = await fetch(`${baseURL}/agent/public/chat`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'text/event-stream',
    },
    body: JSON.stringify({
      sessionID: req.sessionID, // 后端期望 sessionID (大写)
      content: [{ type: 'text', text: req.content }], // 后端期望数组格式
      endUserID: getEndUserID(),
      reasoningMode: req.reasoningMode,
      variables: req.variables,
    }),
    signal,
  })

  if (!response.ok) {
    throw await parseFailedResponse(response)
  }

  if (!response.body) {
    throw new Error('Response body is null')
  }

  return createSSEStream({ readableStream: response.body })
}

// 公开对话 SSE
export const publicChatSSE = (
  payload: PublicChatRequest,
  callbacks: ChatCallbacks
): { close: () => void } => {
  const controller = new AbortController()
  const { signal } = controller
  const endUserID = getEndUserID()

  const connect = async () => {
    try {
      const baseURL = getAgentApiBaseUrl()

      const response = await fetch(`${baseURL}/agent/public/chat`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Accept: 'text/event-stream',
        },
        body: JSON.stringify({
          sessionID: payload.sessionId, // 后端期望 sessionID (大写)
          content: [{ type: 'text', text: payload.content }],
          endUserID,
          reasoningMode: payload.reasoningMode,
        }),
        signal,
      })

      if (!response.ok) {
        throw await parseFailedResponse(response)
      }

      if (!response.body) {
        throw new Error('Response body is null')
      }

      callbacks.onOpen?.()

      const reader = response.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        buffer += decoder.decode(value, { stream: true })

        let eolIndex
        while ((eolIndex = buffer.indexOf('\n\n')) >= 0) {
          const messageBlock = buffer.substring(0, eolIndex)
          buffer = buffer.substring(eolIndex + 2)

          let sseEvent = ''
          let sseData = ''
          let sseId = ''

          const lines = messageBlock.split('\n')
          lines.forEach((line) => {
            line = line.trim()
            if (line.startsWith('event:')) {
              sseEvent = line.substring(6).trim()
            } else if (line.startsWith('id:')) {
              sseId = line.substring(3).trim()
            } else if (line.startsWith('data:')) {
              sseData += (sseData ? '\n' : '') + line.substring(5).trim()
            }
          })

          if (sseData) {
            let parsedPayload: unknown
            let clientEventType: ChatSSEEvent['type']

            if (sseData === '[DONE]') {
              clientEventType = 'final_message'
              parsedPayload = 'Stream completed'
            } else {
              try {
                parsedPayload = JSON.parse(sseData)
              } catch {
                parsedPayload = sseData
              }

              clientEventType = mapServerEventType(sseEvent)
            }

            if (clientEventType === 'error') {
              callbacks.onError(parsedPayload)
            } else if (clientEventType === 'data') {
              callbacks.onMessage({
                type: 'data',
                payload: {
                  content: extractContent(parsedPayload),
                  id: sseId || undefined,
                  raw: parsedPayload,
                },
              })
            } else {
              callbacks.onMessage({
                type: clientEventType,
                payload: parsedPayload,
              })
            }
          }
        }
      }
      callbacks.onClose?.()
    } catch (error: unknown) {
      if (error instanceof Error && error.name === 'AbortError') {
        // 客户端主动中止，属正常，不处理
      } else {
        console.error('SSE connection failed:', error)
        callbacks.onError(error)
      }

      if (!(error instanceof Error && error.name === 'AbortError')) {
        callbacks.onClose?.()
      }
    }
  }

  connect()

  return {
    close: () => {
      controller.abort()
      callbacks.onClose?.()
    },
  }
}

function mapServerEventType(sseEvent: string): ChatSSEEvent['type'] {
  if (!sseEvent || sseEvent === 'message') return 'data'

  const eventMap: Record<string, ChatSSEEvent['type']> = {
    tool_start: 'tool_start',
    tool_end: 'tool_end',
    tool_output: 'tool_output',
    tool_error: 'tool_error',
    tool_progress: 'tool_progress',
    error: 'error',
    session_info: 'session_info',
    end: 'final_message',
  }

  return eventMap[sseEvent] || 'data'
}

function extractContent(parsedPayload: unknown): string {
  if (typeof parsedPayload === 'string') {
    return parsedPayload
  }

  if (parsedPayload && typeof parsedPayload === 'object') {
    const payload = parsedPayload as Record<string, unknown>
    if (payload.output !== undefined) return String(payload.output)
    if (payload.content !== undefined) return String(payload.content)
    if (payload.text !== undefined) return String(payload.text)
    return JSON.stringify(payload)
  }

  return ''
}

// 获取分享的会话详情（只读）
export const getSharedSession = async (token: string): Promise<SharedSessionResponse> => {
  return service.get('/agent/public/getSharedSession', {
    params: { token },
  })
}
