package request

type MemberQuery struct {
	ProjectID uint   `json:"projectID" form:"projectID"`
	MemberKey string `json:"memberKey" form:"memberKey" binding:"required,max=32"`
}
type UpdateMemberConfig struct {
	ProjectID    uint   `json:"projectID" form:"projectID"`
	MemberKey    string `json:"memberKey" binding:"required,max=32"`
	SystemPrompt string `json:"systemPrompt" binding:"max=100000"`
	ModelID      *uint  `json:"modelID"`
}

type CreateMember struct {
	ProjectID    uint   `json:"projectID" binding:"required"`
	Name         string `json:"name" binding:"required,max=100"`
	Description  string `json:"description" binding:"required,max=2000"`
	SystemPrompt string `json:"systemPrompt" binding:"max=100000"`
	ModelID      *uint  `json:"modelID"`
}

type DeleteMember struct {
	ProjectID uint   `json:"projectID" binding:"required"`
	MemberKey string `json:"memberKey" binding:"required,max=32"`
}
