package api

import (
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	annotationService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/service"
)

var (
	Api              = new(apiGroup)
	serviceGroup     = annotationService.Service
	sourceAgentStore = agentService.Agent
)

type apiGroup struct {
	AnnotationAgent AnnotationAgentAPI
}
