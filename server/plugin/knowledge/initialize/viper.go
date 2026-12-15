package initialize

import (
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/plugin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

// Viper 从config.yaml中加载插件配置
func Viper() {
	err := global.GVA_VP.UnmarshalKey("knowledge", &plugin.Config)
	if err != nil {
		err = errors.Wrap(err, "初始化配置文件失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}
}
