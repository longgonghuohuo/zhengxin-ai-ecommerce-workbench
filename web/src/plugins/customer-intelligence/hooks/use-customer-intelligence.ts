import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  askCustomerSession,
  createCustomer,
  createCustomerManager,
  createCustomerSession,
  getCleaningSummary,
  getCustomerDetail,
  getCustomerEvidence,
  getCustomerList,
  getCustomerManagement,
  getSourceHealth,
  getCustomerManagers,
  createManagerDirectory,
  deactivateCustomerManager,
  getManagerPortfolio,
  assignCustomerManager,
  getPendingMeetingReviews,
  resolvePendingMeeting,
  searchAllEvidence,
  getWeeklyFollowUps,
  updateWeeklyFollowUp,
  getCompanyWeeklyFollowUps,
  parseCustomerIntelligenceError,
  reviewMeetingSummary,
  updateCustomerManagement,
  getCustomerChatHistory,
  getCustomerSessionTranscript,
  getCustomerPromptSettings,
  updateCustomerPromptShortcut,
} from '../api'
import type {
  CreateCustomerManagerRequest,
  CreateCustomerRequest,
  CustomerListQuery,
  ReviewMeetingSummaryRequest,
  UpdateCustomerManagementRequest,
} from '../types'

export const CUSTOMER_INTELLIGENCE_QUERY_KEY = 'customer-intelligence'

const errorMessage = (error: unknown): string => parseCustomerIntelligenceError(error).message

export const useCustomerList = (query: CustomerListQuery) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customers', query],
    queryFn: () => getCustomerList(query),
  })

export const useCreateCustomer = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateCustomerRequest) => createCustomer(data),
    onSuccess: () => {
      toast.success('客户已新增并留下管理记录')
      void queryClient.invalidateQueries({
        queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customers'],
      })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useCustomerDetail = (customerUid?: string) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customer-detail', customerUid],
    queryFn: () => getCustomerDetail(customerUid!),
    enabled: Boolean(customerUid),
  })

export const useCustomerEvidence = (customerUid?: string, eventId?: string) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customer-evidence', customerUid, eventId],
    queryFn: () => getCustomerEvidence(customerUid!, eventId!),
    enabled: Boolean(customerUid && eventId),
  })

export const useCustomerManagement = (customerUid?: string) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customer-management', customerUid],
    queryFn: () => getCustomerManagement(customerUid!),
    enabled: Boolean(customerUid),
  })

export const useUpdateCustomerManagement = (customerUid: string) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: UpdateCustomerManagementRequest) => updateCustomerManagement(data),
    onSuccess: () => {
      toast.success('客户面板已保存；有变更时已留下修改记录')
      void queryClient.invalidateQueries({
        queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customer-management', customerUid],
      })
      void queryClient.invalidateQueries({
        queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customer-detail', customerUid],
      })
      void queryClient.invalidateQueries({
        queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customers'],
      })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useCreateCustomerManager = (customerUid: string) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateCustomerManagerRequest) => createCustomerManager(data),
    onSuccess: () => {
      toast.success('客户经理已加入名单')
      void queryClient.invalidateQueries({
        queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customer-management', customerUid],
      })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useReviewMeetingSummary = (customerUid: string) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: ReviewMeetingSummaryRequest) => reviewMeetingSummary(data),
    onSuccess: () => {
      toast.success('会议摘要审核结果已提交')
      void queryClient.invalidateQueries({
        queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'customer-detail', customerUid],
      })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useSourceHealth = () =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'source-health'],
    queryFn: getSourceHealth,
  })

export const useCleaningSummary = (page = 1, pageSize = 20) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'cleaning-summary', page, pageSize],
    queryFn: () => getCleaningSummary(page, pageSize),
  })

export const useCreateCustomerSession = () =>
  useMutation({
    mutationFn: createCustomerSession,
    onError: (error) => toast.error(errorMessage(error)),
  })

export const useAskCustomerSession = () =>
  useMutation({
    mutationFn: askCustomerSession,
    onError: (error) => toast.error(errorMessage(error)),
  })

export const useCustomerChatHistory = (customerUid?: string, enabled = true) => {
  const userId = useAuthStore((state) => state.user?.ID ?? 0)
  const tenantId = useAuthStore((state) => state.user?.tenant_id ?? 0)
  return useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'chat-history', tenantId, userId, customerUid],
    queryFn: () => getCustomerChatHistory(customerUid!),
    enabled: Boolean(customerUid && enabled && userId),
  })
}

export const useCustomerSessionTranscript = (sessionId?: string, enabled = true) => {
  const userId = useAuthStore((state) => state.user?.ID ?? 0)
  const tenantId = useAuthStore((state) => state.user?.tenant_id ?? 0)
  return useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'chat-transcript', tenantId, userId, sessionId],
    queryFn: () => getCustomerSessionTranscript(sessionId!),
    enabled: Boolean(sessionId && enabled && userId),
  })
}

export const useCustomerPromptSettings = (customerUid?: string, enabled = true) => {
  const userId = useAuthStore((state) => state.user?.ID ?? 0)
  const tenantId = useAuthStore((state) => state.user?.tenant_id ?? 0)
  return useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'prompt-settings', tenantId, userId, customerUid],
    queryFn: () => getCustomerPromptSettings(customerUid!),
    enabled: Boolean(customerUid && enabled && userId),
  })
}

export const useUpdateCustomerPromptShortcut = (customerUid: string) => {
  const queryClient = useQueryClient()
  const userId = useAuthStore((state) => state.user?.ID ?? 0)
  const tenantId = useAuthStore((state) => state.user?.tenant_id ?? 0)
  return useMutation({
    mutationFn: updateCustomerPromptShortcut,
    onSuccess: (data) => {
      toast.success('提示词已保存，只对当前客户生效')
      queryClient.setQueryData(
        [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'prompt-settings', tenantId, userId, customerUid],
        data
      )
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useCustomerManagers = (includeInactive = true) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'managers', includeInactive],
    queryFn: () => getCustomerManagers(includeInactive),
  })

export const useCreateManagerDirectory = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: createManagerDirectory,
    onSuccess: () => {
      toast.success('客户经理已加入名单')
      void queryClient.invalidateQueries({ queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'managers'] })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useDeactivateCustomerManager = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: deactivateCustomerManager,
    onSuccess: () => {
      toast.success('客户经理已停用，历史记录仍保留')
      void queryClient.invalidateQueries({ queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'managers'] })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useManagerPortfolio = (managerUid?: string) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'manager-portfolio', managerUid],
    queryFn: () => getManagerPortfolio(managerUid!),
    enabled: Boolean(managerUid),
  })

export const useAssignCustomerManager = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: assignCustomerManager,
    onSuccess: () => {
      toast.success('客户负责人已转移并留下记录')
      void queryClient.invalidateQueries({ queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY] })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const usePendingMeetingReviews = () =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'pending-meetings'],
    queryFn: getPendingMeetingReviews,
  })

export const useResolvePendingMeeting = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: resolvePendingMeeting,
    onSuccess: () => {
      toast.success('会议已绑定到所选客户')
      void queryClient.invalidateQueries({ queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY] })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useGlobalEvidenceSearch = () =>
  useMutation({ mutationFn: searchAllEvidence, onError: (error) => toast.error(errorMessage(error)) })

export const useWeeklyFollowUps = (customerUid?: string) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'weekly-follow-ups', customerUid],
    queryFn: () => getWeeklyFollowUps(customerUid!),
    enabled: Boolean(customerUid),
  })

export const useUpdateWeeklyFollowUp = (customerUid: string) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: updateWeeklyFollowUp,
    onSuccess: () => {
      toast.success('周跟进已保存并留下版本记录')
      void queryClient.invalidateQueries({ queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'weekly-follow-ups', customerUid] })
      void queryClient.invalidateQueries({ queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'company-weekly-follow-ups'] })
    },
    onError: (error) => toast.error(errorMessage(error)),
  })
}

export const useCompanyWeeklyFollowUps = (weekStart: string) =>
  useQuery({
    queryKey: [CUSTOMER_INTELLIGENCE_QUERY_KEY, 'company-weekly-follow-ups', weekStart],
    queryFn: () => getCompanyWeeklyFollowUps(weekStart),
    enabled: Boolean(weekStart),
  })
