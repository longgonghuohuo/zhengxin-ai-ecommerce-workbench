package response

// MeetingAgentInfo 会议助理智能体的展示信息（前端用于「优化提示词」入口跳转智能体中心）。
type MeetingAgentInfo struct {
	ID     uint   `json:"id"`     // 智能体主键ID
	UUID   string `json:"uuid"`   // 智能体UUID（固定种子UUID）
	Name   string `json:"name"`   // 名称
	Avatar string `json:"avatar"` // 头像
}
