package response

// MemberPointsItem 成员积分配额视图（成员 + 上限/已用/剩余）
type MemberPointsItem struct {
	UserId          uint   `json:"userId"`          // 成员用户ID
	UserName        string `json:"userName"`        // 登录名
	NickName        string `json:"nickName"`        // 昵称
	AuthorityName   string `json:"authorityName"`   // 角色名
	PointsLimit     int    `json:"pointsLimit"`     // 个人消耗上限(0=不限)
	PointsUsed      int    `json:"pointsUsed"`      // 已消耗
	PointsRemaining int    `json:"pointsRemaining"` // 剩余可用(上限-已用)；不限时为 -1
	Limited         bool   `json:"limited"`         // 是否设置了上限
}
