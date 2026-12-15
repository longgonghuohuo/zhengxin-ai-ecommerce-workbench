package service

import (
	stdlog "log"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// logWarn 记录不阻断业务但必须留痕的问题。
//
// 存在的理由：本插件的纯函数模块要能在没有初始化 global.GVA_LOG 的单元测试里跑，
// 直接调用 global.GVA_LOG 会空指针。禁止用空 catch 代替，链路出问题必须有人能看到。
func logWarn(message string, fields ...zap.Field) {
	if global.GVA_LOG != nil {
		global.GVA_LOG.Warn("promo_image_experiment: "+message, fields...)
		return
	}
	stdlog.Printf("promo_image_experiment: %s %v", message, fields)
}

// logError 记录会导致本次操作失败的问题。
func logError(message string, fields ...zap.Field) {
	if global.GVA_LOG != nil {
		global.GVA_LOG.Error("promo_image_experiment: "+message, fields...)
		return
	}
	stdlog.Printf("promo_image_experiment: %s %v", message, fields)
}
