package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

// ============================================================================
// 模型删除守卫
// ----------------------------------------------------------------------------
// 事故背景(2026-08-05)：管理员删除了通用助手绑定的模型，所有未显式选模型的对话
// 构建 ChatModel 时直接崩溃；更早(2026-07-30)删除模型时顺手软删了 mm_default 的
// fast 行，标题生成静默失败多日且启动 reseed 永远撞唯一索引。
// 守卫策略：模型被「默认模型配置」或外部插件(如 agent 的助手绑定)引用时拒绝删除，
// 错误信息指明引用方；历史会话等海量弱引用不阻止删除，由聊天链路运行时回退兜底。
// ============================================================================

// ModelUsageChecker 外部插件的模型引用检查器：modelIDs 中任一被引用时返回
// 非空描述(如「2 个智能体(通用助手、创作助手)」)；无引用返回空串。
// 依赖方向保持 业务插件 → model_manager 单向：由引用方在自己的 initialize 里注册。
type ModelUsageChecker func(ctx context.Context, modelIDs []uint) (refDesc string, err error)

var modelUsageCheckers []ModelUsageChecker

// RegisterModelUsageChecker 注册模型引用检查器。init 期写入、运行期只读，不加锁。
func RegisterModelUsageChecker(checker ModelUsageChecker) {
	if checker != nil {
		modelUsageCheckers = append(modelUsageCheckers, checker)
	}
}

// checkModelsDeletable 删除前守卫：默认模型配置(本插件) + 注册表里的外部引用，
// 任一命中即返回可读错误。
func checkModelsDeletable(ctx context.Context, modelIDs []uint) error {
	if len(modelIDs) == 0 {
		return nil
	}
	var keys []string
	if err := global.GVA_DB.WithContext(ctx).Model(&model.ModelDefault{}).
		Where("model_id IN ?", modelIDs).Pluck("key", &keys).Error; err != nil {
		return err
	}
	if len(keys) > 0 {
		return fmt.Errorf("模型正被默认模型配置(%s)引用，请先把对应默认项改指其它模型再删除", strings.Join(keys, "、"))
	}
	for _, checker := range modelUsageCheckers {
		desc, err := checker(ctx, modelIDs)
		if err != nil {
			return err
		}
		if desc != "" {
			return fmt.Errorf("模型正被%s引用，请先改绑其它模型再删除", desc)
		}
	}
	return nil
}
