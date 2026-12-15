import type { QueryClient } from '@tanstack/react-query'
import { getAgentMessageHistory, type MessageResponse as AgentMessage } from '../api'

/** 会话消息历史的统一缓存 key（ChatMessageList / ChatContent / 输入框流式写入共用） */
export const chatMessagesKey = (sessionId: string) => ['chatMessages', sessionId] as const

/**
 * 会话消息历史的 queryFn（**唯一入口**，别再各自直接调 getAgentMessageHistory 拉这个 key）。
 *
 * 关键：流式进行中不拉服务端历史。
 * 本轮的用户消息与 assistant 气泡都是先乐观写进缓存、等这一轮结束后端才落库的，
 * 期间任何一次 refetch(切走再切回来触发的 refetchOnMount、窗口聚焦、别处 invalidate)
 * 都会用「还没有本轮」的服务端结果整体覆盖缓存 —— 表现就是：发完消息切到别的会话再切回来，
 * 页面空白，而且后续 SSE 事件按 assistant 消息 ID 去 map 时已找不到那个气泡，
 * 这一轮的回复永远不会再出现。所以缓存里只要还有 isStreaming 的消息，就原样返回缓存。
 *
 * 请求前后都要判一次。只判请求前挡不住这个竞态：进入会话时的首次拉取已经在飞，
 * 用户随即发出本轮消息(乐观气泡进缓存、SSE 开始写入)，这次拉取才返回——
 * 它带回的是「还没有本轮」的服务端快照，落进缓存就把正在写入的 assistant 气泡冲掉，
 * 后续 SSE 事件按消息 ID 再也 map 不到那个气泡，于是整轮回复不显示、刷新才出来。
 */
const hasStreaming = (list: unknown): list is AgentMessage[] =>
  Array.isArray(list) && list.some((m) => (m as AgentMessage).isStreaming)

export const fetchChatMessages = async (
  queryClient: QueryClient,
  sessionId: string
): Promise<AgentMessage[]> => {
  const key = chatMessagesKey(sessionId)
  const cachedBefore = queryClient.getQueryData<AgentMessage[]>(key)
  if (hasStreaming(cachedBefore)) {
    return cachedBefore
  }
  const fresh = await getAgentMessageHistory({ sessionID: sessionId })
  const cachedAfter = queryClient.getQueryData<AgentMessage[]>(key)
  if (hasStreaming(cachedAfter)) {
    return cachedAfter
  }
  return fresh
}
