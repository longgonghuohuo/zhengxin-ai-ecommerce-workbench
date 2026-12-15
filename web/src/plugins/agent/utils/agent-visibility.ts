/**
 * 智能体分享档位：把 visibilityScope + isPublic 两个正交字段
 * 折叠成用户视角的三档访问级别（Google Drive 式递进语义）。
 * 高级正交组合（如 private + isPublic）不属于快捷档位，仍走「Agent 设置」/「对外发布」。
 */
import type { AgentVisibilityScope } from '../types/agent'

export type AgentShareTier = 'private' | 'organization' | 'link'

export interface AgentShareConfig {
  visibilityScope: AgentVisibilityScope
  isPublic: boolean
}

/** 由当前字段值推导展示档位：开了链接就是 link 档，否则看 scope（platform 归入组织档展示） */
export function resolveShareTier(scope: AgentVisibilityScope, isPublic: boolean): AgentShareTier {
  if (isPublic) return 'link'
  if (scope === 'private') return 'private'
  return 'organization'
}

/**
 * 档位 → 字段值。link 档默认落 organization + 开链接；
 * 若当前已是 platform（超管设的平台公用），保持 platform 不降级。
 */
export function shareTierToConfig(
  tier: AgentShareTier,
  currentScope: AgentVisibilityScope
): AgentShareConfig {
  switch (tier) {
    case 'private':
      return { visibilityScope: 'private', isPublic: false }
    case 'organization':
      return { visibilityScope: 'organization', isPublic: false }
    case 'link':
      return {
        visibilityScope: currentScope === 'platform' ? 'platform' : 'organization',
        isPublic: true,
      }
  }
}

/** isPublic 模式的免登录对话链接（UUID 即分享码，消费方是 public-chat-page） */
export function getAgentShareLink(agentUUID: string): string {
  if (!agentUUID) return ''
  return `${window.location.origin}/agent/share?code=${agentUUID}`
}

export const SHARE_TIER_META: Record<AgentShareTier, { label: string; description: string }> = {
  private: {
    label: '仅自己可见',
    description: '只有你能在后台看到并使用这个智能体',
  },
  organization: {
    label: '组织内可见',
    description: '组织成员都能在后台看到并使用（默认）',
  },
  link: {
    label: '互联网获得链接的人可见',
    description: '组织内可见，并生成免登录链接，任何拿到链接的人都能对话',
  },
}
