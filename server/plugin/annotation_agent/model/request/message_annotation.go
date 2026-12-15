package request

import (
	"time"

	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

// CreateMessageAnnotationRequest adds one voluntary note to an assistant message.
type CreateMessageAnnotationRequest struct {
	SessionID string `json:"sessionID" form:"sessionID" binding:"required"`
	MessageID string `json:"messageID" form:"messageID" binding:"required"`
	Quote     string `json:"quote" form:"quote"`
	Note      string `json:"note" form:"note" binding:"required"`
}

// UpdateMessageAnnotationRequest edits only the current employee's note.
type UpdateMessageAnnotationRequest struct {
	ID    uint   `json:"id" form:"id" binding:"required"`
	Quote string `json:"quote" form:"quote"`
	Note  string `json:"note" form:"note" binding:"required"`
}

// DeleteMessageAnnotationRequest deletes only the current employee's note.
type DeleteMessageAnnotationRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

// OwnAnnotationSearch lists one employee's notes for a message or session.
type OwnAnnotationSearch struct {
	SessionID string `json:"sessionID" form:"sessionID"`
	MessageID string `json:"messageID" form:"messageID"`
}

// AdminAnnotationSearch filters submitted feedback within the caller's organization scope.
type AdminAnnotationSearch struct {
	commonRequest.PageInfo
	ProfileID      uint       `json:"profileID" form:"profileID" binding:"required"`
	VersionID      *uint      `json:"versionID" form:"versionID"`
	UserID         *uint      `json:"userID" form:"userID"`
	OrgID          *uint      `json:"orgID" form:"orgID"`
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
}

// VersionFeedbackSearch lists employee feedback shared within one prompt version.
type VersionFeedbackSearch struct {
	commonRequest.PageInfo
	ProfileID uint `json:"profileID" form:"profileID" binding:"required"`
	VersionID uint `json:"versionID" form:"versionID" binding:"required"`
}

const (
	ExportFormatExcel = "excel"
	ExportFormatJSON  = "json"
	ExportScopeTurn   = "turn"
	ExportScopeFull   = "full"
)

// ExportAnnotationsRequest exports filtered feedback without prompt or internal model data.
type ExportAnnotationsRequest struct {
	AdminAnnotationSearch
	Format string `json:"format" form:"format" binding:"required"`
	Scope  string `json:"scope" form:"scope" binding:"required"`
}
