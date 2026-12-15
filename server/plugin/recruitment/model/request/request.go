package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
)

type CriterionInput struct {
	Type                 model.CriterionType `json:"type" binding:"required"`
	Label                string              `json:"label" binding:"required"`
	VerificationQuestion string              `json:"verificationQuestion"`
	Description          string              `json:"description"`
	Weight               int                 `json:"weight"`
	AnchorLow            string              `json:"anchorLow"`
	AnchorMedium         string              `json:"anchorMedium"`
	AnchorHigh           string              `json:"anchorHigh"`
	MustScore            *bool               `json:"mustScore"`
}

type CreateJobRequest struct {
	Title             string           `json:"title" binding:"required"`
	Department        string           `json:"department"`
	RawJD             string           `json:"rawJd" binding:"required"`
	HiringManager     string           `json:"hiringManager"`
	RecruiterName     string           `json:"recruiterName"`
	TargetHeadcount   int              `json:"targetHeadcount"`
	Priority          string           `json:"priority"`
	HasFinalInterview bool             `json:"hasFinalInterview"`
	CriteriaSummary   string           `json:"criteriaSummary"`
	Criteria          []CriterionInput `json:"criteria" binding:"required,min=1,dive"`
}

type CreateApplicationRequest struct {
	JobID          uint       `json:"jobId" binding:"required"`
	CandidateName  string     `json:"candidateName" binding:"required"`
	PhoneMasked    string     `json:"phoneMasked"`
	EmailMasked    string     `json:"emailMasked"`
	CurrentCompany string     `json:"currentCompany"`
	CurrentTitle   string     `json:"currentTitle"`
	Source         string     `json:"source"`
	OwnerID        uint       `json:"ownerId"`
	OwnerName      string     `json:"ownerName"`
	DueAt          *time.Time `json:"dueAt"`
}

type WorkspaceQuery struct {
	JobID uint `form:"jobId"`
}

type UpdateJobStatusRequest struct {
	JobID          uint            `json:"jobId" binding:"required"`
	Status         model.JobStatus `json:"status" binding:"required"`
	ExpectedStatus model.JobStatus `json:"expectedStatus" binding:"required"`
}

type ApplicationQuery struct {
	ID uint `form:"id" binding:"required"`
}

type SubmitDecisionRequest struct {
	ApplicationID uint                   `json:"applicationId" binding:"required"`
	ExpectedStage model.ApplicationStage `json:"expectedStage" binding:"required"`
	Decision      model.DecisionType     `json:"decision" binding:"required"`
	Reason        string                 `json:"reason" binding:"required"`
	NextOwnerID   uint                   `json:"nextOwnerId"`
	NextOwnerName string                 `json:"nextOwnerName"`
	NextDueAt     *time.Time             `json:"nextDueAt"`
}

type SaveCriterionEvidenceRequest struct {
	ApplicationID uint                 `json:"applicationId" binding:"required"`
	CriterionID   uint                 `json:"criterionId" binding:"required"`
	Status        model.EvidenceStatus `json:"status" binding:"required"`
	EvidenceText  string               `json:"evidenceText"`
	SourceLabel   string               `json:"sourceLabel"`
	TimecodeStart *int                 `json:"timecodeStart"`
	TimecodeEnd   *int                 `json:"timecodeEnd"`
}

type UploadContextRequest struct {
	ApplicationID uint                   `form:"applicationId" binding:"required"`
	Type          model.ContextAssetType `form:"type" binding:"required"`
	Round         string                 `form:"round"`
	Authorized    bool                   `form:"authorized" binding:"required"`
}
