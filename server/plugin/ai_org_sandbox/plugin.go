package ai_org_sandbox

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_org_sandbox/initialize"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

// Register 只注册菜单。
//
// 本插件是纯前端展示页（课程沙盘，数据为前端静态样板），不建表、不注册接口、不发 casbin 策略，
// 因此五件套里只用到 Menu 这一件。后续若真要接企业数据，再补 Gorm / Api / Casbin / Router。
func (p *plugin) Register(_ *gin.Engine) {
	initialize.Menu(context.Background())
}
