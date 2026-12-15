import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { CreateWorkspaceAgentDialog } from './workspace-dialogs'

const testState = vi.hoisted(() => ({
  sourceAgents: [] as Array<{
    uuid: string
    name: string
    description: string
    avatar: string
  }>,
  mutate: vi.fn(),
}))

vi.mock('../hooks', () => ({
  useSourceAgents: () => ({
    data: testState.sourceAgents,
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
  useWorkspaceOrgMembers: () => ({
    data: { list: [] },
    isLoading: false,
    isError: false,
  }),
  useCreateWorkspaceAgent: () => ({
    mutate: testState.mutate,
    isPending: false,
  }),
}))

describe('CreateWorkspaceAgentDialog', () => {
  beforeEach(() => {
    testState.sourceAgents = []
    testState.mutate.mockReset()
  })

  it('explains that the runtime source is required instead of silently disabling submit', () => {
    testState.sourceAgents = [
      { uuid: 'source-1', name: '基础助手一', description: '', avatar: '' },
      { uuid: 'source-2', name: '基础助手二', description: '', avatar: '' },
    ]

    render(<CreateWorkspaceAgentDialog open onOpenChange={vi.fn()} orgID={1} />)

    fireEvent.change(screen.getByLabelText('名称'), { target: { value: '目标拆解' } })
    fireEvent.change(screen.getByLabelText('初始提示词·v1'), {
      target: { value: '把目标拆成可执行步骤' },
    })
    fireEvent.click(screen.getByRole('button', { name: '创建并进入对话' }))

    expect(screen.getByText('请选择运行能力来源')).toBeInTheDocument()
    expect(testState.mutate).not.toHaveBeenCalled()
  })

  it('automatically selects the only available runtime source', async () => {
    testState.sourceAgents = [
      { uuid: 'source-1', name: '企业默认助手', description: '默认模型', avatar: '' },
    ]

    render(<CreateWorkspaceAgentDialog open onOpenChange={vi.fn()} orgID={1} />)

    await waitFor(() =>
      expect(screen.getByRole('combobox', { name: '运行能力来源' })).toHaveTextContent(
        '企业默认助手'
      )
    )
  })
})
