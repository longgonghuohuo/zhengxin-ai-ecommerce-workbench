package initialize

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		&model.AiImage{}, // AI图片生成任务
		&model.AiVideo{}, // AI视频生成任务
		&model.PromptTemplate{},
		&model.PromptDictWord{}, // 提示词词典(词点)
		&model.AigSubject{},     // 主体库(生成原料,组织级)
		&model.AigSchemePlan{},  // 视觉策划批次
		&model.AigScheme{},      // 单条可执行方案
	)
	if err != nil {
		err = errors.Wrap(err, "AI图片生成插件注册表失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
		return
	}

	// 内置「系统预设」提示词模板（电商视觉全链路：主详/翻译/买家秀/精修/还原/换背景/分镜/封面）。
	// 幂等，按 title 补齐缺失项，不覆盖管理员已改动的预设。
	service.ServiceGroupApp.PromptTemplateService.SeedSystemPromptTemplates()
}
