import service from '@/lib/axios'
import { parseFailedResponse } from '@/lib/http-error'
import { createSSEStream, type SSEEvent } from '../components/chat-utils'
import type {
  ChatRequest,
  ChatResponse,
  ChatCallbacks,
  ChatSSEEvent
} from '../types'

export const chatWithAgent = async (payload: ChatRequest): Promise<ChatResponse> => {
  return service.post('/agent/chat', payload)
}

/** 停止生成：取消指定会话当前正在进行的对话生成（幂等，best-effort） */
export const cancelAgentChat = async (sessionID: string): Promise<void> => {
  if (!sessionID) return
  await service.post('/agent/chat/cancel', { sessionID })
}

export const getAgentApiBaseUrl = (): string => {
  const baseURL = service.defaults.baseURL || '/api'
  return String(baseURL).replace(/\/$/, '')
}

export async function getAgentAuthHeaders(): Promise<Record<string, string>> {
  const headers: Record<string, string> = {}

  try {
    const { useAuthStore } = await import('@/store/auth.store')
    const authState = useAuthStore.getState()

    if (authState.token) {
      headers['x-token'] = authState.token
    }

    if (authState.user?.ID) {
      headers['x-user-id'] = String(authState.user.ID)
    }
  } catch (error) {
    console.error('Error getting auth store state:', error)
  }

  if (!headers['x-token']) {
    const tokenStorageKey = import.meta.env.VITE_AUTH_STORAGE_KEY || 'nuwa_auth_token'
    const fallbackToken =
      localStorage.getItem(tokenStorageKey) ||
      localStorage.getItem('nuwa_auth_token') ||
      localStorage.getItem('nuwa_token') ||
      localStorage.getItem('token')

    if (fallbackToken) {
      headers['x-token'] = fallbackToken
    }
  }

  return headers
}

/**
 * 打开 /agent/chat 的 SSE 流（组件不直连后端）：负责拼 URL、带鉴权头、发起请求并按 SSE 事件切分，
 * 返回逐事件的异步迭代器（{event,data,id}），事件如何落缓存/驱动 UI 由调用方处理。
 * signal 用于「停止生成」时中止请求。
 */
export const openAgentChatStream = async (
  payload: ChatRequest,
  signal?: AbortSignal
): Promise<AsyncGenerator<SSEEvent, void, unknown>> => {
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

export const chatWithAgentSSE = (
  payload: ChatRequest,
  callbacks: ChatCallbacks
): { close: () => void } => {
  const controller = new AbortController()
  const { signal } = controller

  const connect = async () => {
    try {
      const baseURL = getAgentApiBaseUrl()
      const authHeaders = await getAgentAuthHeaders()

      const response = await fetch(`${baseURL}/agent/chat`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Accept: 'text/event-stream',
          ...authHeaders,
        },
        body: JSON.stringify(payload),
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
            let parsedPayload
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
    } catch (error: any) {
      if (error.name === 'AbortError') {
        // 客户端主动中止，属正常，不处理
      } else {
        console.error('SSE connection failed:', error)
        callbacks.onError(error)
      }

      if (error.name !== 'AbortError') {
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

function extractContent(parsedPayload: any): string {
  if (typeof parsedPayload === 'string') {
    return parsedPayload
  }

  if (parsedPayload && typeof parsedPayload === 'object') {
    if (parsedPayload.output !== undefined) return String(parsedPayload.output)
    if (parsedPayload.content !== undefined) return String(parsedPayload.content)
    if (parsedPayload.text !== undefined) return String(parsedPayload.text)
    return JSON.stringify(parsedPayload)
  }

  return ''
}
