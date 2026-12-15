package response

import (
	"time"

	"github.com/google/uuid"
)

// AnnotationRecord is a manager-safe feedback row. It never contains the real prompt.
type AnnotationRecord struct {
	ID                uint       `json:"ID"`
	CreatedAt         time.Time  `json:"CreatedAt"`
	UpdatedAt         time.Time  `json:"UpdatedAt"`
	OrgID             uint       `json:"orgID"`
	UserID            uint       `json:"userID"`
	Nickname          string     `json:"nickname"`
	Username          string     `json:"username"`
	VersionID         uint       `json:"versionID"`
	VersionNo         int        `json:"versionNo"`
	SessionID         uuid.UUID  `json:"sessionID"`
	MessageID         uuid.UUID  `json:"messageID"`
	UserMessageID     *uuid.UUID `json:"userMessageID"`
	Quote             string     `json:"quote"`
	Note              string     `json:"note"`
	AssistantSnapshot string     `json:"assistantSnapshot"`
	UserSnapshot      string     `json:"userSnapshot"`
}

// VersionFeedbackRecord is peer-visible feedback. Conversation fields stay nil
// unless the conversation owner has explicitly shared it with agent members.
type VersionFeedbackRecord struct {
	ID                 uint       `json:"ID"`
	CreatedAt          time.Time  `json:"CreatedAt"`
	UserID             uint       `json:"userID"`
	Nickname           string     `json:"nickname"`
	Username           string     `json:"username"`
	ProfileID          uint       `json:"profileID"`
	VersionID          uint       `json:"versionID"`
	VersionNo          int        `json:"versionNo"`
	Note               string     `json:"note"`
	ConversationPublic bool       `json:"conversationPublic"`
	SessionID          *uuid.UUID `json:"sessionID,omitempty"`
	MessageID          *uuid.UUID `json:"messageID,omitempty"`
	Quote              *string    `json:"quote,omitempty"`
	AssistantSnapshot  *string    `json:"assistantSnapshot,omitempty"`
	UserSnapshot       *string    `json:"userSnapshot,omitempty"`
}

// ExportConversationMessage is a sanitized visible conversation message.
type ExportConversationMessage struct {
	SessionID uuid.UUID `json:"sessionID"`
	MessageID uuid.UUID `json:"messageID"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}
