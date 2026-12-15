package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AigSubject 主体库：生成的「原料/参照物」(产品/人物/IP形象等必须 1:1 忠实还原的对象)。
// 与作品库(成品)分开存；组织级隔离，供本插件生成页与 agent 会话 @主体 共用。
type AigSubject struct {
	global.GVA_MODEL
	Name     string `json:"name" gorm:"column:name;comment:主体名称;not null"`
	CoverURL string `json:"coverUrl" gorm:"column:cover_url;comment:白底/正面主图URL"`
	// Images 多角度参照图URL列表(JSON,含主图)；对外通过 ImageList 暴露
	Images    string   `json:"-" gorm:"column:images;type:text;comment:参照图URL列表(JSON)"`
	ImageList []string `json:"imageList" gorm:"-"`
	Notes     string   `json:"notes" gorm:"column:notes;type:text;comment:还原要求/规格(生成时拼进提示词)"`
	GenPrompt string   `json:"genPrompt" gorm:"column:gen_prompt;type:text;comment:默认生成提示词"`
	// UsageCount 被引用生成次数(会话@主体/生成页垫图均累计,best-effort)
	UsageCount int `json:"usageCount" gorm:"column:usage_count;comment:被引用生成次数;default:0"`
	// Status 1=启用 2=归档(归档后@浮层与生成入口不再出现,列表可筛)
	Status    int   `json:"status" gorm:"column:status;comment:状态(1启用2归档);default:1;index"`
	OrgID     *uint `json:"orgId" gorm:"column:org_id;comment:组织ID(组织级隔离);index"`
	CreatedBy *uint `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`
}

func (AigSubject) TableName() string {
	return "aig_subjects"
}

// 主体状态常量
const (
	SubjectStatusActive   = 1
	SubjectStatusArchived = 2
)
