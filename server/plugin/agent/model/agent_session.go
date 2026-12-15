package model

import (
	"time"

	"database/sql/driver"
	"encoding/json"
	"errors"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// AgentSession 会话 结构体
type AgentSession struct {
	ProjectChatMode string         `json:"projectChatMode" gorm:"size:16;default:leader;comment:项目会话模式leader或member"`
	SessionID       *uuid.UUID     `json:"sessionID" form:"sessionID" gorm:"primarykey;type:uuid;column:session_id;comment:会话ID;"` //会话ID作为主键
	CreatedAt       time.Time      // 创建时间
	UpdatedAt       time.Time      // 更新时间
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`                                                                                                      // 删除时间
	AgentUUID       *uuid.UUID     `json:"agentUUID" form:"agentUUID" gorm:"column:agent_uuid;type:uuid;comment:ForeignKey to agents.uuid;" binding:"required"` //助理ID
	Title           *string        `json:"title" form:"title" gorm:"column:title;comment:会话标题;"`                                                                //会话标题
	CreatedBy       *uint          `json:"createdBy" form:"createdBy" gorm:"column:created_by;comment:创建者;"`                                                    //创建者（登录用户，匿名用户为nil）
	TenantID        *uint          `json:"tenantID" form:"tenantID" gorm:"column:tenant_id;index;comment:企业租户ID;"`                                              // 企业安全边界
	OrgID           *uint          `json:"orgID" form:"orgID" gorm:"column:org_id;index;comment:创建时组织节点ID;"`                                                    // 企业内部组织节点
	IsDebug         bool           `json:"isDebug" form:"isDebug" gorm:"column:is_debug;default:false;comment:是否为调试会话;"`                                        //是否为调试会话
	IsPinned        bool           `json:"isPinned" form:"isPinned" gorm:"column:is_pinned;default:false;comment:是否固定;"`                                        //是否固定
	// HasUnread 后台长任务（仿写生成、拆解等）在用户【不在这个会话里】时跑完了 → 侧栏点亮小圆点。
	// 这类任务动辄两三分钟，用户多半会切走干别的；跑完没有任何提示的话，他要么干等、要么忘了回来看。
	// 打开该会话即清零（见 MarkSessionRead）。
	HasUnread bool `json:"hasUnread" form:"hasUnread" gorm:"column:has_unread;default:false;comment:有未读的后台任务结果;"`
	// 匿名用户支持
	EndUserID   *string `json:"endUserID" form:"endUserID" gorm:"column:end_user_id;index;comment:匿名用户ID;"`              // 匿名用户标识（localStorage 中的 UUID）
	IsAnonymous bool    `json:"isAnonymous" form:"isAnonymous" gorm:"column:is_anonymous;default:false;comment:是否匿名会话;"` // 是否匿名会话
	ProjectID   *uint   `json:"projectID" form:"projectID" gorm:"column:project_id;index;comment:项目ID;"`                 // 归属项目ID（可选）
	ShareID     *uint   `json:"shareID" form:"shareID" gorm:"column:share_id;index;comment:来源对外发布凭证ID(匿名会话);"`           // 匿名会话来自哪个对外发布链接（用于用量归属/审计）
	LLMID       *uint   `json:"llmID" form:"llmID" gorm:"column:llm_id;comment:本会话选用的模型(override，空=用agent/组长默认);"`       // 用户在该会话切换并保存的模型
	// 会话级工具偏好(输入框「+」菜单勾选)：叠加在 agent 配置之上，仅本会话生效(类 Claude 的会话级 Skills/Connectors)。
	SessionSkillNames []string `json:"sessionSkillNames" form:"sessionSkillNames" gorm:"column:session_skill_names;type:text;serializer:json;comment:本会话临时启用的技能名(叠加agent配置);"`
	SessionMcpIDs     []uint   `json:"sessionMcpIDs" form:"sessionMcpIDs" gorm:"column:session_mcp_ids;type:text;serializer:json;comment:本会话临时启用的连接器(MCP)ID(叠加agent配置);"`
	// WebSearchEnabled 联网搜索(知乎 global_search)开关：nil = 默认开启；false = 本会话关闭。
	WebSearchEnabled *bool `json:"webSearchEnabled" form:"webSearchEnabled" gorm:"column:web_search_enabled;comment:本会话联网搜索开关(空=默认开);"`
	// Variables 开场变量值(key→用户填写值)：新会话开场填写一次，之后每轮渲染进提示词 {{key}}。
	Variables datatypes.JSONMap `json:"variables" form:"variables" gorm:"column:variables;type:jsonb;comment:开场变量值(渲染提示词{{key}});" swaggertype:"object"`
	// 对话压缩(历史超 token 预算时)：把最旧的若干条消息蒸馏成「前情提要」缓存在此，避免每轮重算。
	SummaryText     *string `json:"summaryText" form:"summaryText" gorm:"column:summary_text;type:text;comment:历史压缩摘要(前情提要)缓存;"`
	SummaryMsgCount int     `json:"summaryMsgCount" form:"summaryMsgCount" gorm:"column:summary_msg_count;default:0;comment:摘要已覆盖的最旧消息条数;"`
	// MemoryExtractedAt 用户全局记忆的规整标记：对话闲置(>1小时)后后台把整段对话蒸馏进用户记忆并盖此时间戳；
	// 之后又有新消息(updated_at 更新)会再次成为待规整候选。
	MemoryExtractedAt *time.Time     `json:"-" gorm:"column:memory_extracted_at;comment:用户记忆已规整至该时刻;"`
	Message           []AgentMessage `json:"message" form:"message" gorm:"foreignKey:SessionID;references:SessionID" swaggertype:"array,object"`
}

// TableName 会话 AgentSession自定义表名 agent_sessions
func (AgentSession) TableName() string {
	return "agent_sessions"
}

type AgentSessionShare struct {
	global.GVA_MODEL
	SessionID    uuid.UUID  `json:"sessionID" form:"sessionID" gorm:"column:session_id;type:uuid;index;comment:会话ID;"`
	Token        string     `json:"token" form:"token" gorm:"column:token;type:varchar(64);uniqueIndex;comment:分享令牌;"`
	CreatedBy    uint       `json:"createdBy" form:"createdBy" gorm:"column:created_by;comment:创建者;"`
	TenantID     *uint      `json:"tenantID" form:"tenantID" gorm:"column:tenant_id;index;comment:企业租户ID;"`
	ShareType    string     `json:"shareType" form:"shareType" gorm:"column:share_type;type:varchar(32);default:'live';comment:分享类型;"`
	ExpiresAt    *time.Time `json:"expiresAt" form:"expiresAt" gorm:"column:expires_at;comment:过期时间;"`
	RevokedAt    *time.Time `json:"revokedAt" form:"revokedAt" gorm:"column:revoked_at;comment:撤销时间;"`
	LastViewedAt *time.Time `json:"lastViewedAt" form:"lastViewedAt" gorm:"column:last_viewed_at;comment:最后查看时间;"`
	ViewCount    int64      `json:"viewCount" form:"viewCount" gorm:"column:view_count;default:0;comment:查看次数;"`
}

func (AgentSessionShare) TableName() string {
	return "agent_session_share"
}

// ChatMessageParts 用于数据库jsonb序列化
type ChatMessageParts []schema.ChatMessagePart

// 实现 driver.Valuer 接口（写入数据库时调用）
func (c ChatMessageParts) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// 实现 sql.Scanner 接口（从数据库读取时调用）
func (c *ChatMessageParts) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		str, ok := value.(string)
		if !ok {
			return errors.New("type assertion to []byte or string failed")
		}
		bytes = []byte(str)
	}
	return json.Unmarshal(bytes, c)
}

// ToolCalls 用于数据库jsonb序列化
type ToolCalls []schema.ToolCall

// 创建一个自定义的ToolCall结构体，与chat.go中的结构匹配
type CustomToolCall struct {
	ID        string                 `json:"id,omitempty"`        // 工具调用ID
	Type      string                 `json:"type,omitempty"`      // 工具类型
	Name      string                 `json:"name,omitempty"`      // 工具名称
	Arguments string                 `json:"arguments,omitempty"` // 工具参数
	Output    string                 `json:"output,omitempty"`    // 工具输出
	Function  map[string]interface{} `json:"function,omitempty"`  // 保持兼容
}

// 实现 driver.Valuer 接口（写入数据库时调用）
func (c ToolCalls) Value() (driver.Value, error) {
	jsonData, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	return jsonData, nil
}

// 实现 sql.Scanner 接口（从数据库读取时调用）
func (c *ToolCalls) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		str, ok := value.(string)
		if !ok {
			return errors.New("type assertion to []byte or string failed")
		}
		bytes = []byte(str)
	}

	// 首先尝试解析为自定义格式
	var customToolCalls []CustomToolCall
	if err := json.Unmarshal(bytes, &customToolCalls); err != nil {
		return err
	}

	// 转换为schema.ToolCall
	result := make([]schema.ToolCall, len(customToolCalls))
	for i, ctc := range customToolCalls {
		// 创建基本的工具调用
		toolCall := schema.ToolCall{
			ID:   ctc.ID,
			Type: ctc.Type,
		}

		// 创建function字段
		functionCall := schema.FunctionCall{}

		// 从自定义结构中提取信息
		if ctc.Name != "" {
			functionCall.Name = ctc.Name
		}
		if ctc.Arguments != "" {
			functionCall.Arguments = ctc.Arguments
		}

		// 设置function字段
		toolCall.Function = functionCall

		// 保存到结果中
		result[i] = toolCall
	}

	// 将结果赋值给c
	*c = ToolCalls(result)

	return nil
}

// AgentMessage 消息 结构体
type AgentMessage struct {
	MessageID        uuid.UUID         `json:"messageID" form:"messageID" gorm:"primarykey;type:uuid;column:message_id;comment:消息ID;"` //消息ID作为主键
	CreatedAt        time.Time         // 创建时间
	UpdatedAt        time.Time         // 更新时间
	DeletedAt        gorm.DeletedAt    `gorm:"index" json:"-"`                                                                                          // 删除时间
	SessionID        *uuid.UUID        `json:"sessionID" form:"sessionID" gorm:"column:session_id;type:uuid;comment:会话ID;" binding:"required"`          //会话ID
	Role             schema.RoleType   `json:"role" form:"role" gorm:"column:role;comment:对话角色;" binding:"required" swaggertype:"string"`               //角色
	AgentName        *string           `json:"agentName" form:"agentName" gorm:"column:agent_name;comment:产生该消息的agent名(多agent);"`                       // 多agent：产生该消息的发言agent名(单agent为空)
	Content          *ChatMessageParts `json:"content" form:"content" gorm:"column:content;comment:内容;type:jsonb;" swaggertype:"array,object"`          // 明确使用 jsonb
	ReasoningContent *string           `json:"reasoningContent" form:"reasoningContent" gorm:"column:reasoning_content;comment:推理内容;type:text;"`        // DeepSeek推理内容
	ToolCalls        *ToolCalls        `json:"toolCalls" form:"toolCalls" gorm:"column:tool_calls;comment:工具调用;type:jsonb;" swaggertype:"array,object"` //工具调用
	// Steps 有序执行步骤(推理/工具按发生顺序)，供前端渲染「执行时间线」；历史也能完美穿插。
	// 元素：{type:"reasoning",text} | {type:"tool",name,arguments,output}
	Steps       datatypes.JSON `json:"steps" form:"steps" gorm:"column:steps;comment:有序执行步骤(推理/工具);type:jsonb;" swaggertype:"array,object"`
	TokenCount  *int           `json:"tokenCount" form:"tokenCount" gorm:"column:token_count;comment:令牌数;"`     //令牌数
	ProcessTime *float64       `json:"processTime" form:"processTime" gorm:"column:process_time;comment:处理时间;"` //处理时间
}

// TableName 消息 AgentMessage自定义表名 agent_message
func (AgentMessage) TableName() string {
	return "agent_message"
}
