import type {
  CustomerIntelligenceError,
  CustomerIntelligenceErrorKind,
  CustomerListQuery,
  CustomerListResponse,
  CustomerListWire,
  CustomerSummary,
  ServiceCustomerDashboardProjection,
  ServiceCustomerRecord,
} from '../types'

const errorKinds = new Set<CustomerIntelligenceErrorKind>([
  'permission_denied',
  'not_found',
  'pending',
  'stale',
  'source_missing',
  'service_unavailable',
  'invalid_response',
  'invalid_request',
  'session_scope_mismatch',
  'conflict',
])

export const normalizeCustomerList = (
  response: CustomerListWire,
  query: CustomerListQuery
): CustomerListResponse => ({
  items: response?.items ?? [],
  total: response?.total ?? 0,
  page: response?.page ?? query.page,
  page_size: response?.page_size ?? query.pageSize,
  data_as_of: response?.data_as_of ?? '',
  source_status: response?.source_status ?? 'error',
  data_mode: response?.data_mode ?? 'remote',
})

export const projectServiceCustomerDashboard = (
  customers: CustomerSummary[]
): ServiceCustomerDashboardProjection => {
  const records: ServiceCustomerRecord[] = []
  let unclassifiedCount = 0
  let hasDashboardContract = false

  for (const customer of customers) {
    const period = customer.service_period
    const confirmedServiceStatus =
      period?.source_status === 'confirmed' &&
      (period.status === 'active' || period.status === 'expired')
        ? period.status
        : null
    const rosterStatus = customer.roster_status ?? confirmedServiceStatus ?? 'unassigned'
    hasDashboardContract = hasDashboardContract || Boolean(customer.roster_status || period)
    if (rosterStatus === 'unassigned') unclassifiedCount += 1

    const dashboardStatus = customer.dashboard_projection_status ?? 'missing'
    const confirmedDashboard = dashboardStatus === 'confirmed'
    records.push({
      customer_uid: customer.customer_uid,
      display_name: customer.display_name,
      service_status: confirmedServiceStatus,
      roster_status: rosterStatus,
      service_ends_at: period?.ends_at ?? null,
      manager_name:
        customer.manager.status === 'confirmed'
          ? customer.manager.manager_name || '—'
          : customer.manager.status === 'no_owner'
            ? '未分配'
            : '待确认',
      manager_team: '—',
      last_customer_message_at: customer.last_customer_message_at ?? null,
      last_meeting_at: customer.last_meeting_at ?? null,
      achievements: confirmedDashboard
        ? (customer.achievements ?? []).map((item) => item.text)
        : [],
      landed_skills: confirmedDashboard
        ? (customer.landed_skills ?? []).map((item) => item.text)
        : [],
      current_step: confirmedDashboard ? customer.current_step?.text || '—' : '待确认',
      next_step: confirmedDashboard ? customer.next_step?.text || '—' : '待确认',
      needs_follow_up: confirmedDashboard && customer.needs_follow_up === true,
      dashboard_status: dashboardStatus,
      customer_level: customer.roster_profile?.customer_level ?? null,
      cohort: customer.roster_profile?.cohort ?? null,
      wechat_group_name: customer.roster_profile?.wechat_group_name ?? null,
      business_category: customer.roster_profile?.business_category ?? null,
      roster_source_file: customer.roster_profile?.roster_source_file ?? null,
      roster_source_row: customer.roster_profile?.roster_source_row ?? null,
    })
  }

  return { records, unclassifiedCount, hasDashboardContract }
}

type ErrorEnvelope = {
  msg?: unknown
  message?: unknown
  data?: {
    kind?: unknown
    message?: unknown
    request_id?: unknown
    retryable?: unknown
  }
}

const text = (value: unknown): string => (typeof value === 'string' ? value.trim() : '')

export const parseCustomerIntelligenceError = (error: unknown): CustomerIntelligenceError => {
  if (!error || typeof error !== 'object') {
    return {
      kind: 'service_unavailable',
      message: text(error) || '客户情报台请求失败',
      retryable: true,
    }
  }

  const envelope = error as ErrorEnvelope
  const rawKind = text(envelope.data?.kind) as CustomerIntelligenceErrorKind
  const kind = errorKinds.has(rawKind) ? rawKind : 'service_unavailable'
  const requestID = text(envelope.data?.request_id)
  return {
    kind,
    message:
      text(envelope.data?.message) ||
      text(envelope.msg) ||
      text(envelope.message) ||
      '客户情报台请求失败',
    ...(requestID ? { request_id: requestID } : {}),
    retryable:
      typeof envelope.data?.retryable === 'boolean'
        ? envelope.data.retryable
        : kind === 'service_unavailable',
  }
}
