package request

import commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

const (
	DeletionDecisionApprove = "approve"
	DeletionDecisionReject  = "reject"
)

// RequestProfileDeletionRequest submits a creator-owned deletion request.
type RequestProfileDeletionRequest struct {
	ProfileID uint   `json:"profileID" form:"profileID" binding:"required"`
	Reason    string `json:"reason" form:"reason" binding:"required"`
}

// DeletionRequestSearch lists deletion reviews visible to the caller.
type DeletionRequestSearch struct {
	commonRequest.PageInfo
	ProfileID *uint  `json:"profileID" form:"profileID"`
	Status    string `json:"status" form:"status"`
}

// ReviewProfileDeletionRequest approves or rejects one pending request.
type ReviewProfileDeletionRequest struct {
	RequestID  uint   `json:"requestID" form:"requestID" binding:"required"`
	Decision   string `json:"decision" form:"decision" binding:"required"`
	ReviewNote string `json:"reviewNote" form:"reviewNote"`
}
