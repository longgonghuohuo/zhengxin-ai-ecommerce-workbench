package request

type JobCardClarificationInput struct {
	HiringReason      string `json:"hiringReason"`
	NinetyDayOutcome  string `json:"ninetyDayOutcome"`
	KeyScenario       string `json:"keyScenario"`
	MustHave          string `json:"mustHave"`
	TrainableAndBonus string `json:"trainableAndBonus"`
	Disqualifiers     string `json:"disqualifiers"`
}

type JobCardOwnerInput struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type JobCardOwnersInput struct {
	HR       *JobCardOwnerInput `json:"hr"`
	Business *JobCardOwnerInput `json:"business"`
	Final    *JobCardOwnerInput `json:"final"`
}

type JobCardPromptInput struct {
	Version int    `json:"version"`
	Content string `json:"content"`
}

type GenerateJobCardRequest struct {
	ModelID       uint                      `json:"modelId" binding:"required"`
	Title         string                    `json:"title"`
	Department    string                    `json:"department"`
	JDText        string                    `json:"jdText"`
	Clarification JobCardClarificationInput `json:"clarification"`
	Owners        JobCardOwnersInput        `json:"owners"`
	Prompt        JobCardPromptInput        `json:"prompt"`
}

type PrefillClarificationRequest struct {
	ModelID uint               `json:"modelId" binding:"required"`
	JDText  string             `json:"jdText" binding:"required"`
	Prompt  JobCardPromptInput `json:"prompt"`
}
