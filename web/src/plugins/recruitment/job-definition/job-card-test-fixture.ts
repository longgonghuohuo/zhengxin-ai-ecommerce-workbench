import type {
  GenerateJobCardInput,
  JobCardDraft,
  JobDefinitionCriterion,
} from './job-definition-contract'

const definitions = [
  ['结果交付', 'required', 25, 'business'],
  ['核心专业能力', 'required', 25, 'business'],
  ['关键场景判断', 'required', 20, 'business'],
  ['协作与推进', 'required', 15, 'hr'],
  ['学习与可培养性', 'trainable', 15, 'final'],
  ['明确不合适情况', 'disqualifier', 0, 'hr'],
] as const

export const createJobCardFixture = (input: GenerateJobCardInput): JobCardDraft => ({
  id: 'job-card-fixture',
  title: input.title,
  department: input.department,
  jdText: input.jdText,
  clarification: { ...input.clarification },
  owners: { ...input.owners },
  criteria: definitions.map(
    ([label, type, weight, primaryStage], index): JobDefinitionCriterion => ({
      id: `criterion-${index + 1}`,
      label,
      type,
      weight,
      description: `${label}与岗位成功直接相关。`,
      primaryStage,
      verificationQuestion: `请讲一次能证明“${label}”的真实经历。`,
      followUpQuestions: ['你的关键判断是什么？', '如何确认结果有效？'],
      evidenceToCapture: ['个人责任', '结果证据'],
      anchors: {
        low: '没有提供达到岗位要求的有效证据。',
        medium: '提供了足以完成本岗位工作的证据。',
        high: '能在复杂场景中稳定复现，并说明结果和方法。',
      },
      jdEvidence: `JD 依据 ${index + 1}；澄清依据 ${index + 1}`,
      supportingJdEvidence: [`JD 依据 ${index + 1}`],
      supportingClarificationEvidence: [`澄清依据 ${index + 1}`],
      sourceStatus: 'confirmed',
      biasWarning: '不要用主观印象代替事实证据。',
    })
  ),
  analysisSummary: '围绕入职结果形成 6 项可复核标准。',
  roleAnalysis: {
    mission: '把模糊需求转成可验收的企业 AI 项目结果。',
    ninetyDayOutcome: input.clarification.ninetyDayOutcome,
    keySuccessConditions: ['需求澄清', '结果交付', '跨团队推进'],
    mainFailureRisks: ['只会演示模型，不能完成业务交付'],
    criteriaDesignLogic: '六项标准覆盖岗位成功条件、关键场景和主要失败风险。',
  },
  inputUsage: {
    jobDescription: 'used',
    recruitmentClarification: 'used',
    companyContextFieldsUsed: [],
    interviewStagesUsed: ['hr', 'business', 'final'],
    missingContext: ['company_context'],
  },
  needsConfirmation: [],
  coverageCheck: {
    coveredJdRequirements: ['结果交付', '专业能力'],
    uncoveredJdRequirements: [],
    weightTotal: 100,
  },
  promptVersion: input.prompt.version,
  modelName: 'claude-opus-4-7',
  generatedAt: '2026-09-01T12:00:00.000Z',
})
