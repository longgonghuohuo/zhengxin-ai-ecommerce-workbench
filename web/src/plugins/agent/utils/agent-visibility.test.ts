import { describe, expect, it } from 'vitest'
import {
  getAgentShareLink,
  resolveShareTier,
  shareTierToConfig,
} from './agent-visibility'

describe('resolveShareTier', () => {
  it('isPublic 优先：无论 scope 是什么都归 link 档', () => {
    expect(resolveShareTier('private', true)).toBe('link')
    expect(resolveShareTier('organization', true)).toBe('link')
    expect(resolveShareTier('platform', true)).toBe('link')
  })

  it('未开链接时按 scope 归档，platform 归入组织档展示', () => {
    expect(resolveShareTier('private', false)).toBe('private')
    expect(resolveShareTier('organization', false)).toBe('organization')
    expect(resolveShareTier('platform', false)).toBe('organization')
  })
})

describe('shareTierToConfig', () => {
  it('private / organization 档关闭链接并落对应 scope', () => {
    expect(shareTierToConfig('private', 'organization')).toEqual({
      visibilityScope: 'private',
      isPublic: false,
    })
    expect(shareTierToConfig('organization', 'private')).toEqual({
      visibilityScope: 'organization',
      isPublic: false,
    })
  })

  it('link 档默认落 organization 并开链接', () => {
    expect(shareTierToConfig('link', 'private')).toEqual({
      visibilityScope: 'organization',
      isPublic: true,
    })
    expect(shareTierToConfig('link', 'organization')).toEqual({
      visibilityScope: 'organization',
      isPublic: true,
    })
  })

  it('link 档不降级 platform（平台公用 Agent 开链接后仍平台公用）', () => {
    expect(shareTierToConfig('link', 'platform')).toEqual({
      visibilityScope: 'platform',
      isPublic: true,
    })
  })
})

describe('getAgentShareLink', () => {
  it('拼接 origin + /agent/share?code={uuid}，与 public-chat-page 消费格式一致', () => {
    expect(getAgentShareLink('abc-123')).toBe(
      `${window.location.origin}/agent/share?code=abc-123`
    )
  })

  it('无 uuid 返回空串（创建未完成时不渲染半截链接）', () => {
    expect(getAgentShareLink('')).toBe('')
  })
})
