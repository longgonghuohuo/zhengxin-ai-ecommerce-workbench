package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

// McpServer 服务配置 结构体
type McpServer struct {
	global.GVA_MODEL
	Name               *string        `json:"name" form:"name" gorm:"column:name;comment:服务器名称;" binding:"required"`                                 //名称
	Avatar             *string        `json:"avatar" form:"avatar" gorm:"column:avatar;comment:服务器头像;"`                                              //头像
	EndpointUrl        *string        `json:"endpointUrl" form:"endpointUrl" gorm:"column:endpoint_url;comment:服务访问地址;" binding:"required"`          //访问地址
	Description        *string        `json:"description" form:"description" gorm:"column:description;comment:描述信息;type:varchar(255);"`              //描述
	Status             int            `json:"status" form:"status" gorm:"column:status;comment:运维状态; default:1; 1正常 2异常" `                           //状态
	Type               *string        `json:"type" form:"type" gorm:"column:type;comment:服务功能类型;"`                                                   //类型
	ToolsList          datatypes.JSON `json:"toolsList" form:"toolsList" gorm:"column:tools_list;comment:服务支持的工具列表;type:text;" swaggertype:"object"` //工具列表
	ToolsListUpdatedAt *time.Time     `json:"toolsListUpdatedAt" form:"toolsListUpdatedAt" gorm:"column:tools_list_updated_at;comment:工具列表更新时间;"`    //更新时间
	LastCheckTime      *time.Time     `json:"lastCheckTime" form:"lastCheckTime" gorm:"column:last_check_time;comment:上次检查时间;"`                      //检查时间
	ConnectionType     ConnectionType `json:"connectionType" form:"connectionType" gorm:"type:varchar(20);default:'sse';comment:连接类型;"`              // 连接类型：http/sse/streamableHttp
	Headers            datatypes.JSON `json:"headers" form:"headers" gorm:"column:headers;comment:请求头信息;type:text;" swaggertype:"object"`            // 请求头信息
	OrgID              *uint          `json:"orgID" form:"orgID" gorm:"column:org_id;comment:组织ID;"`                                                 //组织ID
	UsageCount         int            `json:"usageCount" form:"usageCount" gorm:"column:usage_count;comment:使用次数;default:0"`                         //使用次数
	VisibilityScope    string         `json:"visibilityScope" form:"visibilityScope" gorm:"column:visibility_scope;type:varchar(32);default:'organization';comment:可见范围;"`
	RiskLevel          string         `json:"riskLevel" form:"riskLevel" gorm:"column:risk_level;type:varchar(32);default:'medium';comment:风险等级;"`
	CreatedBy          uint           `gorm:"column:created_by;comment:创建者"`
	UpdatedBy          uint           `gorm:"column:updated_by;comment:更新者"`
	DeletedBy          uint           `gorm:"column:deleted_by;comment:删除者"`
	// CanManage 当前请求者是否可管理(编辑/删除/查看详情)。详情可见性=管理权限，
	// 非管理者只下发「名片」字段，EndpointUrl/Headers/ToolsList 在 Service 层裁剪掉。
	CanManage bool `json:"canManage" gorm:"-"`
}

// TableName 服务配置 McpServer自定义表名 mcp_server
func (McpServer) TableName() string {
	return "mcp_server"
}

// ConnectionType 连接类型
type ConnectionType string

const (
	ConnectionTypeSSE            ConnectionType = "sse"            // Server-Sent Events
	ConnectionTypeStreamableHTTP ConnectionType = "streamableHttp" // 流式HTTP
)

func (c ConnectionType) String() string {
	return string(c)
}

func ParseConnectionType(connectionType string) (ConnectionType, error) {
	switch connectionType {
	case "sse":
		return ConnectionTypeSSE, nil
	case "streamableHttp":
		return ConnectionTypeStreamableHTTP, nil
	default:
		return ConnectionTypeSSE, nil // 默认使用 SSE
	}
}
