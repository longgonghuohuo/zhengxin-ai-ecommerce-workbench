package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AgentArtifactAnnotation artifact 上的「个人批注」——用户选中文案中的一段，附一条意见留档。
//
// 通用能力(作用于任意 agent_artifact)：是否在 UI 暴露由调用方按能力开关决定。
// 锚点策略：存 Quote(选中原文) + AnchorVersion(建立时的版本)；展示时前端在【当前版本内容】里
// 按 Quote 定位高亮，定位不到则标为「已失效」灰显(内容被大改后原文消失)。不存字符偏移(版本一变即失准)。
type AgentArtifactAnnotation struct {
	ID        uuid.UUID      `json:"id" gorm:"primarykey;type:uuid;column:id;"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	// ArtifactID 业务标识(与 AgentArtifact.ArtifactID 对应，跨版本共享)。
	ArtifactID uuid.UUID  `json:"artifactID" gorm:"type:uuid;column:artifact_id;index;comment:所属artifact业务标识;"`
	SessionID  *uuid.UUID `json:"sessionID" gorm:"type:uuid;column:session_id;index;comment:所属会话(鉴权用);"`
	// AnchorVersion 建立批注时 artifact 的版本号(供前端判断是否跨版本、是否需要重定位)。
	AnchorVersion int    `json:"anchorVersion" gorm:"column:anchor_version;comment:建立时的版本号;"`
	Quote         string `json:"quote" gorm:"column:quote;type:text;comment:选中的原文(重定位锚);"`
	Note          string `json:"note" gorm:"column:note;type:text;comment:批注内容;"`
	// Status open=待处理 / resolved=已解决。
	Status    string `json:"status" gorm:"column:status;type:varchar(16);default:open;comment:状态 open/resolved;"`
	CreatedBy *uint  `json:"createdBy" gorm:"column:created_by;comment:创建者;"`
}

// TableName 自定义表名 agent_artifact_annotations
func (AgentArtifactAnnotation) TableName() string {
	return "agent_artifact_annotations"
}
