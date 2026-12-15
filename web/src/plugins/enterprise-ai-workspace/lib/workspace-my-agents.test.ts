import { describe, expect, it } from 'vitest'
import type { Agent, AgentCategoryGroup } from '@/plugins/agent/types/agent'
import type { SessionResponse } from '@/plugins/agent/types/session'
import { deriveMyAgents } from './workspace-my-agents'

const session = (uuid: string, updatedAt: string, name = uuid): SessionResponse =>
  ({
    ID: 1,
    sessionID: `s-${uuid}`,
    UpdatedAt: updatedAt,
    agentUUID: uuid,
    agent: { uuid, name, description: `${name} 简介`, avatar: '' },
  }) as unknown as SessionResponse

const groups: AgentCategoryGroup[] = [
  {
    category: null,
    total: 2,
    agents: [
      { uuid: 'a-mine', name: '我的草稿智能体', createdBy: 9 },
      { uuid: 'a-other', name: '别人的', createdBy: 3 },
      { uuid: 'a-recent', name: '最近用过', createdBy: 9 },
    ] as unknown as Agent[],
  },
]

describe('deriveMyAgents', () => {
  it('最近使用按时间倒序、去重，自建追加在后', () => {
    const result = deriveMyAgents(
      [
        session('a-recent', '2026-08-23T01:00:00Z'),
        session('a-old', '2026-08-20T01:00:00Z'),
        session('a-recent', '2026-08-23T03:00:00Z'),
      ],
      groups,
      9
    )
    expect(result.map((item) => `${item.uuid}:${item.source}`)).toEqual([
      'a-recent:recent',
      'a-old:recent',
      'a-mine:mine',
    ])
    expect(result[0].lastUsedAt).toBe('2026-08-23T03:00:00Z')
  })

  it('没有会话时只剩自建；未登录时不推导自建', () => {
    expect(deriveMyAgents([], groups, 9).map((item) => item.uuid)).toEqual(['a-mine', 'a-recent'])
    expect(deriveMyAgents([], groups, null)).toEqual([])
  })

  it('受 limit 约束', () => {
    const many = Array.from({ length: 12 }, (_, i) => session(`a-${i}`, `2026-08-2${i % 10}T00:00:00Z`))
    expect(deriveMyAgents(many, [], 9, 5)).toHaveLength(5)
  })
})
