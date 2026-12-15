import { describe, expect, it, vi } from 'vitest'
import type { JobDraft, RecruitmentPromptVersion } from '../types'
import { createJobCardFixture } from './job-card-test-fixture'
import { createFormalJobDefinitionRuntime } from './formal-job-definition-runtime'

const prompt = { version: 1, content: '真实岗位卡提示词' }
const members = [
  { ID: 11, name: 'HRBP' },
  { ID: 12, name: '业务负责人' },
  { ID: 13, name: '终面负责人' },
]

const card = createJobCardFixture({
  modelId: 7,
  title: 'FDE 工程师',
  department: '解决方案部',
  jdText: '负责企业 AI 项目交付',
  clarification: {
    hiringReason: '缺少独立交付人才',
    ninetyDayOutcome: '上线一个项目',
    keyScenario: '需求模糊且时间紧',
    mustHave: '复杂 B 端交付',
    trainableAndBonus: '',
    disqualifiers: '',
  },
  owners: {
    hr: { id: '11', name: 'HRBP' },
    business: { id: '12', name: '业务负责人' },
    final: { id: '13', name: '终面负责人' },
  },
  prompt,
})

const jobDraft = (id: number, sessionId: number): JobDraft =>
  ({ job: { ID: id }, session: { ID: sessionId } }) as JobDraft

describe('formal job definition runtime', () => {
  it('用正式插件 API 保存草稿并发布岗位卡', async () => {
    const saveJobDraft = vi.fn().mockResolvedValue(jobDraft(21, 31))
    const publishJob = vi.fn().mockResolvedValue(jobDraft(21, 31))
    const runtime = createFormalJobDefinitionRuntime({
      board: null,
      members,
      storage: window.localStorage,
      services: {
        loadPrompt: vi.fn().mockResolvedValue(prompt as RecruitmentPromptVersion),
        savePrompt: vi.fn(),
        generateJobCard: vi.fn(),
        prefillClarification: vi.fn(),
        listAIModels: vi.fn(),
        saveJobDraft,
        publishJob,
      },
    })

    await expect(runtime.publishJobCard?.(card)).resolves.toEqual({ jobId: 21 })
    expect(saveJobDraft).toHaveBeenCalledWith(
      expect.objectContaining({
        title: 'FDE 工程师',
        criteria: expect.arrayContaining([expect.objectContaining({ mustScore: false })]),
        stageOwners: [
          { stage: 'resume_screening', userId: 11 },
          { stage: 'hr_interview', userId: 11 },
          { stage: 'business_interview', userId: 12 },
          { stage: 'final_interview', userId: 13 },
          { stage: 'final_decision', userId: 11 },
        ],
      })
    )
    expect(publishJob).toHaveBeenCalledWith(expect.objectContaining({ jobId: 21, sessionId: 31 }))
  })
})
