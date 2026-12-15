package recruitment

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/initialize"
	recruitmentservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/service"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
	"go.uber.org/zap"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	if err := recruitmentservice.Service.Recruitment.ValidatePrivateStorage(); err != nil {
		global.GVA_LOG.Error("招聘私有材料存储预检失败，上传功能将不可用", zap.Error(err))
	}
	initialize.Gorm(ctx)
	initialize.Api(ctx)
	initialize.Casbin(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
}
