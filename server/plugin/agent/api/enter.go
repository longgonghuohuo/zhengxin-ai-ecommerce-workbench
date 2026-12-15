package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"

// Api 聚合导出：带包级单例的成员用指针字段指向同一实例，避免旁路出现第二个实例
var (
	Api = &api{
		PublicChat: PublicChat,
		WecomBot:   WecomBot,
		FeishuBot:  FeishuBot,
	}
	serviceAgent         = service.Service.Agent
	serviceAgentSession  = service.Service.AgentSession
	serviceAgentMessage  = service.Service.AgentMessage
	serviceAudit         = service.Service.Audit
	serviceProject       = service.Service.Project
	serviceUserMemory    = service.Service.UserMemory
	serviceScheduledTask = service.Service.ScheduledTask
)

type api struct {
	Agent           agt
	AgentSession    as
	AgentMessage    amsg
	Audit           auditApi
	AgentShare      agentShareApi
	AgentTag        AgentTagApi
	AgentCategory   AgentCategoryApi
	AgentSkill      AgentSkillApi
	Project         projectApi
	UserMemory      userMemoryApi
	ScheduledTask   scheduledTaskApi
	PromptOptimizer promptOptimizerApi
	Artifact        artifactApi
	ApiKey          ApiKeyApi
	OpenAIChat      OpenAIChatApi
	OpenAISession   OpenAISessionApi
	PublicChat      *publicChatApi
	WecomBot        *wecomBotApi
	FeishuBot       *feishuBotApi
}
