package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"

type CustomerListQuery struct {
	Page          int                       `json:"page" form:"page"`
	PageSize      int                       `json:"pageSize" form:"pageSize"`
	Keyword       string                    `json:"keyword" form:"keyword"`
	ManagerStatus model.ManagerStatus       `json:"managerStatus" form:"managerStatus"`
	ManagerName   string                    `json:"managerName" form:"managerName"`
	SourceStatus  model.SourceStatus        `json:"sourceStatus" form:"sourceStatus"`
	ServiceStatus model.ServicePeriodStatus `json:"serviceStatus" form:"serviceStatus"`
}

type CustomerUIDQuery struct {
	CustomerUID string `json:"customerUid" form:"customerUid" binding:"required"`
}

type CreateCustomerRequest struct {
	DisplayName      string                     `json:"display_name" binding:"required,max=256"`
	RosterStatus     model.CustomerRosterStatus `json:"roster_status" binding:"required,oneof=active expired refunded unassigned"`
	ServiceStartedAt *string                    `json:"service_started_at"`
	ServiceEndsAt    *string                    `json:"service_ends_at"`
	ManagerUID       string                     `json:"manager_uid"`
}

type CustomerEvidenceQuery struct {
	CustomerUID string `json:"customerUid" form:"customerUid" binding:"required"`
	EventID     string `json:"eventId" form:"eventId" binding:"required"`
}

type CleaningSummaryQuery struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"pageSize" form:"pageSize"`
}

type CreateCustomerSessionRequest struct {
	CustomerUID string `json:"customerUid" binding:"required"`
	EventID     string `json:"eventId"`
}

type AskCustomerSessionRequest struct {
	SessionID string `json:"sessionId" binding:"required"`
	Prompt    string `json:"prompt" binding:"required,max=2000"`
}

type CustomerChatHistoryQuery struct {
	CustomerUID string `json:"customerUid" form:"customerUid" binding:"required"`
}

type CustomerSessionQuery struct {
	SessionID string `json:"sessionId" form:"sessionId" binding:"required"`
}

type UpdateCustomerPromptShortcutRequest struct {
	CustomerUID string `json:"customerUid" binding:"required"`
	Key         string `json:"key" binding:"required"`
	Prompt      string `json:"prompt" binding:"required,max=2000"`
}

type ReviewMeetingSummaryRequest struct {
	CustomerUID         string `json:"customer_uid" binding:"required"`
	EventID             string `json:"event_id" binding:"required"`
	CandidateID         string `json:"candidate_id" binding:"required"`
	CandidateSummary    string `json:"candidate_summary" binding:"required,max=50"`
	Decision            string `json:"decision" binding:"required,oneof=confirmed rejected"`
	Summary             string `json:"summary" binding:"max=50"`
	Reason              string `json:"reason" binding:"max=512"`
	ExpectedVersion     uint   `json:"expected_version"`
	EvidenceContentHash string `json:"evidence_content_hash" binding:"required"`
}

type UpdateCustomerManagementRequest struct {
	CustomerUID      string  `json:"customer_uid" binding:"required"`
	ServiceStartedAt *string `json:"service_started_at"`
	ServiceEndsAt    *string `json:"service_ends_at"`
	ManagerUID       string  `json:"manager_uid"`
	ManagerName      string  `json:"manager_name" binding:"max=128"`
	ExpectedVersion  uint    `json:"expected_version"`
}

type CreateCustomerManagerRequest struct {
	CustomerUID string `json:"customer_uid" binding:"required"`
	ManagerName string `json:"manager_name" binding:"required,max=128"`
}

type CreateManagerDirectoryRequest struct {
	ManagerName string `json:"manager_name" binding:"required,max=128"`
}

type ManagerUIDQuery struct {
	ManagerUID string `json:"managerUid" form:"managerUid" binding:"required"`
}

type AssignCustomerManagerRequest struct {
	CustomerUID     string `json:"customer_uid" binding:"required"`
	ManagerUID      string `json:"manager_uid"`
	ExpectedVersion uint   `json:"expected_version"`
}

type ResolvePendingMeetingRequest struct {
	ReviewID    string `json:"review_id" binding:"required"`
	CustomerUID string `json:"customer_uid" binding:"required"`
}

type GlobalEvidenceSearchRequest struct {
	Query    string `json:"query" binding:"required,max=128"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

type WeeklyFollowUpQuery struct {
	CustomerUID string `json:"customerUid" form:"customerUid" binding:"required"`
}

type CompanyWeeklyFollowUpQuery struct {
	WeekStart string `json:"weekStart" form:"weekStart" binding:"required"`
}

type UpdateWeeklyFollowUpRequest struct {
	CustomerUID     string `json:"customer_uid" binding:"required"`
	WeekStart       string `json:"week_start" binding:"required"`
	PlanText        string `json:"plan_text" binding:"required,max=2000"`
	OutcomeStatus   string `json:"outcome_status" binding:"required"`
	OutcomeNote     string `json:"outcome_note" binding:"max=2000"`
	ExpectedVersion uint   `json:"expected_version"`
}
