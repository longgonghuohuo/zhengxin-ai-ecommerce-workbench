package response

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
)

type JobSummary struct {
	ID               uint                `json:"id"`
	Code             string              `json:"code"`
	Title            string              `json:"title"`
	Department       string              `json:"department"`
	HiringManager    string              `json:"hiringManager"`
	RecruiterName    string              `json:"recruiterName"`
	TargetHeadcount  int                 `json:"targetHeadcount"`
	Status           model.JobStatus     `json:"status"`
	ApplicationCount int64               `json:"applicationCount"`
	PendingTaskCount int64               `json:"pendingTaskCount"`
	Funnel           FunnelSummary       `json:"funnel"`
	StageOwners      []StageOwnerSummary `json:"stageOwners"`
}

type StageOwnerSummary struct {
	Stage    model.ApplicationStage `json:"stage"`
	UserID   uint                   `json:"userId"`
	UserName string                 `json:"userName"`
}

type FunnelSummary struct {
	Resumes         int64  `json:"resumes"`
	HRScheduled     int64  `json:"hrScheduled"`
	HRPassed        int64  `json:"hrPassed"`
	BusinessEntered int64  `json:"businessEntered"`
	BusinessPassed  int64  `json:"businessPassed"`
	FinalEntered    *int64 `json:"finalEntered"`
	Hired           int64  `json:"hired"`
}

type ApplicationSummary struct {
	ID            uint                   `json:"id"`
	JobID         uint                   `json:"jobId"`
	JobTitle      string                 `json:"jobTitle"`
	CandidateID   uint                   `json:"candidateId"`
	CandidateName string                 `json:"candidateName"`
	CurrentTitle  string                 `json:"currentTitle"`
	Stage         model.ApplicationStage `json:"stage"`
	FinalOutcome  model.FinalOutcome     `json:"finalOutcome"`
	OwnerName     string                 `json:"ownerName"`
	DueAt         *time.Time             `json:"dueAt"`
	UpdatedAt     time.Time              `json:"updatedAt"`
}

type Workspace struct {
	Jobs         []JobSummary         `json:"jobs"`
	Applications []ApplicationSummary `json:"applications"`
}

type CriterionAssessment struct {
	Criterion model.HiringCriterion    `json:"criterion"`
	Evidence  *model.CriterionEvidence `json:"evidence,omitempty"`
	Status    model.EvidenceStatus     `json:"status"`
}

type CandidateTask struct {
	Application model.Application     `json:"application"`
	Candidate   model.Candidate       `json:"candidate"`
	Job         model.JobOpening      `json:"job"`
	Criteria    []CriterionAssessment `json:"criteria"`
	Assets      []model.ContextAsset  `json:"assets"`
	Decisions   []model.Decision      `json:"decisions"`
	Events      []model.AuditEvent    `json:"events"`
	Question    string                `json:"question"`
}
