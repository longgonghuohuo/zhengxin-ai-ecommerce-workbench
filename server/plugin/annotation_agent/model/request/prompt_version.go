package request

// CreatePromptDraftRequest creates the next editable version.
type CreatePromptDraftRequest struct {
	ProfileID       uint   `json:"profileID" form:"profileID" binding:"required"`
	ParentVersionID *uint  `json:"parentVersionID" form:"parentVersionID"`
	PromptContent   string `json:"promptContent" form:"promptContent" binding:"required"`
	ChangeReason    string `json:"changeReason" form:"changeReason"`
}

// UpdatePromptDraftRequest edits an existing draft only.
type UpdatePromptDraftRequest struct {
	ProfileID     uint   `json:"profileID" form:"profileID" binding:"required"`
	ID            uint   `json:"id" form:"id" binding:"required"`
	PromptContent string `json:"promptContent" form:"promptContent" binding:"required"`
	ChangeReason  string `json:"changeReason" form:"changeReason"`
}

// GrayMember identifies one explicitly authorized employee in the gray cohort.
type GrayMember struct {
	OrgNodeID uint `json:"orgNodeID" form:"orgNodeID" binding:"required"`
	UserID    uint `json:"userID" form:"userID" binding:"required"`
}

// StartPromptGrayRequest freezes one draft and assigns its gray cohort.
type StartPromptGrayRequest struct {
	ProfileID uint         `json:"profileID" form:"profileID" binding:"required"`
	VersionID uint         `json:"versionID" form:"versionID" binding:"required"`
	Members   []GrayMember `json:"members" form:"members" binding:"required"`
	Reason    string       `json:"reason" form:"reason"`
}

// PromptVersionActionRequest performs publish, stop-gray, rollback, or retire.
type PromptVersionActionRequest struct {
	ProfileID uint   `json:"profileID" form:"profileID" binding:"required"`
	VersionID uint   `json:"versionID" form:"versionID" binding:"required"`
	Reason    string `json:"reason" form:"reason"`
}
