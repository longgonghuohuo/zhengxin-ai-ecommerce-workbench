package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	knowledgeModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	mcpModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/datatypes"
)

// AgentVariable 开场变量定义：用户在新会话开场填写，提示词中用 {{key}} 引用。
type AgentVariable struct {
	Key       string   `json:"key"`                 // 变量名，提示词中 {{key}} 引用
	Label     string   `json:"label"`               // 显示名称（开场表单字段名）
	Type      string   `json:"type"`                // text | paragraph | select | number
	Required  bool     `json:"required"`            // 是否必填
	Options   []string `json:"options,omitempty"`   // select 类型的候选项
	Default   string   `json:"default,omitempty"`   // 默认值（未填写时用于渲染）
	MaxLength int      `json:"maxLength,omitempty"` // text/paragraph 最大长度(0=不限)
}

// Agent 助理 结构体
type Agent struct {
	ManagedProjectID *uint  `json:"managedProjectID" gorm:"index;comment:托管项目ID"`
	ManagedRole      string `json:"managedRole" gorm:"size:32;comment:托管项目角色"`
	ManagedBy        string `json:"managedBy,omitempty" gorm:"size:64;default:'';index;comment:托管业务插件标识"`
	RequiresVision   bool   `json:"requiresVision" gorm:"default:false;comment:托管智能体是否要求视觉模型"`
	global.GVA_MODEL
	UUID         uuid.UUID `json:"uuid" form:"uuid" gorm:"column:uuid;type:uuid;comment:助理UUID; unique; index;"`
	Name         *string   `json:"name" form:"name" gorm:"column:name;comment:助理名称;size:191;"`
	Description  *string   `json:"description" form:"description" gorm:"column:description;comment:助理描述(展示用简介);type:text;"`
	Avatar       *string   `json:"avatar" form:"avatar" gorm:"column:avatar;comment:;" binding:"required"` //头像
	SystemPrompt *string   `json:"systemPrompt" form:"systemPrompt" gorm:"column:system_prompt;comment:;type:text;"`
	Capability   *string   `json:"capability" form:"capability" gorm:"column:capability;comment:能力声明(擅长什么/何时派给我，多agent编排路由用);type:text;"`
	// OpeningRemark 开场白：新会话里由智能体先说的第一句话（仅展示、不入库、不进模型上下文）。
	// 用途是把「这个智能体能帮你做什么、需要你给什么」讲清楚，替代过去那种"进页面就自动替用户发一条消息"
	// 的做法——那种做法既抢了用户的话，也让开场内容只能写死在代码里、运营改不了。
	OpeningRemark *string `json:"openingRemark" form:"openingRemark" gorm:"column:opening_remark;comment:开场白(新会话首屏展示);type:text;"`
	// InputGuide 输入引导：选中该智能体后聊天输入框的 placeholder——告诉用户第一条消息该发什么、
	// 按什么格式（最好带一个具体示例）。仅前端展示、不进模型上下文；空则输入框回落通用占位文案。
	InputGuide      *string          `json:"inputGuide" form:"inputGuide" gorm:"column:input_guide;comment:输入引导(聊天输入框占位提示);type:text;"`
	CategoryID      *uint            `json:"categoryID" form:"categoryID" gorm:"column:category_id;index;comment:一级分类ID;"`
	DisplayOrder    int              `json:"displayOrder" form:"displayOrder" gorm:"column:display_order;index;default:0;comment:分类内前台排序;"`
	Featured        bool             `json:"featured" form:"featured" gorm:"column:featured;index;default:false;comment:是否推荐;"`
	ShowInWorkbench bool             `json:"showInWorkbench" form:"showInWorkbench" gorm:"column:show_in_workbench;index;default:true;comment:是否在对话工作台展示;"`
	Status          *int             `json:"status" form:"status" gorm:"column:status;comment:;"`                                                      //状态
	LlmID           *uint            `json:"llmID" form:"llmID" gorm:"column:llm_id;comment:;" binding:"required"`                                     //LLM ID
	ImageGenLLMID   *uint            `json:"imageGenLLMID" form:"imageGenLLMID" gorm:"column:image_gen_llm_id;comment:图像生成LLM ID;"`                    //图像生成LLM ID
	ContextConfig   datatypes.JSON   `json:"contextConfig" form:"contextConfig" gorm:"column:context_config;comment:;type:text;" swaggertype:"object"` //上下文配置
	ModelConfig     AgentModelConfig `json:"modelConfig,omitempty" form:"modelConfig" gorm:"-"`
	SkillNames      []string         `json:"skillNames" form:"skillNames" gorm:"column:skill_names;type:text;serializer:json;comment:启用的技能名列表;"`
	WorkflowIDs     []uint           `json:"workflowIDs" form:"workflowIDs" gorm:"column:workflow_ids;type:text;serializer:json;comment:绑定为工具的工作流ID列表;"`
	SubAgentUUIDs   []string         `json:"subAgentUUIDs" form:"subAgentUUIDs" gorm:"column:sub_agent_uuids;type:text;serializer:json;comment:子Agent UUID列表(多agent交接);"`
	Variables       []AgentVariable  `json:"variables" form:"variables" gorm:"column:variables;type:text;serializer:json;comment:开场变量定义(提示词{{key}}引用);"`
	UsageCount      *int             `json:"usageCount" form:"usageCount" gorm:"column:usage_count;comment:使用次数;default:0;"`
	EnableUI        *bool            `json:"enableUI" form:"enableUI" gorm:"column:enable_ui;default:false;comment:是否启用生成式UI(render_ui工具);"` //是否启用生成式UI
	EnableSandbox   *bool            `json:"enableSandbox" form:"enableSandbox" gorm:"column:enable_sandbox;default:false;comment:是否默认启用代码沙箱(code_interpreter/shell/file工具);"`
	EnableBrowser   *bool            `json:"enableBrowser" form:"enableBrowser" gorm:"column:enable_browser;default:false;comment:是否默认启用浏览器(browser_navigate/click/type等工具);"`
	OrgID           *uint            `json:"orgID" form:"orgID" gorm:"column:org_id;comment:组织ID;"`
	// 公开访问配置
	IsPublic        bool   `json:"isPublic" form:"isPublic" gorm:"column:is_public;default:false;comment:是否公开访问;"` // 是否公开访问（使用 UUID 作为分享码）
	VisibilityScope string `json:"visibilityScope" form:"visibilityScope" gorm:"column:visibility_scope;type:varchar(32);default:'organization';comment:可见范围;"`
	// 资源字段
	LLM         *mmModel.Model                  `json:"llm" form:"llm" gorm:"foreignKey:LlmID;"`
	ImageGenLLM *mmModel.Model                  `json:"imageGenLLM" form:"imageGenLLM" gorm:"foreignKey:ImageGenLLMID;"`                                                                              // 图像生成LLM关联
	KBs         *[]knowledgeModel.KnowledgeBase `json:"kbs" form:"kbs" gorm:"many2many:agent_knowledge;foreignKey:ID;joinForeignKey:AgentID;References:ID;joinReferences:KnowledgeID"`                // 多对多关系
	McpServers  *[]mcpModel.McpServer           `json:"mcpServers" form:"mcpServers" gorm:"many2many:agent_mcp_server;foreignKey:ID;joinForeignKey:AgentID;References:ID;joinReferences:McpServerID"` // 多对多关系
	Tags        *[]AgentTag                     `json:"tags" form:"tags" gorm:"many2many:agent_tag_relation;foreignKey:ID;joinForeignKey:AgentID;References:ID;joinReferences:TagID"`                 // 标签多对多关系
	Category    *AgentCategory                  `json:"category" form:"category" gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Org         *orgModel.Organizational        `json:"org" form:"org" gorm:"foreignKey:OrgID;"`
	CreatedBy   uint                            `json:"createdBy" gorm:"column:created_by;comment:创建者"`
	UpdatedBy   uint                            `json:"updatedBy" gorm:"column:updated_by;comment:更新者"`
	DeletedBy   uint                            `json:"deletedBy" gorm:"column:deleted_by;comment:删除者"`
}

// TableName 助理 Agent自定义表名 agents
func (Agent) TableName() string {
	return "agents"
}

// AgentKnowledge Agent和KnowledgeBase的多对多关系中间表
type AgentKnowledge struct {
	global.GVA_MODEL
	AgentID     uint `json:"agentID" gorm:"column:agent_id;comment:Agent ID;"`
	KnowledgeID uint `json:"knowledgeID" gorm:"column:knowledge_id;comment:Knowledge ID;"`
}

// TableName agent_knowledge
func (AgentKnowledge) TableName() string {
	return "agent_knowledge"
}

// AgentMcpServer Agent和McpServer的多对多关系中间表
type AgentMcpServer struct {
	global.GVA_MODEL
	AgentID     uint `json:"agentID" gorm:"column:agent_id;comment:Agent ID;"`
	McpServerID uint `json:"mcpServerID" gorm:"column:mcp_server_id;comment:McpServer ID;"`
}

// TableName agent_mcp_server
func (AgentMcpServer) TableName() string {
	return "agent_mcp_server"
}
