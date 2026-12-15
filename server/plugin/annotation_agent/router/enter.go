package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/api"

var (
	Router             = new(routerGroup)
	annotationAgentAPI = api.Api.AnnotationAgent
)

type routerGroup struct{ AnnotationAgent AnnotationAgentRouter }
