package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
)

type StageOwnerInput struct {
	Stage  model.ApplicationStage `json:"stage" binding:"required"`
	UserID uint                   `json:"userId" binding:"required"`
}

type SaveJobDraftRequest struct {
	JobID             *uint             `json:"jobId"`
	SessionID         *uint             `json:"sessionId"`
	Title             string            `json:"title"`
	Department        string            `json:"department"`
	RawJD             string            `json:"rawJd"`
	TargetHeadcount   int               `json:"targetHeadcount"`
	Priority          string            `json:"priority"`
	HasFinalInterview bool              `json:"hasFinalInterview"`
	CriteriaSummary   string            `json:"criteriaSummary"`
	Criteria          []CriterionInput  `json:"criteria"`
	StageOwners       []StageOwnerInput `json:"stageOwners"`
}

type PublishJobRequest struct {
	SaveJobDraftRequest
}

type ClarifyJobRequest struct {
	ModelID   uint                     `json:"modelId"`
	SessionID *uint                    `json:"sessionId"`
	JobID     *uint                    `json:"jobId"`
	Phase     model.ClarificationPhase `json:"phase" binding:"required"`
	Message   string                   `json:"message" binding:"required"`
}

type PromptVersionQuery struct {
	Scene model.PromptScene `form:"scene" binding:"required"`
}

type CreatePromptVersionRequest struct {
	Scene   model.PromptScene `json:"scene" binding:"required"`
	Content string            `json:"content" binding:"required"`
}

type JobBoardQuery struct {
	JobID uint `form:"jobId" binding:"required"`
}

type CandidateDossierQuery struct {
	ApplicationID uint `form:"applicationId" binding:"required"`
}

type ImportResumeRequest struct {
	JobID           uint `form:"jobId" binding:"required"`
	ModelID         uint `form:"modelId"`
	Authorized      bool `form:"authorized" binding:"required"`
	ParseAuthorized bool `form:"parseAuthorized"`
}

type ResumeIntakeQuery struct {
	ID uint `form:"id" binding:"required"`
}

type RetryResumeAnalysisRequest struct {
	IntakeID uint `json:"intakeId" binding:"required"`
	ModelID  uint `json:"modelId" binding:"required"`
}

type AIModelQuery struct {
	Capability string `form:"capability" binding:"required"`
}

type ConfirmResumeIntakeRequest struct {
	IntakeID       uint       `json:"intakeId" binding:"required"`
	CandidateName  string     `json:"candidateName" binding:"required"`
	CurrentCompany string     `json:"currentCompany"`
	CurrentTitle   string     `json:"currentTitle"`
	PhoneMasked    string     `json:"phoneMasked"`
	EmailMasked    string     `json:"emailMasked"`
	Source         string     `json:"source"`
	Greeting       string     `json:"greeting"`
	OwnerID        uint       `json:"ownerId"`
	DueAt          *time.Time `json:"dueAt"`
}

type CriterionScoreInput struct {
	CriterionID uint   `json:"criterionId" binding:"required"`
	Score       int    `json:"score" binding:"required,min=1,max=5"`
	Note        string `json:"note"`
}

type SubmitStageAssessmentRequest struct {
	ApplicationID   uint                   `json:"applicationId" binding:"required"`
	ExpectedStage   model.ApplicationStage `json:"expectedStage" binding:"required"`
	ExpectedVersion int                    `json:"expectedVersion" binding:"required"`
	OverallNote     string                 `json:"overallNote"`
	Scores          []CriterionScoreInput  `json:"scores" binding:"max=50,dive"`
	Decision        model.DecisionType     `json:"decision" binding:"required"`
	NextOwnerID     uint                   `json:"nextOwnerId"`
	NextDueAt       *time.Time             `json:"nextDueAt"`
}

type SuggestStageAssessmentRequest struct {
	ApplicationID uint                   `json:"applicationId" binding:"required"`
	ExpectedStage model.ApplicationStage `json:"expectedStage" binding:"required"`
	ModelID       uint                   `json:"modelId" binding:"required"`
	Prompt        JobCardPromptInput     `json:"prompt"`
}

type TranscribeRecordingRequest struct {
	ApplicationID    uint   `form:"applicationId"`
	Round            string `form:"round"`
	ModelID          uint   `form:"modelId"`
	Authorized       bool   `form:"authorized"`
	BillingConfirmed bool   `form:"billingConfirmed"`
}
