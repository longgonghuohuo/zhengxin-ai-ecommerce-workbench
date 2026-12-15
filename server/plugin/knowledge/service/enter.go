package service

import (
	knowledge_base "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service/knowledge_base"
)

type ServiceGroup struct {
	knowledge_base.KnowledgeBaseService
	knowledge_base.DocumentService
	knowledge_base.ChunkService
	knowledge_base.QaService
	knowledge_base.KnowledgeLogService
}

var ServiceGroupApp = new(ServiceGroup)
