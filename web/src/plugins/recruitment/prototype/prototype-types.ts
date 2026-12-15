export type PrototypeStage = 'resume' | 'hr' | 'business' | 'final' | 'hired'

export type PrototypeCriterionType = 'required' | 'preferred' | 'trainable' | 'disqualifier'

export interface PrototypeMember {
  id: string
  name: string
  role: string
  department: string
}

export interface PrototypeScore {
  score: number
  note: string
}

export interface PrototypeCriterion {
  id: string
  label: string
  type: PrototypeCriterionType
  weight: number
  description: string
  verificationQuestion: string
  anchors: {
    low: string
    medium: string
    high: string
  }
}

export interface PrototypeResume {
  name: string
  mimeType: string
  sizeLabel: string
  parsedText: string
  parsedSummary: string[]
  objectUrl?: string
}

export interface PrototypeAiScreening {
  overallScore: number
  summary: string
  greeting: string
  criteriaNotes: Array<{
    criterionId: string
    score: number
    note: string
  }>
}

export interface PrototypeStageRecord {
  id: string
  stage: PrototypeStage
  title: string
  at: string
  ownerName: string
  score?: number
  evaluation: string
  transcript?: string
  materials: Array<{
    type: 'resume' | 'recording' | 'score' | 'decision'
    label: string
  }>
}

export interface PrototypeHistoryItem {
  id: string
  title: string
  detail: string
  at: string
}

export interface PrototypeCandidate {
  id: string
  jobId: string
  name: string
  currentCompany: string
  currentTitle: string
  source: string
  stage: PrototypeStage
  ownerId: string
  dueAt: string
  score: number
  scores: Record<string, PrototypeScore>
  resume: PrototypeResume
  aiScreening?: PrototypeAiScreening
  recordingName?: string
  recordingTranscript?: string
  risk?: string
  history: PrototypeHistoryItem[]
  stageRecords?: PrototypeStageRecord[]
}

export interface PrototypeFunnel {
  resumes: number
  hrScheduled: number
  hrPassed: number
  secondEntered: number
  secondPassed: number
  finalEntered: number
  hired: number
}

export interface PrototypeJob {
  id: string
  code: string
  title: string
  department: string
  targetHeadcount: number
  status: 'draft' | 'recruiting' | 'paused'
  ownerId: string
  rawJd: string
  criteriaVersion: number
  criteria: PrototypeCriterion[]
  stageOwners: Record<Exclude<PrototypeStage, 'resume'>, string>
  funnel: PrototypeFunnel
}

export type PrototypeClarificationPhase = 'intake' | 'jd' | 'criteria' | 'ready'

export interface PrototypeClarificationMessage {
  id: string
  role: 'assistant' | 'user'
  content: string
}

export interface PrototypeJdDraft {
  title: string
  department: string
  mission: string
  responsibilities: string[]
  requirements: string[]
  preferred: string[]
}

export type PrototypeView =
  { name: 'jobs' } | { name: 'pipeline'; jobId: string } | { name: 'clarification'; jobId?: string }
