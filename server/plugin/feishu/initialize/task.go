package initialize

import (
	"context"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	feishuPlugin "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu/plugin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu/task"
	"go.uber.org/zap"
)

// Task 注册任务处理器并发送启动通知
func Task(ctx context.Context) {
	if global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return
	}

	// 1. 注册飞书消息发送任务处理器
	global.GVA_ASYNQ_MUX.HandleFunc(task.TypeSendMessage, task.HandleSendMessageTask)

	// 2. 发送系统启动通知 (2分钟后执行)
	//
	// 未配置 webhook 时直接跳过：否则任务必然发不出去，asynq 会按退避策略一直重试，
	// 全新安装的「任务监控」页一进去就是红的，看着像系统坏了。
	if strings.TrimSpace(feishuPlugin.Config.Url) == "" {
		global.GVA_LOG.Info("[飞书] 未配置 webhook（config.yaml 的 feishu.url 为空），跳过启动通知")
		return
	}
	sendStartupNotification()
}

// sendStartupNotification 发送系统启动通知
func sendStartupNotification() {
	// 创建任务
	messageTask, err := task.NewSendMessageTask(
		"", // URL 留空,在 service 中会使用默认配置
		"🚀 系统启动成功!\n启动时间: "+time.Now().Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		global.GVA_LOG.Error("[飞书] 创建启动通知任务失败", zap.Error(err))
		return
	}

	// 发送延时任务 (2分钟后执行)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(
		messageTask,
		asynq.ProcessIn(2*time.Minute), // 2分钟后执行
		asynq.Queue("default"),
	)
	if err != nil {
		global.GVA_LOG.Error("[飞书] 发送启动通知任务失败", zap.Error(err))
		return
	}

}
