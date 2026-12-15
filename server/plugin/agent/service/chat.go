package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/datatypes"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/sandbox"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/skills"
	tools "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

// 服务层实例
var serviceAgentSession = new(as)

// --- SSE 相关 ---

var agentCache = &sync.Map{} // 使用 sync.Map 处理并发

// LLM价格常量
const (
	// LLM每百万tokens的价格（单位：积分）
	LLMCost = 1 // 可根据实际定价调整
	// 最小积分消耗
	MinPoints = 1.0
)

// AgentSSEHandler 处理Agent聊天的SSE请求
// 改为直接接收必要参数，而非从请求中提取
func AgentSSEHandler(c *gin.Context, info request.ChatRequest) {
	// 初始化sse，用sse对话
	srw, ok := agent_builder.NewSSEResponseWriter(c.Writer)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	// 注入登录用户身份：供会话感知型工具在深层调用点拿到 userID/orgID(向子 agent 传递)。
	ctx = tools.WithEnterpriseScope(ctx, sys_utils.GetUserID(c), sys_utils.GetUserAuthorityId(c), sys_utils.GetTenantId(c), sys_utils.GetOrgId(c))

	var sessionResult agent_builder.SessionResult
	var oldMsgs []*schema.Message

	// 确保claims正确传递
	claims, claimsErr := sys_utils.GetClaims(c)
	if claimsErr != nil {
		global.GVA_LOG.Warn("无法获取用户claims", zap.Error(claimsErr))
	}

	// 根据claims状态决定如何创建会话
	if claims != nil && claims.BaseClaims.ID > 0 {

		// Fix: 使用显式用户ID创建会话，确保与用户绑定
		// 原问题：通过空SessionID创建的会话没有正确绑定用户ID，导致在会话列表中看不到
		// 解决方法：从claims中直接获取userID并用于创建会话，不依赖于gin上下文的传递
		customCreateFunc := func(ginCtx *gin.Context, req request.AgentSessionCreate) (string, error) {
			// 直接在会话创建时使用从claims获取的用户ID
			uuidStr := uuid.New()
			uuidStrStr := uuidStr.String()
			agentUUID, parseErr := agentuuid.ParseOptional(req.AgentUUID, "agentUUID")
			if parseErr != nil {
				return "", parseErr
			}

			userID := claims.BaseClaims.ID

			as := &model.AgentSession{
				SessionID: &uuidStr,
				CreatedBy: &userID,
				AgentUUID: agentUUID,
				TenantID:  sys_utils.Pointer(sys_utils.GetTenantId(c)),
				OrgID:     sys_utils.Pointer(sys_utils.GetOrgId(c)),
				IsDebug:   info.IsDebug, // 传递调试标记
			}
			createErr := global.GVA_DB.Create(as).Error
			return uuidStrStr, createErr
		}

		// 使用自定义的会话创建函数
		sessionConfig := agent_builder.SessionHandlerConfig{
			Ctx:               ctx,
			SessionID:         info.SessionID,
			AgentUUID:         info.AgentUUID,
			Writer:            srw,
			GinCtx:            c,
			CreateSessionFunc: customCreateFunc,
			GetHistoryFunc:    AgentMessage.GetHistory,
			HistoryCount:      10,
		}

		sessionResult = agent_builder.HandleSession(sessionConfig)
	} else {

		// 创建带有调试标记的会话创建函数
		createWithDebugFunc := func(ginCtx *gin.Context, req request.AgentSessionCreate) (string, error) {
			uuidStr := uuid.New()
			uuidStrStr := uuidStr.String()
			agentUUID, parseErr := agentuuid.ParseOptional(req.AgentUUID, "agentUUID")
			if parseErr != nil {
				return "", parseErr
			}

			userID := sys_utils.GetUserID(ginCtx)

			as := &model.AgentSession{
				SessionID: &uuidStr,
				CreatedBy: &userID,
				AgentUUID: agentUUID,
				TenantID:  sys_utils.Pointer(sys_utils.GetTenantId(ginCtx)),
				OrgID:     sys_utils.Pointer(sys_utils.GetOrgId(ginCtx)),
				IsDebug:   info.IsDebug, // 传递调试标记
			}
			createErr := global.GVA_DB.Create(as).Error
			return uuidStrStr, createErr
		}

		sessionConfig := agent_builder.SessionHandlerConfig{
			Ctx:               ctx,
			SessionID:         info.SessionID,
			AgentUUID:         info.AgentUUID,
			Writer:            srw,
			GinCtx:            c,
			CreateSessionFunc: createWithDebugFunc,
			GetHistoryFunc:    AgentMessage.GetHistory,
			HistoryCount:      10,
		}

		sessionResult = agent_builder.HandleSession(sessionConfig)
	}

	if !sessionResult.Success {
		// 已经发送过错误消息，直接返回
		return
	}

	// 更新会话ID（可能是新创建的）
	info.SessionID = sessionResult.SessionID
	ctx = agent_builder.WithManagedSession(ctx, info.SessionID, sys_utils.GetOrgId(c), sys_utils.GetTenantId(c), sys_utils.GetUserID(c))
	// 使用历史消息
	oldMsgs = sessionResult.History

	if err := Service.ManagedProject.ValidateSession(ctx, sys_utils.GetOrgId(c), info.AgentUUID, info.SessionID); err != nil {
		global.GVA_LOG.Warn("项目会话校验失败", zap.String("sessionID", info.SessionID), zap.Error(err))
		srw.SendEventHelper(ctx, info.SessionID, "error", agent_builder.SSEMessage{Error: err.Error()})
		return
	}
	// 获取 host 配置（v2 分层）：
	//   - 会话归属项目 → host = 项目「组长」（项目自带的编排人格：组长 prompt + 组长 LLM，无技能/MCP/图像等，
	//     纯协调者）。专家 = 项目关联 agents，由 adk_chat 走 SetSubAgents 挂上，组长按能力动态派活。
	//   - 否则 → 单 agent 独立作答（GetAgentConfig），不挂任何子 agent。
	var runtimeConfig agent_builder.RuntimeConfig
	isProjectSession := false
	if leaderCfg, isProject := Project.GetSessionLeaderConfig(c.Request.Context(), info.SessionID); isProject {
		isProjectSession = true
		if leaderCfg.LLMID == 0 {
			srw.SendEventHelper(c.Request.Context(), info.SessionID, "error", agent_builder.SSEMessage{Error: "项目未配置组长模型，请在项目设置里为组长选择一个 LLM"})
			return
		}
		runtimeConfig = agent_builder.RuntimeConfig{
			ManagedBy:    leaderCfg.ManagedBy,
			LLMID:        leaderCfg.LLMID,
			SystemPrompt: leaderCfg.SystemPrompt,
			AgentName:    strings.TrimSpace(leaderCfg.ProjectName + " 组长"),
		}
		if leaderCfg.ManagedBy == "operations_analysis" {
			experts, availability, err := Service.ManagedProject.ReadyExperts(ctx, leaderCfg.ProjectID)
			if err != nil {
				global.GVA_LOG.Warn("读取项目专家失败", zap.Uint("projectID", leaderCfg.ProjectID), zap.Error(err))
				srw.SendEventHelper(ctx, info.SessionID, "error", agent_builder.SSEMessage{Error: "读取项目专家失败"})
				return
			}
			runtimeConfig.ManagedExperts = experts
			runtimeConfig.SystemPrompt += "\n本项目专家状态（未就绪成员不可派发，需告知用户配置）：\n" + availability
		}
	} else {
		var cfgErr error
		runtimeConfig, cfgErr = agent_builder.GetAgentConfig(ctx, info.AgentUUID)
		if cfgErr != nil {
			srw.SendEventHelper(c.Request.Context(), info.SessionID, "error", agent_builder.SSEMessage{Error: fmt.Sprintf("获取代理配置失败: %v", cfgErr)})
			return
		}
	}

	// 可选业务插件可在此安全替换运行配置。批注式智能体只替换已授权
	// 会话所绑定版本的提示词；任何绑定错误都中止回答，绝不回退占位提示词。
	overrideResult, overrideErr := ApplyRuntimeConfigOverrides(RuntimeConfigOverrideInput{
		Context: c.Request.Context(), SessionID: info.SessionID, AgentUUID: info.AgentUUID,
		TenantID: sys_utils.GetTenantId(c), UserID: sys_utils.GetUserID(c), OrgID: sys_utils.GetOrgId(c),
		IsProject: isProjectSession,
	}, runtimeConfig)
	if overrideErr != nil {
		srw.SendEventHelper(c.Request.Context(), info.SessionID, "error", agent_builder.SSEMessage{Error: fmt.Sprintf("加载批注式智能体提示词版本失败: %v", overrideErr)})
		return
	}
	runtimeConfig = overrideResult.Config
	redactSystemPromptLog := overrideResult.RedactSystemPrompt || runtimeConfig.ManagedBy == "operations_analysis"

	// 模型 override：用户在输入框切换了模型(info.LLMID>0)，覆盖默认模型(agent / 项目组长)。
	// 对单 agent 与项目组长两条链路都适用。
	if info.LLMID != nil && *info.LLMID > 0 {
		runtimeConfig.LLMID = *info.LLMID
		// 会话尚未保存过模型时（典型：新对话落地页选完模型发首条消息），把本次选择持久化为会话模型，
		// 否则前端组件在会话创建瞬间重挂载会丢掉本地选择，第二轮开始静默换回默认模型。
		// 只在 llm_id 为空时写入：会话内后续切换由 updateAgentSession 显式落库，这里不覆盖。
		if err := global.GVA_DB.Model(&model.AgentSession{}).
			Where("session_id = ? AND llm_id IS NULL", info.SessionID).
			Update("llm_id", *info.LLMID).Error; err != nil {
			global.GVA_LOG.Warn("持久化会话模型失败", zap.String("sessionID", info.SessionID), zap.Error(err))
		}
	}

	if runtimeConfig.ManagedBy == "operations_analysis" {
		if err := agent_builder.ValidateManagedRuntime(ctx, info.AgentUUID, runtimeConfig.LLMID, sys_utils.GetOrgId(c)); err != nil {
			global.GVA_LOG.Warn("分析员运行配置不可用", zap.String("agentUUID", info.AgentUUID), zap.Uint("orgID", sys_utils.GetOrgId(c)), zap.Error(err))
			srw.SendEventHelper(ctx, info.SessionID, "error", agent_builder.SSEMessage{Error: err.Error()})
			return
		}

	}

	// 开场变量：首条消息携带的变量值持久化到会话，之后每轮用会话存值渲染提示词 {{key}}。
	// 项目组长链路无变量定义，ApplyVariables 为 no-op。放在 MergeContext / artifacts 拼接之前，
	// 只渲染 agent 自己的提示词，不误伤后拼进来的项目指令等内容。
	// 有变量定义时追加「变量协议」：模型优先从对话推断缺失值(推断出即调 save_variables 落库)，
	// 确定不了才用 render_ui 的 question 组件向用户提问 —— 对话中心不放静态表单，全靠这条链路。
	sessionVars := resolveSessionVariables(c.Request.Context(), info.SessionID, info.Variables)
	runtimeConfig.ApplyVariables(sessionVars)
	if len(runtimeConfig.Variables) > 0 {
		runtimeConfig.SystemPrompt += agent_builder.BuildVariablesProtocol(runtimeConfig.Variables, sessionVars)
	}

	// 注入项目上下文（仅当会话归属某项目时生效）：项目指令 + 项目记忆拼进 system prompt，项目知识库并入向量检索
	runtimeConfig.KnowledgeIDs, runtimeConfig.SystemPrompt = Project.MergeContext(
		c.Request.Context(), info.SessionID, runtimeConfig.KnowledgeIDs, runtimeConfig.SystemPrompt,
	)

	// 注入用户全局记忆（类 Claude Memory，跨所有会话）：记忆关闭/为空时为 no-op
	runtimeConfig.SystemPrompt = UserMemory.MergePrompt(
		c.Request.Context(), sys_utils.GetUserID(c), sys_utils.GetTenantId(c), info.SessionID, runtimeConfig.SystemPrompt,
	)

	// 注入「本会话已有 artifacts」上下文：让模型在后续轮次能复用 id 做 update/rewrite(跨轮迭代/版本切换)，
	// 而不是每次改动都新建一个 artifact。
	runtimeConfig.SystemPrompt += Service.Artifact.BuildContextPrompt(c.Request.Context(), info.SessionID)

	// 注入交付纪律：思考只规划不打草稿、多交付物逐个完成且每步间汇报进展(对齐 Claude 的交错式体验)。
	runtimeConfig.SystemPrompt += agent_builder.DeliveryDisciplinePrompt
	runtimeConfig.SystemPrompt += agent_builder.ToneBaselinePrompt

	// 对话压缩：用「模型上下文窗口」做 token 预算，从最新往回装满；超出的最旧消息蒸馏成「前情提要」
	// 缓存进会话(增量)。替代写死的「末 10 条」——既不失忆，也按各模型窗口自适应。
	{
		maxOut := 0
		if runtimeConfig.ModelConfig.MaxCompletionTokens != nil {
			maxOut = *runtimeConfig.ModelConfig.MaxCompletionTokens
		}
		if compacted, cerr := AgentMessage.GetCompactedHistory(
			c.Request.Context(), info.SessionID, runtimeConfig.LLMID, maxOut, runtimeConfig.SystemPrompt,
		); cerr != nil {
			global.GVA_LOG.Warn("对话压缩失败，回退原历史", zap.Error(cerr), zap.String("sessionID", info.SessionID))
		} else {
			// 压缩历史直接来自 DB 行(保留了 file_url 分片)，必须再过一次降级，
			// 否则原生 Claude/Gemini 协议对历史里的 file_url 会报 not supported
			agent_builder.ProcessHistoryMessages(c.Request.Context(), compacted)
			oldMsgs = compacted
		}
	}

	// 个人技能全局加载：用户在「自定义」创建的个人技能自动在其所有会话生效（与 agent 勾选的技能合并去重）
	runtimeConfig.SkillNames = Service.AgentSkill.MergePersonalSkillNames(c, runtimeConfig.SkillNames)

	// 会话级临时启用(输入框「+」菜单勾选)：技能名 / 连接器(MCP)ID 叠加到 agent 配置之上，仅本会话生效。
	runtimeConfig.SkillNames = mergeUniqueStrings(runtimeConfig.SkillNames, info.SessionSkillNames)
	runtimeConfig.McpIDs = mergeUniqueUints(runtimeConfig.McpIDs, info.SessionMcpIDs)

	// 联网搜索开关：请求带 false → 本会话关闭(不挂 web_search 工具)；nil/true = 默认开启。经 ctx 传给 GetAgentTools。
	webSearchOn := info.WebSearch == nil || *info.WebSearch
	ctx = tools.WithWebSearch(ctx, webSearchOn)

	// 运行环境注入：当前日期 + (开启时)联网搜索调用纪律。不告知日期模型意识不到知识过时，从不主动搜索。
	runtimeConfig.SystemPrompt += agent_builder.BuildRuntimeEnvPrompt(webSearchOn)

	// 代码沙箱开关：会话级(输入框「+」菜单)显式开/关优先，否则跟随 agent 默认(EnableSandbox)。
	// 需沙箱已配置(config.enabled + 私钥有效)才真正挂载工具。
	// 代码沙箱默认开启(对齐 Claude 的分析工具——模型需要算/画/跑脚本时自动调用，无需手动开)。
	// 会话级可显式关闭(info.Sandbox=false)。需沙箱已配置。
	sandboxOn := (info.Sandbox == nil || *info.Sandbox) && sandbox.Available()
	ctx = tools.WithSandbox(ctx, sandboxOn)
	if sandboxOn {
		runtimeConfig.SystemPrompt += tools.SandboxRuntimePrompt
		// 技能自带文件：把本会话已启用技能的文件写入沙箱 /skills/<slug>/(幂等去重、best-effort、带超时)，
		// 使技能说明里的“运行自带脚本”可落地。放在跑模型前，保证工具调用时文件已就绪。
		materializeSkillFilesToSandbox(ctx, info.SessionID, runtimeConfig.SkillNames)
	}

	// 浏览器默认开启(对齐代码沙箱——"帮我打开某网站/查资料/在页面上操作"时自动浏览，无需手动开)。
	// 会话级可显式关闭(info.Browser=false)。需沙箱已配置。
	browserOn := (info.Browser == nil || *info.Browser) && sandbox.Available()
	ctx = tools.WithBrowser(ctx, browserOn)
	if browserOn {
		runtimeConfig.SystemPrompt += tools.BrowserRuntimePrompt
		// 直播面板由前端在检测到 browser_* 工具调用时自动打开(见 use-chat-sse)，
		// 通过 GET /agent/browserLiveView 现拉票据——不再每轮下发 vnc 事件。
	}

	// 生图能力：注入"本会话已生成的图片"URL，让跨轮改图能引用上一版图(结果内联在对话，URL 不进文本历史)。
	// 开关：agent 自己配了生图模型，或业务插件(ai_image_gen)给该固定 agent 注册了聊天生图工具。
	imageChatOn := (runtimeConfig.ImageGenLLMID != nil && *runtimeConfig.ImageGenLLMID > 0) ||
		ChatImageEnabled(info.AgentUUID)
	if imageChatOn {
		runtimeConfig.SystemPrompt += buildRecentImagesPrompt(info.SessionID, sys_utils.GetUserID(c))
		// 用户本轮引用/上传的图片(消息里的 image 附件)是明确的改图基准，优先级高于"最近生成图"列表——
		// 否则模型可能拿最新那张改，而非用户点「引用」指定的那张。
		if urls := userMessageImageURLs(info.Content); len(urls) > 0 {
			runtimeConfig.SystemPrompt += buildQuotedImagesPrompt(urls)
		}
	}

	// 创作模式：给模型追加系统级引导——本轮直接产出该模态，不闲聊反问。
	// 图片模式仅当 agent 配了生图模型才生效；视频模式仅当创作助手(挂了 video_generator)才有意义。
	switch info.CreationMode {
	case "image":
		if imageChatOn {
			runtimeConfig.SystemPrompt += "\n\n【当前为图片创作模式】用户本轮的诉求是生成/修改图片：直接调用 image_generator 工具完成，" +
				"不要反问确认、不要输出与生图无关的长篇内容；关键信息缺失时用合理默认值补全；" +
				"用户消息中的 [主体#id 名称] 标记必须转成工具的 subject_ids 参数。"
		}
		// case "video" / "music" / "voice" / "digital_human"：
		// 多模态创作模式属于 ai_image_gen / music / digital_human 等业务插件，
		// 纯净版对应工具未挂载，这些模式分支已移除（mode 传进来也只走默认路径）。
	}

	// 调试日志：打印Agent配置
	global.GVA_LOG.Info("Agent配置",
		zap.String("sessionID", info.SessionID),
		zap.Uint("llmID", runtimeConfig.LLMID),
		zap.Any("knowledgeIDs", runtimeConfig.KnowledgeIDs),
		zap.Any("mcpIDs", runtimeConfig.McpIDs),
		zap.Any("skillNames", runtimeConfig.SkillNames),
		zap.Any("imageGenLLMID", runtimeConfig.ImageGenLLMID),
		zap.String("systemPromptPrefix", func() string {
			if redactSystemPromptLog {
				return "[REDACTED: versioned prompt]"
			}
			if len(runtimeConfig.SystemPrompt) > 100 {
				return runtimeConfig.SystemPrompt[:100] + "..."
			}
			return runtimeConfig.SystemPrompt
		}()))

	// 获取代理工具，并处理可能的错误
	toolsList, err := tools.GetAgentTools(
		ctx,
		runtimeConfig.KnowledgeIDs,
		runtimeConfig.McpIDs,
		runtimeConfig.SkillNames,
		runtimeConfig.ImageGenLLMID,
		runtimeConfig.WorkflowIDs,
		runtimeConfig.EnableUI,
	)

	if err != nil {
		srw.SendEventHelper(ctx, info.SessionID, "error", agent_builder.SSEMessage{Error: fmt.Sprintf("获取工具失败: %v", err)})
		return
	}
	defer tools.CleanupTools(toolsList.Tools)

	// 注入 Claude 式 artifacts 工具(create/update/rewrite)：闭包捕获 sessionID，落库版本栈。
	// 桥(adk_stream.go)按工具名 == "artifact" 拦截结果，下发 SSE "artifact" 事件 + 落指针消息。
	toolsList.Tools = append(toolsList.Tools, buildArtifactTool(info.SessionID))

	// 代码沙箱工具(code_interpreter/shell/file)：会话感知，sessionID 用于内核/命令状态跨轮保留。
	// 仅登录聊天路径启用；公开页/机器人不挂(任意代码执行属高权限能力)。
	if sandboxOn {
		toolsList.Tools = append(toolsList.Tools, tools.CreateSandboxTools(info.SessionID)...)
	}

	// 浏览器工具(browser_navigate/view/click/type/scroll/screenshot)：会话开启浏览器时挂载。
	if browserOn {
		toolsList.Tools = append(toolsList.Tools, tools.CreateBrowserTools(info.SessionID)...)
	}

	// 注入 save_variables 工具(仅当 agent 定义了变量)：模型推断出变量值后落库到会话。
	if len(runtimeConfig.Variables) > 0 {
		toolsList.Tools = append(toolsList.Tools, buildSaveVariablesTool(info.SessionID, runtimeConfig.Variables))
	}

	// 定时任务创建工具(类 Claude「Create with Claude」)：对话里引导用户敲定后一键创建，
	// 也支持任意会话里直接说「帮我建个每天9点的简报任务」。仅登录聊天路径挂载。
	toolsList.Tools = append(toolsList.Tools, buildScheduledTaskTool(
		sys_utils.GetUserID(c), sys_utils.GetTenantId(c), sys_utils.GetOrgId(c), info.AgentUUID,
	))

	// render_ui 换成会话感知版本：question 走提问面板，其余大块 UI 作为「造物」进右侧面板。
	replaceRenderUITool(ctx, toolsList.Tools, info.SessionID)

	// image_generator 换成会话感知版：产物落 image artifact(版本栈=生成历史) + @主体按组织解析 + 按用户/组织计费。
	replaceImageGeneratorTool(ctx, toolsList.Tools, info.SessionID, sys_utils.GetUserID(c), sys_utils.GetOrgId(c))

	// 创作助手：追加多模态生成工具(视频等，按默认模型是否配置决定可用性)。
	if info.AgentUUID == CreationAgentUUID {
		toolsList.Tools = appendCreationMediaTools(ctx, toolsList.Tools, info.SessionID, sys_utils.GetUserID(c), sys_utils.GetOrgId(c))
	}

	// 自定义智能体选择了图片模型时，由 ai_image_gen 插件构造会话感知的 image_generator。
	// 通用助手/创作助手已有固定 provider，不能重复挂载同名工具。
	toolsList.Tools = appendConfiguredImageTools(
		ctx,
		toolsList.Tools,
		info.SessionID,
		sys_utils.GetUserID(c),
		sys_utils.GetOrgId(c),
		runtimeConfig.ImageGenLLMID,
		ChatImageEnabled(info.AgentUUID),
	)

	// 业务插件注册的固定 agent 专属工具(由各插件在自己的 initialize 里注册)。
	// 由业务插件 initialize 阶段 RegisterAgentToolProvider 注入，agent 插件不反向依赖业务插件。
	if provider := AgentToolProviderFor(info.AgentUUID); provider != nil {
		toolsList.Tools = append(toolsList.Tools, provider(ctx, info.SessionID, sys_utils.GetUserID(c), sys_utils.GetOrgId(c))...)
	}

	// 修复工具schema，确保符合OpenAI API要求
	toolsList = agent_builder.FixToolSchemas(ctx, toolsList)

	// 调试日志：打印工具列表
	if len(toolsList.Tools) > 0 {
		global.GVA_LOG.Info("工具列表配置",
			zap.String("sessionID", info.SessionID),
			zap.Int("toolCount", len(toolsList.Tools)))
		for i, t := range toolsList.Tools {
			toolInfo, _ := t.Info(ctx)
			if toolInfo != nil {
				global.GVA_LOG.Info("工具详情",
					zap.Int("index", i),
					zap.String("name", toolInfo.Name))
			}
		}
	} else {
		global.GVA_LOG.Warn("工具列表为空", zap.String("sessionID", info.SessionID))
	}

	// 处理用户输入内容，使用ProcessUserContent函数
	originalMessage, processedMessage := agent_builder.ProcessUserContent(ctx, info.Content, info.SessionID, srw)
	// 保存原始用户消息到数据库，而不是处理后的消息
	AgentMessage.SaveAgentMessage(c.Request.Context(), info.SessionID, originalMessage)

	// 调试日志：打印用户输入
	global.GVA_LOG.Info("用户输入内容",
		zap.String("sessionID", info.SessionID),
		zap.String("content", processedMessage.Content),
		zap.Int("multiContentLen", len(processedMessage.MultiContent)),
		zap.Any("multiContent", processedMessage.MultiContent))

	// 视觉转述桥：主模型不识图(如 DeepSeek)时，用「默认视觉模型」把历史+当轮消息里的图片
	// 转述成文字替换掉，保证对话不因图片断流。支持视觉的模型零开销跳过。
	agent_builder.BridgeVisionMessages(ctx, runtimeConfig.LLMID, append(append([]*schema.Message{}, oldMsgs...), processedMessage))

	// Eino ADK 为唯一运行时：会话/配置/工具/用户输入已解析完毕，交由 ADK 链路处理。
	// runADKChat 内部已负责落库、标题、积分以及 Project.AutoExtractMemoryAsync。
	global.GVA_LOG.Info("使用 ADK 运行时处理对话", zap.String("sessionID", info.SessionID))
	runADKChat(c, ctx, srw, info, &runtimeConfig, toolsList, oldMsgs, processedMessage)
}

// resolveSessionVariables 解析会话的开场变量值：请求带了新值(非空)就持久化覆盖到会话，
// 否则读会话里已存的值。持久化失败只告警不阻断——本轮仍用请求里的值渲染。
func resolveSessionVariables(ctx context.Context, sessionID string, incoming map[string]string) map[string]string {
	if sessionID == "" {
		return incoming
	}
	if len(incoming) > 0 {
		jm := make(datatypes.JSONMap, len(incoming))
		for k, v := range incoming {
			jm[k] = v
		}
		if err := global.GVA_DB.WithContext(ctx).Model(&model.AgentSession{}).
			Where("session_id = ?", sessionID).Update("variables", jm).Error; err != nil {
			global.GVA_LOG.Warn("保存会话开场变量失败", zap.Error(err), zap.String("sessionID", sessionID))
		}
		return incoming
	}
	var sess model.AgentSession
	if err := global.GVA_DB.WithContext(ctx).Select("variables").
		Where("session_id = ?", sessionID).First(&sess).Error; err != nil {
		return nil
	}
	if len(sess.Variables) == 0 {
		return nil
	}
	values := make(map[string]string, len(sess.Variables))
	for k, v := range sess.Variables {
		if s, ok := v.(string); ok {
			values[k] = s
		} else if v != nil {
			values[k] = fmt.Sprintf("%v", v)
		}
	}
	return values
}

// mergeUniqueStrings 把 extra 追加到 base 之上并去重(保序)。空/重复项忽略。
// 用于会话级临时启用的技能名叠加到 agent 配置之上。
func mergeUniqueStrings(base, extra []string) []string {
	if len(extra) == 0 {
		return base
	}
	seen := make(map[string]struct{}, len(base)+len(extra))
	out := make([]string, 0, len(base)+len(extra))
	for _, s := range append(append([]string{}, base...), extra...) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// materializeSkillFilesToSandbox 把已启用技能物化成沙箱里的完整技能目录 /skills/<slug>/：
// SKILL.md(frontmatter + 技能正文，Claude 技能包约定) + 自带文件树。
// best-effort：整体带 20s 超时、单文件失败只记日志；无沙箱客户端时静默跳过。
func materializeSkillFilesToSandbox(ctx context.Context, sessionID string, skillNames []string) {
	client := sandbox.ForSession(ctx, sessionID)
	if client == nil || len(skillNames) == 0 {
		return
	}
	mctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	for _, name := range skillNames {
		detail, err := skills.GetSkill(mctx, name)
		if err != nil || (len(detail.Files) == 0 && strings.TrimSpace(detail.Content) == "") {
			continue
		}
		inputs := make([]sandbox.SkillFileInput, 0, len(detail.Files)+1)
		// SKILL.md = 技能正文(带 name/description frontmatter)，让沙箱目录成为自包含的 Claude 式技能包：
		// 脚本可相对引用同目录资源，模型也可在沙箱里重读技能说明。
		if strings.TrimSpace(detail.Content) != "" {
			skillMD := "---\nname: " + detail.Name + "\ndescription: " + strings.ReplaceAll(detail.Description, "\n", " ") + "\n---\n\n" + detail.Content
			inputs = append(inputs, sandbox.SkillFileInput{Path: "SKILL.md", Content: skillMD})
		}
		for _, f := range detail.Files {
			inputs = append(inputs, sandbox.SkillFileInput{Path: f.Path, Content: f.Content})
		}
		client.MaterializeSkillFiles(mctx, detail.Name, inputs)
	}
}

// mergeUniqueUints 把 extra 追加到 base 之上并去重(保序)。0 值忽略。
// 用于会话级临时启用的连接器(MCP)ID 叠加到 agent 配置之上。
func mergeUniqueUints(base, extra []uint) []uint {
	if len(extra) == 0 {
		return base
	}
	seen := make(map[uint]struct{}, len(base)+len(extra))
	out := make([]uint, 0, len(base)+len(extra))
	for _, v := range append(append([]uint{}, base...), extra...) {
		if v == 0 {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
