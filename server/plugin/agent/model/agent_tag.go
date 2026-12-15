package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AgentTag Agent标签
type AgentTag struct {
	global.GVA_MODEL
	Name        string `json:"name" gorm:"column:name;comment:标签名称;size:50;not null;"`
	Description string `json:"description" gorm:"column:description;comment:标签描述;size:200;"`
	CreatedBy   uint   `json:"createdBy" gorm:"column:created_by;comment:创建者"`
}

// TableName AgentTag自定义表名
func (AgentTag) TableName() string {
	return "agent_tags"
}

// AgentTagRelation Agent和Tag的多对多关系中间表
type AgentTagRelation struct {
	global.GVA_MODEL
	AgentID uint `json:"agentID" gorm:"column:agent_id;comment:Agent ID;index;"`
	TagID   uint `json:"tagID" gorm:"column:tag_id;comment:Tag ID;index;"`
}

// TableName agent_tag_relation
func (AgentTagRelation) TableName() string {
	return "agent_tag_relation"
}
