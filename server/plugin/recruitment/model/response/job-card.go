package response

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
)

type JobCardCriterionAnchors struct {
	Low    string `json:"low"`
	Medium string `json:"medium"`
	High   string `json:"high"`
}

type JobCardCriterion struct {
	ID                              string                  `json:"id"`
	Label                           string                  `json:"label"`
	Type                            string                  `json:"type"`
	Weight                          int                     `json:"weight"`
	Description                     string                  `json:"description"`
	PrimaryStage                    string                  `json:"primaryStage"`
	VerificationQuestion            string                  `json:"verificationQuestion"`
	FollowUpQuestions               []string                `json:"followUpQuestions"`
	EvidenceToCapture               []string                `json:"evidenceToCapture"`
	Anchors                         JobCardCriterionAnchors `json:"anchors"`
	JDEvidence                      string                  `json:"jdEvidence"`
	SupportingJDEvidence            []string                `json:"supportingJdEvidence"`
	SupportingClarificationEvidence []string                `json:"supportingClarificationEvidence"`
	SourceStatus                    string                  `json:"sourceStatus"`
	BiasWarning                     string                  `json:"biasWarning"`
}

type JobCardRoleAnalysis struct {
	Mission              string   `json:"mission"`
	NinetyDayOutcome     string   `json:"ninetyDayOutcome"`
	KeySuccessConditions []string `json:"keySuccessConditions"`
	MainFailureRisks     []string `json:"mainFailureRisks"`
	CriteriaDesignLogic  string   `json:"criteriaDesignLogic"`
}

type JobCardInputUsage struct {
	JobDescription           string   `json:"jobDescription"`
	RecruitmentClarification string   `json:"recruitmentClarification"`
	CompanyContextFieldsUsed []string `json:"companyContextFieldsUsed"`
	InterviewStagesUsed      []string `json:"interviewStagesUsed"`
	MissingContext           []string `json:"missingContext"`
}

type JobCardConfirmation struct {
	Question string `json:"question"`
	Reason   string `json:"reason"`
}

type JobCardCoverageCheck struct {
	CoveredJDRequirements   []string `json:"coveredJdRequirements"`
	UncoveredJDRequirements []string `json:"uncoveredJdRequirements"`
	WeightTotal             int      `json:"weightTotal"`
}

type JobCardDraft struct {
	ID                string                            `json:"id"`
	Title             string                            `json:"title"`
	Department        string                            `json:"department"`
	JDText            string                            `json:"jdText"`
	Clarification     request.JobCardClarificationInput `json:"clarification"`
	Owners            request.JobCardOwnersInput        `json:"owners"`
	Criteria          []JobCardCriterion                `json:"criteria"`
	AnalysisSummary   string                            `json:"analysisSummary"`
	RoleAnalysis      JobCardRoleAnalysis               `json:"roleAnalysis"`
	InputUsage        JobCardInputUsage                 `json:"inputUsage"`
	NeedsConfirmation []JobCardConfirmation             `json:"needsConfirmation"`
	CoverageCheck     JobCardCoverageCheck              `json:"coverageCheck"`
	PromptVersion     int                               `json:"promptVersion"`
	ModelName         string                            `json:"modelName"`
	GeneratedAt       time.Time                         `json:"generatedAt"`
}
