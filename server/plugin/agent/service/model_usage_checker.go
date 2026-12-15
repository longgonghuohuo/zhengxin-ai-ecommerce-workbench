package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

// RegisterModelUsageChecks 向 model_manager 注册「模型被智能体引用」的删除守卫
// （依赖方向保持 agent → model_manager 单向，注册表范式同 RegisterAgentToolProvider）。
// 历史会话 agent_sessions.llm_id 不参与阻止：量大且属历史数据，
// 由聊天链路的默认模型回退兜底（见 agent_builder.NewChatModelWithConfig）。
func RegisterModelUsageChecks() {
	mmService.RegisterModelUsageChecker(func(ctx context.Context, modelIDs []uint) (string, error) {
		if len(modelIDs) == 0 {
			return "", nil
		}
		// Count 与 Pluck 分开建链，避免 GORM 语句状态复用的坑
		var total int64
		if err := global.GVA_DB.WithContext(ctx).Model(&model.Agent{}).
			Where("llm_id IN ? OR image_gen_llm_id IN ?", modelIDs, modelIDs).
			Count(&total).Error; err != nil {
			return "", err
		}
		if total == 0 {
			return "", nil
		}
		var names []string
		if err := global.GVA_DB.WithContext(ctx).Model(&model.Agent{}).
			Where("llm_id IN ? OR image_gen_llm_id IN ?", modelIDs, modelIDs).
			Limit(3).Pluck("COALESCE(name, '未命名智能体')", &names).Error; err != nil {
			return "", err
		}
		suffix := ""
		if total > int64(len(names)) {
			suffix = "等"
		}
		return fmt.Sprintf("%d 个智能体（%s%s）", total, strings.Join(names, "、"), suffix), nil
	})
}
