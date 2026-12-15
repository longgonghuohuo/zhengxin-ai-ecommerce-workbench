package ai_image_gen

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/initialize"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
	"go.uber.org/zap"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(group *gin.Engine) {
	ctx := context.Background()
	// 先创建并装配图片/视频生成器工厂（空工厂，模型随后由 model_manager 注册）
	service.InitializeGeneratorFactory()

	// Nuwa V4 插件初始化五件套：迁移 → API → Casbin → 菜单 → 路由。
	initialize.Gorm(ctx)
	initialize.Api(ctx)
	initialize.Casbin(ctx)
	initialize.Menu(ctx)
	initialize.Router(group)

	// 只有本地协程兜底模式会因重启丢任务；Asynq 队列持久化时不能把在途任务误判失败。
	if global.GVA_ASYNQ_CLIENT == nil || global.GVA_ASYNQ_MUX == nil {
		service.ServiceGroupApp.AiImageService.FailOrphanedImagesOnStartup()
		service.ServiceGroupApp.AiVideoService.FailOrphanedVideosOnStartup()
	} else {
		// Asynq 可以恢复生成任务，但本地进程仍可能在积分扣减提交后、
		// 任务状态落库前崩溃。该窗口依赖稳定订单键独立恢复。
		service.ServiceGroupApp.AiImageService.RecoverStaleImageBillingOnStartup()
	}
	// 首次启动时导入内置提示词词库（幂等）
	service.ServiceGroupApp.PromptDictWordService.SeedPromptDictIfEmpty()
	service.ServiceGroupApp.PromptTemplateService.SeedSystemPromptTemplates()
	// 媒体模型：注册表在 model_manager(mm_model)；本插件作消费方——按表注册到图片/视频生成器工厂
	service.ServiceGroupApp.MediaDriverService.RegisterEnabledImageModels()
	service.ServiceGroupApp.MediaDriverService.RegisterEnabledVideoModels()
	// 注册 asynq 任务处理器：图片生成走队列并持久化；付费调用不自动重试，避免重复计费。
	p.registerAsynqTasks()
	// 给通用助手/创作助手的对话挂 image_generator 工具（依赖方向 ai_image_gen → agent 单向，
	// 模型固定用 model_manager 的默认图片模型，结果 JSON 与前端图卡合同对齐）。
	agentService.RegisterAgentToolProvider(agentService.DefaultAgentUUID, service.BuildAgentImageTools)
	agentService.RegisterAgentToolProvider(agentService.CreationAgentUUID, service.BuildAgentImageTools)
	// 自定义智能体选择图片模型后，按该模型构造同一套会话生图工具。
	agentService.RegisterConfiguredImageToolProvider(service.BuildConfiguredAgentImageTools)
	// 聊天生图系统提示：要图必须调工具的引导 + 本会话已生成图列表（跨轮「在原图基础上改」靠它）。
	agentService.RegisterChatImageSupport(
		[]string{agentService.DefaultAgentUUID, agentService.CreationAgentUUID},
		service.BuildChatImagePrompt,
	)
	// 运行期僵尸任务巡检（后台定时，取代原来在每次列表 GET 里写库）
	service.StartStaleSweeper()
}

func (p *plugin) registerAsynqTasks() {
	if global.GVA_ASYNQ_MUX == nil {
		global.GVA_LOG.Warn("⚠️  [AI Image Gen] Asynq 未加载，图片生成退化为本地协程(不抗重启)")
		return
	}
	global.GVA_ASYNQ_MUX.HandleFunc(service.TypeAiImageGenerate, service.HandleAiImageGenerate)
	global.GVA_ASYNQ_MUX.HandleFunc(service.TypeAiVideoGenerate, service.HandleAiVideoGenerate)
	global.GVA_LOG.Info("✅ [AI Image Gen] Asynq 任务注册完成", zap.Int("tasks", 2))
}
