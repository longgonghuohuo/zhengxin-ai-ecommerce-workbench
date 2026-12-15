package request

// SetMemberPointsLimitRequest 设置成员积分上限
type SetMemberPointsLimitRequest struct {
	OrgNodeId   uint `json:"orgNodeId" binding:"required"` // 组织节点ID
	UserId      uint `json:"userId" binding:"required"`    // 成员用户ID
	PointsLimit int  `json:"pointsLimit"`                  // 个人消耗上限(0=不限，必须>=0)
}

// ResetMemberPointsUsedRequest 重置成员已用积分
type ResetMemberPointsUsedRequest struct {
	OrgNodeId uint `json:"orgNodeId" binding:"required"` // 组织节点ID
	UserId    uint `json:"userId" binding:"required"`    // 成员用户ID
}
