package service

// Service 聚合导出：带包级单例的成员用指针字段指向同一实例，避免旁路出现第二个实例
var Service = &service{
	ApiKey:          ApiKey,
	PublicChat:      PublicChat,
	WecomBot:        WecomBot,
	FeishuBot:       FeishuBot,
	OpenAIChat:      OpenAIChat,
	OpenAISession:   OpenAISession,
	PromptOptimizer: PromptOptimizer,
}

type service struct {
	ManagedProject  ManagedProjectService
	ManagedAgent    ManagedAgentService
	Agent           agt
	AgentSession    as
	AgentMessage    amsg
	Audit           auditService
	AgentShare      agentShare
	ApiKey          *ApiKeyService
	AgentTag        AgentTagService
	AgentCategory   AgentCategoryService
	AgentSkill      AgentSkillService
	Project         projectService
	UserMemory      userMemoryService
	ScheduledTask   scheduledTaskService
	Artifact        artifactService
	PublicChat      *publicChat
	WecomBot        *wecomBotService
	FeishuBot       *feishuBotService
	OpenAIChat      *OpenAIChatService
	OpenAISession   *OpenAISessionService
	PromptOptimizer *promptOptimizer
}
