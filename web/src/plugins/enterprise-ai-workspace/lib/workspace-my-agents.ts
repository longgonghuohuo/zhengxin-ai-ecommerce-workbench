import type { Agent, AgentCategoryGroup } from '@/plugins/agent/types/agent'
import type { SessionResponse } from '@/plugins/agent/types/session'

export type MyAgentSource = 'recent' | 'mine'

/** 「我的智能体」条目：最近使用（来自会话）或自建（来自货架且 createdBy 是我） */
export interface MyAgentEntry {
  uuid: string
  name: string
  description: string
  avatar: string
  source: MyAgentSource
  /** 最近使用时间（ISO），自建且未使用过时为空 */
  lastUsedAt: string
}

/**
 * 我的智能体 = 最近使用 ∪ 自建，按 uuid 去重：
 * - 最近使用按会话更新时间倒序（会话列表本身已按更新时间排序，这里再保险排一次）；
 * - 自建追加在后，已出现过的只补 source 优先级（最近使用优先展示）。
 * 零配置即有内容，避免员工看到空区。
 */
export function deriveMyAgents(
  sessions: SessionResponse[],
  groups: AgentCategoryGroup[],
  userID: number | null,
  limit = 8
): MyAgentEntry[] {
  const byUUID = new Map<string, MyAgentEntry>()

  const sortedSessions = [...sessions].sort(
    (a, b) => toTime(b.UpdatedAt) - toTime(a.UpdatedAt)
  )
  for (const session of sortedSessions) {
    const agent = session.agent
    const uuid = agent?.uuid || session.agentUUID || ''
    if (!uuid || byUUID.has(uuid)) continue
    byUUID.set(uuid, {
      uuid,
      name: agent?.name || '未命名智能体',
      description: agent?.description || '',
      avatar: agent?.avatar || '',
      source: 'recent',
      lastUsedAt: session.UpdatedAt || '',
    })
  }

  if (userID) {
    const mine = groups.flatMap((group) => group.agents ?? []).filter(
      (agent): agent is Agent => Boolean(agent?.uuid) && agent.createdBy === userID
    )
    for (const agent of mine) {
      const uuid = agent.uuid as string
      if (byUUID.has(uuid)) continue
      byUUID.set(uuid, {
        uuid,
        name: agent.name || '未命名智能体',
        description: agent.description || '',
        avatar: agent.avatar || '',
        source: 'mine',
        lastUsedAt: '',
      })
    }
  }

  return Array.from(byUUID.values()).slice(0, limit)
}

function toTime(value?: string | null): number {
  if (!value) return 0
  const time = new Date(value).getTime()
  return Number.isNaN(time) ? 0 : time
}
