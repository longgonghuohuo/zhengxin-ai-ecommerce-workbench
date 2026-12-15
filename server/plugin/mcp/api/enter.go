package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/service"

var (
	Api              = new(api)
	serviceMcpServer = service.Service.McpServer
)

type api struct{ McpServer MCP }
