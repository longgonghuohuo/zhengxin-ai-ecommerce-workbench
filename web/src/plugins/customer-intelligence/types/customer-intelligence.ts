export type DataMode = 'remote' | 'fixture'
export type ManagerStatus = 'confirmed' | 'no_owner' | 'pending' | 'historical'
export type SourceStatus = 'healthy' | 'stale' | 'missing' | 'error' | 'unknown'
export type SourceType = 'chat' | 'meeting' | 'manual'
export type SourceSystem = 'wechat_chat' | 'feishu_chat' | 'feishu_meeting' | 'feishu_minutes'
export type MeetingSummaryStatus = 'pending' | 'confirmed' | 'rejected' | 'missing'
export type CustomerRosterStatus = 'active' | 'expired' | 'refunded' | 'unassigned'

export type CustomerIntelligenceErrorKind =
  | 'permission_denied'
  | 'not_found'
  | 'pending'
  | 'stale'
  | 'source_missing'
  | 'service_unavailable'
  | 'invalid_response'
  | 'invalid_request'
  | 'session_scope_mismatch'
  | 'conflict'

export interface ManagerAssignment {
  status: ManagerStatus
  manager_uid?: string
  manager_name?: string
  source_file?: string
  source_row?: number | null
  match_method?: string
  match_score?: number | null
  confirmed_at?: string | null
  rule_version?: string
  evidence_note?: string
}

export interface CustomerManagementProfile {
  customer_uid: string
  service_started_at: string | null
  service_ends_at: string | null
  manager_uid: string | null
  manager_name: string | null
  version: number
  updated_at: string
  updated_by_name: string
}

export interface CustomerManagerOption {
  manager_uid: string
  manager_name: string
  source: 'manual' | 'customer_data' | 'fixture' | string
  active: boolean
  current_customer_count?: number
}

export interface CustomerPortfolioItem {
  customer_uid: string
  display_name: string
  service_period_status: string
  service_ends_at?: string | null
}

export interface ManagerPortfolio {
  manager: CustomerManagerOption
  items: CustomerPortfolioItem[]
}

export interface PendingMeetingReview {
  review_id: string
  review_type: 'customer_match'
  status: string
  reason: string
  source_type: 'feishu_meeting' | 'feishu_minutes'
  source_record_id: string
  occurred_at?: string | null
  title: string
  source_url?: string | null
}

export interface PendingMeetingReviewList {
  items: PendingMeetingReview[]
  total: number
}

export interface GlobalEvidenceSearchItem {
  event_id: string
  customer_uid: string
  customer_name: string
  manager_name?: string | null
  source_type: SourceSystem
  occurred_at?: string | null
  title?: string | null
  excerpt: string
}

export interface GlobalEvidenceSearchResult {
  items: GlobalEvidenceSearchItem[]
  total: number
  page: number
  page_size: number
  data_as_of: string
}

export type WeeklyOutcomeStatus =
  | 'pending'
  | 'landed'
  | 'partially_landed'
  | 'not_landed'
  | 'cancelled'

export interface WeeklyFollowUpRevision {
  version: number
  plan_text: string
  outcome_status: WeeklyOutcomeStatus
  outcome_note?: string | null
  manager_uid?: string | null
  manager_name?: string | null
  changed_by_name: string
  changed_at: string
}

export interface WeeklyFollowUp {
  follow_up_id?: string
  customer_uid: string
  display_name?: string
  week_start: string
  plan_text?: string
  outcome_status?: WeeklyOutcomeStatus
  outcome_note?: string | null
  manager_uid?: string | null
  manager_name?: string | null
  version: number
  updated_at?: string
  updated_by_name?: string
  status?: 'missing' | 'recorded'
  history?: WeeklyFollowUpRevision[]
}

export interface CustomerManagementAudit {
  audit_id: string
  customer_uid: string
  action: 'profile_updated' | 'manager_created' | string
  change_summary: string
  changed_fields: string[]
  before?: Partial<CustomerManagementProfile>
  after?: Partial<CustomerManagementProfile>
  changed_by_user_id: string
  changed_by_name: string
  changed_at: string
}

export interface CustomerManagement {
  profile: CustomerManagementProfile
  managers: CustomerManagerOption[]
  audit_logs: CustomerManagementAudit[]
}

export interface UpdateCustomerManagementRequest {
  customer_uid: string
  service_started_at: string | null
  service_ends_at: string | null
  manager_uid: string | null
  manager_name: string | null
  expected_version: number
}

export interface CreateCustomerManagerRequest {
  customer_uid: string
  manager_name: string
}

export interface CreateCustomerRequest {
  display_name: string
  roster_status: CustomerRosterStatus
  service_started_at: string | null
  service_ends_at: string | null
  manager_uid: string | null
}

export interface CustomerState {
  summary: string
  risks: string[]
  commitments: string[]
  action_items: string[]
  updated_at: string
}

export interface CustomerRosterProfile {
  customer_level?: string | null
  cohort?: string | null
  wechat_group_name?: string | null
  business_category?: string | null
  desired_problem?: string | null
  demand_type?: string | null
  first_meeting_at?: string | null
  demand_breakdown?: string | null
  communication_record?: string | null
  meeting_replay_url?: string | null
  deliverable_url?: string | null
  last_communication_at?: string | null
  landed_agents?: string | null
  current_week_goal?: string | null
  roster_source_file?: string | null
  roster_source_row?: number | null
}

export interface CustomerSummary {
  customer_uid: string
  display_name: string
  aliases: string[]
  manager: ManagerAssignment
  state_summary: string
  last_activity_at?: string | null
  data_as_of: string
  source_status: SourceStatus
  data_mode: DataMode
  roster_status?: CustomerRosterStatus
  roster_profile?: CustomerRosterProfile | null
  service_period?: ServicePeriodProjection
  last_customer_message_at?: string | null
  last_meeting_at?: string | null
  achievements?: EvidenceBackedText[]
  landed_skills?: EvidenceBackedText[]
  current_step?: EvidenceBackedText | null
  next_step?: EvidenceBackedText | null
  needs_follow_up?: boolean | null
  dashboard_projection_status?: DashboardProjectionStatus
}

export interface EvidenceBackedText {
  text: string
  evidence_event_ids: string[]
}

export type ServicePeriodProjectionStatus = 'active' | 'expired' | 'unknown'
export type ServicePeriodSourceStatus = 'confirmed' | 'pending' | 'missing'
export type DashboardProjectionStatus = 'confirmed' | 'pending' | 'missing'

export interface ServicePeriodProjection {
  status: ServicePeriodProjectionStatus
  started_at?: string | null
  ends_at?: string | null
  source_status: ServicePeriodSourceStatus
}

export interface TimelineEvent {
  event_id: string
  event_type?: 'chat_message' | 'meeting'
  occurred_at: string
  source_type: SourceType
  source_system: SourceSystem
  title: string
  summary: string
  meeting_summary?: string | null
  meeting_summary_candidate?: string | null
  meeting_summary_status?: MeetingSummaryStatus
  meeting_summary_review?: MeetingSummaryReview | null
  content?: string | null
  content_available: boolean
  actor_role?: 'customer' | 'staff' | 'unknown'
  actor_name?: string | null
  evidence_id: string
  evidence_hash: string
  run_id: string
  data_as_of: string
  source_url?: string | null
}

export interface MeetingSummaryReview {
  candidate_id?: string
  candidate_summary?: string
  reviewer_name?: string | null
  reviewed_at?: string | null
  version: number
  evidence_id: string
  evidence_content_hash: string
}

export interface Evidence {
  event_id: string
  customer_uid: string
  source_type: SourceType
  source_system: SourceSystem
  source_freshness?: string
  external_object_type: string
  external_id: string
  content: string
  content_hash: string
  captured_at: string
  run_id: string
  data_as_of: string
}

export interface CustomerDetail {
  customer: CustomerSummary
  state: CustomerState
  timeline: TimelineEvent[]
  data_mode: DataMode
}

export interface SourceHealthItem {
  source_name?: string
  source_type: string
  status: SourceStatus
  last_record_at?: string | null
  last_checked_at?: string | null
  record_count?: number
  error_code?: string | null
  metadata?: Record<string, unknown>
  last_success_at?: string | null
  data_as_of?: string | null
  message: string
  pending_count: number
  failed_item_count: number
}

export interface SourceHealthResponse {
  items: SourceHealthItem[]
  data_mode: DataMode
}

export interface CleaningRun {
  run_id: string
  status: string
  started_at: string
  finished_at?: string | null
  rule_version: string
  input_count: number
  confirmed_count: number
  pending_count: number
  failed_count: number
}

export interface PendingReviewSummary {
  total: number
  by_type: Record<string, number>
}

export interface CleaningSummaryResponse {
  runs: CleaningRun[]
  pending_reviews: PendingReviewSummary
  total: number
  page: number
  page_size: number
  data_mode: DataMode
}

export interface CustomerListQuery {
  page: number
  pageSize: number
  keyword?: string
  managerStatus?: ManagerStatus
  managerName?: string
  sourceStatus?: SourceStatus
  serviceStatus?: ServicePeriodProjectionStatus
}

export interface CustomerListResponse {
  items: CustomerSummary[]
  total: number
  page: number
  page_size: number
  data_as_of: string
  source_status: SourceStatus
  data_mode: DataMode
}

export interface CustomerSession {
  session_id: string
  customer_uid: string
  event_id?: string
  scope: 'customer' | 'meeting'
  created_at: string
  expires_at: string
}

export interface CustomerChatMessage {
  role: 'user' | 'assistant'
  content: string
  created_at: string
}

export interface CustomerChatHistoryItem {
  session_id: string
  customer_uid: string
  event_id?: string
  scope: 'customer' | 'meeting'
  title: string
  preview: string
  message_count: number
  created_at: string
  updated_at: string
}

export interface CustomerSessionTranscript {
  session: CustomerSession
  messages: CustomerChatMessage[]
}

export interface CustomerPromptShortcut {
  key: 'deliverable' | 'next_week' | 'risk'
  label: string
  prompt: string
}

export interface CustomerPromptSettings {
  customer_uid: string
  items: CustomerPromptShortcut[]
}

export interface Citation {
  evidence_id: string
  occurred_at: string
  source_type: SourceType
  source_system: SourceSystem
  title: string
  excerpt: string
  data_as_of: string
  source_status: SourceStatus
}

export interface AIAnswer {
  session_id: string
  customer_uid: string
  facts: string
  inferences: string
  suggestions: string
  citations: Citation[]
  data_as_of: string
  model_mode: 'context_preview' | 'nuwa_default'
  model_called: boolean
  context_notice: string
}

export interface ReviewMeetingSummaryRequest {
  customer_uid: string
  event_id: string
  candidate_id: string
  candidate_summary: string
  decision: 'confirmed' | 'rejected'
  summary?: string
  reason?: string
  expected_version: number
  evidence_content_hash: string
}

export interface MeetingSummaryReviewResult {
  customer_uid: string
  event_id: string
  candidate_id: string
  status: 'confirmed' | 'rejected'
  summary?: string
  candidate?: string
  reviewer_name?: string
  reviewed_at?: string
  version: number
  evidence_id: string
  evidence_content_hash: string
  data_as_of: string
  data_mode: DataMode
}

export interface CreateCustomerSessionRequest {
  customerUid: string
  eventId?: string
}

export interface AskCustomerSessionRequest {
  sessionId: string
  prompt: string
}

export interface UpdateCustomerPromptShortcutRequest {
  customerUid: string
  key: CustomerPromptShortcut['key']
  prompt: string
}

export interface CustomerIntelligenceError {
  kind: CustomerIntelligenceErrorKind
  message: string
  request_id?: string
  retryable: boolean
}

export interface CustomerListWire extends Omit<CustomerListResponse, 'items'> {
  items: CustomerSummary[] | null
}

export type ServicePeriodStatus = 'active' | 'expired'

export interface ServiceCustomerRecord {
  customer_uid: string
  display_name: string
  service_status: ServicePeriodStatus | null
  roster_status: CustomerRosterStatus
  service_ends_at: string | null
  manager_name: string
  manager_team: string
  last_customer_message_at: string | null
  last_meeting_at: string | null
  achievements: string[]
  landed_skills: string[]
  current_step: string
  next_step: string
  needs_follow_up: boolean
  dashboard_status: DashboardProjectionStatus
  customer_level?: string | null
  cohort?: string | null
  wechat_group_name?: string | null
  business_category?: string | null
  roster_source_file?: string | null
  roster_source_row?: number | null
}

export interface ServiceCustomerDashboardProjection {
  records: ServiceCustomerRecord[]
  unclassifiedCount: number
  hasDashboardContract: boolean
}
