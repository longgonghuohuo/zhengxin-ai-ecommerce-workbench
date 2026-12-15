import type { AxiosRequestConfig } from 'axios'
import service from '@/lib/axios'
import type {
  ClarificationPrefillResult,
  GenerateJobCardInput,
  JobCardDraft,
  PromptSnapshot,
} from './job-definition-contract'

const PREFIX = '/recruitment'
const JOB_CARD_REQUEST_TIMEOUT_MS = 4 * 60 * 1000 + 15 * 1000

export const generateJobCardWithAI = (data: GenerateJobCardInput): Promise<JobCardDraft> =>
  service({
    url: `${PREFIX}/generateJobCard`,
    method: 'post',
    data,
    timeout: JOB_CARD_REQUEST_TIMEOUT_MS,
    donNotShowLoading: true,
    donNotShowError: true,
  } as AxiosRequestConfig & { donNotShowLoading: boolean; donNotShowError: boolean })

export const prefillClarificationWithAI = (data: {
  modelId: number
  jdText: string
  prompt: PromptSnapshot
}): Promise<ClarificationPrefillResult> =>
  service({
    url: `${PREFIX}/prefillClarification`,
    method: 'post',
    data,
    timeout: 6 * 60 * 1000,
    donNotShowLoading: true,
    donNotShowError: true,
  } as AxiosRequestConfig & { donNotShowLoading: boolean; donNotShowError: boolean })
