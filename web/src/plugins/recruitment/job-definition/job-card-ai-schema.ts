import { z } from 'zod'
import type { GenerateJobCardInput, JobCardDraft } from './job-definition-contract'

export interface ParseJobCardAIResponseInput {
  rawText: string
  generationInput: GenerateJobCardInput
  modelName: string
  generatedAt?: string
}

const nonEmptyText = z.string().trim().min(1)
const textList = z.array(nonEmptyText)

const criterionSchema = z
  .object({
    label: nonEmptyText,
    type: z.enum(['required', 'preferred', 'trainable', 'disqualifier']),
    description: nonEmptyText,
    supporting_jd_evidence: textList,
    supporting_clarification_evidence: textList,
    source_status: z.enum(['confirmed', 'suggested']),
    weight: z.number().int().min(0).max(100),
    primary_stage: z.enum(['hr', 'business', 'final']),
    verification_question: nonEmptyText,
    follow_up_questions: textList.min(2),
    evidence_to_capture: textList.min(1),
    anchor_1: nonEmptyText,
    anchor_3: nonEmptyText,
    anchor_5: nonEmptyText,
    bias_warning: nonEmptyText,
  })
  .strict()
  .superRefine((criterion, context) => {
    if (
      criterion.supporting_jd_evidence.length === 0 &&
      criterion.supporting_clarification_evidence.length === 0
    ) {
      context.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['supporting_jd_evidence'],
        message: '每项标准至少需要一条 JD 或澄清依据',
      })
    }
    if (criterion.type === 'disqualifier' && criterion.weight !== 0) {
      context.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['weight'],
        message: '淘汰项权重必须为 0',
      })
    }
    if (criterion.type !== 'disqualifier' && criterion.weight <= 0) {
      context.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['weight'],
        message: '非淘汰项权重必须大于 0',
      })
    }
  })

const aiOutputSchema = z
  .object({
    assistant_summary: nonEmptyText,
    prompt_version: z.number().int().positive(),
    role_analysis: z
      .object({
        mission: nonEmptyText,
        ninety_day_outcome: nonEmptyText,
        key_success_conditions: textList.min(1),
        main_failure_risks: textList.min(1),
        criteria_design_logic: nonEmptyText,
      })
      .strict(),
    input_usage: z
      .object({
        job_description: z.literal('used'),
        recruitment_clarification: z.literal('used'),
        company_context_fields_used: textList,
        interview_stages_used: z.array(z.enum(['hr', 'business', 'final'])).min(1),
        missing_context: textList,
      })
      .strict(),
    needs_confirmation: z
      .array(
        z
          .object({
            question: nonEmptyText,
            reason: nonEmptyText,
          })
          .strict()
      )
      .max(12),
    criteria: z
      .array(criterionSchema)
      .min(5, '评价标准必须为 5 至 7 项')
      .max(7, '评价标准必须为 5 至 7 项'),
    coverage_check: z
      .object({
        covered_jd_requirements: textList,
        uncovered_jd_requirements: textList,
        weight_total: z.number().int(),
      })
      .strict(),
  })
  .strict()
  .superRefine((output, context) => {
    const weightTotal = output.criteria
      .filter((criterion) => criterion.type !== 'disqualifier')
      .reduce((total, criterion) => total + criterion.weight, 0)
    if (weightTotal !== 100 || output.coverage_check.weight_total !== 100) {
      context.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['coverage_check', 'weight_total'],
        message: `非淘汰项权重必须等于 100，当前为 ${weightTotal}`,
      })
    }
  })

const stableId = (value: string) => {
  let hash = 2166136261
  for (let index = 0; index < value.length; index += 1) {
    hash ^= value.charCodeAt(index)
    hash = Math.imul(hash, 16777619)
  }
  return Math.abs(hash).toString(36)
}

const formatSchemaError = (error: z.ZodError) => {
  const issue = error.issues[0]
  const field = issue?.path.length ? `${issue.path.join('.')}：` : ''
  return `${field}${issue?.message ?? '结构不符合约定'}`
}

export const parseJobCardAIResponse = (input: ParseJobCardAIResponseInput): JobCardDraft => {
  const rawText = input.rawText.trim()
  let decoded: unknown
  try {
    decoded = JSON.parse(rawText)
  } catch (error) {
    const reason = error instanceof Error ? error.message : '无法解析'
    throw new Error(`模型没有返回严格 JSON：${reason}`)
  }

  const parsed = aiOutputSchema.safeParse(decoded)
  if (!parsed.success) {
    throw new Error(`岗位卡 JSON 校验失败：${formatSchemaError(parsed.error)}`)
  }
  const output = parsed.data
  if (output.prompt_version !== input.generationInput.prompt.version) {
    throw new Error(
      `岗位卡 JSON 校验失败：提示词版本应为 ${input.generationInput.prompt.version}，实际为 ${output.prompt_version}`
    )
  }
  for (const criterion of output.criteria) {
    if (!input.generationInput.owners[criterion.primary_stage]) {
      throw new Error(`岗位卡 JSON 校验失败：${criterion.primary_stage} 环节没有负责人`)
    }
  }

  const generatedAt = input.generatedAt ?? new Date().toISOString()
  const criteria = output.criteria.map((criterion, index) => ({
    id: `criterion-${stableId(`${input.generationInput.title}-${index}-${criterion.label}`)}`,
    label: criterion.label,
    type: criterion.type,
    weight: criterion.weight,
    description: criterion.description,
    primaryStage: criterion.primary_stage,
    verificationQuestion: criterion.verification_question,
    followUpQuestions: criterion.follow_up_questions,
    evidenceToCapture: criterion.evidence_to_capture,
    anchors: {
      low: criterion.anchor_1,
      medium: criterion.anchor_3,
      high: criterion.anchor_5,
    },
    jdEvidence: [
      ...criterion.supporting_jd_evidence,
      ...criterion.supporting_clarification_evidence,
    ].join('；'),
    supportingJdEvidence: criterion.supporting_jd_evidence,
    supportingClarificationEvidence: criterion.supporting_clarification_evidence,
    sourceStatus: criterion.source_status,
    biasWarning: criterion.bias_warning,
  }))

  return {
    id: `job-card-${stableId(`${input.generationInput.title}-${input.generationInput.jdText}-${generatedAt}`)}`,
    title: input.generationInput.title,
    department: input.generationInput.department,
    jdText: input.generationInput.jdText,
    clarification: { ...input.generationInput.clarification },
    owners: { ...input.generationInput.owners },
    criteria,
    analysisSummary: output.assistant_summary,
    roleAnalysis: {
      mission: output.role_analysis.mission,
      ninetyDayOutcome: output.role_analysis.ninety_day_outcome,
      keySuccessConditions: output.role_analysis.key_success_conditions,
      mainFailureRisks: output.role_analysis.main_failure_risks,
      criteriaDesignLogic: output.role_analysis.criteria_design_logic,
    },
    inputUsage: {
      jobDescription: output.input_usage.job_description,
      recruitmentClarification: output.input_usage.recruitment_clarification,
      companyContextFieldsUsed: output.input_usage.company_context_fields_used,
      interviewStagesUsed: output.input_usage.interview_stages_used,
      missingContext: output.input_usage.missing_context,
    },
    needsConfirmation: output.needs_confirmation,
    coverageCheck: {
      coveredJdRequirements: output.coverage_check.covered_jd_requirements,
      uncoveredJdRequirements: output.coverage_check.uncovered_jd_requirements,
      weightTotal: output.coverage_check.weight_total,
    },
    promptVersion: output.prompt_version,
    modelName: input.modelName,
    generatedAt,
  }
}
