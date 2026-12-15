export type JobDefinitionStep = 'jd' | 'clarification' | 'card'

export type InterviewStage = 'hr' | 'business' | 'final'

export type CriterionType = 'required' | 'preferred' | 'trainable' | 'disqualifier'

export interface RecruitmentClarificationAnswers {
  hiringReason: string
  ninetyDayOutcome: string
  keyScenario: string
  mustHave: string
  trainableAndBonus: string
  disqualifiers: string
}

export interface InterviewOwner {
  id: string
  name: string
}

export interface InterviewOwners {
  hr: InterviewOwner | null
  business: InterviewOwner | null
  final: InterviewOwner | null
}

export interface JobDefinitionCriterion {
  id: string
  label: string
  type: CriterionType
  weight: number
  description: string
  primaryStage: InterviewStage
  verificationQuestion: string
  followUpQuestions: string[]
  evidenceToCapture?: string[]
  anchors: {
    low: string
    medium: string
    high: string
  }
  jdEvidence: string
  supportingJdEvidence?: string[]
  supportingClarificationEvidence?: string[]
  sourceStatus?: 'confirmed' | 'suggested'
  biasWarning: string
}

export interface JobCardInputUsage {
  jobDescription: 'used'
  recruitmentClarification: 'used'
  companyContextFieldsUsed: string[]
  interviewStagesUsed: InterviewStage[]
  missingContext: string[]
}

export interface JobCardConfirmation {
  question: string
  reason: string
}

export interface JobCardCoverageCheck {
  coveredJdRequirements: string[]
  uncoveredJdRequirements: string[]
  weightTotal: number
}

export interface JobCardRoleAnalysis {
  mission: string
  ninetyDayOutcome: string
  keySuccessConditions: string[]
  mainFailureRisks: string[]
  criteriaDesignLogic: string
}

export interface JobCardDraft {
  id: string
  title: string
  department: string
  jdText: string
  clarification: RecruitmentClarificationAnswers
  owners: InterviewOwners
  criteria: JobDefinitionCriterion[]
  analysisSummary?: string
  roleAnalysis?: JobCardRoleAnalysis
  inputUsage?: JobCardInputUsage
  needsConfirmation?: JobCardConfirmation[]
  coverageCheck?: JobCardCoverageCheck
  promptVersion: number
  modelName?: string
  generatedAt: string
}

export interface JobDefinitionDraft {
  schemaVersion: 1
  step: JobDefinitionStep
  jdText: string
  title: string
  department: string
  clarification: RecruitmentClarificationAnswers
  owners: InterviewOwners
  card: JobCardDraft | null
  aiModelId: number | null
  uncertainties: string[]
}

export interface PromptSnapshot {
  version: number
  content: string
}

export interface MemberOption {
  id: string
  name: string
}

export interface AIModelOption {
  modelId: number
  name: string
  displayName: string
  providerName: string
  recommended: boolean
  inputPrice: number
  outputPrice: number
}

export interface GenerateJobCardInput {
  modelId: number
  title: string
  department: string
  jdText: string
  clarification: RecruitmentClarificationAnswers
  owners: InterviewOwners
  prompt: PromptSnapshot
}

export interface ClarificationPrefillResult {
  title: string
  department: string
  clarification: RecruitmentClarificationAnswers
  uncertainties: string[]
  modelId: number
  modelName: string
  promptVersion: number
}

export interface JobDefinitionRuntime {
  loadDraft: () => Promise<JobDefinitionDraft | null>
  saveDraft: (draft: JobDefinitionDraft) => Promise<void>
  clearDraft: () => Promise<void>
  loadPrompt: () => Promise<PromptSnapshot>
  savePrompt: (content: string) => Promise<PromptSnapshot>
  loadClarificationPrompt: () => Promise<PromptSnapshot>
  saveClarificationPrompt: (content: string) => Promise<PromptSnapshot>
  listAIModels: () => Promise<AIModelOption[]>
  prefillClarification: (input: {
    modelId: number
    jdText: string
    prompt: PromptSnapshot
  }) => Promise<ClarificationPrefillResult>
  listMembers: () => Promise<MemberOption[]>
  generateJobCard: (input: GenerateJobCardInput) => Promise<JobCardDraft>
  publishJobCard?: (card: JobCardDraft) => Promise<{ jobId: number }>
}

export const emptyClarificationAnswers = (): RecruitmentClarificationAnswers => ({
  hiringReason: '',
  ninetyDayOutcome: '',
  keyScenario: '',
  mustHave: '',
  trainableAndBonus: '',
  disqualifiers: '',
})

export const emptyInterviewOwners = (): InterviewOwners => ({
  hr: null,
  business: null,
  final: null,
})

export const createEmptyJobDefinitionDraft = (): JobDefinitionDraft => ({
  schemaVersion: 1,
  step: 'jd',
  jdText: '',
  title: '',
  department: '',
  clarification: emptyClarificationAnswers(),
  owners: emptyInterviewOwners(),
  card: null,
  aiModelId: null,
  uncertainties: [],
})

export const clarificationRequiredKeys: Array<keyof RecruitmentClarificationAnswers> = [
  'hiringReason',
  'ninetyDayOutcome',
  'keyScenario',
  'mustHave',
]
