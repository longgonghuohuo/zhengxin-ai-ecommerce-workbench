package response

import (
	"time"

	"github.com/google/uuid"
)

// ProfileSummary never contains the real prompt content.
type ProfileSummary struct {
	ID                uint       `json:"ID"`
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	Avatar            string     `json:"avatar"`
	ManagedAgentUUID  uuid.UUID  `json:"managedAgentUUID"`
	SourceAgentUUID   uuid.UUID  `json:"sourceAgentUUID"`
	StableVersionID   *uint      `json:"stableVersionID"`
	GrayVersionID     *uint      `json:"grayVersionID"`
	ActivatedAt       time.Time  `json:"activatedAt"`
	DisabledAt        *time.Time `json:"disabledAt"`
	IsMaintainer      bool       `json:"isMaintainer"`
	CanManage         bool       `json:"canManage"`
	CanManageFeedback bool       `json:"canManageFeedback"`
	CreatedBy         uint       `json:"createdBy"`
}

// EntryContext is the minimum information required to open the dedicated
// conversation page. The managed agent UUID is omitted unless the current
// user is actually allowed to use it.
type EntryContext struct {
	Configured       bool       `json:"configured"`
	Authorized       bool       `json:"authorized"`
	ManagedAgentUUID *uuid.UUID `json:"managedAgentUUID,omitempty"`
	CanManage        bool       `json:"canManage"`
}

// SessionContext controls the employee message action without revealing the prompt.
type SessionContext struct {
	Enabled           bool      `json:"enabled"`
	ProfileID         uint      `json:"profileID"`
	ManagedAgentUUID  uuid.UUID `json:"managedAgentUUID"`
	SessionID         uuid.UUID `json:"sessionID"`
	VersionID         uint      `json:"versionID"`
	VersionNo         int       `json:"versionNo"`
	VisibilityScope   string    `json:"visibilityScope"`
	CanEditVisibility bool      `json:"canEditVisibility"`
	CanEditPrompt     bool      `json:"canEditPrompt"`
}

// MaintainerItem is safe for the management page.
type MaintainerItem struct {
	UserID   uint   `json:"userID"`
	Nickname string `json:"nickname"`
	Username string `json:"username"`
}
