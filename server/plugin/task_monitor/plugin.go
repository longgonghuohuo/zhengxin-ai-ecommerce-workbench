package task_monitor

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/initialize"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/service"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(group *gin.Engine) {
	ctx := context.Background()

	initialize.Gorm(ctx)   // 建表
	initialize.Api(ctx)    // 写 sys_apis
	initialize.Casbin(ctx) // 写 casbin 授权 (v0=888)，否则 403
	initialize.Menu(ctx)   // 写 sys_base_menus + 给 888 补 sys_authority_menus
	initialize.Router(group)

	// asynq 已在 initialize.Tasker() 中初始化（main 启动流程早于插件注册），
	// 复用全局 GVA_ASYNQ_SCHEDULER，把 DB 中 enabled 的定时任务全量注册。
	service.GetScheduleService().LoadAndRegisterAll()

	// 在共享 mux 上挂中间件，记录全进程任务执行报错（含定时任务）。ServeMux.Use 并发安全。
	service.RegisterRunObserver()
}
