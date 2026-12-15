import { describe, expect, it } from 'vitest'
import {
  buildJobCriteriaGenerationInput,
  JOB_CRITERIA_PROMPT_VERSION,
  jobCriteriaGeneratorPromptV3,
} from './job-criteria-generator-prompt'

describe('job criteria generator prompt contract', () => {
  it('keeps the JD evidence, human confirmation, scoring anchors and stage assignment gates', () => {
    expect(JOB_CRITERIA_PROMPT_VERSION).toBe(4)
    expect(jobCriteriaGeneratorPromptV3).toContain('role_analysis')
    expect(jobCriteriaGeneratorPromptV3).toContain('岗位因果链')
    expect(jobCriteriaGeneratorPromptV3).toContain('反证检查')
    expect(jobCriteriaGeneratorPromptV3).toContain('supporting_jd_evidence')
    expect(jobCriteriaGeneratorPromptV3).toContain('supporting_clarification_evidence')
    expect(jobCriteriaGeneratorPromptV3).toContain('recruitment_clarification')
    expect(jobCriteriaGeneratorPromptV3).toContain('needs_confirmation')
    expect(jobCriteriaGeneratorPromptV3).toContain('anchor_1')
    expect(jobCriteriaGeneratorPromptV3).toContain('anchor_3')
    expect(jobCriteriaGeneratorPromptV3).toContain('anchor_5')
    expect(jobCriteriaGeneratorPromptV3).toContain('primary_stage')
    expect(jobCriteriaGeneratorPromptV3).toContain('weight_total')
    expect(jobCriteriaGeneratorPromptV3).toContain('不能自行补成正式要求')
    expect(jobCriteriaGeneratorPromptV3).toContain('不是替公司决定招谁')
    expect(jobCriteriaGeneratorPromptV3).toContain('生成 5 至 7 项')
    expect(jobCriteriaGeneratorPromptV3).toContain('不得少于 5 项')
    expect(jobCriteriaGeneratorPromptV3).toContain(
      'company_context 和 interview_stages 由系统自动注入'
    )
    expect(jobCriteriaGeneratorPromptV3).toContain('缺失的组织资料不得阻断生成')
    expect(jobCriteriaGeneratorPromptV3).toContain('input_usage')
  })

  it('composes organization context and interview owners without adding user fields', () => {
    const message = buildJobCriteriaGenerationInput({
      jobDescription: '负责企业 AI 项目交付。',
      companyContext: {
        business: '企业 AI 与数字化落地',
        customers: '复杂 B 端客户',
        team: 'FDE、产品与 AI 工程协作',
        waysOfWorking: '先定义验收标准，再小步上线',
      },
      interviewStages: [
        { id: 'hr', goal: '动机与基础经历', owner: '传忻 · HRBP' },
        { id: 'business', goal: '业务与交付能力', owner: '林然 · FDE 负责人' },
      ],
      clarification: {
        hiringReason: '当前缺少能独立交付的人',
        ninetyDayOutcome: '独立主导一个项目上线',
        keyScenario: '在需求模糊时完成澄清与验收',
        mustHave: '复杂 B 端交付与跨团队推进',
        trainableAndBonus: 'AI 工具经验是加分项',
        disqualifiers: '无法说清个人贡献',
      },
    })

    expect(message).toContain('<job_description>')
    expect(message).toContain('企业 AI 与数字化落地')
    expect(message).toContain('复杂 B 端客户')
    expect(message).toContain('FDE、产品与 AI 工程协作')
    expect(message).toContain('user_input_required="false"')
    expect(message).toContain('<recruitment_clarification')
    expect(message).toContain('独立主导一个项目上线')
    expect(message).toContain('复杂 B 端交付与跨团队推进')
    expect(message).toContain('owner="传忻 · HRBP"')
    expect(message).toContain('owner="林然 · FDE 负责人"')
  })
})
