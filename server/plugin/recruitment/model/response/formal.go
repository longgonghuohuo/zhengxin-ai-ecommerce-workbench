package response

import (
	"encoding/json"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
)

type MemberOption struct {
	ID   uint   `json:"ID"`
	Name string `json:"name"`
}

type JobDraft struct {
	Job         model.JobOpening              `json:"job"`
	Session     model.JobClarificationSession `json:"session"`
	Criteria    []model.HiringCriterion       `json:"criteria"`
	StageOwners []StageOwnerSummary           `json:"stageOwners"`
}

type ClarificationTurn struct {
	ID        uint      `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type ClarificationResult struct {
	Session       model.JobClarificationSession  `json:"session"`
	Turns         []ClarificationTurn            `json:"turns"`
	AssistantText string                         `json:"assistantText"`
	Structured    json.RawMessage                `json:"structured"`
	PromptVersion model.RecruitmentPromptVersion `json:"promptVersion"`
	ModelName     string                         `json:"modelName"`
}

type AIModelOption struct {
	ModelID      uint    `json:"modelId"`
	Name         string  `json:"name"`
	DisplayName  string  `json:"displayName"`
	ProviderName string  `json:"providerName"`
	ModelType    string  `json:"modelType"`
	InputPrice   float64 `json:"inputPrice"`
	OutputPrice  float64 `json:"outputPrice"`
	HourPrice    float64 `json:"hourPrice"`
	Recommended  bool    `json:"recommended"`
}

type ClarificationPrefillResult struct {
	Title         string                            `json:"title"`
	Department    string                            `json:"department"`
	Clarification request.JobCardClarificationInput `json:"clarification"`
	Uncertainties []string                          `json:"uncertainties"`
	ModelID       uint                              `json:"modelId"`
	ModelName     string                            `json:"modelName"`
	PromptVersion int                               `json:"promptVersion"`
}

type CandidateBoardItem struct {
	ApplicationID      uint                     `json:"applicationId"`
	ApplicationVersion int                      `json:"applicationVersion"`
	CandidateID        uint                     `json:"candidateId"`
	CandidateName      string                   `json:"candidateName"`
	CurrentCompany     string                   `json:"currentCompany"`
	CurrentTitle       string                   `json:"currentTitle"`
	Source             string                   `json:"source"`
	Stage              model.ApplicationStage   `json:"stage"`
	FinalOutcome       model.FinalOutcome       `json:"finalOutcome"`
	OwnerID            uint                     `json:"ownerId"`
	OwnerName          string                   `json:"ownerName"`
	DueAt              *time.Time               `json:"dueAt"`
	AIScore            *float64                 `json:"aiScore"`
	AIStatus           model.ResumeIntakeStatus `json:"aiStatus"`
}

type JobBoard struct {
	Job                  model.JobOpening               `json:"job"`
	Summary              JobSummary                     `json:"summary"`
	Criteria             []model.HiringCriterion        `json:"criteria"`
	ClarificationSession *model.JobClarificationSession `json:"clarificationSession"`
	StageOwners          []StageOwnerSummary            `json:"stageOwners"`
	Candidates           []CandidateBoardItem           `json:"candidates"`
}

type ResumeIntake struct {
	ID                     uint                     `json:"id"`
	JobID                  uint                     `json:"jobId"`
	Name                   string                   `json:"name"`
	MIMEType               string                   `json:"mimeType"`
	FileSize               int64                    `json:"fileSize"`
	Authorized             bool                     `json:"authorized"`
	ParseAuthorized        bool                     `json:"parseAuthorized"`
	Status                 model.ResumeIntakeStatus `json:"status"`
	CandidateName          string                   `json:"candidateName"`
	CurrentCompany         string                   `json:"currentCompany"`
	CurrentTitle           string                   `json:"currentTitle"`
	ParsedText             string                   `json:"parsedText"`
	AISummary              string                   `json:"aiSummary"`
	AIOverallScore         *float64                 `json:"aiOverallScore"`
	AICriterionScores      json.RawMessage          `json:"aiCriterionScores"`
	Greeting               string                   `json:"greeting"`
	ProviderType           string                   `json:"providerType"`
	ModelName              string                   `json:"modelName"`
	AIModelID              *uint                    `json:"aiModelId"`
	PromptVersionID        *uint                    `json:"promptVersionId"`
	ErrorMessage           string                   `json:"errorMessage"`
	ConfirmedApplicationID *uint                    `json:"confirmedApplicationId"`
	CreatedAt              time.Time                `json:"createdAt"`
	UpdatedAt              time.Time                `json:"updatedAt"`
}

type CandidateDossier struct {
	CandidateTask
	Assessments    []model.StageAssessment   `json:"assessments"`
	AIAssessments  []model.AIStageAssessment `json:"aiAssessments"`
	ResumeAnalysis *ResumeIntake             `json:"resumeAnalysis"`
}

type RecordingTranscription struct {
	Transcript string                    `json:"transcript"`
	Segments   []model.TranscriptSegment `json:"segments"`
	ModelID    uint                      `json:"modelId"`
	ModelName  string                    `json:"modelName"`
	Asset      *model.ContextAsset       `json:"asset,omitempty"`
}

type StageAssessmentSuggestion struct {
	ID                uint                          `json:"id"`
	Summary           string                        `json:"summary"`
	TotalScore        float64                       `json:"totalScore"`
	Decision          model.DecisionType            `json:"decision"`
	CriterionScores   []request.CriterionScoreInput `json:"criterionScores"`
	FollowUpQuestions []string                      `json:"followUpQuestions"`
	ModelID           uint                          `json:"modelId"`
	ModelName         string                        `json:"modelName"`
	PromptVersion     int                           `json:"promptVersion"`
	GeneratedAt       time.Time                     `json:"generatedAt"`
}

type TranscriptionModelOption struct {
	ModelID           uint   `json:"modelId"`
	Name              string `json:"name"`
	DisplayName       string `json:"displayName"`
	ProviderName      string `json:"providerName"`
	PointsPerHour     int    `json:"pointsPerHour"`
	Available         bool   `json:"available"`
	UnavailableReason string `json:"unavailableReason,omitempty"`
}
