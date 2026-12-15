package initialize

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

// Task 注册 Agent 插件的 Asynq 任务处理器（飞书机器人异步回复等），并拉起飞书长连接 bot。
// 需在 Tasker() 初始化 GVA_ASYNQ_MUX 之后调用（core/server.go 中 Tasker 早于插件注册）。
func Task() {
	// 启动时拉起所有「长连接 + 启用」的飞书机器人（与 asynq 是否可用无关，放在前面）。
	go service.FeishuBot.StartAllWS()

	if global.GVA_ASYNQ_MUX == nil {
		global.GVA_LOG.Warn("[Agent] Asynq 未启用(UseRedis=false)，飞书机器人将走内联处理")
		return
	}
	global.GVA_ASYNQ_MUX.HandleFunc(service.FeishuReplyTaskType, service.HandleFeishuReplyTask)
	global.GVA_ASYNQ_MUX.HandleFunc(service.WecomReplyTaskType, service.HandleWecomReplyTask)
	global.GVA_LOG.Info("[Agent] 已注册机器人回复任务处理器",
		zap.String("feishu", service.FeishuReplyTaskType),
		zap.String("wecom", service.WecomReplyTaskType))
}
