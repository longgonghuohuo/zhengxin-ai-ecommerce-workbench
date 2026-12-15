import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import type { UIAgentMessage } from './chat-message-list'
import { ChatMessage } from './chat-message'

const mocks = vi.hoisted(() => ({
  copyText: vi.fn(),
  toastSuccess: vi.fn(),
}))

vi.mock('@/lib/clipboard', () => ({ copyText: mocks.copyText }))
vi.mock('sonner', () => ({
  toast: { success: mocks.toastSuccess, error: vi.fn() },
}))
vi.mock('./chat-message-content', () => ({
  default: ({ message }: { message: UIAgentMessage }) => <div>{message.content}</div>,
}))
vi.mock('./chat-thought-chain', () => ({ ChatThoughtChain: () => null }))
vi.mock('./reasoning-chain', () => ({ default: () => null }))
vi.mock('./thought-timeline', () => ({
  ThoughtTimeline: () => <div data-testid="thought-timeline" />,
}))
vi.mock('./file-preview-panel', () => ({
  deriveFileMeta: () => ({ name: '', ext: '' }),
  isPastedTextFile: () => false,
  PastedTextCard: () => null,
}))
vi.mock('../store/use-artifact-store', () => ({
  default: (selector: (state: { openFilePreview: () => void }) => unknown) =>
    selector({ openFilePreview: vi.fn() }),
}))
vi.mock('../utils/message-action-registry', () => ({ renderMessageActions: () => null }))

const markdownTable = [
  '| 标题1 | 标题2 | 标题3 |',
  '| --- | --- | --- |',
  '| 内容A1 | 内容A2 | 内容A3 |',
].join('\n')

const assistantMessage: UIAgentMessage = {
  ID: 1,
  messageID: 'message-1',
  ChatSessionID: 1,
  UserID: 1,
  AgentID: 1,
  ParentMessageID: null,
  role: 'assistant',
  content: markdownTable,
  tokens: null,
  model_name: null,
  finish_reason: 'stop',
  extra: null,
  CreatedAt: '2026-09-10T10:00:00+08:00',
  UpdatedAt: '2026-09-10T10:00:00+08:00',
  isUser: false,
  timestamp: new Date('2026-09-10T10:00:00+08:00'),
  isToolLoadingPlaceholder: false,
  isStreaming: false,
}

describe('ChatMessage copy action', () => {
  beforeEach(() => {
    mocks.copyText.mockResolvedValue(true)
  })

  it('keeps a visible whole-response copy button for a completed Markdown reply', async () => {
    const user = userEvent.setup()

    renderWithProviders(
      <ChatMessage
        message={assistantMessage}
        sessionId="session-1"
        setArtifactsVisible={vi.fn()}
        setCurrentArtifact={vi.fn()}
      />
    )

    const copyButton = screen.getByRole('button', { name: '复制整条回复' })
    expect(copyButton).toBeVisible()

    await user.click(copyButton)

    expect(mocks.copyText).toHaveBeenCalledWith(markdownTable)
    expect(mocks.toastSuccess).toHaveBeenCalledWith('已复制到剪贴板')
  })

  it('places the copy button before a historical reply rendered in the timeline', () => {
    renderWithProviders(
      <ChatMessage
        message={{
          ...assistantMessage,
          steps: [{ type: 'text', text: markdownTable }],
        }}
        sessionId="session-1"
        setArtifactsVisible={vi.fn()}
        setCurrentArtifact={vi.fn()}
      />
    )

    const copyButton = screen.getByRole('button', { name: '复制整条回复' })
    const timeline = screen.getByTestId('thought-timeline')

    expect(copyButton.compareDocumentPosition(timeline) & Node.DOCUMENT_POSITION_FOLLOWING).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING
    )
  })
})
