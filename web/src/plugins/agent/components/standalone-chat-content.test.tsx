import { beforeEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render'
import { StandaloneChatContent } from './standalone-chat-content'

const mocks = vi.hoisted(() => ({
  getAgentById: vi.fn(),
  getAgentSessionBySessionID: vi.fn(),
  getAllModels: vi.fn(),
}))

vi.mock('../api', () => ({
  getAgentById: mocks.getAgentById,
  getAgentSessionBySessionID: mocks.getAgentSessionBySessionID,
}))
vi.mock('@/plugins/model-manager/api/model-new', () => ({
  getAllModels: mocks.getAllModels,
}))
vi.mock('./chat-message-list', () => ({
  ChatMessageList: ({ showUserMessageNavigator }: { showUserMessageNavigator?: boolean }) => (
    <div
      data-testid="message-list"
      data-user-message-navigator={showUserMessageNavigator || undefined}
    />
  ),
}))
vi.mock('./shadcn-chat-input', () => ({
  ShadcnChatInput: ({
    defaultModel,
    sessionModelId,
    focusExpandable,
  }: {
    defaultModel?: { id: number; displayName: string } | null
    sessionModelId?: number
    focusExpandable?: boolean
  }) => (
    <div data-testid="chat-model-state" data-focus-expandable={focusExpandable || undefined}>
      default:{defaultModel?.displayName ?? 'none'};session:{sessionModelId ?? 'none'}
    </div>
  ),
}))
vi.mock('./public-chat-input', () => ({ PublicChatInput: () => null }))
vi.mock('./agent-variable-fill', () => ({ AgentVariableFill: () => null }))
vi.mock('./agent-question-panel', () => ({ AgentQuestionPanel: () => null }))

const configuredModel = {
  id: 47,
  providerId: 1,
  providerName: 'Anthropic',
  providerType: 'anthropic',
  name: 'claude-opus-4-7',
  displayName: 'Claude Opus 4.7',
  modelType: 'llm',
  baseUrl: 'https://example.invalid',
}

describe('StandaloneChatContent model defaults', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    mocks.getAgentById.mockResolvedValue({
      ID: 1,
      uuid: 'leader-agent',
      name: '组长',
      llmID: configuredModel.id,
      llm: { reasoning: true },
      variables: [],
    })
    mocks.getAgentSessionBySessionID.mockResolvedValue({
      sessionID: 'project-session',
      llmID: null,
    })
    mocks.getAllModels.mockResolvedValue([configuredModel])
  })

  it('uses the agent configured model when a new managed conversation has no session override', async () => {
    renderWithProviders(
      <StandaloneChatContent
        agentUUID="leader-agent"
        mode="internal"
        initialSessionId="project-session"
      />
    )

    expect(await screen.findByTestId('chat-model-state')).toHaveTextContent(
      'default:Claude Opus 4.7;session:none'
    )
  })

  it('preserves the model manually selected for an existing conversation', async () => {
    mocks.getAgentSessionBySessionID.mockResolvedValue({
      sessionID: 'project-session',
      llmID: 88,
    })

    renderWithProviders(
      <StandaloneChatContent
        agentUUID="leader-agent"
        mode="internal"
        initialSessionId="project-session"
      />
    )

    expect(await screen.findByText(/session:88/)).toBeInTheDocument()
  })

  it('forwards the optional focus-expandable composer mode', async () => {
    renderWithProviders(
      <StandaloneChatContent
        agentUUID="leader-agent"
        mode="internal"
        initialSessionId="project-session"
        focusExpandableComposer
      />
    )

    expect(await screen.findByTestId('chat-model-state')).toHaveAttribute(
      'data-focus-expandable',
      'true'
    )
  })

  it('forwards the optional user message navigator mode', async () => {
    renderWithProviders(
      <StandaloneChatContent
        agentUUID="leader-agent"
        mode="internal"
        initialSessionId="project-session"
        showUserMessageNavigator
      />
    )

    expect(await screen.findByTestId('message-list')).toHaveAttribute(
      'data-user-message-navigator',
      'true'
    )
  })
})
