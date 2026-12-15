package router

type RouterGroup struct {
	AuditRouter
	AgentShareRouter
	AgentMessageRouter
	AgentSessionRouter
	AgentRouter
	ApiKeyRouter
	OpenAIChatRouter
	OpenAISessionRouter
	AgentTagRouter
	AgentCategoryRouter
	AgentSkillRouter
	PublicChatRouter
	ProjectRouter
	UserMemoryRouter
	ScheduledTaskRouter
	PromptOptimizeRouter
	ArtifactRouter
	FeishuBotRouter
	WecomBotRouter
}

var RouterGroupApp = new(RouterGroup)
