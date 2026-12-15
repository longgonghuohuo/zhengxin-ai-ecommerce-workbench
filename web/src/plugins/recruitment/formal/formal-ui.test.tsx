import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { JobBoard, JobSummary } from '../types'
import { CandidateBoard } from './candidate-board'
import { JobOverview } from './job-overview'

const summary: JobSummary = {
  id: 7,
  code: 'JOB-FDE-007',
  title: 'FDE 工程师',
  department: '解决方案部',
  hiringManager: '',
  recruiterName: '',
  targetHeadcount: 2,
  status: 'recruiting',
  applicationCount: 8,
  pendingTaskCount: 5,
  funnel: {
    resumes: 8,
    hrScheduled: 5,
    hrPassed: 3,
    businessEntered: 3,
    businessPassed: 2,
    finalEntered: 1,
    hired: 1,
  },
  stageOwners: [
    { stage: 'resume_screening', userId: 11, userName: '徐婷' },
    { stage: 'hr_interview', userId: 12, userName: '传忻' },
    { stage: 'business_interview', userId: 13, userName: '林然' },
    { stage: 'final_interview', userId: 14, userName: '周嘉' },
    { stage: 'final_decision', userId: 11, userName: '徐婷' },
  ],
}

const board: JobBoard = {
  job: {
    ID: 7,
    code: summary.code,
    title: summary.title,
    department: summary.department,
    rawJd: 'JD',
    hiringManager: '',
    recruiterName: '',
    targetHeadcount: 2,
    priority: 'normal',
    status: 'recruiting',
    hasFinalInterview: true,
    currentCriteriaId: 19,
  },
  summary,
  stageOwners: summary.stageOwners,
  criteria: [],
  clarificationSession: null,
  candidates: [],
}

describe('正式招聘工作台', () => {
  it('岗位卡只展示关键摘要，整张卡明确进入候选人看板', async () => {
    const user = userEvent.setup()
    const onOpen = vi.fn()
    render(
      <JobOverview
        jobs={[summary]}
        loading={false}
        failed={false}
        onRetry={vi.fn()}
        onCreate={vi.fn()}
        onOpen={onOpen}
        onEdit={vi.fn()}
        onStatusChange={vi.fn()}
        statusChangingJobId={null}
      />
    )

    expect(screen.getByRole('heading', { name: '正在招聘' })).toBeInTheDocument()
    expect(screen.getByText('流程中')).toBeInTheDocument()
    expect(screen.getByText('拟录用')).toBeInTheDocument()
    expect(screen.queryByText('约到一面')).not.toBeInTheDocument()
    expect(screen.queryByText('传忻')).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '查看 FDE 工程师的候选人' }))
    expect(onOpen).toHaveBeenCalledWith(7)
  })

  it('暂停岗位前说明影响，确认后进入可恢复的已暂停招聘区', async () => {
    const user = userEvent.setup()
    const onStatusChange = vi.fn()
    const paused = { ...summary, id: 8, title: '历史岗位', status: 'paused' as const }
    render(
      <JobOverview
        jobs={[summary, paused]}
        loading={false}
        failed={false}
        onRetry={vi.fn()}
        onCreate={vi.fn()}
        onOpen={vi.fn()}
        onEdit={vi.fn()}
        onStatusChange={onStatusChange}
        statusChangingJobId={null}
      />
    )

    expect(screen.getByRole('heading', { name: '已暂停招聘' })).toBeInTheDocument()
    expect(screen.getByText('历史岗位')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '暂停招聘' }))
    expect(screen.getByRole('alertdialog')).toHaveTextContent(
      '已有候选人、面试记录和交接材料都会保留'
    )
    await user.click(screen.getByRole('button', { name: '确认暂停' }))
    expect(onStatusChange).toHaveBeenCalledWith(7, 'paused', 'recruiting')

    await user.click(screen.getByRole('button', { name: '恢复招聘' }))
    expect(onStatusChange).toHaveBeenCalledWith(8, 'recruiting', 'paused')
  })

  it('顶部导入简历与初筛列加号复用同一个导入动作', async () => {
    const user = userEvent.setup()
    const onImport = vi.fn()
    render(
      <CandidateBoard
        board={board}
        onBack={vi.fn()}
        onEdit={vi.fn()}
        onImport={onImport}
        onOpenCandidate={vi.fn()}
      />
    )

    await user.click(screen.getByRole('button', { name: '导入简历' }))
    await user.click(screen.getByRole('button', { name: '添加简历' }))
    expect(onImport).toHaveBeenCalledTimes(2)
    expect(screen.getByText('负责人：传忻')).toBeInTheDocument()
    expect(screen.getByText('负责人：林然')).toBeInTheDocument()
  })

  it('历史岗位看板没有阶段负责人时显示待分配', () => {
    render(
      <CandidateBoard
        board={{ ...board, stageOwners: null } as unknown as JobBoard}
        onBack={vi.fn()}
        onEdit={vi.fn()}
        onImport={vi.fn()}
        onOpenCandidate={vi.fn()}
      />
    )

    expect(screen.getAllByText('负责人：待分配').length).toBeGreaterThan(0)
  })

  it('已暂停岗位仍可查看候选人，但不再提供导入简历入口', () => {
    render(
      <CandidateBoard
        board={{
          ...board,
          job: { ...board.job, status: 'paused' },
          candidates: [
            {
              applicationId: 31,
              candidateId: 21,
              candidateName: '保留候选人',
              currentCompany: '星辰科技',
              currentTitle: 'FDE 工程师',
              source: '简历导入',
              stage: 'hr_interview',
              ownerId: 11,
              ownerName: '徐婷',
              dueAt: null,
              applicationVersion: 2,
              aiStatus: 'ready',
              aiScore: 4.2,
              finalOutcome: '',
            },
          ],
        }}
        onBack={vi.fn()}
        onEdit={vi.fn()}
        onImport={vi.fn()}
        onOpenCandidate={vi.fn()}
      />
    )

    expect(screen.getByText('已暂停')).toBeInTheDocument()
    expect(screen.getByText('保留候选人')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '导入简历' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '添加简历' })).not.toBeInTheDocument()
  })

  it('已录取候选人仍保留在岗位看板中', () => {
    render(
      <CandidateBoard
        board={{
          ...board,
          candidates: [
            {
              applicationId: 31,
              candidateId: 21,
              candidateName: '张三',
              currentCompany: '星辰科技',
              currentTitle: 'FDE 工程师',
              source: '简历导入',
              stage: 'ended',
              ownerId: 11,
              ownerName: '徐婷',
              dueAt: null,
              applicationVersion: 6,
              aiStatus: 'ready',
              aiScore: 4.6,
              finalOutcome: 'offer_intent',
            },
          ],
        }}
        onBack={vi.fn()}
        onEdit={vi.fn()}
        onImport={vi.fn()}
        onOpenCandidate={vi.fn()}
      />
    )

    expect(screen.getByText('已结束')).toBeInTheDocument()
    expect(screen.getByText('拟录用')).toBeInTheDocument()
    expect(screen.getByText('张三')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '拖动 张三' })).not.toBeInTheDocument()
  })
})
