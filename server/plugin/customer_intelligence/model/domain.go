package model

import "time"

type DataMode string

const (
	DataModeRemote  DataMode = "remote"
	DataModeFixture DataMode = "fixture"
)

type ManagerStatus string

const (
	ManagerStatusConfirmed  ManagerStatus = "confirmed"
	ManagerStatusNoOwner    ManagerStatus = "no_owner"
	ManagerStatusPending    ManagerStatus = "pending"
	ManagerStatusHistorical ManagerStatus = "historical"
)

type SourceStatus string

const (
	SourceStatusHealthy SourceStatus = "healthy"
	SourceStatusStale   SourceStatus = "stale"
	SourceStatusMissing SourceStatus = "missing"
	SourceStatusError   SourceStatus = "error"
	SourceStatusUnknown SourceStatus = "unknown"
)

type ServicePeriodStatus string

const (
	ServicePeriodStatusActive  ServicePeriodStatus = "active"
	ServicePeriodStatusExpired ServicePeriodStatus = "expired"
	ServicePeriodStatusUnknown ServicePeriodStatus = "unknown"
)

type ServicePeriodSourceStatus string

const (
	ServicePeriodSourceStatusConfirmed ServicePeriodSourceStatus = "confirmed"
	ServicePeriodSourceStatusPending   ServicePeriodSourceStatus = "pending"
	ServicePeriodSourceStatusMissing   ServicePeriodSourceStatus = "missing"
)

type DashboardProjectionStatus string

const (
	DashboardProjectionStatusConfirmed DashboardProjectionStatus = "confirmed"
	DashboardProjectionStatusPending   DashboardProjectionStatus = "pending"
	DashboardProjectionStatusMissing   DashboardProjectionStatus = "missing"
)

type EvidenceBackedText struct {
	Text             string   `json:"text"`
	EvidenceEventIDs []string `json:"evidence_event_ids"`
}

type ServicePeriod struct {
	Status       ServicePeriodStatus       `json:"status"`
	StartedAt    *time.Time                `json:"started_at,omitempty"`
	EndsAt       *time.Time                `json:"ends_at,omitempty"`
	SourceStatus ServicePeriodSourceStatus `json:"source_status"`
}

type SourceType string

const (
	SourceTypeChat    SourceType = "chat"
	SourceTypeMeeting SourceType = "meeting"
	SourceTypeManual  SourceType = "manual"
)

type SourceSystem string

const (
	SourceSystemWeChatChat    SourceSystem = "wechat_chat"
	SourceSystemFeishuChat    SourceSystem = "feishu_chat"
	SourceSystemFeishuMeeting SourceSystem = "feishu_meeting"
	SourceSystemFeishuMinutes SourceSystem = "feishu_minutes"
)

type CustomerRosterStatus string

const (
	CustomerRosterStatusActive     CustomerRosterStatus = "active"
	CustomerRosterStatusExpired    CustomerRosterStatus = "expired"
	CustomerRosterStatusRefunded   CustomerRosterStatus = "refunded"
	CustomerRosterStatusUnassigned CustomerRosterStatus = "unassigned"
)

type CustomerRosterProfile struct {
	CustomerLevel       string     `json:"customer_level,omitempty"`
	Cohort              string     `json:"cohort,omitempty"`
	WeChatGroupName     string     `json:"wechat_group_name,omitempty"`
	BusinessCategory    string     `json:"business_category,omitempty"`
	DesiredProblem      string     `json:"desired_problem,omitempty"`
	DemandType          string     `json:"demand_type,omitempty"`
	FirstMeetingAt      *time.Time `json:"first_meeting_at,omitempty"`
	DemandBreakdown     string     `json:"demand_breakdown,omitempty"`
	CommunicationRecord string     `json:"communication_record,omitempty"`
	MeetingReplayURL    string     `json:"meeting_replay_url,omitempty"`
	DeliverableURL      string     `json:"deliverable_url,omitempty"`
	LastCommunicationAt *time.Time `json:"last_communication_at,omitempty"`
	LandedAgents        string     `json:"landed_agents,omitempty"`
	CurrentWeekGoal     string     `json:"current_week_goal,omitempty"`
	RosterSourceFile    string     `json:"roster_source_file,omitempty"`
	RosterSourceRow     *int       `json:"roster_source_row,omitempty"`
}

type MeetingSummaryStatus string

const (
	MeetingSummaryPending   MeetingSummaryStatus = "pending"
	MeetingSummaryConfirmed MeetingSummaryStatus = "confirmed"
	MeetingSummaryRejected  MeetingSummaryStatus = "rejected"
	MeetingSummaryMissing   MeetingSummaryStatus = "missing"
)

type MeetingSummaryReview struct {
	CandidateID         string     `json:"candidate_id,omitempty"`
	CandidateSummary    string     `json:"candidate_summary,omitempty"`
	ReviewerName        string     `json:"reviewer_name,omitempty"`
	ReviewedAt          *time.Time `json:"reviewed_at,omitempty"`
	Version             uint       `json:"version"`
	EvidenceID          string     `json:"evidence_id"`
	EvidenceContentHash string     `json:"evidence_content_hash"`
}

type ManagerAssignment struct {
	Status       ManagerStatus `json:"status"`
	ManagerUID   string        `json:"manager_uid,omitempty"`
	ManagerName  string        `json:"manager_name,omitempty"`
	SourceFile   string        `json:"source_file,omitempty"`
	SourceRow    *int          `json:"source_row,omitempty"`
	MatchMethod  string        `json:"match_method,omitempty"`
	MatchScore   *float64      `json:"match_score,omitempty"`
	ConfirmedAt  *time.Time    `json:"confirmed_at,omitempty"`
	RuleVersion  string        `json:"rule_version,omitempty"`
	EvidenceNote string        `json:"evidence_note,omitempty"`
}

type CustomerManagementProfile struct {
	CustomerUID      string     `json:"customer_uid"`
	ServiceStartedAt *time.Time `json:"service_started_at"`
	ServiceEndsAt    *time.Time `json:"service_ends_at"`
	ManagerUID       string     `json:"manager_uid"`
	ManagerName      string     `json:"manager_name"`
	Version          uint       `json:"version"`
	UpdatedAt        time.Time  `json:"updated_at"`
	UpdatedByName    string     `json:"updated_by_name"`
}

type CustomerManagerOption struct {
	ManagerUID           string `json:"manager_uid"`
	ManagerName          string `json:"manager_name"`
	Source               string `json:"source"`
	Active               bool   `json:"active"`
	CurrentCustomerCount int    `json:"current_customer_count"`
}

type ManagerPortfolio struct {
	Manager CustomerManagerOption   `json:"manager"`
	Items   []CustomerPortfolioItem `json:"items"`
}

type CustomerPortfolioItem struct {
	CustomerUID         string     `json:"customer_uid"`
	DisplayName         string     `json:"display_name"`
	ServicePeriodStatus string     `json:"service_period_status"`
	ServiceEndsAt       *time.Time `json:"service_ends_at"`
}

type PendingMeetingReview struct {
	ReviewID       string       `json:"review_id"`
	ReviewType     string       `json:"review_type"`
	Status         string       `json:"status"`
	Reason         string       `json:"reason"`
	SourceType     SourceSystem `json:"source_type"`
	SourceRecordID string       `json:"source_record_id"`
	OccurredAt     *time.Time   `json:"occurred_at"`
	Title          string       `json:"title"`
	SourceURL      string       `json:"source_url,omitempty"`
}

type PendingMeetingReviewList struct {
	Items []PendingMeetingReview `json:"items"`
	Total int                    `json:"total"`
}

type PendingMeetingResolution struct {
	ReviewID    string `json:"review_id"`
	EventID     string `json:"event_id"`
	CustomerUID string `json:"customer_uid"`
	Status      string `json:"status"`
	Idempotent  bool   `json:"idempotent"`
}

type GlobalEvidenceSearchItem struct {
	EventID      string       `json:"event_id"`
	CustomerUID  string       `json:"customer_uid"`
	CustomerName string       `json:"customer_name"`
	ManagerName  string       `json:"manager_name"`
	SourceType   SourceSystem `json:"source_type"`
	OccurredAt   *time.Time   `json:"occurred_at"`
	Title        string       `json:"title"`
	Excerpt      string       `json:"excerpt"`
}

type GlobalEvidenceSearchResult struct {
	Items    []GlobalEvidenceSearchItem `json:"items"`
	Total    int                        `json:"total"`
	Page     int                        `json:"page"`
	PageSize int                        `json:"page_size"`
	DataAsOf time.Time                  `json:"data_as_of"`
}

type WeeklyFollowUpRevision struct {
	Version       uint      `json:"version"`
	PlanText      string    `json:"plan_text"`
	OutcomeStatus string    `json:"outcome_status"`
	OutcomeNote   string    `json:"outcome_note"`
	ManagerUID    string    `json:"manager_uid"`
	ManagerName   string    `json:"manager_name"`
	ChangedByName string    `json:"changed_by_name"`
	ChangedAt     time.Time `json:"changed_at"`
}

type WeeklyFollowUp struct {
	FollowUpID    string                   `json:"follow_up_id"`
	CustomerUID   string                   `json:"customer_uid"`
	DisplayName   string                   `json:"display_name,omitempty"`
	WeekStart     string                   `json:"week_start"`
	PlanText      string                   `json:"plan_text"`
	OutcomeStatus string                   `json:"outcome_status"`
	OutcomeNote   string                   `json:"outcome_note"`
	ManagerUID    string                   `json:"manager_uid"`
	ManagerName   string                   `json:"manager_name"`
	Version       uint                     `json:"version"`
	UpdatedAt     time.Time                `json:"updated_at"`
	UpdatedByName string                   `json:"updated_by_name"`
	Status        string                   `json:"status,omitempty"`
	History       []WeeklyFollowUpRevision `json:"history"`
}

type CustomerManagementAudit struct {
	AuditID         string                    `json:"audit_id"`
	CustomerUID     string                    `json:"customer_uid"`
	Action          string                    `json:"action"`
	ChangeSummary   string                    `json:"change_summary"`
	ChangedFields   []string                  `json:"changed_fields"`
	Before          CustomerManagementProfile `json:"before"`
	After           CustomerManagementProfile `json:"after"`
	ChangedByUserID string                    `json:"changed_by_user_id"`
	ChangedByName   string                    `json:"changed_by_name"`
	ChangedAt       time.Time                 `json:"changed_at"`
}

type CustomerManagement struct {
	Profile   CustomerManagementProfile `json:"profile"`
	Managers  []CustomerManagerOption   `json:"managers"`
	AuditLogs []CustomerManagementAudit `json:"audit_logs"`
}

type CustomerState struct {
	Summary     string    `json:"summary"`
	Risks       []string  `json:"risks"`
	Commitments []string  `json:"commitments"`
	ActionItems []string  `json:"action_items"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CustomerSummary struct {
	CustomerUID               string                    `json:"customer_uid"`
	DisplayName               string                    `json:"display_name"`
	Aliases                   []string                  `json:"aliases"`
	Manager                   ManagerAssignment         `json:"manager"`
	ManagerStatusProjection   ManagerStatus             `json:"manager_status,omitempty"`
	ManagerNameProjection     string                    `json:"manager_name,omitempty"`
	StateSummary              string                    `json:"state_summary"`
	LastActivityAt            *time.Time                `json:"last_activity_at,omitempty"`
	DataAsOf                  time.Time                 `json:"data_as_of"`
	DataCutoffAt              *time.Time                `json:"data_cutoff_at,omitempty"`
	SourceStatus              SourceStatus              `json:"source_status"`
	SourceFreshness           string                    `json:"source_freshness,omitempty"`
	DataMode                  DataMode                  `json:"data_mode"`
	RosterStatus              CustomerRosterStatus      `json:"roster_status,omitempty"`
	RosterProfile             *CustomerRosterProfile    `json:"roster_profile,omitempty"`
	ServicePeriod             *ServicePeriod            `json:"service_period,omitempty"`
	LastCustomerMessageAt     *time.Time                `json:"last_customer_message_at,omitempty"`
	LastMeetingAt             *time.Time                `json:"last_meeting_at,omitempty"`
	Achievements              []EvidenceBackedText      `json:"achievements"`
	LandedSkills              []EvidenceBackedText      `json:"landed_skills"`
	CurrentStep               *EvidenceBackedText       `json:"current_step,omitempty"`
	NextStep                  *EvidenceBackedText       `json:"next_step,omitempty"`
	NeedsFollowUp             *bool                     `json:"needs_follow_up,omitempty"`
	DashboardProjectionStatus DashboardProjectionStatus `json:"dashboard_projection_status,omitempty"`
}

type TimelineEvent struct {
	EventID                 string                `json:"event_id"`
	EventType               string                `json:"event_type,omitempty"`
	OccurredAt              time.Time             `json:"occurred_at"`
	SourceType              SourceType            `json:"source_type"`
	SourceSystem            SourceSystem          `json:"source_system"`
	SourceFreshness         string                `json:"source_freshness,omitempty"`
	Title                   string                `json:"title"`
	Summary                 string                `json:"summary"`
	MeetingSummary          string                `json:"meeting_summary,omitempty"`
	MeetingSummaryCandidate string                `json:"meeting_summary_candidate,omitempty"`
	MeetingSummaryStatus    MeetingSummaryStatus  `json:"meeting_summary_status,omitempty"`
	MeetingSummaryReview    *MeetingSummaryReview `json:"meeting_summary_review,omitempty"`
	Content                 string                `json:"content,omitempty"`
	ContentAvailable        bool                  `json:"content_available"`
	ActorRole               string                `json:"actor_role,omitempty"`
	ActorName               string                `json:"actor_name,omitempty"`
	EvidenceID              string                `json:"evidence_id"`
	EvidenceHash            string                `json:"evidence_hash"`
	CleaningRunID           string                `json:"cleaning_run_id,omitempty"`
	SourceURL               string                `json:"source_url,omitempty"`
	RunID                   string                `json:"run_id"`
	DataAsOf                time.Time             `json:"data_as_of"`
}

type Evidence struct {
	EventID            string       `json:"event_id"`
	CustomerUID        string       `json:"customer_uid"`
	SourceType         SourceType   `json:"source_type"`
	SourceSystem       SourceSystem `json:"source_system"`
	SourceFreshness    string       `json:"source_freshness,omitempty"`
	SourceRecordID     string       `json:"source_record_id,omitempty"`
	ExternalObjectType string       `json:"external_object_type"`
	ExternalID         string       `json:"external_id"`
	Content            string       `json:"content"`
	ContentHash        string       `json:"content_hash"`
	CapturedAt         time.Time    `json:"captured_at"`
	OccurredAt         *time.Time   `json:"occurred_at,omitempty"`
	IngestedAt         *time.Time   `json:"ingested_at,omitempty"`
	RunID              string       `json:"run_id"`
	DataAsOf           time.Time    `json:"data_as_of"`
}

type CustomerDetail struct {
	Customer CustomerSummary `json:"customer"`
	State    CustomerState   `json:"state"`
	Timeline []TimelineEvent `json:"timeline"`
	DataMode DataMode        `json:"data_mode"`
}

type SourceHealth struct {
	SourceName      string         `json:"source_name,omitempty"`
	SourceType      string         `json:"source_type"`
	Status          SourceStatus   `json:"status"`
	LastRecordAt    *time.Time     `json:"last_record_at,omitempty"`
	LastCheckedAt   *time.Time     `json:"last_checked_at,omitempty"`
	RecordCount     int            `json:"record_count"`
	ErrorCode       string         `json:"error_code,omitempty"`
	Metadata        map[string]any `json:"metadata,omitempty"`
	LastSuccessAt   *time.Time     `json:"last_success_at,omitempty"`
	DataAsOf        *time.Time     `json:"data_as_of,omitempty"`
	Message         string         `json:"message"`
	PendingCount    int            `json:"pending_count"`
	FailedItemCount int            `json:"failed_item_count"`
}

type CleaningRun struct {
	RunID          string     `json:"run_id"`
	Status         string     `json:"status"`
	StartedAt      time.Time  `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at,omitempty"`
	RuleVersion    string     `json:"rule_version"`
	InputCount     int        `json:"input_count"`
	ConfirmedCount int        `json:"confirmed_count"`
	PendingCount   int        `json:"pending_count"`
	FailedCount    int        `json:"failed_count"`
}

type PendingReviewSummary struct {
	Total  int            `json:"total"`
	ByType map[string]int `json:"by_type"`
}

type Citation struct {
	EvidenceID   string       `json:"evidence_id"`
	OccurredAt   time.Time    `json:"occurred_at"`
	SourceType   SourceType   `json:"source_type"`
	SourceSystem SourceSystem `json:"source_system"`
	Title        string       `json:"title"`
	Excerpt      string       `json:"excerpt"`
	DataAsOf     time.Time    `json:"data_as_of"`
	SourceStatus SourceStatus `json:"source_status"`
}

type CustomerSession struct {
	SessionID   string    `json:"session_id"`
	CustomerUID string    `json:"customer_uid"`
	EventID     string    `json:"event_id,omitempty"`
	Scope       string    `json:"scope"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type CustomerChatMessage struct {
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type CustomerChatHistoryItem struct {
	SessionID    string    `json:"session_id"`
	CustomerUID  string    `json:"customer_uid"`
	EventID      string    `json:"event_id,omitempty"`
	Scope        string    `json:"scope"`
	Title        string    `json:"title"`
	Preview      string    `json:"preview"`
	MessageCount int       `json:"message_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CustomerSessionTranscript struct {
	Session  CustomerSession       `json:"session"`
	Messages []CustomerChatMessage `json:"messages"`
}

type CustomerPromptShortcut struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Prompt string `json:"prompt"`
}

type CustomerPromptSettings struct {
	CustomerUID string                   `json:"customer_uid"`
	Items       []CustomerPromptShortcut `json:"items"`
}

type AIAnswer struct {
	SessionID     string     `json:"session_id"`
	CustomerUID   string     `json:"customer_uid"`
	Facts         string     `json:"facts"`
	Inferences    string     `json:"inferences"`
	Suggestions   string     `json:"suggestions"`
	Citations     []Citation `json:"citations"`
	DataAsOf      time.Time  `json:"data_as_of"`
	ModelMode     string     `json:"model_mode"`
	ModelCalled   bool       `json:"model_called"`
	ContextNotice string     `json:"context_notice"`
}

type MeetingSummaryReviewResult struct {
	CustomerUID         string               `json:"customer_uid"`
	EventID             string               `json:"event_id"`
	CandidateID         string               `json:"candidate_id"`
	Status              MeetingSummaryStatus `json:"status"`
	Summary             string               `json:"summary,omitempty"`
	Candidate           string               `json:"candidate,omitempty"`
	ReviewerName        string               `json:"reviewer_name,omitempty"`
	ReviewedAt          *time.Time           `json:"reviewed_at,omitempty"`
	Version             uint                 `json:"version"`
	EvidenceID          string               `json:"evidence_id"`
	EvidenceContentHash string               `json:"evidence_content_hash"`
	DataAsOf            time.Time            `json:"data_as_of"`
	DataMode            DataMode             `json:"data_mode"`
}
