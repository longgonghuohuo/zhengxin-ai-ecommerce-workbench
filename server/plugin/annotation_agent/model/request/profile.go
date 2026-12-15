package request

const (
	ProfileVisibilityAll      = "all"
	ProfileVisibilitySelected = "selected"
)

// CreateProfileRequest creates one managed annotation agent from an accessible source agent.
type CreateProfileRequest struct {
	SourceAgentUUID string `json:"sourceAgentUUID" form:"sourceAgentUUID" binding:"required"`
	Name            string `json:"name" form:"name" binding:"required"`
	Description     string `json:"description" form:"description"`
	PromptContent   string `json:"promptContent" form:"promptContent" binding:"required"`
	VisibilityScope string `json:"visibilityScope" form:"visibilityScope"`
	OrgNodeID       uint   `json:"orgNodeID" form:"orgNodeID" binding:"required"`
	UserIDs         []uint `json:"userIDs" form:"userIDs"`
}

// SetMaintainersRequest replaces the explicit prompt maintainers for one profile.
type SetMaintainersRequest struct {
	ProfileID uint   `json:"profileID" form:"profileID" binding:"required"`
	UserIDs   []uint `json:"userIDs" form:"userIDs"`
}

// SetMemberAccessRequest atomically assigns the managed agent to one org node
// and narrows it to the explicitly checked members.
type SetMemberAccessRequest struct {
	ProfileID       uint   `json:"profileID" form:"profileID" binding:"required"`
	VisibilityScope string `json:"visibilityScope" form:"visibilityScope" binding:"required"`
	OrgNodeID       uint   `json:"orgNodeID" form:"orgNodeID" binding:"required"`
	UserIDs         []uint `json:"userIDs" form:"userIDs"`
}

// ProfileAccessRequest reads the simple all/selected access scope.
type ProfileAccessRequest struct {
	ProfileID uint `json:"profileID" form:"profileID" binding:"required"`
	OrgNodeID uint `json:"orgNodeID" form:"orgNodeID" binding:"required"`
}
