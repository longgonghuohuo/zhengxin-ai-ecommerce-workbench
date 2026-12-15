import service from '@/lib/axios'
import type {
  AIAnswer,
  AskCustomerSessionRequest,
  CleaningSummaryResponse,
  CreateCustomerRequest,
  CreateCustomerManagerRequest,
  CreateCustomerSessionRequest,
  CustomerDetail,
  CustomerManagement,
  CustomerManagerOption,
  CustomerListQuery,
  CustomerListResponse,
  CustomerListWire,
  CustomerSummary,
  CustomerSession,
  CustomerChatHistoryItem,
  CustomerSessionTranscript,
  CustomerPromptSettings,
  UpdateCustomerPromptShortcutRequest,
  Evidence,
  SourceHealthResponse,
  MeetingSummaryReviewResult,
  PendingMeetingReviewList,
  GlobalEvidenceSearchResult,
  ManagerPortfolio,
  WeeklyFollowUp,
  ReviewMeetingSummaryRequest,
  UpdateCustomerManagementRequest,
} from '../types'
import { normalizeCustomerList } from './normalizers'

const PREFIX = '/customerIntelligence'

export const getCustomerList = async (params: CustomerListQuery): Promise<CustomerListResponse> => {
  const response: CustomerListWire = await service({
    url: `${PREFIX}/getCustomerList`,
    method: 'get',
    params,
  })
  return normalizeCustomerList(response, params)
}

export const createCustomer = (data: CreateCustomerRequest): Promise<CustomerSummary> =>
  service({ url: `${PREFIX}/createCustomer`, method: 'post', data })

export const getCustomerDetail = async (customerUid: string): Promise<CustomerDetail> => {
  const response: CustomerDetail = await service({
    url: `${PREFIX}/getCustomerDetail`,
    method: 'get',
    params: { customerUid },
  })
  return {
    ...response,
    customer: {
      ...response.customer,
      aliases: response.customer?.aliases ?? [],
    },
    state: {
      ...response.state,
      risks: response.state?.risks ?? [],
      commitments: response.state?.commitments ?? [],
      action_items: response.state?.action_items ?? [],
    },
    timeline: response.timeline ?? [],
  }
}

export const getCustomerManagement = (customerUid: string): Promise<CustomerManagement> =>
  service({
    url: `${PREFIX}/getCustomerManagement`,
    method: 'get',
    params: { customerUid },
  })

export const updateCustomerManagement = (
  data: UpdateCustomerManagementRequest
): Promise<CustomerManagement> =>
  service({
    url: `${PREFIX}/updateCustomerManagement`,
    method: 'put',
    data,
  })

export const createCustomerManager = (
  data: CreateCustomerManagerRequest
): Promise<CustomerManagerOption> =>
  service({
    url: `${PREFIX}/createCustomerManager`,
    method: 'post',
    data,
  })

export const getCustomerManagers = (includeInactive = false): Promise<CustomerManagerOption[]> =>
  service({
    url: `${PREFIX}/getCustomerManagers`,
    method: 'get',
    params: { includeInactive },
  })

export const createManagerDirectory = (managerName: string): Promise<CustomerManagerOption> =>
  service({ url: `${PREFIX}/createManagerDirectory`, method: 'post', data: { manager_name: managerName } })

export const deactivateCustomerManager = (managerUid: string): Promise<CustomerManagerOption> =>
  service({ url: `${PREFIX}/deactivateCustomerManager`, method: 'post', data: { managerUid } })

export const getManagerPortfolio = (managerUid: string): Promise<ManagerPortfolio> =>
  service({ url: `${PREFIX}/getManagerPortfolio`, method: 'get', params: { managerUid } })

export const assignCustomerManager = (data: {
  customer_uid: string
  manager_uid: string | null
  expected_version: number
}): Promise<CustomerManagement> =>
  service({ url: `${PREFIX}/assignCustomerManager`, method: 'post', data })

export const getPendingMeetingReviews = async (): Promise<PendingMeetingReviewList> => {
  const response: PendingMeetingReviewList = await service({
    url: `${PREFIX}/getPendingMeetingReviews`, method: 'get',
  })
  return { ...response, items: response?.items ?? [] }
}

export const resolvePendingMeeting = (data: {
  review_id: string
  customer_uid: string
}) => service({ url: `${PREFIX}/resolvePendingMeeting`, method: 'post', data })

export const searchAllEvidence = async (data: {
  query: string
  page?: number
  page_size?: number
}): Promise<GlobalEvidenceSearchResult> => {
  const response: GlobalEvidenceSearchResult = await service({
    url: `${PREFIX}/searchAllEvidence`, method: 'post', data,
  })
  return { ...response, items: response?.items ?? [] }
}

export const getWeeklyFollowUps = (customerUid: string): Promise<WeeklyFollowUp[]> =>
  service({ url: `${PREFIX}/getWeeklyFollowUps`, method: 'get', params: { customerUid } })

export const updateWeeklyFollowUp = (data: {
  customer_uid: string
  week_start: string
  plan_text: string
  outcome_status: string
  outcome_note: string | null
  expected_version: number
}): Promise<WeeklyFollowUp> =>
  service({ url: `${PREFIX}/updateWeeklyFollowUp`, method: 'put', data })

export const getCompanyWeeklyFollowUps = (weekStart: string): Promise<WeeklyFollowUp[]> =>
  service({ url: `${PREFIX}/getCompanyWeeklyFollowUps`, method: 'get', params: { weekStart } })

export const getCustomerEvidence = (customerUid: string, eventId: string): Promise<Evidence> =>
  service({
    url: `${PREFIX}/getCustomerEvidence`,
    method: 'get',
    params: { customerUid, eventId },
  })

export const reviewMeetingSummary = (
  data: ReviewMeetingSummaryRequest
): Promise<MeetingSummaryReviewResult> =>
  service({
    url: `${PREFIX}/reviewMeetingSummary`,
    method: 'put',
    data,
  })

export const getSourceHealth = async (): Promise<SourceHealthResponse> => {
  const response: SourceHealthResponse = await service({
    url: `${PREFIX}/getSourceHealth`,
    method: 'get',
  })
  return { ...response, items: response?.items ?? [] }
}

export const getCleaningSummary = async (
  page = 1,
  pageSize = 20
): Promise<CleaningSummaryResponse> => {
  const response: CleaningSummaryResponse = await service({
    url: `${PREFIX}/getCleaningSummary`,
    method: 'get',
    params: { page, pageSize },
  })
  return {
    ...response,
    runs: response?.runs ?? [],
    pending_reviews: {
      total: response?.pending_reviews?.total ?? 0,
      by_type: response?.pending_reviews?.by_type ?? {},
    },
  }
}

export const createCustomerSession = (
  data: CreateCustomerSessionRequest
): Promise<CustomerSession> =>
  service({
    url: `${PREFIX}/createCustomerSession`,
    method: 'post',
    data,
  })

export const askCustomerSession = async (data: AskCustomerSessionRequest): Promise<AIAnswer> => {
  const response: AIAnswer = await service({
    url: `${PREFIX}/askCustomerSession`,
    method: 'post',
    data,
  })
  return { ...response, citations: response?.citations ?? [] }
}

export const getCustomerChatHistory = async (customerUid: string): Promise<CustomerChatHistoryItem[]> => {
  const response: CustomerChatHistoryItem[] = await service({
    url: `${PREFIX}/getCustomerChatHistory`,
    method: 'get',
    params: { customerUid },
  })
  return response ?? []
}

export const getCustomerSessionTranscript = async (sessionId: string): Promise<CustomerSessionTranscript> => {
  const response: CustomerSessionTranscript = await service({
    url: `${PREFIX}/getCustomerSessionTranscript`,
    method: 'get',
    params: { sessionId },
  })
  return { ...response, messages: response?.messages ?? [] }
}

export const getCustomerPromptSettings = async (customerUid: string): Promise<CustomerPromptSettings> => {
  const response: CustomerPromptSettings = await service({
    url: `${PREFIX}/getCustomerPromptSettings`,
    method: 'get',
    params: { customerUid },
  })
  return { ...response, items: response?.items ?? [] }
}

export const updateCustomerPromptShortcut = (
  data: UpdateCustomerPromptShortcutRequest
): Promise<CustomerPromptSettings> =>
  service({ url: `${PREFIX}/updateCustomerPromptShortcut`, method: 'put', data })
