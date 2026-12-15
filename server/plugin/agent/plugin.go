package agent

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/initialize"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	mcpInitialize "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/initialize"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

// 如果需要配置文件，请到config.Config中填充配置结构，且到下方发放中填入其在config.yaml中的key并添加如下方法
// initialize.Viper()
// 安装插件时候自动注册的api数据请到下方法.Api方法中实现并添加如下方法
// initialize.Api(ctx)
// 安装插件时候自动注册的api数据请到下方法.Menu方法中实现并添加如下方法
// initialize.Menu(ctx)
func (p *plugin) Register(group *gin.Engine) {
	ctx := context.Background()

	// Agent 插件原有初始化
	initialize.Gorm(ctx)
	// 首次启动写入内置提示词优化模板（幂等）
	service.PromptOptimizer.SeedTemplatesIfEmpty()
	// 首次启动为存量智能体补全输入框「输入引导」（幂等一次性，异步不阻塞启动）
	service.Agent.SeedInputGuidesIfMissing()
	// 模型删除守卫：把「模型被智能体引用」的检查注册进 model_manager，
	// 防止管理员删掉助手绑定的模型导致对话崩溃（2026-08-05 生产事故）
	service.RegisterModelUsageChecks()
	initialize.Api(ctx)
	initialize.Casbin(ctx)
	initialize.Menu(ctx)
	initialize.Router(group)
	initialize.Viper()
	// 注册 Asynq 任务处理器（飞书机器人异步回复）
	initialize.Task()
	// 用户全局记忆后台规整器：对话闲置 1 小时后用快速模型把整段对话蒸馏进用户记忆
	service.UserMemory.StartIdleConsolidator()
	service.Service.ScheduledTask.StartScheduler()

	// 融合 MCP 能力到 Agent 插件生命周期（保留原 /MCP API 兼容）
	mcpInitialize.Gorm()
	mcpInitialize.Router(group)
}
