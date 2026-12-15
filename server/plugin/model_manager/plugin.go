package model_manager

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/initialize"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
	"go.uber.org/zap"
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
	initialize.Gorm(ctx)
	initialize.Api(ctx)
	initialize.Casbin(ctx) // 写 casbin 授权 (v0=888)，否则新接口 403
	initialize.Menu(ctx)
	initialize.Router(group)
	registerBalanceAlertCron()
}

// registerBalanceAlertCron 注册低余额巡检定时任务（每小时一次）。
// 巡检开启「低余额预警」的服务商，余额低于阈值时经通知中心(飞书等)告警。
func registerBalanceAlertCron() {
	_, err := global.GVA_Timer.AddTaskByFunc(
		"mm_balance_alert",
		"@every 1h",
		func() {
			mmService.Service.ProviderService.CheckAndAlertBalances(context.Background())
		},
		"模型服务商低余额预警",
	)
	if err != nil {
		global.GVA_LOG.Error("注册模型服务商余额预警定时任务失败", zap.Error(err))
	}
}
