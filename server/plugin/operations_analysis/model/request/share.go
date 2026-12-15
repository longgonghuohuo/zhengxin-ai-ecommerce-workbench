package request

type CreateProjectShare struct {
	ProjectID uint `json:"projectID" binding:"required"`
	// Nil preserves existing clients' behavior: include the sharing user's conversations.
	IncludeConversations *bool `json:"includeConversations" form:"includeConversations"`
}

type CreateConversationShare struct {
	ProjectID uint   `json:"projectID" binding:"required"`
	MemberKey string `json:"memberKey" binding:"required,max=32"`
	SessionID string `json:"sessionID" binding:"required,uuid"`
}

type ShareTokenQuery struct {
	Token string `json:"token" form:"token" binding:"required,max=64"`
}

type ImportShare struct {
	Token string `json:"token" binding:"required,max=64"`
}

type RevokeShare struct {
	ID uint `json:"id" binding:"required"`
}
