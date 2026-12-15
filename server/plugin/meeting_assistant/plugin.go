package meeting_assistant

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/initialize"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Gorm(ctx)   // 建表
	initialize.Api(ctx)    // 写 sys_apis
	initialize.Casbin(ctx) // 给 888 发 casbin 授权（漏了连超管都 403）
	initialize.Menu(ctx)   // 写菜单 + 补 888 菜单授权
	initialize.Router(engine)
	initialize.Jobs(ctx) // asynq 处理器注册 + 滞留任务恢复
}
