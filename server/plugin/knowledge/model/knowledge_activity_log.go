package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

const (
	ActivityResourceKnowledgeBase = "knowledge_base"
	ActivityResourceDocument      = "document"
	ActivityResourceChunk         = "chunk"
	ActivityResourceQaItem        = "qa_item"
)

const (
	ActivitySourceUser   = "user"
	ActivitySourceSystem = "system"
)

const (
	ActivityLevelInfo  = "info"
	ActivityLevelError = "error"
)

const (
	ActivityActionKnowledgeBaseCreated = "knowledge_base_created"
	ActivityActionKnowledgeBaseUpdated = "knowledge_base_updated"
	ActivityActionKnowledgeBaseDeleted = "knowledge_base_deleted"

	ActivityActionDocumentUploaded         = "document_uploaded"
	ActivityActionDocumentReprocessed      = "document_reprocessed"
	ActivityActionDocumentDeleted          = "document_deleted"
	ActivityActionDocumentProcessCompleted = "document_process_completed"
	ActivityActionDocumentProcessFailed    = "document_process_failed"

	ActivityActionChunkCreated = "chunk_created"
	ActivityActionChunkUpdated = "chunk_updated"
	ActivityActionChunkDeleted = "chunk_deleted"

	ActivityActionQaItemCreated   = "qa_item_created"
	ActivityActionQaItemUpdated   = "qa_item_updated"
	ActivityActionQaItemDeleted   = "qa_item_deleted"
	ActivityActionQaItemImported  = "qa_item_imported"
	ActivityActionQaItemImportErr = "qa_item_import_failed"
)

// KnowledgeActivityLog 知识库操作日志
type KnowledgeActivityLog struct {
	global.GVA_MODEL
	KnowledgeBaseID uint                `gorm:"index;not null" json:"knowledgeBaseID"`
	OrgID           *uint               `gorm:"index" json:"orgId"`
	ResourceType    string              `gorm:"type:varchar(32);index;not null" json:"resourceType"`
	ResourceID      uint                `gorm:"index" json:"resourceID"`
	Action          string              `gorm:"type:varchar(64);index;not null" json:"action"`
	Source          string              `gorm:"type:varchar(16);index;default:'user'" json:"source"`
	Level           string              `gorm:"type:varchar(16);index;default:'info'" json:"level"`
	Message         string              `gorm:"type:varchar(255);not null" json:"message"`
	Detail          string              `gorm:"type:text" json:"detail"`
	DocumentID      *uint               `gorm:"index" json:"documentID,omitempty"`
	ChunkID         *uint               `gorm:"index" json:"chunkID,omitempty"`
	OperatorID      *uint               `gorm:"index" json:"operatorID,omitempty"`
	Operator        systemModel.SysUser `gorm:"foreignKey:OperatorID;references:ID" json:"operator,omitempty"`
	DocumentDelta   int64               `gorm:"type:bigint;default:0" json:"documentDelta"`
	ChunkDelta      int64               `gorm:"type:bigint;default:0" json:"chunkDelta"`
}

func (KnowledgeActivityLog) TableName() string {
	return "kb_activity_logs"
}
