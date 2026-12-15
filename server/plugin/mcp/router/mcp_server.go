package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

var McpServer = new(MCP)

type MCP struct{}

// Init 初始化 服务配置 路由信息
func (r *MCP) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	{
		group := private.Group("MCP").Use(middleware.OperationRecord())
		group.POST("createMcpServer", apiMcpServer.CreateMcpServer)             // 新建服务配置
		group.DELETE("deleteMcpServer", apiMcpServer.DeleteMcpServer)           // 删除服务配置
		group.DELETE("deleteMcpServerByIds", apiMcpServer.DeleteMcpServerByIds) // 批量删除服务配置
		group.PUT("updateMcpServer", apiMcpServer.UpdateMcpServer)              // 更新服务配置
		group.GET("getMcpServer", apiMcpServer.GetMcpServer)                    // 根据ID获取服务配置
		group.GET("getMcpServerList", apiMcpServer.GetMcpServerList)            // 获取服务配置列表
		group.POST("refreshMcpServer", apiMcpServer.RefreshMcpServer)           // 刷新服务配置
		group.GET("getAllMCPType", apiMcpServer.GetAllMCPType)                  // 获取所有mcp类型
	}
}
