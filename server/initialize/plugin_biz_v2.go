package initialize

import (
	"os"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen"
	ai_org_sandbox "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_org_sandbox"
	amazon_main_image "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image"
	annotation_agent "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/announcement"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual"
	buyer_show_photographer "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer"
	capability_library "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library"
	customer_intelligence "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence"
	detail_page_generator "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator"
	enterprise_ai_workspace "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge"
	low_angle_fashion "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion"
	main_image_ctr "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr"
	main_image_fission "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission"
	main_image_replicator "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator"
	media_library "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library"
	meeting_assistant "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational"
	product_analysis "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/product_analysis"
	promo_image_experiment "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor"
	training_center "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/training_center"
	viral_video_replicator "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator"
	visual_asset_center "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center"
	visual_showcase "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase"
	white_bg_retouch "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/white_bg_retouch"
	plugin "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
	"go.uber.org/zap"
)

func PluginInitV2(group *gin.Engine, plugins ...plugin.Plugin) {
	for i := 0; i < len(plugins); i++ {
		plugins[i].Register(group)
	}
}

type disabledPluginCleanup interface {
	Disable()
}

// disabledPluginSet 解析 NUWA_DISABLED_PLUGINS 环境变量（逗号分隔的注册键，见 bizPluginV2 的 registry）。
// 被禁用的插件完全不注册：不迁移表、不注册路由/菜单/casbin/定时任务（代码仍编译进二进制，去掉变量即可开回）。
// 例：NUWA_DISABLED_PLUGINS=task_monitor,feishu
func disabledPluginSet() map[string]bool {
	set := map[string]bool{}
	for _, k := range strings.Split(os.Getenv("NUWA_DISABLED_PLUGINS"), ",") {
		if k = strings.TrimSpace(k); k != "" {
			set[k] = true
		}
	}
	return set
}

// bizPluginV2 插件注册总表。
//
// 新增业务插件时：在 registry 里追加一行 {"<key>", <pkg>.Plugin}。
// 注册顺序即初始化顺序，被依赖的插件必须排在依赖方前面（例：notification 必须早于 task_monitor）。
func bizPluginV2(engine *gin.Engine) {
	if err := retireRecruitment(global.GVA_DB); err != nil {
		global.GVA_LOG.Fatal("清理退役插件 recruitment 失败", zap.Error(err))
		return
	}
	if err := retireDeliveryBlueprint(global.GVA_DB); err != nil {
		global.GVA_LOG.Fatal("清理退役插件 delivery_blueprint 失败", zap.Error(err))
		return
	}
	if err := retireVisualAccess(global.GVA_DB); err != nil {
		global.GVA_LOG.Fatal("清理退役插件 visual_access 失败", zap.Error(err))
		return
	}
	disabled := disabledPluginSet()

	registry := []struct {
		key string
		p   plugin.Plugin
	}{
		// —— 系统底座 ——
		{"organizational", organizational.Plugin},   // 组织 / 部门 / 角色 / 成员 / 数据权限
		{"sse", sse.Plugin},                         // 服务端推送通道
		{"announcement", announcement.Plugin},       // 站内公告
		{"notification", notification.Plugin},       // 通知中心（飞书/企微/钉钉/邮件统一出口）
		{"task_monitor", task_monitor.Plugin},       // 异步任务与定时任务监控（依赖 notification）
		{"feishu", feishu.Plugin},                   // 飞书组织同步（依赖 announcement）
		{"media_library", media_library.Plugin},     // 素材库（图片上传/预览/生成图入库,供 main_image_ctr 等复用）
		{"visual_showcase", visual_showcase.Plugin}, // 效果案例库（跨组织前后对比，依赖 media_library；必须早于各作图场景插件）
		// —— 客户数据插件（共享 REST v1，不复制客户正本） ——
		{"customer_intelligence", customer_intelligence.Plugin},
		{"training_center", training_center.Plugin}, // 培训中心（只读课程回放与文字稿页面）

		// —— AI 能力插件（依赖顺序：模型管理 → 知识库 → Agent） ——
		{"model_manager", model_manager.Plugin},
		{"ai_image_gen", ai_image_gen.Plugin}, // AI 图片/视频生成（依赖 model_manager、sse、organizational）
		{"knowledge", knowledge.Plugin},
		{"agent", agent.Plugin},                                     // 内部融合 MCP 生命周期，不再单独注册 MCP
		{"operations_analysis", operations_analysis.Plugin},         // 运营分析小组（依赖 agent、model_manager）
		{"annotation_agent", annotation_agent.Plugin},               // 批注式智能体（依赖 agent、organizational）
		{"capability_library", capability_library.Plugin},           // 智能体能力库（内部 Agent/Skill 母版与客户方案）
		{"enterprise_ai_workspace", enterprise_ai_workspace.Plugin}, // 企业 AI 工作台（依赖 capability_library）
		{"product_analysis", product_analysis.Plugin},               // 产品分析助手（依赖 knowledge，原生页面通过服务端代理复用独立分析引擎）
		{"main_image_ctr", main_image_ctr.Plugin},                   // 主图点击率预测（依赖 media_library、model_manager、organizational、task_monitor、notification、agent）
		{"main_image_fission", main_image_fission.Plugin},           // 爆款主图裂变（依赖 media_library、model_manager、organizational、task_monitor、notification、agent）
		{"promo_image_experiment", promo_image_experiment.Plugin},   // 推广图裂变实验（消费 main_image_fission 的方案做验证与沉淀）
		{"main_image_replicator", main_image_replicator.Plugin},     // 主图视觉复刻（依赖 agent、media_library、model_manager、notification、task_monitor）
		{"sku_image_generator", sku_image_generator.Plugin},         // SKU 单图生成
		{"low_angle_fashion", low_angle_fashion.Plugin},
		{"white_bg_retouch", white_bg_retouch.Plugin},               // 精修白底图（依赖 media_library、model_manager、agent、notification、visual_showcase 与 Asynq）
		{"buyer_show_photographer", buyer_show_photographer.Plugin}, // AI真实买家秀摄影师（依赖 media_library、model_manager、notification、task_monitor）
		{"viral_video_replicator", viral_video_replicator.Plugin},   // 爆款短视频复刻（依赖 ai_image_gen、organizational、notification、task_monitor）
		{"amazon_main_image", amazon_main_image.Plugin},             // 亚马逊 Listing 7图（依赖 agent、ai_image_gen、media_library、model_manager、notification、task_monitor）
		{"detail_page_generator", detail_page_generator.Plugin},     // 详情与商品套图（依赖 media_library、model_manager、task_monitor、notification）
		{"apparel_visual", apparel_visual.Plugin},                   // 服饰原子操作（依赖 media_library、model_manager、task_monitor、notification）
		{"visual_asset_center", visual_asset_center.Plugin},         // 企业视觉资产中心（依赖 media_library、main_image_ctr、organizational）
		{"style_clone", style_clone.Plugin},                         // 风格复制·批量出图（依赖 ai_image_gen、model_manager、organizational）
		{"meeting_assistant", meeting_assistant.Plugin},             // 会议助理（依赖 model_manager、knowledge、agent 与 Asynq）
		{"ai_org_sandbox", ai_org_sandbox.Plugin},                   // AI 组织沙盘（课程展示页，只注册一个 blank 布局菜单，无表无接口）
	}

	skipped := make([]string, 0, len(disabled))
	for _, r := range registry {
		if disabled[r.key] {
			if cleanup, ok := r.p.(disabledPluginCleanup); ok {
				cleanup.Disable()
			}
			skipped = append(skipped, r.key)
			continue
		}
		PluginInitV2(engine, r.p)
	}
	if len(skipped) > 0 {
		zap.L().Info("已按 NUWA_DISABLED_PLUGINS 跳过插件注册", zap.Strings("skipped", skipped))
	}
}
