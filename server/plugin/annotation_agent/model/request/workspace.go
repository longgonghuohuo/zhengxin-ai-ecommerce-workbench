package request

// WorkspaceProfileRequest scopes a workspace read to one managed annotation agent.
type WorkspaceProfileRequest struct {
	ProfileID uint `json:"profileID" form:"profileID" binding:"required"`
}

// UpdateSessionVisibilityRequest changes only the current user's own conversation visibility.
type UpdateSessionVisibilityRequest struct {
	SessionID       string `json:"sessionID" form:"sessionID" binding:"required"`
	VisibilityScope string `json:"visibilityScope" form:"visibilityScope" binding:"required"`
}

// PublishedSessionRequest reads one internally shared conversation.
type PublishedSessionRequest struct {
	SessionID string `json:"sessionID" form:"sessionID" binding:"required"`
}
