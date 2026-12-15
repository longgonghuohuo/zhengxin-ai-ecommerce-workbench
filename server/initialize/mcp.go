package initialize

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mcpTool "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const MCPStreamableHTTPPath = "/mcp"

func McpRun() *server.SSEServer {
	config := global.GVA_CONFIG.MCP

	s := server.NewMCPServer(
		config.Name,
		config.Version,
	)

	global.GVA_MCP_SERVER = s

	mcpTool.RegisterAllTools(s)

	return server.NewSSEServer(s,
		server.WithSSEEndpoint(config.SSEPath),
		server.WithMessageEndpoint(config.MessagePath),
		server.WithBaseURL(config.UrlPrefix))
}

func registerMCPRoutes(router *gin.Engine, sseServer *server.SSEServer) {
	streamableHTTPServer := server.NewStreamableHTTPServer(global.GVA_MCP_SERVER)

	router.GET(global.GVA_CONFIG.MCP.SSEPath, func(c *gin.Context) {
		sseServer.SSEHandler().ServeHTTP(c.Writer, c.Request)
	})

	router.POST(global.GVA_CONFIG.MCP.MessagePath, func(c *gin.Context) {
		sseServer.MessageHandler().ServeHTTP(c.Writer, c.Request)
	})

	router.Any(MCPStreamableHTTPPath, gin.WrapH(streamableHTTPServer))
}

func GetMCPRouter(sseServer *server.SSEServer) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	registerMCPRoutes(router, sseServer)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return router
}
