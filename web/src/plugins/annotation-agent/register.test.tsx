import { isValidElement } from 'react'
import { afterEach, describe, expect, it } from 'vitest'
import {
  clearMessageActionProvidersForTest,
  getMessageActionProviders,
} from '@/plugins/agent/utils/message-action-registry'
import { registerAnnotationAgent } from './register'

describe('annotation agent message action registration', () => {
  afterEach(clearMessageActionProvidersForTest)

  it('keeps the annotation coordinator mounted while a completed assistant message waits for its ID', () => {
    registerAnnotationAgent()
    const provider = getMessageActionProviders()[0]
    expect(provider).toBeDefined()

    const base = { sessionId: 'session-1', message: { content: 'answer', isUser: false } }
    expect(provider.render({ ...base, message: { ...base.message, isUser: true } })).toBeNull()
    expect(
      provider.render({
        ...base,
        message: { ...base.message, messageID: 'message-1', isStreaming: true },
      })
    ).toBeNull()
    expect(
      provider.render({
        ...base,
        message: { ...base.message, messageID: 'message-1', isLoading: true },
      })
    ).toBeNull()
    expect(isValidElement(provider.render(base))).toBe(true)
    expect(
      isValidElement(
        provider.render({ ...base, message: { ...base.message, messageID: 'message-1' } })
      )
    ).toBe(true)
  })
})
