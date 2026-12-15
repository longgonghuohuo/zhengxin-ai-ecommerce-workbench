package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/router"
)

func Router(engine *gin.Engine) {
	// 创建API路由组
	private := engine.Group("agent")
	private.Use(middleware.JWTAuth())
	public := engine.Group("agent")

	// 创建OpenAI兼容的公开路由组（不需要JWT认证）
	openaiPublic := engine.Group("agent")

	// 初始化路由
	router.RouterGroupApp.AgentRouter.Init(public, private)
	router.RouterGroupApp.AuditRouter.Init(public, private)
	router.RouterGroupApp.AgentShareRouter.Init(public, private)
	router.RouterGroupApp.AgentSessionRouter.Init(public, private)
	router.RouterGroupApp.AgentMessageRouter.Init(public, private)
	router.RouterGroupApp.ApiKeyRouter.Init(public, private)
	router.RouterGroupApp.AgentTagRouter.Init(public, private)
	router.RouterGroupApp.AgentCategoryRouter.Init(public, private)
	router.RouterGroupApp.AgentSkillRouter.Init(public, private)
	router.RouterGroupApp.ProjectRouter.Init(public, private)
	router.RouterGroupApp.UserMemoryRouter.Init(public, private)

	// 周期任务(类 Claude Scheduled)：定时让 agent 跑任务，结果进专属会话
	router.RouterGroupApp.ScheduledTaskRouter.Init(public, private)

	// 初始化OpenAI兼容路由（使用独立的认证中间件）
	router.RouterGroupApp.OpenAIChatRouter.Init(openaiPublic, private)
	router.RouterGroupApp.OpenAISessionRouter.Init(openaiPublic, private)

	// 匿名 PublicChat 路由默认不注册。当前实现允许匿名会话驱动 Agent
	// 绑定的知识库、MCP 和联网工具，未完成能力降权与服务端会话签发前不可暴露。

	// 提示词优化器（移植自 prompt-optimizer）
	router.RouterGroupApp.PromptOptimizeRouter.Init(public, private)

	// Artifacts(Claude 式 artifact 只读接口：列表/版本)
	router.RouterGroupApp.ArtifactRouter.Init(public, private)

	// 飞书机器人：公开事件回调 + 管理 CRUD（智能体/项目一键对接飞书）
	router.RouterGroupApp.FeishuBotRouter.Init(public, private)

	// 企业微信机器人：公开接收消息回调 + 管理 CRUD
	router.RouterGroupApp.WecomBotRouter.Init(public, private)
}
