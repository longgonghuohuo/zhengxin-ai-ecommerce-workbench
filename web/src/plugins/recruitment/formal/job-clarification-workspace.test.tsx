import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ClarificationResult, RecruitmentPromptVersion } from '../types'
import { JobClarificationWorkspace } from './job-clarification-workspace'

const apiMocks = vi.hoisted(() => ({
  clarifyRecruitmentJob: vi.fn(),
  createRecruitmentPromptVersion: vi.fn(),
  getRecruitmentPromptVersion: vi.fn(),
  publishRecruitmentJob: vi.fn(),
  saveRecruitmentJobDraft: vi.fn(),
}))

vi.mock('../api', () => apiMocks)

const prompt: RecruitmentPromptVersion = {
  ID: 1,
  orgId: 0,
  scene: 'job_clarification',
  version: 1,
  content: '生成结构化岗位草稿',
  active: true,
}

const clarificationResult: ClarificationResult = {
  session: {
    ID: 9,
    phase: 'jd',
    title: 'FDE 工程师',
    department: '解决方案部',
    rawJd: '负责企业 AI 项目的需求澄清、交付和结果回读。',
    criteriaDraft: [],
    promptVersionId: 1,
  },
  turns: [
    { id: 1, role: 'user', content: '我要招一个 FDE', createdAt: '2026-09-01T06:00:00Z' },
    {
      id: 2,
      role: 'assistant',
      content: '我已经整理成一版岗位 JD。',
      createdAt: '2026-09-01T06:00:01Z',
    },
  ],
  assistantText: '我已经整理成一版岗位 JD。',
  structured: {
    assistantText: '我已经整理成一版岗位 JD。',
    phase: 'jd',
    title: 'FDE 工程师',
    department: '解决方案部',
    rawJd: '负责企业 AI 项目的需求澄清、交付和结果回读。',
    criteria: [],
  },
  promptVersion: prompt,
  modelName: 'test-model',
}

const renderWorkspace = () =>
  render(
    <JobClarificationWorkspace
      board={null}
      members={[]}
      onBack={vi.fn()}
      onSaved={vi.fn()}
      onPublished={vi.fn()}
    />
  )

describe('正式岗位澄清首步', () => {
  beforeEach(() => {
    apiMocks.clarifyRecruitmentJob.mockReset()
    apiMocks.getRecruitmentPromptVersion.mockResolvedValue(prompt)
  })

  it('只暴露一个有界输入区，长 JD 不会把发送按钮顶出容器', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWorkspace()

    const editor = screen.getByPlaceholderText(/我要招一个能驻场/)
    await user.click(editor)
    await user.paste('【公司介绍】\n'.repeat(180))

    expect(screen.getAllByRole('textbox')).toHaveLength(1)
    expect(editor).toHaveClass('field-sizing-fixed', 'max-h-40', 'overflow-y-auto')
    expect(screen.getByRole('button', { name: '发送' })).toBeVisible()
  })

  it('发送成功后显示成果稿并自动定位最新回复', async () => {
    apiMocks.clarifyRecruitmentJob.mockResolvedValue(clarificationResult)
    const scrollSpy = vi.spyOn(Element.prototype, 'scrollIntoView')
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWorkspace()

    const editor = screen.getByPlaceholderText(/我要招一个能驻场/)
    await user.type(editor, '我要招一个 FDE')
    scrollSpy.mockClear()
    await user.click(screen.getByRole('button', { name: '发送' }))

    expect(await screen.findByText('我已经整理成一版岗位 JD。')).toBeInTheDocument()
    expect(editor).toHaveValue('')
    expect(
      screen.getByDisplayValue('负责企业 AI 项目的需求澄清、交付和结果回读。')
    ).toBeInTheDocument()
    await waitFor(() => expect(scrollSpy).toHaveBeenCalled())
  })

  it('发送失败后保留原文、显示原因并允许重试', async () => {
    apiMocks.clarifyRecruitmentJob.mockRejectedValue(new Error('招聘 AI 暂时不可用'))
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    renderWorkspace()

    const editor = screen.getByPlaceholderText(/我要招一个能驻场/)
    await user.type(editor, '这是一段真实岗位 JD')
    await user.click(screen.getByRole('button', { name: '发送' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('招聘 AI 暂时不可用')
    expect(editor).toHaveValue('这是一段真实岗位 JD')
    expect(screen.getByRole('button', { name: '重试' })).toBeEnabled()
    expect(warn).toHaveBeenCalledWith('[recruitment] 岗位澄清失败:', expect.any(Error))
    warn.mockRestore()
  })
})
