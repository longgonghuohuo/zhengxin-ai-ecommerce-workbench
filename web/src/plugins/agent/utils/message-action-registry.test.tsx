import { describe, expect, it } from 'vitest'
import {
  clearMessageActionProvidersForTest,
  getMessageActionProviders,
  registerMessageActionProvider,
} from './message-action-registry'

describe('message action registry', () => {
  it('is a no-op when no plugin registers an action', () => {
    clearMessageActionProvidersForTest()
    expect(getMessageActionProviders()).toEqual([])
  })

  it('keeps one provider per stable name', () => {
    clearMessageActionProvidersForTest()
    registerMessageActionProvider({ name: 'annotation', render: () => null })
    registerMessageActionProvider({ name: 'annotation', render: () => null })
    expect(getMessageActionProviders().map((provider) => provider.name)).toEqual(['annotation'])
  })
})
