package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	entities := []model.SysApi{
		// Agent管理 - 写操作（需要操作记录）
		{Path: "/agent/createAgent", Description: "创建Agent", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/deleteAgent", Description: "删除Agent", ApiGroup: "Agent管理", Method: "DELETE"},
		{Path: "/agent/updateAgent", Description: "更新Agent", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/copyAgent", Description: "复制Agent", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/generatePrompt", Description: "生成提示词", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/generateCapability", Description: "生成能力声明", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/generateInputGuide", Description: "生成输入引导", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/backfillInputGuides", Description: "批量补全输入引导", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/setAgentOrgGrants", Description: "设置助理组织分配", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/setAgentMemberGrants", Description: "设置助理成员白名单", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/getWorkbench", Description: "工作台聚合", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getOrgGrantedAgents", Description: "本组织获配助理", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getAgentOrgGrants", Description: "某助理获配组织", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getAgentMemberGrants", Description: "某助理成员白名单", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/browserLiveView", Description: "浏览器实时观看链接", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/chat/cancel", Description: "停止生成", ApiGroup: "Agent管理", Method: "POST"},

		// Agent管理 - 读操作（需要鉴权）
		{Path: "/agent/getAgentById", Description: "根据ID获取Agent", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getDefaultAgent", Description: "获取通用助手", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getCreationAgent", Description: "获取创作助手", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getAgentList", Description: "获取Agent列表", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getAgentTagGroups", Description: "按标签分组获取Agent", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getAgentCategoryGroups", Description: "按一级分类分组获取Agent", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getSkillList", Description: "获取可用技能列表", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/getSessionExperts", Description: "获取会话可@的专家列表", ApiGroup: "Agent管理", Method: "GET"},

		// Agent一级分类管理。写操作由 API 层二次限制为精确的分类管理员角色。
		{Path: "/agent/category/getAgentCategoryList", Description: "获取Agent一级分类", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/category/assignAgentCategory", Description: "批量设置Agent一级分类", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/category/createAgentCategory", Description: "创建Agent一级分类", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/category/updateAgentCategory", Description: "更新Agent一级分类", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/category/deleteAgentCategory", Description: "删除Agent一级分类", ApiGroup: "Agent管理", Method: "DELETE"},
		{Path: "/agent/category/reorderAgentCategories", Description: "调整Agent一级分类顺序", ApiGroup: "Agent管理", Method: "PUT"},

		// Agent消息管理 - 写操作（需要操作记录）
		{Path: "/agent/message/createAgentMessage", Description: "创建Agent消息", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/message/updateAgentMessage", Description: "更新Agent消息", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/message/deleteAgentMessage", Description: "删除Agent消息", ApiGroup: "Agent管理", Method: "DELETE"},
		{Path: "/agent/message/deleteAgentMessageByIds", Description: "批量删除Agent消息", ApiGroup: "Agent管理", Method: "DELETE"},

		// Agent消息管理 - 读操作（需要鉴权）
		{Path: "/agent/message/getAgentMessageList", Description: "获取Agent消息列表", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/message/getMessageHistory", Description: "获取消息历史", ApiGroup: "Agent管理", Method: "GET"},

		// Agent会话管理 - 写操作（需要操作记录）
		{Path: "/agent/session/createAgentSession", Description: "创建Agent会话", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/session/updateAgentSession", Description: "更新Agent会话", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/session/markSessionRead", Description: "标记会话已读(清未读点)", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/session/deleteAgentSession", Description: "删除Agent会话", ApiGroup: "Agent管理", Method: "DELETE"},
		{Path: "/agent/session/deleteAgentSessionByIDs", Description: "批量删除Agent会话", ApiGroup: "Agent管理", Method: "DELETE"},

		// Agent会话管理 - 读操作（需要鉴权）
		{Path: "/agent/session/getAgentSessionList", Description: "获取Agent会话列表", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/session/getAgentSessionBySessionID", Description: "根据会话ID获取会话", ApiGroup: "Agent管理", Method: "GET"},

		// Agent会话审计与分享治理
		{Path: "/agent/audit/getSessionAuditList", Description: "获取会话审计列表", ApiGroup: "Agent审计", Method: "GET"},
		{Path: "/agent/audit/getSessionAuditDetail", Description: "获取会话审计详情", ApiGroup: "Agent审计", Method: "GET"},
		{Path: "/agent/audit/createSessionShare", Description: "创建会话分享", ApiGroup: "Agent审计", Method: "POST"},
		{Path: "/agent/audit/getSessionShareList", Description: "获取会话分享列表", ApiGroup: "Agent审计", Method: "GET"},
		{Path: "/agent/audit/getMySessionShareList", Description: "获取我的会话分享列表", ApiGroup: "Agent审计", Method: "GET"},
		{Path: "/agent/audit/revokeSessionShare", Description: "撤销会话分享", ApiGroup: "Agent审计", Method: "POST"},
		{Path: "/agent/audit/revokeMySessionShare", Description: "撤销我的会话分享", ApiGroup: "Agent审计", Method: "POST"},

		// Agent对外发布（对外共享）
		{Path: "/agent/share/createAgentShare", Description: "创建对外发布凭证", ApiGroup: "Agent对外发布", Method: "POST"},
		{Path: "/agent/share/updateAgentShare", Description: "更新对外发布凭证", ApiGroup: "Agent对外发布", Method: "PUT"},
		{Path: "/agent/share/revokeAgentShare", Description: "停用对外发布凭证", ApiGroup: "Agent对外发布", Method: "POST"},
		{Path: "/agent/share/deleteAgentShare", Description: "删除对外发布凭证", ApiGroup: "Agent对外发布", Method: "DELETE"},
		{Path: "/agent/share/getAgentShareList", Description: "获取对外发布凭证列表", ApiGroup: "Agent对外发布", Method: "GET"},

		// 公开接口
		{Path: "/agent/chat", Description: "Agent聊天接口", ApiGroup: "Agent管理", Method: "POST"},

		// 项目管理相关API
		{Path: "/agent/createProject", Description: "创建项目", ApiGroup: "智能体项目", Method: "POST"},
		{Path: "/agent/updateProject", Description: "更新项目", ApiGroup: "智能体项目", Method: "PUT"},
		{Path: "/agent/deleteProject", Description: "删除项目", ApiGroup: "智能体项目", Method: "DELETE"},
		{Path: "/agent/getProjectById", Description: "根据UUID获取项目", ApiGroup: "智能体项目", Method: "GET"},
		{Path: "/agent/getProjectList", Description: "获取项目列表", ApiGroup: "智能体项目", Method: "GET"},

		// 项目记忆相关API
		{Path: "/agent/createProjectMemory", Description: "创建项目记忆", ApiGroup: "智能体项目", Method: "POST"},
		{Path: "/agent/updateProjectMemory", Description: "更新项目记忆", ApiGroup: "智能体项目", Method: "PUT"},
		{Path: "/agent/rewriteProjectMemory", Description: "按指令改写项目记忆", ApiGroup: "智能体项目", Method: "POST"},
		{Path: "/agent/deleteProjectMemory", Description: "删除项目记忆", ApiGroup: "智能体项目", Method: "DELETE"},
		{Path: "/agent/getProjectMemoryList", Description: "获取项目记忆列表", ApiGroup: "智能体项目", Method: "GET"},

		// 项目会话相关API
		{Path: "/agent/getProjectSessionList", Description: "获取项目会话列表", ApiGroup: "智能体项目", Method: "GET"},

		// API密钥管理 - 写操作（需要操作记录）
		{Path: "/agent/createApiKey", Description: "创建API密钥", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/updateApiKey", Description: "更新API密钥", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/deleteApiKey", Description: "删除API密钥", ApiGroup: "Agent管理", Method: "DELETE"},

		// API密钥管理 - 读操作（需要鉴权）
		{Path: "/agent/getApiKeyList", Description: "获取API密钥列表", ApiGroup: "Agent管理", Method: "GET"},

		// Agent标签管理 - 写操作（需要操作记录）
		{Path: "/agent/tag/createAgentTag", Description: "创建Agent标签", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/tag/updateAgentTag", Description: "更新Agent标签", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/tag/deleteAgentTag", Description: "删除Agent标签", ApiGroup: "Agent管理", Method: "DELETE"},
		{Path: "/agent/tag/deleteAgentTagByIds", Description: "批量删除Agent标签", ApiGroup: "Agent管理", Method: "DELETE"},

		// Agent标签管理 - 读操作（需要鉴权）
		{Path: "/agent/tag/getAgentTag", Description: "获取Agent标签", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/tag/getAgentTagList", Description: "获取Agent标签列表", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/tag/getAllAgentTags", Description: "获取所有Agent标签", ApiGroup: "Agent管理", Method: "GET"},

		// Agent技能管理 - 写操作（需要操作记录）
		{Path: "/agent/skill/createAgentSkill", Description: "创建Agent技能", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/skill/updateAgentSkill", Description: "更新Agent技能", ApiGroup: "Agent管理", Method: "PUT"},
		{Path: "/agent/skill/deleteAgentSkill", Description: "删除Agent技能", ApiGroup: "Agent管理", Method: "DELETE"},
		{Path: "/agent/skill/deleteAgentSkillByIds", Description: "批量删除Agent技能", ApiGroup: "Agent管理", Method: "DELETE"},
		{Path: "/agent/skill/assignAgentSkillCategory", Description: "批量归类Agent技能", ApiGroup: "Agent管理", Method: "PUT"},

		// Agent技能管理 - 读操作（需要鉴权）
		{Path: "/agent/skill/getAgentSkill", Description: "获取Agent技能", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/skill/getAgentSkillList", Description: "获取Agent技能列表", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/skill/getAllAgentSkills", Description: "获取全部Agent技能", ApiGroup: "Agent管理", Method: "GET"},

		// OpenAI兼容接口 - 使用API密钥认证（公开接口，不需要JWT）
		{Path: "/agent/v1/chat/completions", Description: "OpenAI兼容聊天完成接口", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/v1/getSessionsList", Description: "OpenAI兼容获取会话列表", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/v1/getSessionMessagesList", Description: "OpenAI兼容获取会话消息列表", ApiGroup: "Agent管理", Method: "GET"},
		{Path: "/agent/v1/updateSession", Description: "OpenAI兼容更新会话", ApiGroup: "Agent管理", Method: "POST"},
		{Path: "/agent/v1/deleteSession", Description: "OpenAI兼容删除会话", ApiGroup: "Agent管理", Method: "DELETE"},

		// MCP服务管理（融合到 Agent）- 写操作
		{Path: "/MCP/createMcpServer", Description: "新增MCP服务配置", ApiGroup: "Agent-MCP服务", Method: "POST"},
		{Path: "/MCP/updateMcpServer", Description: "更新MCP服务配置", ApiGroup: "Agent-MCP服务", Method: "PUT"},
		{Path: "/MCP/deleteMcpServer", Description: "删除MCP服务配置", ApiGroup: "Agent-MCP服务", Method: "DELETE"},
		{Path: "/MCP/deleteMcpServerByIds", Description: "批量删除MCP服务配置", ApiGroup: "Agent-MCP服务", Method: "DELETE"},
		{Path: "/MCP/refreshMcpServer", Description: "刷新MCP服务配置", ApiGroup: "Agent-MCP服务", Method: "POST"},

		// MCP服务管理（融合到 Agent）- 读操作
		{Path: "/MCP/getMcpServer", Description: "根据ID获取MCP服务配置", ApiGroup: "Agent-MCP服务", Method: "GET"},
		{Path: "/MCP/getMcpServerList", Description: "获取MCP服务配置列表", ApiGroup: "Agent-MCP服务", Method: "GET"},
		{Path: "/MCP/getAllMCPType", Description: "获取所有MCP类型", ApiGroup: "Agent-MCP服务", Method: "GET"},

		// 提示词优化器（移植自 prompt-optimizer）
		{Path: "/agent/promptOptimize/optimize", Description: "优化提示词", ApiGroup: "Agent-提示词优化", Method: "POST"},
		{Path: "/agent/promptOptimize/optimizeStream", Description: "流式优化提示词", ApiGroup: "Agent-提示词优化", Method: "POST"},
		{Path: "/agent/promptOptimize/iterate", Description: "迭代优化提示词", ApiGroup: "Agent-提示词优化", Method: "POST"},
		{Path: "/agent/promptOptimize/iterateStream", Description: "流式迭代提示词", ApiGroup: "Agent-提示词优化", Method: "POST"},
		{Path: "/agent/promptOptimize/compareTest", Description: "提示词对比测试", ApiGroup: "Agent-提示词优化", Method: "POST"},
		{Path: "/agent/promptOptimize/compareTestStream", Description: "提示词对比测试(流式)", ApiGroup: "Agent-提示词优化", Method: "POST"},
		{Path: "/agent/promptOptimize/templateList", Description: "获取优化模板列表", ApiGroup: "Agent-提示词优化", Method: "GET"},
		{Path: "/agent/promptOptimize/enabledTemplates", Description: "获取启用优化模板", ApiGroup: "Agent-提示词优化", Method: "GET"},
		{Path: "/agent/promptOptimize/createTemplate", Description: "创建优化模板", ApiGroup: "Agent-提示词优化", Method: "POST"},
		{Path: "/agent/promptOptimize/updateTemplate", Description: "更新优化模板", ApiGroup: "Agent-提示词优化", Method: "PUT"},
		{Path: "/agent/promptOptimize/deleteTemplate", Description: "删除优化模板", ApiGroup: "Agent-提示词优化", Method: "DELETE"},
		{Path: "/agent/promptOptimize/createFavorite", Description: "收藏优化结果", ApiGroup: "Agent-提示词优化", Method: "POST"},
		{Path: "/agent/promptOptimize/favoriteList", Description: "获取我的收藏", ApiGroup: "Agent-提示词优化", Method: "GET"},
		{Path: "/agent/promptOptimize/deleteFavorite", Description: "删除收藏", ApiGroup: "Agent-提示词优化", Method: "DELETE"},

		// Artifacts(Claude 式 artifact 只读接口)
		{Path: "/agent/artifact/listBySession", Description: "列出会话artifacts", ApiGroup: "Agent-Artifact", Method: "GET"},
		{Path: "/agent/artifact/getArtifact", Description: "获取artifact当前版本", ApiGroup: "Agent-Artifact", Method: "GET"},
		{Path: "/agent/artifact/getArtifactVersions", Description: "获取artifact版本列表", ApiGroup: "Agent-Artifact", Method: "GET"},
		{Path: "/agent/artifact/listMine", Description: "列出我的artifacts", ApiGroup: "Agent-Artifact", Method: "GET"},
		{Path: "/agent/artifact/publish", Description: "发布artifact", ApiGroup: "Agent-Artifact", Method: "POST"},
		{Path: "/agent/artifact/unpublish", Description: "取消分享artifact", ApiGroup: "Agent-Artifact", Method: "POST"},
		{Path: "/agent/artifact/getPublicArtifact", Description: "公开获取已分享artifact", ApiGroup: "Agent-Artifact", Method: "GET"},

		// 飞书机器人（智能体/项目一键对接飞书自建应用）
		{Path: "/agent/feishu/bot/createFeishuBot", Description: "创建飞书机器人绑定", ApiGroup: "Agent-飞书机器人", Method: "POST"},
		{Path: "/agent/feishu/bot/updateFeishuBot", Description: "更新飞书机器人绑定", ApiGroup: "Agent-飞书机器人", Method: "POST"},
		{Path: "/agent/feishu/bot/deleteFeishuBot", Description: "删除飞书机器人绑定", ApiGroup: "Agent-飞书机器人", Method: "POST"},
		{Path: "/agent/feishu/bot/testFeishuBot", Description: "飞书机器人连通自测", ApiGroup: "Agent-飞书机器人", Method: "POST"},
		{Path: "/agent/feishu/bot/getFeishuBotList", Description: "获取飞书机器人绑定列表", ApiGroup: "Agent-飞书机器人", Method: "GET"},
		{Path: "/agent/feishu/bot/getFeishuBot", Description: "获取飞书机器人绑定详情", ApiGroup: "Agent-飞书机器人", Method: "GET"},

		// 企业微信机器人
		{Path: "/agent/wecom/bot/createWecomBot", Description: "创建企微机器人绑定", ApiGroup: "Agent-企微机器人", Method: "POST"},
		{Path: "/agent/wecom/bot/updateWecomBot", Description: "更新企微机器人绑定", ApiGroup: "Agent-企微机器人", Method: "POST"},
		{Path: "/agent/wecom/bot/deleteWecomBot", Description: "删除企微机器人绑定", ApiGroup: "Agent-企微机器人", Method: "POST"},
		{Path: "/agent/wecom/bot/testWecomBot", Description: "企微机器人连通自测", ApiGroup: "Agent-企微机器人", Method: "POST"},
		{Path: "/agent/wecom/bot/getWecomBotList", Description: "获取企微机器人绑定列表", ApiGroup: "Agent-企微机器人", Method: "GET"},
		{Path: "/agent/wecom/bot/getWecomBot", Description: "获取企微机器人绑定详情", ApiGroup: "Agent-企微机器人", Method: "GET"},
	}

	// 清理历史 Agent/MCP 接口记录，再强制按当前配置重建
	global.GVA_DB.Where("api_group IN ?", []string{"Agent管理", "Agent-MCP服务", "MCP服务", "智能体项目", "Agent-提示词优化", "Agent对外发布", "Agent-Artifact", "Agent-飞书机器人", "Agent-企微机器人"}).Delete(&model.SysApi{})
	utils.ForceRegisterApis(entities...)
}
