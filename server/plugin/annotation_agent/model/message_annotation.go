package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// MessageAnnotation is one voluntary note on a completed assistant message.
type MessageAnnotation struct {
	global.GVA_MODEL
	TenantID          uint       `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	OrgID             uint       `json:"orgID" gorm:"column:org_id;index;not null;comment:提交批注时员工组织节点"`
	ProfileID         uint       `json:"profileID" gorm:"column:profile_id;index;not null;comment:批注式智能体配置ID"`
	VersionID         uint       `json:"versionID" gorm:"column:version_id;index;not null;comment:该会话锁定的提示词版本ID"`
	SessionID         uuid.UUID  `json:"sessionID" gorm:"column:session_id;type:uuid;index;not null;comment:会话ID"`
	MessageID         uuid.UUID  `json:"messageID" gorm:"column:message_id;type:uuid;index;not null;comment:被批注的assistant消息ID"`
	UserMessageID     *uuid.UUID `json:"userMessageID" gorm:"column:user_message_id;type:uuid;index;comment:同轮最近一条user消息ID"`
	Quote             string     `json:"quote" gorm:"column:quote;type:text;comment:选中的AI原文,空表示整条消息"`
	Note              string     `json:"note" gorm:"column:note;type:text;not null;comment:员工自愿填写的批注"`
	AssistantSnapshot string     `json:"assistantSnapshot" gorm:"column:assistant_snapshot;type:text;not null;comment:提交时AI消息文本快照"`
	UserSnapshot      string     `json:"userSnapshot" gorm:"column:user_snapshot;type:text;comment:提交时同轮用户消息文本快照"`
	CreatedBy         uint       `json:"createdBy" gorm:"column:created_by;index;not null;comment:批注员工ID"`
	UpdatedBy         uint       `json:"updatedBy" gorm:"column:updated_by;comment:最后更新人"`
}

func (MessageAnnotation) TableName() string { return "annotation_agent_message_annotations" }
