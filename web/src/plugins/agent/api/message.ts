import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type {
  AgentMessage,
  MessageResponse,
  CreateMessageRequest,
  UpdateMessageRequest,
  MessageSearch,
  MessageToolCall,
} from '../types'

type RawMessageResponse = Partial<MessageResponse> & {
  message_id?: string
  session_id?: string
  createdAt?: string
  created_at?: string
}

const normalizeToolCalls = (
  toolCalls?: MessageToolCall[] | null
): MessageToolCall[] | null => {
  if (!Array.isArray(toolCalls) || toolCalls.length === 0) {
    return null
  }

  return toolCalls.map((toolCall) => ({
    ...toolCall,
    function: toolCall.function || (
      toolCall.name
        ? {
            name: toolCall.name,
            arguments: toolCall.arguments || '',
          }
        : undefined
    ),
  }))
}

const normalizeMessage = (message: RawMessageResponse): MessageResponse => {
  const toolCalls = normalizeToolCalls(message.toolCalls || message.tool_calls)
  const reasoningContent = message.reasoningContent ?? message.reasoning_content ?? null

  return {
    ...message,
    messageID: message.messageID || message.message_id,
    sessionID: message.sessionID || message.session_id || '',
    role: message.role || 'assistant',
    content: message.content ?? '',
    reasoningContent,
    reasoning_content: reasoningContent,
    toolCalls,
    tool_calls: toolCalls,
    CreatedAt: message.CreatedAt || message.createdAt || message.created_at,
    extra: {
      ...(message.extra || {}),
      toolCalls,
      tool_calls: toolCalls,
      reasoningContent: reasoningContent ?? undefined,
    },
  }
}

export const createAgentMessage = async (data: CreateMessageRequest): Promise<void> => {
  await service.post('/agent/message/createAgentMessage', data)
}

export const getAgentMessageList = async (params: MessageSearch): Promise<PageResult<MessageResponse>> => {
  const response = await service.get(
    '/agent/message/getAgentMessageList',
    { params }
  ) as unknown as PageResult<RawMessageResponse>

  return {
    ...response,
    list: Array.isArray(response.list) ? response.list.map(normalizeMessage) : [],
  }
}

export const updateAgentMessage = async (data: UpdateMessageRequest): Promise<void> => {
  return service.put('/agent/message/updateAgentMessage', data)
}

export const deleteAgentMessage = async (messageID: string): Promise<void> => {
  return service.delete('/agent/message/deleteAgentMessage', { data: { messageID } })
}

export const deleteAgentMessageByIds = async (ids: string[]): Promise<void> => {
  const params = new URLSearchParams()
  ids.forEach(id => params.append('IDs[]', id.toString()))
  return service.delete(`/agent/message/deleteAgentMessageByIds?${params.toString()}`)
}

export const getAgentMessageHistory = async (params: { sessionID: string }): Promise<MessageResponse[]> => {
  const response = await service.get(
    '/agent/message/getMessageHistory',
    { params }
  ) as unknown as RawMessageResponse[]
  return Array.isArray(response) ? response.map(normalizeMessage) : []
}
