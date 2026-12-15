import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { CandidateTaskView } from './candidate-task-view'
import type { CandidateTask } from '../types'

const task: CandidateTask = {
  application: {
    ID: 41,
    jobId: 7,
    candidateId: 9,
    criteriaVersionId: 3,
    stage: 'hr_interview',
    finalOutcome: '',
    ownerId: 101,
    ownerName: '招聘 HR',
    dueAt: '2026-08-23T10:00:00+08:00',
    source: 'HR 推荐',
    version: 1,
  },
  candidate: {
    ID: 9,
    name: '张三',
    phoneMasked: '138****1234',
    emailMasked: '',
    currentCompany: '示例科技',
    currentTitle: '高级产品经理',
  },
  job: {
    ID: 7,
    code: 'JOB-DEMO',
    title: 'AI 产品经理',
    department: '产品部',
    rawJd: '负责 AI 产品',
    hiringManager: '吴总',
    recruiterName: '招聘 HR',
    targetHeadcount: 1,
    priority: 'high',
    status: 'recruiting',
    hasFinalInterview: false,
    currentCriteriaId: 3,
  },
  criteria: [
    {
      criterion: {
        ID: 11,
        criteriaVersionId: 3,
        type: 'required',
        label: '独立负责复杂产品',
        verificationQuestion: '请讲一个端到端项目',
        sort: 1,
      },
      status: 'verified',
      evidence: {
        ID: 21,
        applicationId: 41,
        criterionId: 11,
        status: 'verified',
        evidenceText: '负责从 0 到 1 上线 AI 工作流',
        sourceLabel: 'HR 一面录音',
        timecodeStart: 132,
        timecodeEnd: 168,
        generatedByAi: true,
      },
    },
    {
      criterion: {
        ID: 12,
        criteriaVersionId: 3,
        type: 'preferred',
        label: '有招聘产品经验',
        verificationQuestion: '业务二面继续验证',
        sort: 2,
      },
      status: 'unknown',
    },
  ],
  assets: [
    {
      ID: 31,
      applicationId: 41,
      uploadedBy: 101,
      type: 'recording',
      name: 'HR一面录音.mp3',
      mimeType: 'audio/mpeg',
      fileSize: 2048,
      round: 'hr_interview',
      authorized: true,
      processingStatus: 'original_ready',
      CreatedAt: '2026-08-21T10:00:00+08:00',
    },
  ],
  decisions: [],
  events: [],
  question: '是否进入业务二面？',
}

describe('CandidateTaskView', () => {
  it('先呈现任务与证据，材料默认收起，保存只提交内部决定', async () => {
    const user = userEvent.setup({ pointerEventsCheck: 0 })
    const onSubmitDecision = vi.fn()
    render(
      <CandidateTaskView
        task={task}
        submitting={false}
        onSubmitDecision={onSubmitDecision}
        onUploadContext={vi.fn()}
        onEditEvidence={vi.fn()}
      />
    )

    expect(screen.getByRole('heading', { name: '是否进入业务二面？' })).toBeInTheDocument()
    expect(screen.getByText('负责从 0 到 1 上线 AI 工作流')).toBeInTheDocument()
    expect(screen.getByText('业务二面继续验证')).toBeInTheDocument()
    expect(screen.queryByText('HR一面录音.mp3')).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /支持材料/ }))
    expect(screen.getByRole('link', { name: /HR一面录音.mp3/ })).toHaveAttribute(
      'href',
      '/api/recruitment/downloadContextAsset?id=31'
    )

    await user.type(screen.getByLabelText('决定理由'), '证据满足当前阶段要求')
    await user.click(screen.getByRole('button', { name: '保存内部决定' }))

    expect(onSubmitDecision).toHaveBeenCalledWith(expect.objectContaining({
      applicationId: 41,
      expectedStage: 'hr_interview',
      decision: 'advance',
      reason: '证据满足当前阶段要求',
    }))
    expect(screen.getByText(/不会自动向候选人发送消息/)).toBeInTheDocument()
  })
})
