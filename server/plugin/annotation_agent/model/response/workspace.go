package response

import (
	"time"

	"github.com/google/uuid"
)

// SourceAgentSummary is the only source-agent information exposed during
// creation. Prompt, model, knowledge, tool and runtime configuration stay on
// the server and are copied only after the create request is authorized.
type SourceAgentSummary struct {
	UUID        uuid.UUID `json:"uuid"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Avatar      string    `json:"avatar"`
}

// WorkspaceAgent is one safe first-level sidebar item.
type WorkspaceAgent struct {
	ProfileID         uint       `json:"profileID"`
	ManagedAgentUUID  uuid.UUID  `json:"managedAgentUUID"`
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	Avatar            string     `json:"avatar"`
	StableVersionID   *uint      `json:"stableVersionID"`
	StableVersionNo   int        `json:"stableVersionNo"`
	CreatedBy         uint       `json:"createdBy"`
	CreatorName       string     `json:"creatorName"`
	CanManage         bool       `json:"canManage"`
	CanManageFeedback bool       `json:"canManageFeedback"`
	PendingDeletion   bool       `json:"pendingDeletion"`
	DisabledAt        *time.Time `json:"disabledAt"`
}

// WorkspaceSession is one current-user conversation with immutable prompt-version metadata.
type WorkspaceSession struct {
	SessionID       uuid.UUID `json:"sessionID"`
	Title           string    `json:"title"`
	VersionID       uint      `json:"versionID"`
	VersionNo       int       `json:"versionNo"`
	VisibilityScope string    `json:"visibilityScope"`
	IsPinned        bool      `json:"isPinned"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// PublishedSession is a read-only enterprise-internal conversation.
type PublishedSession struct {
	SessionID uuid.UUID                   `json:"sessionID"`
	ProfileID uint                        `json:"profileID"`
	VersionID uint                        `json:"versionID"`
	VersionNo int                         `json:"versionNo"`
	Title     string                      `json:"title"`
	OwnerName string                      `json:"ownerName"`
	Messages  []ExportConversationMessage `json:"messages"`
}

// ProfileAccessSummary is the simple all/selected permission state.
type ProfileAccessSummary struct {
	ProfileID       uint   `json:"profileID"`
	OrgNodeID       uint   `json:"orgNodeID"`
	VisibilityScope string `json:"visibilityScope"`
	UserIDs         []uint `json:"userIDs"`
}
