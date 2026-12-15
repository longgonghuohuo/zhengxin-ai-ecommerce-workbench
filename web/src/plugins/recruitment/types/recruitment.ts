export type JobStatus = 'draft' | 'recruiting' | 'paused' | 'closed'
export type CriterionType = 'required' | 'preferred' | 'trainable' | 'disqualifier'
export type EvidenceStatus = 'verified' | 'unknown' | 'mismatch'
export type ApplicationStage =
  | 'resume_screening'
  | 'hr_interview'
  | 'business_interview'
  | 'final_interview'
  | 'final_decision'
  | 'ended'
export type DecisionType =
  'advance' | 'hold' | 'reject' | 'no_show' | 'candidate_withdrew' | 'offer_intent' | 'terminate'
export type FinalOutcome =
  '' | 'rejected' | 'no_show' | 'candidate_withdrew' | 'offer_intent' | 'terminated'
export type ContextAssetType = 'resume' | 'recording' | 'replay' | 'other'

export interface JobOpening {
  ID: number
  code: string
  title: string
  department: string
  rawJd: string
  hiringManager: string
  recruiterName: string
  targetHeadcount: number
  priority: string
  status: JobStatus
  hasFinalInterview: boolean
  currentCriteriaId: number
}

export interface Candidate {
  ID: number
  name: string
  phoneMasked: string
  emailMasked: string
  currentCompany: string
  currentTitle: string
}

export interface Application {
  ID: number
  jobId: number
  candidateId: number
  criteriaVersionId: number
  stage: ApplicationStage
  finalOutcome: FinalOutcome
  ownerId: number
  ownerName: string
  dueAt: string | null
  source: string
  version: number
}

export interface HiringCriterion {
  ID: number
  criteriaVersionId: number
  type: CriterionType
  label: string
  verificationQuestion: string
  description?: string
  weight?: number
  anchorLow?: string
  anchorMedium?: string
  anchorHigh?: string
  mustScore?: boolean
  sort: number
}

export interface CriterionEvidence {
  ID: number
  applicationId: number
  criterionId: number
  status: EvidenceStatus
  evidenceText: string
  sourceAssetId?: number
  sourceLabel: string
  timecodeStart?: number
  timecodeEnd?: number
  generatedByAi: boolean
}

export interface CriterionAssessment {
  criterion: HiringCriterion
  evidence?: CriterionEvidence
  status: EvidenceStatus
}

export interface ContextAsset {
  ID: number
  applicationId: number
  uploadedBy: number
  type: ContextAssetType
  name: string
  mimeType: string
  fileSize: number
  round: string
  stage?: ApplicationStage
  authorized: boolean
  parseAuthorized?: boolean
  parseProvider?: string
  processingStatus: string
  transcript?: string
  transcriptSegments?: TranscriptSegment[] | null
  transcriptionModelId?: number
  transcriptionModel?: string
  transcribedAt?: string | null
  transcriptionError?: string
  CreatedAt?: string
}

export interface TranscriptSegment {
  speakerId?: number
  startMs: number
  endMs: number
  text: string
}

export interface Decision {
  ID: number
  applicationId: number
  fromStage: ApplicationStage
  toStage: ApplicationStage
  type: DecisionType
  reason: string
  decidedBy: number
  nextOwnerId: number
  nextOwnerName: string
  nextDueAt: string | null
  CreatedAt?: string
}

export interface AuditEvent {
  ID: number
  applicationId?: number
  jobId?: number
  actorId: number
  eventType: string
  payload: Record<string, unknown>
  CreatedAt?: string
}

export interface CandidateTask {
  application: Application
  candidate: Candidate
  job: JobOpening
  criteria: CriterionAssessment[]
  assets: ContextAsset[]
  decisions: Decision[]
  events: AuditEvent[]
  question: string
}

export interface JobSummary {
  id: number
  code: string
  title: string
  department: string
  hiringManager: string
  recruiterName: string
  targetHeadcount: number
  status: JobStatus
  applicationCount: number
  pendingTaskCount: number
  funnel: FunnelSummary
  stageOwners: StageOwner[]
}

export interface ApplicationSummary {
  id: number
  jobId: number
  jobTitle: string
  candidateId: number
  candidateName: string
  currentTitle: string
  stage: ApplicationStage
  finalOutcome: FinalOutcome
  ownerName: string
  dueAt: string | null
  updatedAt: string
}

export interface RecruitmentWorkspace {
  jobs: JobSummary[]
  applications: ApplicationSummary[]
}

export interface CriterionInput {
  type: CriterionType
  label: string
  verificationQuestion: string
  description?: string
  weight?: number
  anchorLow?: string
  anchorMedium?: string
  anchorHigh?: string
  mustScore?: boolean
}

export interface CreateJobInput {
  title: string
  department: string
  rawJd: string
  hiringManager: string
  recruiterName: string
  targetHeadcount: number
  priority: string
  hasFinalInterview: boolean
  criteriaSummary: string
  criteria: CriterionInput[]
}

export interface CreateApplicationInput {
  jobId: number
  candidateName: string
  phoneMasked: string
  emailMasked: string
  currentCompany: string
  currentTitle: string
  source: string
  ownerName: string
  dueAt: string | null
}

export interface SubmitDecisionInput {
  applicationId: number
  expectedStage: ApplicationStage
  decision: DecisionType
  reason: string
  nextOwnerName: string
  nextDueAt: string | null
}

export interface SaveCriterionEvidenceInput {
  applicationId: number
  criterionId: number
  status: EvidenceStatus
  evidenceText: string
  sourceLabel: string
  timecodeStart?: number
  timecodeEnd?: number
}

export interface UploadContextInput {
  applicationId: number
  type: ContextAssetType
  round: string
  authorized: boolean
  file: File
}

export interface FunnelSummary {
  resumes: number
  hrScheduled: number
  hrPassed: number
  businessEntered: number
  businessPassed: number
  finalEntered: number | null
  hired: number
}

export interface StageOwner {
  stage: ApplicationStage
  userId: number
  userName: string
}

export interface MemberOption {
  ID: number
  name: string
}

export interface CandidateBoardItem {
  applicationId: number
  applicationVersion: number
  candidateId: number
  candidateName: string
  currentCompany: string
  currentTitle: string
  source: string
  stage: ApplicationStage
  finalOutcome: FinalOutcome
  ownerId: number
  ownerName: string
  dueAt: string | null
  aiScore: number | null
  aiStatus: ResumeIntakeStatus | ''
}

export interface JobBoard {
  job: JobOpening
  summary: JobSummary
  criteria: HiringCriterion[]
  clarificationSession: JobClarificationSession | null
  stageOwners: StageOwner[]
  candidates: CandidateBoardItem[]
}

export type PromptScene =
  | 'clarification_prefill'
  | 'job_clarification'
  | 'job_card_generation'
  | 'resume_screening'
  | 'interview_assessment'
export type ClarificationPhase = 'intake' | 'jd' | 'criteria' | 'ready'

export interface RecruitmentPromptVersion {
  ID: number
  orgId: number
  scene: PromptScene
  version: number
  content: string
  active: boolean
}

export interface JobClarificationSession {
  ID: number
  jobId?: number
  phase: ClarificationPhase
  title: string
  department: string
  rawJd: string
  criteriaDraft: CriterionInput[] | null
  promptVersionId?: number
}

export interface ClarificationTurn {
  id: number
  role: 'user' | 'assistant'
  content: string
  createdAt: string
}

export interface ClarificationResult {
  session: JobClarificationSession
  turns: ClarificationTurn[]
  assistantText: string
  structured: {
    assistantText: string
    phase: ClarificationPhase
    title: string
    department: string
    rawJd: string
    criteria: CriterionInput[]
  }
  promptVersion: RecruitmentPromptVersion
  modelName: string
}

export interface StageOwnerInput {
  stage: ApplicationStage
  userId: number
}

export interface SaveJobDraftInput {
  jobId?: number
  sessionId?: number
  title: string
  department: string
  rawJd: string
  targetHeadcount: number
  priority: string
  hasFinalInterview: boolean
  criteriaSummary: string
  criteria: CriterionInput[]
  stageOwners: StageOwnerInput[]
}

export interface JobDraft {
  job: JobOpening
  session: JobClarificationSession
  criteria: HiringCriterion[]
  stageOwners: StageOwner[]
}

export type ResumeIntakeStatus = 'uploaded' | 'processing' | 'ready' | 'failed' | 'confirmed'

export interface ResumeCriterionSuggestion {
  criterionId: number
  score: number
  reason: string
}

export interface ResumeIntake {
  id: number
  jobId: number
  name: string
  mimeType: string
  fileSize: number
  authorized: boolean
  parseAuthorized: boolean
  status: ResumeIntakeStatus
  candidateName: string
  currentCompany: string
  currentTitle: string
  parsedText: string
  aiSummary: string
  aiOverallScore: number | null
  aiCriterionScores: ResumeCriterionSuggestion[]
  greeting: string
  providerType: string
  modelName: string
  aiModelId?: number
  promptVersionId?: number
  errorMessage: string
  confirmedApplicationId?: number
  createdAt: string
  updatedAt: string
}

export interface CriterionScore {
  ID: number
  criterionId: number
  score: number
  note: string
}

export interface StageAssessment {
  ID: number
  stage: ApplicationStage
  criteriaVersionId: number
  evaluatorId: number
  evaluatorName: string
  overallNote: string
  totalScore: number
  decision: DecisionType | ''
  toStage: ApplicationStage | ''
  submittedAt: string
  scores: CriterionScore[]
  scoreCount?: number
}

export interface AIStageAssessment {
  ID: number
  stage: ApplicationStage
  applicationVersion: number
  criteriaVersionId: number
  generatedBy: number
  modelId: number
  modelName: string
  promptVersionId: number
  promptVersion: number
  summary: string
  totalScore: number
  suggestedDecision: 'advance' | 'hold' | 'reject'
  criterionScores: Array<{ criterionId: number; score: number; note: string }>
  followUpQuestions: string[]
  generatedAt: string
}

export interface StageAssessmentSuggestion {
  id: number
  summary: string
  totalScore: number
  decision: 'advance' | 'hold' | 'reject'
  criterionScores: Array<{ criterionId: number; score: number; note: string }>
  followUpQuestions: string[]
  modelId: number
  modelName: string
  promptVersion: number
  generatedAt: string
}

export interface RecordingTranscription {
  transcript: string
  segments: TranscriptSegment[]
  modelId: number
  modelName: string
  asset?: ContextAsset
}

export interface TranscriptionModelOption {
  modelId: number
  name: string
  displayName: string
  providerName: string
  pointsPerHour: number
  available: boolean
  unavailableReason?: string
}

export interface CandidateDossier extends CandidateTask {
  assessments: StageAssessment[]
  aiAssessments: AIStageAssessment[]
  resumeAnalysis: ResumeIntake | null
}

export interface ImportResumeInput {
  jobId: number
  modelId?: number
  authorized: boolean
  parseAuthorized: boolean
  file: File
}

export type RecruitmentAICapability =
  'job_definition' | 'resume_screening' | 'recording_transcription' | 'interview_assessment'

export interface RecruitmentAIModelOption {
  modelId: number
  name: string
  displayName: string
  providerName: string
  modelType: 'llm' | 'asr'
  inputPrice: number
  outputPrice: number
  hourPrice: number
  recommended: boolean
}

export interface ConfirmResumeIntakeInput {
  intakeId: number
  candidateName: string
  currentCompany: string
  currentTitle: string
  phoneMasked?: string
  emailMasked?: string
  source: string
  greeting: string
  ownerId?: number
  dueAt?: string | null
}

export interface SubmitStageAssessmentInput {
  applicationId: number
  expectedStage: ApplicationStage
  expectedVersion: number
  overallNote: string
  scores: Array<{ criterionId: number; score: number; note: string }>
  decision: DecisionType
  nextOwnerId?: number
  nextDueAt?: string | null
}
