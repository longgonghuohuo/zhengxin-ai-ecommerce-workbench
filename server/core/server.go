package core

import (
	"fmt"
	"net/http"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/initialize"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/service/system"
	"go.uber.org/zap"
)

func RunServer() {
	if global.GVA_CONFIG.System.UseRedis {
		// 初始化redis服务
		initialize.Redis()
		if global.GVA_CONFIG.System.UseMultipoint {
			initialize.RedisList()
		}
	}

	if global.GVA_CONFIG.System.UseMongo {
		err := initialize.Mongo.Initialization()
		if err != nil {
			zap.L().Error(fmt.Sprintf("%+v", err))
		}
	}
	// 从db加载jwt数据
	if global.GVA_DB != nil {
		system.LoadAll()
	}

	// 初始化 Asynq 任务队列服务 (必须在 Redis 初始化之后,在插件初始化之后)
	if global.GVA_CONFIG.System.UseRedis {
		initialize.Tasker()
	}

	if global.GVA_CONFIG.MCP.Separate {
		startSeparateMCPServer()
	}

	Router := initialize.Routers()

	address := fmt.Sprintf(":%d", global.GVA_CONFIG.System.Addr)
	mcpAddress := address
	if global.GVA_CONFIG.MCP.Separate && global.GVA_CONFIG.MCP.Addr != 0 {
		mcpAddress = fmt.Sprintf(":%d", global.GVA_CONFIG.MCP.Addr)
	}

	fmt.Printf(`
	欢迎使用 nuwa-admin
	当前版本:v0.0.3
	默认自动化文档地址:http://127.0.0.1%s/swagger/index.html
	默认MCP SSE地址:http://127.0.0.1%s%s
	默认MCP Message地址:http://127.0.0.1%s%s
	默认MCP Streamable HTTP地址:http://127.0.0.1%s%s
`, address, mcpAddress, global.GVA_CONFIG.MCP.SSEPath, mcpAddress, global.GVA_CONFIG.MCP.MessagePath, mcpAddress, initialize.MCPStreamableHTTPPath)

	initServer(address, Router, 10*time.Minute, 10*time.Minute)
}

func startSeparateMCPServer() {
	sseServer := initialize.McpRun()
	mcpRouter := initialize.GetMCPRouter(sseServer)
	mcpAddress := fmt.Sprintf(":%d", global.GVA_CONFIG.MCP.Addr)

	go func() {
		if err := http.ListenAndServe(mcpAddress, mcpRouter); err != nil && err != http.ErrServerClosed {
			global.GVA_LOG.Error("MCP独立服务启动失败", zap.Error(err))
		}
	}()
}
