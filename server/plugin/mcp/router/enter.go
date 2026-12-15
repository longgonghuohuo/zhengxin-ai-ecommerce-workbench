package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/api"

var (
	Router       = new(router)
	apiMcpServer = api.Api.McpServer
)

type router struct{ McpServer MCP }
