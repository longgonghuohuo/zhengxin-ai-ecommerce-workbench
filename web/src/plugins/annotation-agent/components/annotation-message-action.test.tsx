import { screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/test/render'
import { AnnotationMessageAction } from './annotation-message-action'

const mocks = vi.hoisted(() => ({
  invalidateQueries: vi.fn().mockResolvedValue(undefined),
  mutate: vi.fn(),
  context: { enabled: true },
}))

vi.mock('@tanstack/react-query', async () => {
  const actual = await vi.importActual<typeof import('@tanstack/react-query')>(
    '@tanstack/react-query'
  )
  return {
    ...actual,
    useQueryClient: () => ({ invalidateQueries: mocks.invalidateQueries }),
  }
})

vi.mock('../hooks', () => ({
  useAnnotationSessionContext: () => ({ data: mocks.context }),
  useOwnMessageAnnotations: () => ({ data: [], isLoading: false }),
  useCreateMessageAnnotation: () => ({ mutate: mocks.mutate, isPending: false }),
  useDeleteMessageAnnotation: () => ({ mutate: mocks.mutate, isPending: false }),
  useUpdateMessageAnnotation: () => ({ mutate: mocks.mutate, isPending: false }),
}))

vi.mock('@/hooks/useConfirmDialog', () => ({
  useConfirmDialog: () => ({ confirm: vi.fn(), ConfirmDialog: () => null }),
}))

describe('AnnotationMessageAction', () => {
  beforeEach(() => {
    mocks.invalidateQueries.mockClear()
    mocks.mutate.mockClear()
    mocks.context.enabled = true
  })

  it('refreshes the finished managed conversation when the live assistant message has no ID yet', async () => {
    renderWithProviders(
      <AnnotationMessageAction
        sessionId="session-1"
        messageID={undefined as unknown as string}
        messageText="answer"
      />
    )

    await waitFor(() => {
      expect(mocks.invalidateQueries).toHaveBeenCalledWith({
        queryKey: ['chatMessages', 'session-1'],
      })
    })
  })

  it('shows a persistent text label instead of an icon-only annotation action', () => {
    renderWithProviders(
      <AnnotationMessageAction
        sessionId="session-1"
        messageID="message-1"
        messageText="answer"
      />
    )

    expect(screen.getByRole('button', { name: '批注这条 AI 回复' })).toHaveTextContent('批注')
  })

  it('does not refresh or show annotations in an ordinary agent conversation', () => {
    mocks.context.enabled = false

    renderWithProviders(
      <AnnotationMessageAction
        sessionId="ordinary-session"
        messageID={undefined as unknown as string}
        messageText="answer"
      />
    )

    expect(mocks.invalidateQueries).not.toHaveBeenCalled()
    expect(screen.queryByRole('button', { name: '批注这条 AI 回复' })).not.toBeInTheDocument()
  })
})
