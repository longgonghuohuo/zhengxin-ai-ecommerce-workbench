package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/pgvector/pgvector-go"
)

// QaItem QA问答主记录
type QaItem struct {
	global.GVA_MODEL
	KnowledgeBaseID            uint         `gorm:"index;not null" json:"knowledgeBaseID"`
	StandardQuestion           string       `gorm:"column:standard_question;type:text;not null" json:"standardQuestion"`
	StandardQuestionNormalized string       `gorm:"column:standard_question_normalized;type:text;not null" json:"-"`
	Answer                     string       `gorm:"column:answer;type:text;not null" json:"answer"`
	CreatedBy                  uint         `gorm:"column:created_by;comment:创建者" json:"createdBy"`
	UpdatedBy                  uint         `gorm:"column:updated_by;comment:更新者" json:"updatedBy"`
	DeletedBy                  uint         `gorm:"column:deleted_by;comment:删除者" json:"deletedBy"`
	QuestionCount              int64        `gorm:"-" json:"questionCount"`
	Questions                  []QaQuestion `gorm:"foreignKey:QaItemID" json:"questions,omitempty"`
}

func (QaItem) TableName() string {
	return "kb_qa_items"
}

// QaQuestion QA问题索引记录
type QaQuestion struct {
	global.GVA_MODEL
	QaItemID           uint            `gorm:"column:qa_item_id;index;not null" json:"qaItemID"`
	KnowledgeBaseID    uint            `gorm:"column:knowledge_base_id;index;not null" json:"knowledgeBaseID"`
	Question           string          `gorm:"column:question;type:text;not null" json:"question"`
	QuestionNormalized string          `gorm:"column:question_normalized;type:text;not null" json:"-"`
	IsPrimary          bool            `gorm:"column:is_primary;default:false" json:"isPrimary"`
	Embedding          pgvector.Vector `gorm:"type:vector(1024)" json:"-"`
}

func (QaQuestion) TableName() string {
	return "kb_qa_questions"
}
