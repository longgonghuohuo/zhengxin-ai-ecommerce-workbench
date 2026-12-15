package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/api"

var (
	Router        = new(router)
	apiSSEMessage = api.Api.SSEMessage
	apiSSE        = api.Api.SSEService
	// apiMessage    = api.Api.Message
)

type router struct {
	SysSSE     Ss
	SSEMessage SSEMsg
	// Message    msg
}
