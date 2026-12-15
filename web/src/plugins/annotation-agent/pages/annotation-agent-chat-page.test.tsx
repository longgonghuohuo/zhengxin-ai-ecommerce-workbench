import { MemoryRouter } from 'react-router-dom'
import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { AnnotationAgentChatPage } from './annotation-agent-chat-page'

const testState = vi.hoisted(() => ({
  agents: [] as Array<{
    profileID: number
    managedAgentUUID: string
    name: string
    description: string
    avatar: string
    stableVersionID: number
    stableVersionNo: number
    createdBy: number
    creatorName: string
    canManage: boolean
    canManageFeedback: boolean
    pendingDeletion: boolean
  }>,
  isLoading: false,
  isError: false,
  refetch: vi.fn(),
  sessions: [] as Array<{
    sessionID: string
    title: string
    versionNo: number
    visibilityScope: 'private' | 'agent_members'
  }>,
  sessionContext: undefined as
    | undefined
    | {
        enabled: boolean
        versionID: number
        versionNo: number
        visibilityScope: 'private' | 'agent_members'
        canEditVisibility: boolean
      },
}))

vi.mock('../hooks', () => ({
  useWorkspaceAgents: () => ({
    data: testState.agents,
    isLoading: testState.isLoading,
    isError: testState.isError,
    refetch: testState.refetch,
  }),
  useWorkspaceSessions: () => ({ data: testState.sessions }),
  useAnnotationSessionContext: () => ({ data: testState.sessionContext }),
  useSessionVisibility: () => ({ mutate: vi.fn(), isPending: false }),
}))

vi.mock('../components', () => ({
  CreateWorkspaceAgentDialog: () => null,
  DeletionReviewDialog: () => null,
  ProfileAccessDialog: () => null,
  PromptVersionsSheet: () => null,
  VersionFeedbackSheet: ({ versionID, versionNo }: { versionID?: number; versionNo?: number }) => (
    <div data-testid="feedback-version">
      {versionID}:{versionNo}
    </div>
  ),
}))

vi.mock('@/plugins/agent/pages', () => ({
  StandaloneChatPage: ({
    fixedAgentUUID,
    sessionMetaByID,
    conversationSidebarTitle,
    hideWelcomeHeader,
  }: {
    fixedAgentUUID: string
    sessionMetaByID: Record<string, { badge: string; meta?: string }>
    conversationSidebarTitle?: string
    hideWelcomeHeader?: boolean
  }) => (
    <div
      data-testid="standalone-chat"
      data-meta={JSON.stringify(sessionMetaByID)}
      data-sidebar-title={conversationSidebarTitle}
      data-hide-welcome={String(hideWelcomeHeader)}
    >
      {fixedAgentUUID}
    </div>
  ),
}))

describe('AnnotationAgentChatPage', () => {
  beforeEach(() => {
    testState.agents = []
    testState.isLoading = false
    testState.isError = false
    testState.sessions = []
    testState.sessionContext = undefined
  })

  it('opens peer feedback for the prompt version bound to the current conversation', async () => {
    testState.agents = [
      {
        profileID: 1,
        managedAgentUUID: 'managed-agent-1',
        name: '客服回复助手',
        description: '客服场景',
        avatar: '',
        stableVersionID: 10,
        stableVersionNo: 3,
        createdBy: 9,
        creatorName: '小牛',
        canManage: true,
        canManageFeedback: true,
        pendingDeletion: false,
      },
    ]
    testState.sessionContext = {
      enabled: true,
      versionID: 7,
      versionNo: 2,
      visibilityScope: 'private',
      canEditVisibility: true,
    }

    render(
      <MemoryRouter initialEntries={['/annotation-agent?sessionId=session-1']}>
        <AnnotationAgentChatPage />
      </MemoryRouter>
    )

    expect(await screen.findByTestId('feedback-version')).toHaveTextContent('7:2')
    expect(screen.getByRole('combobox', { name: '对话可见范围' })).toBeEnabled()
  })

  it('renders a true multi-agent workspace and opens the selected managed agent', async () => {
    testState.agents = [
      {
        profileID: 1,
        managedAgentUUID: 'managed-agent-1',
        name: '客服回复助手',
        description: '客服场景',
        avatar: '',
        stableVersionID: 10,
        stableVersionNo: 3,
        createdBy: 9,
        creatorName: '小牛',
        canManage: true,
        canManageFeedback: true,
        pendingDeletion: false,
      },
    ]

    render(
      <MemoryRouter>
        <AnnotationAgentChatPage />
      </MemoryRouter>
    )

    expect(await screen.findByTestId('standalone-chat')).toHaveTextContent('managed-agent-1')
    expect(screen.getByRole('combobox', { name: '选择智能体' })).toHaveTextContent('客服回复助手')
    expect(screen.getAllByText('客服回复助手')).toHaveLength(1)
    expect(screen.getByTestId('standalone-chat')).toHaveAttribute('data-sidebar-title', '对话')
    expect(screen.getByTestId('standalone-chat')).toHaveAttribute('data-hide-welcome', 'true')
    expect(screen.getByRole('button', { name: '权限管理' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '编辑提示词' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '创建智能体' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: '对话可见范围' })).toBeDisabled()
  })

  it('passes prompt version as primary conversation metadata', async () => {
    testState.agents = [
      {
        profileID: 1,
        managedAgentUUID: 'managed-agent-1',
        name: '客服回复助手',
        description: '客服场景',
        avatar: '',
        stableVersionID: 10,
        stableVersionNo: 3,
        createdBy: 9,
        creatorName: '小牛',
        canManage: true,
        canManageFeedback: true,
        pendingDeletion: false,
      },
    ]
    testState.sessions = [
      {
        sessionID: 'session-1',
        title: '退款回复检查',
        versionNo: 2,
        visibilityScope: 'agent_members',
      },
    ]

    render(
      <MemoryRouter>
        <AnnotationAgentChatPage />
      </MemoryRouter>
    )

    expect(await screen.findByTestId('standalone-chat')).toHaveAttribute(
      'data-meta',
      JSON.stringify({ 'session-1': { badge: 'v2', meta: '成员可见' } })
    )
  })

  it('offers creation directly when the employee has no visible annotation agents', () => {
    render(
      <MemoryRouter>
        <AnnotationAgentChatPage />
      </MemoryRouter>
    )

    expect(screen.getByText('创建第一个批注式智能体')).toBeInTheDocument()
    expect(screen.queryByTestId('standalone-chat')).not.toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: '创建智能体' }).length).toBeGreaterThan(0)
  })
})
