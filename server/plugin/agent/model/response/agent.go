package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"

// GeneratePromptResponse 生成提示词响应
type GeneratePromptResponse struct {
	Prompt           string   `json:"prompt"`           // 生成的提示词
	Variables        []string `json:"variables"`        // 提取的变量
	OpeningStatement string   `json:"openingStatement"` // 开场白
	Error            string   `json:"error,omitempty"`  // 错误信息
}

// AgentTagGroup 按标签分组的 Agent 预览（每组返回前 N 个 + 该组总数，前端按需展开加载剩余）
type AgentTagGroup struct {
	Tag    *model.AgentTag `json:"tag"`    // 标签；nil 表示「未分类」分组
	Total  int64           `json:"total"`  // 该分组下 Agent 总数（用于展开/「查看全部」）
	Agents []model.Agent   `json:"agents"` // 预览列表（前 N 个）
}

// AgentCategoryGroup 按一级分类分组的预览；Category 为 nil 时表示“其他”。
// Skills 只在工作台货架里填充（Agent 中心的分组接口不下发技能）。
type AgentCategoryGroup struct {
	Category   *model.AgentCategory `json:"category"`
	Total      int64                `json:"total"`      // 该分类下对我可见的智能体总数
	Agents     []model.Agent        `json:"agents"`     // 智能体预览
	Skills     []model.AgentSkill   `json:"skills"`     // 技能预览（工作台货架专用）
	SkillTotal int64                `json:"skillTotal"` // 该分类下对我可见的技能总数
}

// AssignAgentCategoryResult 批量归类结果。
type AssignAgentCategoryResult struct {
	Updated int64 `json:"updated"`
}

type AgentSkillOption struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AgentOrgGrantItem 助理的一条组织分配（超管分配面板用）
type AgentOrgGrantItem struct {
	OrgID     uint   `json:"orgID"`
	OrgName   string `json:"orgName"`
	CreatedAt string `json:"createdAt"`
}

// AgentMemberGrantItem 助理在某组织节点的一条成员白名单（负责人成员可见性面板用）
type AgentMemberGrantItem struct {
	UserID   uint   `json:"userID"`
	NickName string `json:"nickName"`
	Username string `json:"username"`
}

// Workbench 工作台聚合：企业智能体（共享目录）+ 我的智能体 + 分类目录
// （工具入口由前端按菜单权限过滤，不出后端）
type Workbench struct {
	MyAgents         []model.Agent        `json:"myAgents"`         // 当前用户的私有智能体（按使用频次排序，不含通用助手）
	MySkills         []model.AgentSkill   `json:"mySkills"`         // 当前用户的个人技能（private + 已启用）
	Groups           []AgentCategoryGroup `json:"groups"`           // 企业智能体：组织可见 + 获配 + 平台公用 + 团队共享技能，按一级分类分组
	DefaultAgentUUID string               `json:"defaultAgentUUID"` // 通用助手 UUID（输入框直接对话的兜底）
}

// SharedSessionResponse 分享对话响应
type SharedSessionResponse struct {
	SessionID string               `json:"sessionID"` // 会话ID
	Title     string               `json:"title"`     // 会话标题
	Agent     SharedAgentInfo      `json:"agent"`     // Agent 信息
	Messages  []model.AgentMessage `json:"messages"`  // 消息列表
	CreatedAt string               `json:"createdAt"` // 创建时间
	SharedBy  string               `json:"sharedBy"`  // 分享者昵称（用于「Shared by xxx」）
}

// SharedAgentInfo 分享的 Agent 信息
type SharedAgentInfo struct {
	UUID   string `json:"uuid"`   // Agent UUID
	Name   string `json:"name"`   // Agent 名称
	Avatar string `json:"avatar"` // Agent 头像
}

// SessionExpert @专家：本会话当前可 @ 的专家(子agent)基本信息。
// 来源 = 主 agent 自带 SubAgentUUIDs ∪ 会话所属项目群成员。
type SessionExpert struct {
	UUID   string `json:"uuid"`   // 专家 Agent UUID（前端把它作为 @专家 时的 targetAgent 传入）
	Name   string `json:"name"`   // 专家名称
	Avatar string `json:"avatar"` // 专家头像
}
