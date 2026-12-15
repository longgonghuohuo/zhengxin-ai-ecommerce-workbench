package request

import (
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
)

type CreateAgent struct {
	Name            string                       `json:"name" form:"name"`
	Description     string                       `json:"description" form:"description"` // 助理描述(展示用简介)，可空
	Avatar          string                       `json:"avatar" form:"avatar"`
	LLMID           uint                         `json:"llmID" form:"llmID"`
	ImageGenLLMID   *uint                        `json:"imageGenLLMID" form:"imageGenLLMID"` // 图像生成LLM ID，可选
	McpServerIDs    []uint                       `json:"mcpServerIDs" form:"mcpServerIDs"`
	KbIDs           []uint                       `json:"kbIDs" form:"kbIDs"`
	TagIDs          []uint                       `json:"tagIDs" form:"tagIDs"` // 标签ID列表
	SkillNames      []string                     `json:"skillNames" form:"skillNames"`
	WorkflowIDs     []uint                       `json:"workflowIDs" form:"workflowIDs"`     // 绑定为工具的工作流ID列表
	SubAgentUUIDs   []string                     `json:"subAgentUUIDs" form:"subAgentUUIDs"` // 子Agent UUID列表(多agent交接)
	Variables       []agentModel.AgentVariable   `json:"variables" form:"variables"`         // 开场变量定义(提示词{{key}}引用)
	ContextConfig   string                       `json:"contextConfig" form:"contextConfig"`
	ModelConfig     *agentModel.AgentModelConfig `json:"modelConfig" form:"modelConfig"`
	SystemPrompt    string                       `json:"systemPrompt" form:"systemPrompt"`
	Capability      string                       `json:"capability" form:"capability"` // 能力声明(擅长什么/何时派给我)，多agent编排路由用，可空
	OpeningRemark   string                       `json:"openingRemark" form:"openingRemark"`
	InputGuide      string                       `json:"inputGuide" form:"inputGuide"` // 输入引导(聊天输入框占位提示)，可空
	CategoryID      *uint                        `json:"categoryID" form:"categoryID"`
	DisplayOrder    int                          `json:"displayOrder" form:"displayOrder"`
	Featured        *bool                        `json:"featured" form:"featured"`
	ShowInWorkbench *bool                        `json:"showInWorkbench" form:"showInWorkbench"`
	Status          *int                         `json:"status" form:"status"`
	IsPublic        *bool                        `json:"isPublic" form:"isPublic"`
	VisibilityScope string                       `json:"visibilityScope" form:"visibilityScope"`
	EnableUI        *bool                        `json:"enableUI" form:"enableUI"`           // 是否启用生成式UI(render_ui工具)，nil 时按默认(关闭)
	EnableSandbox   *bool                        `json:"enableSandbox" form:"enableSandbox"` // 是否默认启用代码沙箱，nil 时按默认(关闭)
	EnableBrowser   *bool                        `json:"enableBrowser" form:"enableBrowser"` // 是否默认启用浏览器，nil 时按默认(关闭)
}

type AgentSearch struct {
	Name              string     `json:"name" form:"name"`
	StartCreatedAt    *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt      *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	TagID             *uint      `json:"tagID" form:"tagID"`       // 按标签过滤（展开某分类、加载该分类全部时用）
	TagIDs            []uint     `json:"-" form:"-"`               // 多标签 AND 过滤，由 API 解析逗号分隔参数
	Untagged          bool       `json:"untagged" form:"untagged"` // 仅未分类（无任何标签）的 Agent
	CategoryID        *uint      `json:"categoryID" form:"categoryID"`
	Uncategorized     bool       `json:"uncategorized" form:"uncategorized"`
	WorkbenchOnly     bool       `json:"-" form:"-"`
	SharedCatalogOnly bool       `json:"-" form:"-"`                           // 仅非私有智能体；继续叠加当前用户的可见性过滤
	PlatformOnly      bool       `json:"-" form:"-"`                           // 仅平台公用（工作台「公共智能体」目录）
	OrgSharedOnly     bool       `json:"-" form:"-"`                           // 排除平台公用（配合 SharedCatalogOnly=组织可见+获配，工作台「企业智能体」）
	ExcludeMine       bool       `json:"excludeMine" form:"excludeMine"`       // 排除自建与通用助手（「分配给我的」视图用）
	ExcludeDefault    bool       `json:"excludeDefault" form:"excludeDefault"` // 仅排除通用助手兜底（工作台分类网格用）
	request.PageInfo
}

// SetAgentOrgGrants 全量设置某助理的组织分配（集合语义：传入即全部获配组织，缺席即撤销）
type SetAgentOrgGrants struct {
	AgentUUID string `json:"agentUuid" form:"agentUuid" binding:"required"`
	OrgIDs    []uint `json:"orgIDs" form:"orgIDs"`
}

// SetAgentMemberGrants 全量设置某助理在某组织节点的成员白名单（空列表=清除白名单，恢复节点全员可见）
type SetAgentMemberGrants struct {
	AgentUUID string `json:"agentUuid" form:"agentUuid" binding:"required"`
	OrgNodeID uint   `json:"orgNodeID" form:"orgNodeID" binding:"required"`
	UserIDs   []uint `json:"userIDs" form:"userIDs"`
}

type UpdateAgent struct {
	UUID            string                       `json:"uuid" form:"uuid"`
	Name            *string                      `json:"name" form:"name"`                   // 使用指针，nil 表示不更新
	Description     *string                      `json:"description" form:"description"`     // 助理描述，使用指针，nil 表示不更新
	Avatar          *string                      `json:"avatar" form:"avatar"`               // 使用指针，nil 表示不更新
	LLMID           *uint                        `json:"llmID" form:"llmID"`                 // 使用指针，nil 表示不更新
	ImageGenLLMID   *uint                        `json:"imageGenLLMID" form:"imageGenLLMID"` // 图像生成LLM ID，可选
	ContextConfig   *string                      `json:"contextConfig" form:"contextConfig"` // 使用指针，nil 表示不更新
	ModelConfig     *agentModel.AgentModelConfig `json:"modelConfig" form:"modelConfig"`
	SystemPrompt    *string                      `json:"systemPrompt" form:"systemPrompt"` // 使用指针，nil 表示不更新
	Capability      *string                      `json:"capability" form:"capability"`     // 能力声明，使用指针，nil 表示不更新
	OpeningRemark   *string                      `json:"openingRemark" form:"openingRemark"`
	InputGuide      *string                      `json:"inputGuide" form:"inputGuide"` // 输入引导，使用指针，nil 表示不更新
	CategoryID      *uint                        `json:"categoryID" form:"categoryID"` // 0 表示清空分类，nil 表示不更新
	DisplayOrder    *int                         `json:"displayOrder" form:"displayOrder"`
	Featured        *bool                        `json:"featured" form:"featured"`
	ShowInWorkbench *bool                        `json:"showInWorkbench" form:"showInWorkbench"`
	Status          *int                         `json:"status" form:"status"`     // 状态，nil 表示不更新
	IsPublic        *bool                        `json:"isPublic" form:"isPublic"` // 是否公开，nil 表示不更新
	VisibilityScope *string                      `json:"visibilityScope" form:"visibilityScope"`
	EnableUI        *bool                        `json:"enableUI" form:"enableUI"`           // 是否启用生成式UI(render_ui工具)，nil 表示不更新
	EnableSandbox   *bool                        `json:"enableSandbox" form:"enableSandbox"` // 是否默认启用代码沙箱，nil 表示不更新
	EnableBrowser   *bool                        `json:"enableBrowser" form:"enableBrowser"` // 是否默认启用浏览器，nil 表示不更新

	McpServerIDs  *[]uint                     `json:"mcpServerIDs" form:"mcpServerIDs"`   // 使用指针，nil 表示不更新
	KbIDs         *[]uint                     `json:"kbIDs" form:"kbIDs"`                 // 使用指针，nil 表示不更新
	TagIDs        *[]uint                     `json:"tagIDs" form:"tagIDs"`               // 使用指针，nil 表示不更新
	SkillNames    *[]string                   `json:"skillNames" form:"skillNames"`       // 使用指针，nil 表示不更新
	WorkflowIDs   *[]uint                     `json:"workflowIDs" form:"workflowIDs"`     // 绑定为工具的工作流ID列表，nil 不更新、空数组清空
	SubAgentUUIDs *[]string                   `json:"subAgentUUIDs" form:"subAgentUUIDs"` // 子Agent UUID列表，nil 表示不更新；空数组表示清空
	Variables     *[]agentModel.AgentVariable `json:"variables" form:"variables"`         // 开场变量定义，nil 表示不更新；空数组表示清空
}

type CopyAgentRequest struct {
	UUID string `json:"uuid" form:"uuid"`
}

type ChatRequest struct {
	SessionID     string                   `json:"sessionID" form:"sessionID"`
	Content       []schema.ChatMessagePart `json:"content" form:"content" swaggertype:"array,object"` // 消息内容数组，支持文本、图片等多种媒体类型
	AgentUUID     string                   `json:"agentUUID" form:"agentUUID"`
	ReasoningMode string                   `json:"reasoningMode" form:"reasoningMode"`
	IsDebug       bool                     `json:"isDebug" form:"isDebug"`         // 是否为调试会话
	TargetAgent   string                   `json:"targetAgent" form:"targetAgent"` // @专家：本轮强制由该专家(子agent)回答；可传 agent 名或 uuid，可空(空=不指定，行为不变)
	// LLMID 模型 override：用户在输入框切换了模型时传入(>0)，覆盖 agent/组长 的默认模型；空或 0 = 用默认。
	LLMID *uint `json:"llmID" form:"llmID"`
	// Variables 开场变量值(key→填写值)：新会话首条消息携带，持久化到会话后每轮渲染提示词 {{key}}；空 = 沿用会话已存值。
	Variables map[string]string `json:"variables" form:"variables"`
	// CreationMode 创作模式：空/"agent"=默认编排；"image"=图片模式(引导模型本轮直接调 image_generator 出图)。
	CreationMode string `json:"creationMode" form:"creationMode"`
	// SessionSkillNames 会话级临时启用的技能名(输入框「+」菜单勾选)：叠加到 agent 配置之上，仅本轮/本会话生效。
	SessionSkillNames []string `json:"sessionSkillNames" form:"sessionSkillNames"`
	// SessionMcpIDs 会话级临时启用的连接器(MCP)ID：叠加到 agent 配置之上。
	SessionMcpIDs []uint `json:"sessionMcpIDs" form:"sessionMcpIDs"`
	// WebSearch 联网搜索(知乎 global_search)开关：nil = 默认开启；false = 本轮关闭，不挂 web_search 工具。
	WebSearch *bool `json:"webSearch" form:"webSearch"`
	// Sandbox 代码沙箱开关：nil = 跟随 agent 默认(EnableSandbox)；true/false = 本会话显式开/关。
	Sandbox *bool `json:"sandbox" form:"sandbox"`
	// Browser 浏览器开关：nil = 跟随 agent 默认(EnableBrowser)；true/false = 本会话显式开/关。
	Browser *bool `json:"browser" form:"browser"`
}

type GetUUID struct {
	UUID string `json:"uuid" form:"uuid"`
}

// GenerateCapabilityRequest 由系统提示词生成能力声明请求
type GenerateCapabilityRequest struct {
	SystemPrompt string `json:"systemPrompt" binding:"required"`
}

// GenerateInputGuideRequest 由系统提示词生成输入引导请求。
// Name/Description 可选，带上能让引导更贴合智能体的人设与用途。
type GenerateInputGuideRequest struct {
	SystemPrompt string `json:"systemPrompt" binding:"required"`
	Name         string `json:"name"`
	Description  string `json:"description"`
}

// GeneratePromptRequest 生成提示词请求
type GeneratePromptRequest struct {
	Instruction   string `json:"instruction" form:"instruction" binding:"required"` // 任务描述指令
	IdealOutput   string `json:"idealOutput" form:"idealOutput"`                    // 理想输出示例（可选）
	CurrentPrompt string `json:"currentPrompt" form:"currentPrompt"`                // 当前提示词（用于修改场景）
	ModelId       uint   `json:"modelId" form:"modelId" binding:"required"`         // 使用的LLM模型ID
}

// ========== 公开访问 API 请求模型 ==========

// PublicAgentInfoRequest 获取公开Agent信息请求
type PublicAgentInfoRequest struct {
	ShareCode string `json:"shareCode" form:"shareCode" binding:"required"` // 分享码（Agent UUID）
}

// PublicCreateSessionRequest 匿名用户创建会话请求
type PublicCreateSessionRequest struct {
	ShareCode string `json:"shareCode" form:"shareCode" binding:"required"` // 分享码（对外发布 token 或旧版 Agent UUID）
	EndUserID string `json:"endUserID" form:"endUserID" binding:"required"` // 匿名用户ID（前端生成的UUID，存储在localStorage）
	Password  string `json:"password" form:"password"`                      // 访问口令（口令型分享必填）
}

// PublicChatRequest 公开聊天请求
type PublicChatRequest struct {
	SessionID     string                   `json:"sessionID" form:"sessionID" binding:"required"`     // 会话ID
	Content       []schema.ChatMessagePart `json:"content" form:"content" swaggertype:"array,object"` // 消息内容
	EndUserID     string                   `json:"endUserID" form:"endUserID" binding:"required"`     // 匿名用户ID
	ReasoningMode string                   `json:"reasoningMode" form:"reasoningMode"`
	// Variables 开场变量值：同内部聊天，新会话首条消息携带并持久化到会话。
	Variables map[string]string `json:"variables" form:"variables"`
}

// PublicGetSessionsRequest 获取匿名用户会话列表请求
type PublicGetSessionsRequest struct {
	ShareCode string `json:"shareCode" form:"shareCode" binding:"required"` // 分享码（Agent UUID）
	EndUserID string `json:"endUserID" form:"endUserID" binding:"required"` // 匿名用户ID
}

// PublicGetMessagesRequest 获取会话消息历史请求
type PublicGetMessagesRequest struct {
	SessionID string `json:"sessionID" form:"sessionID" binding:"required"` // 会话ID
	EndUserID string `json:"endUserID" form:"endUserID" binding:"required"` // 匿名用户ID
}

// GetSharedSessionRequest 获取分享的会话详情请求（公开访问，不需要登录）
type GetSharedSessionRequest struct {
	Token string `json:"token" form:"token" binding:"required"` // 分享令牌
}
