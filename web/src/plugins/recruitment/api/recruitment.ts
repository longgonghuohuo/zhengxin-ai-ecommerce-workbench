import service from '@/lib/axios'
import type { AxiosRequestConfig } from 'axios'
import type {
  ApplicationStage,
  CandidateTask,
  ContextAsset,
  CreateApplicationInput,
  CreateJobInput,
  JobOpening,
  JobStatus,
  RecruitmentWorkspace,
  SaveCriterionEvidenceInput,
  SubmitDecisionInput,
  UploadContextInput,
  CandidateDossier,
  ClarificationResult,
  ConfirmResumeIntakeInput,
  ImportResumeInput,
  JobBoard,
  JobDraft,
  MemberOption,
  PromptScene,
  RecruitmentPromptVersion,
  ResumeIntake,
  SaveJobDraftInput,
  SubmitStageAssessmentInput,
  RecordingTranscription,
  TranscriptionModelOption,
  RecruitmentAICapability,
  RecruitmentAIModelOption,
  StageAssessmentSuggestion,
} from '../types'

const PREFIX = '/recruitment'

export const getRecruitmentWorkspace = (jobId?: number): Promise<RecruitmentWorkspace> =>
  service({ url: `${PREFIX}/getWorkspace`, method: 'get', params: jobId ? { jobId } : undefined })

export const createRecruitmentJob = (data: CreateJobInput): Promise<JobOpening> =>
  service({ url: `${PREFIX}/createJob`, method: 'post', data })

export const updateRecruitmentJobStatus = (data: {
  jobId: number
  status: JobStatus
  expectedStatus: JobStatus
}): Promise<JobOpening> => service({ url: `${PREFIX}/updateJobStatus`, method: 'post', data })

export const createCandidateApplication = (data: CreateApplicationInput): Promise<CandidateTask> =>
  service({ url: `${PREFIX}/createApplication`, method: 'post', data })

export const getCandidateTask = (id: number): Promise<CandidateTask> =>
  service({ url: `${PREFIX}/getCandidateTask`, method: 'get', params: { id } })

export const submitRecruitmentDecision = (data: SubmitDecisionInput): Promise<CandidateTask> =>
  service({ url: `${PREFIX}/submitDecision`, method: 'post', data })

export const saveCriterionEvidence = (data: SaveCriterionEvidenceInput): Promise<CandidateTask> =>
  service({ url: `${PREFIX}/saveCriterionEvidence`, method: 'post', data })

export const uploadCandidateContext = ({
  applicationId,
  type,
  round,
  authorized,
  file,
}: UploadContextInput): Promise<ContextAsset> => {
  const form = new FormData()
  form.append('applicationId', String(applicationId))
  form.append('type', type)
  form.append('round', round)
  form.append('authorized', String(authorized))
  form.append('file', file)
  return service({ url: `${PREFIX}/uploadContextAsset`, method: 'post', data: form })
}

export const getRecruitmentJobBoard = (jobId: number): Promise<JobBoard> =>
  service({ url: `${PREFIX}/getJobBoard`, method: 'get', params: { jobId } })

export const getCandidateDossier = (applicationId: number): Promise<CandidateDossier> =>
  service({ url: `${PREFIX}/getCandidateDossier`, method: 'get', params: { applicationId } })

export const getRecruitmentMemberOptions = (): Promise<MemberOption[]> =>
  service({ url: `${PREFIX}/getMemberOptions`, method: 'get' })

export const getRecruitmentAIModels = (
  capability: RecruitmentAICapability
): Promise<RecruitmentAIModelOption[]> =>
  service({ url: `${PREFIX}/getAIModels`, method: 'get', params: { capability } })

export const getRecruitmentTranscriptionModels = (): Promise<TranscriptionModelOption[]> =>
  service({
    url: `${PREFIX}/getTranscriptionModels`,
    method: 'get',
    donNotShowLoading: true,
    donNotShowError: true,
  } as AxiosRequestConfig & { donNotShowLoading: boolean; donNotShowError: boolean })

export const getRecruitmentPromptVersion = (
  scene: PromptScene
): Promise<RecruitmentPromptVersion> =>
  service({ url: `${PREFIX}/getPromptVersion`, method: 'get', params: { scene } })

export const createRecruitmentPromptVersion = (data: {
  scene: PromptScene
  content: string
}): Promise<RecruitmentPromptVersion> =>
  service({ url: `${PREFIX}/createPromptVersion`, method: 'post', data })

export const clarifyRecruitmentJob = (data: {
  modelId?: number
  sessionId?: number
  jobId?: number
  phase: 'intake' | 'jd' | 'criteria' | 'ready'
  message: string
}): Promise<ClarificationResult> => service({ url: `${PREFIX}/clarifyJob`, method: 'post', data })

export const saveRecruitmentJobDraft = (data: SaveJobDraftInput): Promise<JobDraft> =>
  service({ url: `${PREFIX}/saveJobDraft`, method: 'post', data })

export const publishRecruitmentJob = (data: SaveJobDraftInput): Promise<JobDraft> =>
  service({ url: `${PREFIX}/publishJob`, method: 'post', data })

export const importRecruitmentResume = ({
  jobId,
  modelId,
  authorized,
  parseAuthorized,
  file,
}: ImportResumeInput): Promise<ResumeIntake> => {
  const form = new FormData()
  form.append('jobId', String(jobId))
  if (modelId) form.append('modelId', String(modelId))
  form.append('authorized', String(authorized))
  form.append('parseAuthorized', String(parseAuthorized))
  form.append('file', file)
  return service({ url: `${PREFIX}/importResume`, method: 'post', data: form })
}

export const getRecruitmentResumeIntake = (id: number): Promise<ResumeIntake> =>
  service({
    url: `${PREFIX}/getResumeIntake`,
    method: 'get',
    params: { id },
    donNotShowLoading: true,
    donNotShowError: true,
  } as AxiosRequestConfig & { donNotShowLoading: boolean; donNotShowError: boolean })

export const retryRecruitmentResumeAnalysis = (
  intakeId: number,
  modelId: number
): Promise<ResumeIntake> =>
  service({ url: `${PREFIX}/retryResumeAnalysis`, method: 'post', data: { intakeId, modelId } })

export const confirmRecruitmentResumeIntake = (
  data: ConfirmResumeIntakeInput
): Promise<CandidateDossier> =>
  service({ url: `${PREFIX}/confirmResumeIntake`, method: 'post', data })

export const submitRecruitmentStageAssessment = (
  data: SubmitStageAssessmentInput
): Promise<CandidateDossier> =>
  service({ url: `${PREFIX}/submitStageAssessment`, method: 'post', data })

export const suggestRecruitmentStageAssessment = (data: {
  applicationId: number
  expectedStage: ApplicationStage
  modelId: number
  prompt: { version: number; content: string }
}): Promise<StageAssessmentSuggestion> =>
  service({ url: `${PREFIX}/suggestStageAssessment`, method: 'post', data, timeout: 4 * 60 * 1000 })

export const transcribeRecruitmentRecording = ({
  file,
  authorized,
  billingConfirmed,
  modelId,
  applicationId,
  round,
}: {
  file: File
  authorized: boolean
  billingConfirmed: boolean
  modelId: number
  applicationId?: number
  round?: string
}): Promise<RecordingTranscription> => {
  const form = new FormData()
  form.append('file', file)
  form.append('authorized', String(authorized))
  form.append('billingConfirmed', String(billingConfirmed))
  form.append('modelId', String(modelId))
  if (applicationId) form.append('applicationId', String(applicationId))
  if (round) form.append('round', round)
  return service({
    url: `${PREFIX}/transcribeRecording`,
    method: 'post',
    data: form,
    timeout: 10 * 60 * 1000,
  })
}

export const recruitmentAssetURL = (kind: 'context' | 'resume', id: number) => {
  const baseAPI = String(service.defaults.baseURL || '/api').replace(/\/$/, '')
  const endpoint = kind === 'resume' ? 'downloadResumeIntake' : 'downloadContextAsset'
  return `${baseAPI}${PREFIX}/${endpoint}?id=${id}`
}

export const downloadRecruitmentAsset = async (
  kind: 'context' | 'resume',
  id: number
): Promise<Blob> => {
  const endpoint = kind === 'resume' ? 'downloadResumeIntake' : 'downloadContextAsset'
  const response = await service({
    url: `${PREFIX}/${endpoint}`,
    method: 'get',
    params: { id },
    responseType: 'blob',
  })
  return (response as unknown as { data: Blob }).data
}
