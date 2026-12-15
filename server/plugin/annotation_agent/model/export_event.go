package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

// ExportEvent is a content-free audit record for one completed feedback export.
type ExportEvent struct {
	global.GVA_MODEL
	TenantID        uint           `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	ProfileID       uint           `json:"profileID" gorm:"column:profile_id;index;not null;comment:批注式智能体配置ID"`
	OperatorID      uint           `json:"operatorID" gorm:"column:operator_id;index;not null;comment:导出人"`
	Format          string         `json:"format" gorm:"column:format;type:varchar(16);not null;comment:excel/json"`
	Scope           string         `json:"scope" gorm:"column:scope;type:varchar(16);not null;comment:turn/full"`
	AnnotationCount int            `json:"annotationCount" gorm:"column:annotation_count;not null;comment:实际导出批注数"`
	FilterSnapshot  datatypes.JSON `json:"filterSnapshot" gorm:"column:filter_snapshot;type:jsonb;comment:不含对话正文的筛选条件" swaggertype:"object"`
}

func (ExportEvent) TableName() string { return "annotation_agent_export_events" }
