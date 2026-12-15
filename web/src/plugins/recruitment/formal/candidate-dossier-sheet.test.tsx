import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { CandidateDossier } from '../types'
import { CandidateDossierSheet } from './candidate-dossier-sheet'

vi.mock('../api', () => ({
  createRecruitmentPromptVersion: vi.fn(),
  downloadRecruitmentAsset: vi.fn(),
  getRecruitmentAIModels: vi.fn().mockResolvedValue([]),
  getRecruitmentPromptVersion: vi.fn().mockResolvedValue({
    ID: 7,
    orgId: 1,
    scene: 'interview_assessment',
    version: 2,
    content: '测试提示词',
    active: true,
  }),
  suggestRecruitmentStageAssessment: vi.fn(),
  submitRecruitmentStageAssessment: vi.fn(),
  transcribeRecruitmentRecording: vi.fn(),
  uploadCandidateContext: vi.fn(),
}))

const dossier: CandidateDossier = {
  application: {
    ID: 31,
    jobId: 7,
    candidateId: 21,
    criteriaVersionId: 19,
    stage: 'business_interview',
    finalOutcome: '',
    ownerId: 13,
    ownerName: '林然',
    dueAt: null,
    source: '简历导入',
    version: 3,
  },
  candidate: {
    ID: 21,
    name: '顾晨',
    phoneMasked: '',
    emailMasked: '',
    currentCompany: '星辰科技',
    currentTitle: '全栈工程师',
  },
  job: {
    ID: 7,
    code: 'JOB-FDE-007',
    title: 'FDE 工程师',
    department: '解决方案部',
    rawJd: 'JD',
    hiringManager: '',
    recruiterName: '',
    targetHeadcount: 2,
    priority: 'normal',
    status: 'recruiting',
    hasFinalInterview: true,
    currentCriteriaId: 19,
  },
  criteria: [
    {
      criterion: {
        ID: 101,
        criteriaVersionId: 19,
        type: 'required',
        label: '结果交付',
        verificationQuestion: '请讲一次交付',
        weight: 100,
        sort: 1,
      },
      status: 'unknown',
    },
  ],
  assets: [
    {
      ID: 201,
      applicationId: 31,
      uploadedBy: 12,
      type: 'recording',
      name: 'HR-一面.m4a',
      mimeType: 'audio/mp4',
      fileSize: 100,
      round: 'hr_interview',
      stage: 'hr_interview',
      authorized: true,
      processingStatus: 'transcribed',
      transcript: '面试官你好。候选人你好。',
      transcriptSegments: [
        { speakerId: 0, startMs: 0, endMs: 900, text: '面试官你好。' },
        { speakerId: 1, startMs: 1000, endMs: 1800, text: '候选人你好。' },
      ],
    },
  ],
  decisions: [],
  events: [],
  question: '是否进入下一轮？',
  resumeAnalysis: {
    id: 301,
    jobId: 7,
    name: '顾晨简历.pdf',
    mimeType: 'application/pdf',
    fileSize: 100,
    authorized: true,
    parseAuthorized: true,
    status: 'confirmed',
    candidateName: '顾晨',
    currentCompany: '星辰科技',
    currentTitle: '全栈工程师',
    parsedText: '简历文字',
    aiSummary: '简历中有交付经验。',
    aiOverallScore: 4.1,
    aiCriterionScores: [],
    greeting: '',
    providerType: 'local',
    modelName: 'qwen',
    errorMessage: '',
    createdAt: '2026-09-04T08:00:00Z',
    updatedAt: '2026-09-04T08:00:00Z',
  },
  aiAssessments: [
    {
      ID: 401,
      stage: 'hr_interview',
      applicationVersion: 2,
      criteriaVersionId: 19,
      generatedBy: 12,
      modelId: 63,
      modelName: 'qwen3.7-plus',
      promptVersionId: 7,
      promptVersion: 2,
      summary: 'AI 认为交付证据较完整。',
      totalScore: 4,
      suggestedDecision: 'advance',
      criterionScores: [{ criterionId: 101, score: 4, note: '有明确交付结果。' }],
      followUpQuestions: [],
      generatedAt: '2026-09-04T09:00:00Z',
    },
  ],
  assessments: [
    {
      ID: 501,
      stage: 'hr_interview',
      criteriaVersionId: 19,
      evaluatorId: 12,
      evaluatorName: '传忻',
      overallNote: '人工确认能独立交付。',
      totalScore: 5,
      decision: 'advance',
      toStage: 'business_interview',
      submittedAt: '2026-09-04T09:10:00Z',
      scores: [{ ID: 601, criterionId: 101, score: 5, note: '证据充分。' }],
      scoreCount: 1,
    },
  ],
}

describe('候选人完整档案', () => {
  it('按初筛、评价、交接顺序展示，并区分 AI、人工和发言人', async () => {
    render(
      <CandidateDossierSheet
        open
        dossier={dossier}
        members={[]}
        loading={false}
        onOpenChange={vi.fn()}
        onSubmitted={vi.fn()}
      />
    )

    const resume = await screen.findByText('AI 简历初筛')
    const evaluations = screen.getByText('面试评价记录')
    const handoff = screen.getByText('交接材料')
    expect(
      resume.compareDocumentPosition(evaluations) & Node.DOCUMENT_POSITION_FOLLOWING
    ).toBeTruthy()
    expect(
      evaluations.compareDocumentPosition(handoff) & Node.DOCUMENT_POSITION_FOLLOWING
    ).toBeTruthy()
    expect(screen.getByText('评分人：传忻')).toBeInTheDocument()
    expect(screen.getAllByText('AI 评价').length).toBeGreaterThan(0)
    expect(screen.getAllByText('人工评价').length).toBeGreaterThan(0)
    expect(screen.getByText('发言人 1')).toBeInTheDocument()
    expect(screen.getByText('发言人 2')).toBeInTheDocument()
  })

  it('每一轮都直接展示进级、淘汰和终止流程操作', async () => {
    render(
      <CandidateDossierSheet
        open
        intendedStage="final_interview"
        dossier={dossier}
        members={[]}
        loading={false}
        onOpenChange={vi.fn()}
        onSubmitted={vi.fn()}
      />
    )

    expect(await screen.findByText('本轮状态与流转')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '进入下一阶段' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '淘汰' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '终止招聘流程' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '未到场' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '候选人退出' })).toBeInTheDocument()
  })

  it('历史候选人没有 AI 初筛快照时仍保留完整档案结构，并从成员表还原评分人', async () => {
    render(
      <CandidateDossierSheet
        open
        dossier={{
          ...dossier,
          resumeAnalysis: null,
          assessments: [{ ...dossier.assessments[0], evaluatorName: '' }],
        }}
        members={[{ ID: 12, name: '传忻' }]}
        loading={false}
        onOpenChange={vi.fn()}
        onSubmitted={vi.fn()}
      />
    )

    const resume = await screen.findByText('AI 简历初筛')
    const evaluations = screen.getByText('面试评价记录')
    const handoff = screen.getByText('交接材料')
    expect(screen.getByText('尚无 AI 简历初筛记录')).toBeInTheDocument()
    expect(screen.getByText('评分人：传忻')).toBeInTheDocument()
    expect(
      resume.compareDocumentPosition(evaluations) & Node.DOCUMENT_POSITION_FOLLOWING
    ).toBeTruthy()
    expect(
      evaluations.compareDocumentPosition(handoff) & Node.DOCUMENT_POSITION_FOLLOWING
    ).toBeTruthy()
  })
})
