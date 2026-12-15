import { describe, expect, it } from 'vitest'
import type { GenerateJobCardInput } from './job-definition-contract'
import { parseJobCardAIResponse } from './job-card-ai-schema'

const generationInput: GenerateJobCardInput = {
  modelId: 7,
  title: 'FDE 工程师',
  department: '解决方案部',
  jdText: '负责企业 AI 项目的需求澄清、方案设计和落地交付。',
  clarification: {
    hiringReason: '缺少能独立交付的人',
    ninetyDayOutcome: '90 天内主导一个项目上线',
    keyScenario: '客户需求模糊且多方目标不一致',
    mustHave: '复杂 B 端交付与跨团队推进',
    trainableAndBonus: 'AI 工具经验是加分项',
    disqualifiers: '无法说清个人贡献',
  },
  owners: {
    hr: { id: '1', name: '传忻 · HRBP' },
    business: { id: '2', name: '林然 · FDE 负责人' },
    final: { id: '3', name: '周嘉 · 业务负责人' },
  },
  prompt: { version: 3, content: '只输出严格 JSON' },
}

const criterion = (index: number, weight: number) => ({
  label: `标准 ${index}`,
  type: index === 5 ? 'trainable' : 'required',
  description: `标准 ${index} 与岗位结果的关系。`,
  supporting_jd_evidence: [`JD 依据 ${index}`],
  supporting_clarification_evidence: [`澄清依据 ${index}`],
  source_status: 'confirmed',
  weight,
  primary_stage: index === 4 ? 'hr' : index === 5 ? 'final' : 'business',
  verification_question: `请讲标准 ${index} 的真实经历。`,
  follow_up_questions: ['你的关键判断是什么？', '如何确认结果有效？'],
  evidence_to_capture: ['个人责任', '结果证据'],
  anchor_1: '没有提供有效证据。',
  anchor_3: '能说明行动和结果。',
  anchor_5: '能在复杂场景稳定复现。',
  bias_warning: '不要用表达流畅度代替事实证据。',
})

const validOutput = () => ({
  assistant_summary: '围绕入职结果形成 5 项可复核标准。',
  prompt_version: 3,
  role_analysis: {
    mission: '把模糊的企业 AI 需求转成可验收结果。',
    ninety_day_outcome: '独立主导一个项目上线并完成验收。',
    key_success_conditions: ['需求澄清', '复杂项目交付'],
    main_failure_risks: ['只会演示模型，不能完成业务交付'],
    criteria_design_logic: '标准覆盖结果交付、专业判断、协作和学习复盘。',
  },
  input_usage: {
    job_description: 'used',
    recruitment_clarification: 'used',
    company_context_fields_used: [],
    interview_stages_used: ['hr', 'business', 'final'],
    missing_context: ['company_context'],
  },
  needs_confirmation: [],
  criteria: [
    criterion(1, 25),
    criterion(2, 20),
    criterion(3, 20),
    criterion(4, 20),
    criterion(5, 15),
  ],
  coverage_check: {
    covered_jd_requirements: ['需求澄清', '项目交付'],
    uncovered_jd_requirements: [],
    weight_total: 100,
  },
})

describe('job card AI JSON schema', () => {
  it('把严格 JSON 转成页面唯一使用的岗位卡结构', () => {
    const card = parseJobCardAIResponse({
      rawText: JSON.stringify(validOutput()),
      generationInput,
      modelName: 'claude-opus-4-7',
      generatedAt: '2026-09-01T12:00:00.000Z',
    })

    expect(card.modelName).toBe('claude-opus-4-7')
    expect(card.promptVersion).toBe(3)
    expect(card.criteria).toHaveLength(5)
    expect(card.criteria[0].supportingJdEvidence).toEqual(['JD 依据 1'])
    expect(card.roleAnalysis?.mission).toContain('可验收结果')
    expect(card.coverageCheck?.weightTotal).toBe(100)
    expect(card.generatedAt).toBe('2026-09-01T12:00:00.000Z')
  })

  it('拒绝代码围栏、少于 5 项和错误权重，不让页面展示半成品', () => {
    expect(() =>
      parseJobCardAIResponse({
        rawText: `\`\`\`json\n${JSON.stringify(validOutput())}\n\`\`\``,
        generationInput,
        modelName: 'claude-opus-4-7',
      })
    ).toThrow(/严格 JSON/)

    const invalid = validOutput()
    invalid.criteria = invalid.criteria.slice(0, 4)
    invalid.coverage_check.weight_total = 85
    expect(() =>
      parseJobCardAIResponse({
        rawText: JSON.stringify(invalid),
        generationInput,
        modelName: 'claude-opus-4-7',
      })
    ).toThrow(/5 至 7|权重/)
  })
})
