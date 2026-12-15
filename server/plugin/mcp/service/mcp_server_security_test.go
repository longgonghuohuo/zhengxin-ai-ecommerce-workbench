package service

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	mcpModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model"
)

func TestGetMcpServerToolsListRejectsPrivateEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	context, _ := gin.CreateTestContext(nil)

	_, err := (&MCP{}).GetMcpServerToolsList(
		context,
		"http://169.254.169.254/latest/meta-data",
		"metadata",
		mcpModel.ConnectionTypeStreamableHTTP,
		nil,
	)
	if err == nil || !strings.Contains(err.Error(), "受限地址") {
		t.Fatalf("expected restricted endpoint error, got %v", err)
	}
}
