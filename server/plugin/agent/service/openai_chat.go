package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	tools "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

type OpenAIChatService struct{}

var OpenAIChat = new(OpenAIChatService)

// OpenAIChatRequest 定义OpenAI格式的聊天请求
type OpenAIChatRequest struct {
	Model       string          `json:"model" binding:"required"`
	Messages    []OpenAIMessage `json:"messages" binding:"required"`
	Stream      *bool           `json:"stream,omitempty"`
	SessionID   string          `json:"session_id,omitempty"` // 扩展字段
	MaxTokens   *int            `json:"max_tokens,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
}

// OpenAIMessage 定义OpenAI格式的消息
type OpenAIMessage struct {
	Role    string `json:"role" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// OpenAIStreamChunk 定义OpenAI格式的流式响应块
type OpenAIStreamChunk struct {
	ID      string               `json:"id"`
	Object  string               `json:"object"`
	Created int64                `json:"created"`
	Model   string               `json:"model"`
	Choices []OpenAIStreamChoice `json:"choices"`
	// Usage 仅在流式收尾的最后一个 chunk 携带（choices 为空）；对齐 OpenAI
	// stream_options.include_usage 行为，便于调用方统计 token 成本。
	Usage *OpenAIUsage `json:"usage,omitempty"`
}

// OpenAIStreamChoice 定义OpenAI格式的选择
type OpenAIStreamChoice struct {
	Index        int                `json:"index"`
	Delta        *OpenAIStreamDelta `json:"delta,omitempty"`
	FinishReason *string            `json:"finish_reason"`
}

// OpenAIStreamDelta 定义OpenAI格式的增量内容
type OpenAIStreamDelta struct {
	Role        string             `json:"role,omitempty"`
	Content     string             `json:"content,omitempty"`
	ToolCalls   []OpenAIToolCall   `json:"tool_calls,omitempty"`
	ToolResults []OpenAIToolResult `json:"tool_results,omitempty"`
}

// OpenAIToolCall 定义OpenAI格式的工具调用
type OpenAIToolCall struct {
	ID       string              `json:"id"`
	Type     string              `json:"type"`
	Function OpenAIToolFunction  `json:"function"`
	Metadata *OpenAIToolMetadata `json:"metadata,omitempty"` // 扩展字段
}

// OpenAIToolFunction 定义OpenAI格式的工具函数
type OpenAIToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// OpenAIToolMetadata 定义工具元数据（扩展字段）
type OpenAIToolMetadata struct {
	ToolType string `json:"tool_type"` // "knowledge_base" | "mcp_server" | "image_generator" | "other"
	Source   string `json:"source"`    // 具体的工具来源名称
	Provider string `json:"provider"`  // "internal" | "external"
}

// OpenAIToolResult 定义工具执行结果（扩展字段）
type OpenAIToolResult struct {
	ID            string  `json:"id"`
	Result        string  `json:"result"`
	Status        string  `json:"status"`         // "success" | "error" | "timeout"
	ExecutionTime float64 `json:"execution_time"` // 执行时间（秒）
}

// OpenAIErrorResponse 定义OpenAI格式的错误响应
type OpenAIErrorResponse struct {
	Error OpenAIError `json:"error"`
}

// OpenAIError 定义OpenAI格式的错误
type OpenAIError struct {
	Message string  `json:"message"`
	Type    string  `json:"type"`
	Param   *string `json:"param"`
	Code    string  `json:"code"`
}

// OpenAIChatCompletion 定义OpenAI格式的非流式响应
type OpenAIChatCompletion struct {
	ID      string                       `json:"id"`
	Object  string                       `json:"object"`
	Created int64                        `json:"created"`
	Model   string                       `json:"model"`
	Choices []OpenAIChatCompletionChoice `json:"choices"`
	Usage   *OpenAIUsage                 `json:"usage,omitempty"`
}

// OpenAIChatCompletionChoice 定义OpenAI格式的非流式选择
type OpenAIChatCompletionChoice struct {
	Index        int               `json:"index"`
	Message      OpenAIChatMessage `json:"message"`
	FinishReason string            `json:"finish_reason"`
}

// OpenAIChatMessage 定义OpenAI格式的消息
type OpenAIChatMessage struct {
	Role        string             `json:"role"`
	Content     string             `json:"content"`
	ToolCalls   []OpenAIToolCall   `json:"tool_calls,omitempty"`
	ToolResults []OpenAIToolResult `json:"tool_results,omitempty"`
}

// OpenAIUsage 定义OpenAI格式的使用统计
type OpenAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// toOpenAIUsage 把 eino 模型返回的 token 用量(*schema.TokenUsage)转成 OpenAI 兼容格式；
// 没有用量信息时返回 nil(响应里 usage 字段 omitempty 直接省略)。
func toOpenAIUsage(u *schema.TokenUsage) *OpenAIUsage {
	if u == nil {
		return nil
	}
	return &OpenAIUsage{
		PromptTokens:     u.PromptTokens,
		CompletionTokens: u.CompletionTokens,
		TotalTokens:      u.TotalTokens,
	}
}

// OpenAISSEResponseWriter OpenAI兼容的SSE响应写入器
type OpenAISSEResponseWriter struct {
	*agent_builder.SSEResponseWriter
	requestID string
	model     string
	created   int64
}

// NewOpenAISSEResponseWriter 创建OpenAI兼容的SSE响应写入器
func NewOpenAISSEResponseWriter(w *agent_builder.SSEResponseWriter, model string) *OpenAISSEResponseWriter {
	return &OpenAISSEResponseWriter{
		SSEResponseWriter: w,
		requestID:         generateChatCompletionID(),
		model:             model,
		created:           time.Now().Unix(),
	}
}

// SendOpenAIChunk 发送OpenAI格式的流式响应块
func (w *OpenAISSEResponseWriter) SendOpenAIChunk(ctx context.Context, chunk OpenAIStreamChunk) {
	chunk.ID = w.requestID
	chunk.Object = "chat.completion.chunk"
	chunk.Created = w.created
	chunk.Model = w.model

	w.SendEventHelper(ctx, "", "", chunk)
}

// SendOpenAIError 发送OpenAI格式的错误响应
func (w *OpenAISSEResponseWriter) SendOpenAIError(ctx context.Context, message, errorType, code string) {
	errorResp := OpenAIErrorResponse{
		Error: OpenAIError{
			Message: message,
			Type:    errorType,
			Code:    code,
		},
	}
	w.SendEventHelper(ctx, "", "error", errorResp)
}

// SendOpenAIDone 发送OpenAI格式的结束标记
func (w *OpenAISSEResponseWriter) SendOpenAIDone(ctx context.Context) {
	w.SendEventHelper(ctx, "", "", "[DONE]")
}

// ChatCompletions 处理OpenAI兼容的聊天完成请求
func (s *OpenAIChatService) ChatCompletions(c *gin.Context, req OpenAIChatRequest, apiKey string) {
	// 验证API密钥并获取允许的Agent列表
	allowedAgents, err := ApiKey.ValidateApiKey(c.Request.Context(), apiKey)
	if err != nil {
		s.sendErrorResponse(c, 401, "invalid_api_key", "invalid_request_error",
			fmt.Sprintf("Incorrect API key provided: %s. You can find your API key in the agent management panel.", maskApiKey(apiKey)))
		return
	}
	var keyRecord model.AgentApiKey
	if err := global.GVA_DB.WithContext(c.Request.Context()).Select("org_id").Where("key = ? AND is_active = ?", apiKey, true).First(&keyRecord).Error; err != nil {
		s.sendErrorResponse(c, 503, "billing_context_unavailable", "server_error", "检查组织积分失败")
		return
	}
	if _, err := orgService.RequirePositiveAIBalance(c.Request.Context(), keyRecord.OrgID); err != nil {
		status := 503
		code := "billing_context_unavailable"
		errType := "server_error"
		if errors.Is(err, orgService.ErrOrgPointsDepleted) {
			status = 402
			code = "insufficient_organization_points"
			errType = "billing_error"
		}
		s.sendErrorResponse(c, status, code, errType, err.Error())
		return
	}

	// 验证模型（Agent UUID）是否在允许列表中
	agentUUID, err := uuid.Parse(req.Model)
	if err != nil {
		s.sendErrorResponse(c, 400, "invalid_model", "invalid_request_error",
			fmt.Sprintf("The model '%s' does not exist or is not a valid agent UUID.", req.Model))
		return
	}

	// 检查Agent是否在允许列表中
	agentAllowed := false
	for _, allowed := range allowedAgents {
		if allowed == agentUUID {
			agentAllowed = true
			break
		}
	}
	if !agentAllowed {
		s.sendErrorResponse(c, 403, "model_not_allowed", "invalid_request_error",
			fmt.Sprintf("The model '%s' is not allowed for this API key.", req.Model))
		return
	}

	if err := Service.ManagedAgent.RejectExternalUse(c.Request.Context(), agentUUID.String()); err != nil {
		s.sendErrorResponse(c, 403, "project_chat_required", "invalid_request_error", err.Error())
		return
	}
	// 设置默认非流式响应（符合OpenAI协议）
	stream := false
	if req.Stream != nil {
		stream = *req.Stream
	}

	if stream {
		// 流式响应处理
		s.handleStreamingResponse(c, &req, agentUUID.String())
	} else {
		// 非流式响应处理
		s.handleNonStreamingResponse(c, &req, agentUUID.String())
	}
}

// handleStreamingResponse 处理流式响应
func (s *OpenAIChatService) handleStreamingResponse(c *gin.Context, req *OpenAIChatRequest, agentUUID string) {
	// 初始化SSE响应
	srw, ok := agent_builder.NewSSEResponseWriter(c.Writer)
	if !ok {
		return
	}

	// 创建OpenAI兼容的响应写入器
	openaiWriter := NewOpenAISSEResponseWriter(srw, req.Model)

	// 发送初始响应块
	openaiWriter.SendOpenAIChunk(c.Request.Context(), OpenAIStreamChunk{
		Choices: []OpenAIStreamChoice{
			{
				Index: 0,
				Delta: &OpenAIStreamDelta{
					Role:    "assistant",
					Content: "",
				},
				FinishReason: nil,
			},
		},
	})

	// 处理会话和Agent逻辑
	sessionID := req.SessionID
	oldMsgs := sanitizeSchemaMessages(s.convertOpenAIMessagesToSchema(req.Messages[:len(req.Messages)-1]))

	if sessionID != "" {
		if err := s.ensureSessionForOpenAI(sessionID, agentUUID); err != nil {
			openaiWriter.SendOpenAIError(c.Request.Context(), fmt.Sprintf("Failed to validate session: %v", err), "session_error", "internal_error")
			return
		}
	} else {
		// 为这次对话生成一个临时session ID用于日志记录
		sessionID = generateTempSessionID()
	}

	// 执行Agent并处理流式响应
	s.executeAgentWithStreaming(c, req, agentUUID, sessionID, oldMsgs, openaiWriter)
}

// handleNonStreamingResponse 处理非流式响应
func (s *OpenAIChatService) handleNonStreamingResponse(c *gin.Context, req *OpenAIChatRequest, agentUUID string) {
	// 处理会话逻辑
	sessionID := req.SessionID
	oldMsgs := sanitizeSchemaMessages(s.convertOpenAIMessagesToSchema(req.Messages[:len(req.Messages)-1]))

	if sessionID != "" {
		if err := s.ensureSessionForOpenAI(sessionID, agentUUID); err != nil {
			s.sendErrorResponse(c, 500, "session_error", "internal_error",
				fmt.Sprintf("Failed to validate session: %v", err))
			return
		}
	} else {
		// 为这次对话生成一个临时session ID用于日志记录
		sessionID = generateTempSessionID()
	}

	// 执行Agent并处理非流式响应
	s.executeAgentWithoutStreaming(c, req, agentUUID, sessionID, oldMsgs)
}

// executeAgentWithStreaming 执行Agent并处理流式响应
func (s *OpenAIChatService) executeAgentWithStreaming(c *gin.Context, req *OpenAIChatRequest, agentUUID, sessionID string, oldMsgs []*schema.Message, openaiWriter *OpenAISSEResponseWriter) {
	// 获取Agent配置
	runtimeConfig, err := agent_builder.GetAgentConfig(c.Request.Context(), agentUUID)
	if err != nil {
		openaiWriter.SendOpenAIError(c.Request.Context(), fmt.Sprintf("Failed to get agent configuration: %v", err), "agent_config_error", "internal_error")
		return
	}
	// OpenAI 兼容端点无开场填写入口：按会话已存值(如有)/默认值渲染开场变量。
	runtimeConfig.ApplyVariables(resolveSessionVariables(c.Request.Context(), sessionID, nil))

	// 注入项目上下文（会话归属项目时生效）+ 用户全局记忆（按会话所有者解析，记忆关闭/为空时 no-op）
	if req.SessionID != "" {
		runtimeConfig.KnowledgeIDs, runtimeConfig.SystemPrompt = Project.MergeContext(
			c.Request.Context(), sessionID, runtimeConfig.KnowledgeIDs, runtimeConfig.SystemPrompt,
		)
		runtimeConfig.SystemPrompt = UserMemory.MergePrompt(c.Request.Context(), 0, 0, sessionID, runtimeConfig.SystemPrompt)
	}

	// 获取代理工具
	toolsList, err := tools.GetAgentTools(
		c.Request.Context(),
		runtimeConfig.KnowledgeIDs,
		runtimeConfig.McpIDs,
		runtimeConfig.SkillNames,
		runtimeConfig.ImageGenLLMID,
		runtimeConfig.WorkflowIDs,
		runtimeConfig.EnableUI,
	)
	if err != nil {
		openaiWriter.SendOpenAIError(c.Request.Context(), fmt.Sprintf("Failed to get agent tools: %v", err), "tools_error", "internal_error")
		return
	}
	defer tools.CleanupTools(toolsList.Tools)

	// 生图计费：API 通道扣 agent 归属人/归属组织(API Key 无归属人，按 agent 归属计)。
	billUserID, billOrgID := agentBillingIdentity(agentUUID)
	replaceImageGeneratorToolBilling(c.Request.Context(), toolsList.Tools, billUserID, billOrgID)

	// 修复工具schema
	toolsList = agent_builder.FixToolSchemas(c.Request.Context(), toolsList)

	// 处理用户输入
	currentMessage := req.Messages[len(req.Messages)-1]
	userMessage := &schema.Message{
		Role:    schema.User,
		Content: currentMessage.Content,
	}

	// 保存用户消息（如果有session_id）
	if req.SessionID != "" {
		AgentMessage.SaveAgentMessage(c.Request.Context(), sessionID, userMessage)
	}

	// 创建LLM模型
	modelConfig := runtimeConfig.ModelConfig
	if req.Temperature != nil {
		value := float32(*req.Temperature)
		modelConfig.Temperature = &value
	}
	if req.MaxTokens != nil {
		value := *req.MaxTokens
		modelConfig.MaxCompletionTokens = &value
	}
	model := agent_builder.NewChatModelWithConfig(c.Request.Context(), runtimeConfig.LLMID, modelConfig, "")
	systemPromptConfig := runtimeConfig.SystemPrompt

	// Eino ADK 为唯一运行时。
	global.GVA_LOG.Info("OpenAI流式使用 ADK 运行时", zap.String("sessionID", sessionID))
	emit := func(delta string) {
		openaiWriter.SendOpenAIChunk(c.Request.Context(), OpenAIStreamChunk{
			Choices: []OpenAIStreamChoice{
				{Index: 0, Delta: &OpenAIStreamDelta{Content: delta}, FinishReason: nil},
			},
		})
	}
	fullContent, usage := runADKForOpenAI(
		c.Request.Context(), model, toolsList.Tools, systemPromptConfig, oldMsgs, userMessage, emit,
	)
	// 收尾：finish_reason=stop + [DONE]
	openaiWriter.SendOpenAIChunk(c.Request.Context(), OpenAIStreamChunk{
		Choices: []OpenAIStreamChoice{
			{Index: 0, Delta: &OpenAIStreamDelta{}, FinishReason: stringPtr("stop")},
		},
	})
	// 拿到真实 token 用量时，补发一个仅含 usage 的收尾 chunk(choices 为空)，
	// 对齐 OpenAI stream_options.include_usage，便于调用方统计成本。
	if u := toOpenAIUsage(usage); u != nil {
		openaiWriter.SendOpenAIChunk(c.Request.Context(), OpenAIStreamChunk{
			Choices: []OpenAIStreamChoice{},
			Usage:   u,
		})
	}
	// 保存助手消息（持久化会话）
	if req.SessionID != "" && fullContent != "" {
		assistantMessage := agent_builder.CreateAssistantMessage(fullContent)
		AgentMessage.SaveAgentMessage(c.Request.Context(), sessionID, assistantMessage)
	}
	openaiWriter.SendOpenAIDone(c.Request.Context())
	if req.SessionID != "" {
		Project.AutoExtractMemoryAsync(sessionID)
	}
}

// executeAgentWithoutStreaming 执行Agent并处理非流式响应
func (s *OpenAIChatService) executeAgentWithoutStreaming(c *gin.Context, req *OpenAIChatRequest, agentUUID, sessionID string, oldMsgs []*schema.Message) {
	// 获取Agent配置
	runtimeConfig, err := agent_builder.GetAgentConfig(c.Request.Context(), agentUUID)
	if err != nil {
		s.sendErrorResponse(c, 500, "agent_config_error", "internal_error", fmt.Sprintf("Failed to get agent configuration: %v", err))
		return
	}
	// OpenAI 兼容端点无开场填写入口：按会话已存值(如有)/默认值渲染开场变量。
	runtimeConfig.ApplyVariables(resolveSessionVariables(c.Request.Context(), sessionID, nil))

	// 注入项目上下文（会话归属项目时生效）+ 用户全局记忆（按会话所有者解析，记忆关闭/为空时 no-op）
	if req.SessionID != "" {
		runtimeConfig.KnowledgeIDs, runtimeConfig.SystemPrompt = Project.MergeContext(
			c.Request.Context(), sessionID, runtimeConfig.KnowledgeIDs, runtimeConfig.SystemPrompt,
		)
		runtimeConfig.SystemPrompt = UserMemory.MergePrompt(c.Request.Context(), 0, 0, sessionID, runtimeConfig.SystemPrompt)
	}

	// 获取代理工具
	toolsList, err := tools.GetAgentTools(
		c.Request.Context(),
		runtimeConfig.KnowledgeIDs,
		runtimeConfig.McpIDs,
		runtimeConfig.SkillNames,
		runtimeConfig.ImageGenLLMID,
		runtimeConfig.WorkflowIDs,
		runtimeConfig.EnableUI,
	)
	if err != nil {
		s.sendErrorResponse(c, 500, "tools_error", "internal_error", fmt.Sprintf("Failed to get agent tools: %v", err))
		return
	}
	defer tools.CleanupTools(toolsList.Tools)

	// 生图计费：API 通道扣 agent 归属人/归属组织(API Key 无归属人，按 agent 归属计)。
	billUserID, billOrgID := agentBillingIdentity(agentUUID)
	replaceImageGeneratorToolBilling(c.Request.Context(), toolsList.Tools, billUserID, billOrgID)

	// 修复工具schema
	toolsList = agent_builder.FixToolSchemas(c.Request.Context(), toolsList)

	// 处理用户输入
	currentMessage := req.Messages[len(req.Messages)-1]
	userMessage := &schema.Message{
		Role:    schema.User,
		Content: currentMessage.Content,
	}

	// 保存用户消息（如果有session_id）
	if req.SessionID != "" {
		AgentMessage.SaveAgentMessage(c.Request.Context(), sessionID, userMessage)
	}

	// 创建LLM模型
	modelConfig := runtimeConfig.ModelConfig
	if req.Temperature != nil {
		value := float32(*req.Temperature)
		modelConfig.Temperature = &value
	}
	if req.MaxTokens != nil {
		value := *req.MaxTokens
		modelConfig.MaxCompletionTokens = &value
	}
	model := agent_builder.NewChatModelWithConfig(c.Request.Context(), runtimeConfig.LLMID, modelConfig, "")
	systemPromptConfig := runtimeConfig.SystemPrompt

	// Eino ADK 为唯一运行时。
	global.GVA_LOG.Info("OpenAI非流式使用 ADK 运行时", zap.String("sessionID", sessionID))
	fullContent, usage := runADKForOpenAI(
		c.Request.Context(), model, toolsList.Tools, systemPromptConfig, oldMsgs, userMessage, nil,
	)

	// 创建结果消息
	result := &schema.Message{
		Role:    schema.Assistant,
		Content: fullContent,
	}

	// 构建OpenAI格式的响应
	response := OpenAIChatCompletion{
		ID:      generateChatCompletionID(),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   req.Model,
		Choices: []OpenAIChatCompletionChoice{
			{
				Index: 0,
				Message: OpenAIChatMessage{
					Role:    "assistant",
					Content: result.Content,
				},
				FinishReason: "stop",
			},
		},
		// 真实 token 用量：取自 eino 模型返回的 ResponseMeta.Usage（provider 上报）；
		// 拿不到时(usage=nil)由 omitempty 省略 usage 字段，不再写死 0。
		Usage: toOpenAIUsage(usage),
	}

	// 保存助手消息（如果有session_id）
	if req.SessionID != "" {
		assistantMessage := agent_builder.CreateAssistantMessage(result.Content)
		AgentMessage.SaveAgentMessage(c.Request.Context(), sessionID, assistantMessage)
		// 一轮对话结束后异步沉淀项目记忆（仅项目会话生效）
		Project.AutoExtractMemoryAsync(sessionID)
	}

	// 返回JSON响应
	c.JSON(200, response)
}

func sanitizeSchemaMessages(messages []*schema.Message) []*schema.Message {
	if len(messages) == 0 {
		return messages
	}

	result := make([]*schema.Message, 0, len(messages))
	for _, message := range messages {
		if message == nil {
			continue
		}
		result = append(result, sanitizeSchemaMessage(message))
	}

	return result
}

func sanitizeSchemaMessage(message *schema.Message) *schema.Message {
	if message == nil {
		return nil
	}

	cloned := *message
	if len(cloned.MultiContent) == 0 {
		return &cloned
	}

	onlyText := true
	textParts := make([]string, 0, len(cloned.MultiContent))
	for _, part := range cloned.MultiContent {
		if part.Type != "text" {
			onlyText = false
			break
		}
		if part.Text != "" {
			textParts = append(textParts, part.Text)
		}
	}

	if onlyText {
		cloned.Content = strings.Join(textParts, "\n")
		cloned.MultiContent = nil
		return &cloned
	}

	cloned.Content = ""
	return &cloned
}

func (s *OpenAIChatService) getSessionHistoryForOpenAI(ctx context.Context, sessionID string, agentUUID string, limit int) ([]*schema.Message, error) {
	var session model.AgentSession
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return nil, err
	}
	parsedAgentUUID, err := agentuuid.Parse(agentUUID, "agentUUID")
	if err != nil {
		return nil, err
	}

	if err := global.GVA_DB.Where("session_id = ? AND is_debug = ? AND is_anonymous = ?", sessionUUID, false, false).First(&session).Error; err != nil {
		return nil, err
	}

	if session.AgentUUID == nil || *session.AgentUUID == uuid.Nil {
		return nil, fmt.Errorf("session has no associated agent")
	}
	if *session.AgentUUID != parsedAgentUUID {
		return nil, fmt.Errorf("session belongs to another agent")
	}

	rawMessages, err := AgentMessage.GetHistoryRaw(ctx, sessionID, limit)
	if err != nil {
		return nil, err
	}

	history := make([]*schema.Message, 0, len(rawMessages))
	for _, rawMessage := range rawMessages {
		role, ok := getStringFromMap(rawMessage, "role")
		if !ok || role == "" {
			continue
		}

		message := &schema.Message{
			Role: schema.RoleType(role),
		}

		if multiContent, ok := getSliceFromMap(rawMessage, "multi_content", "multiContent"); ok && len(multiContent) > 0 {
			parts := make([]schema.ChatMessagePart, 0, len(multiContent))
			textParts := make([]string, 0, len(multiContent))
			textOnly := true

			for _, item := range multiContent {
				partMap, ok := item.(map[string]interface{})
				if !ok {
					continue
				}

				partType, _ := partMap["type"].(string)
				text, _ := partMap["text"].(string)
				part := schema.ChatMessagePart{
					Type: schema.ChatMessagePartType(partType),
					Text: text,
				}
				// 多模态分片(image / audio / video / file)靠 json 整体还原载荷：
				// 只手抄 type + text 会让 ImageURL/VideoURL 变成 nil，协议转换层直接抛
				// "must not be nil when Type is ..."，整个会话从此每轮都失败。
				if partType != "" && partType != string(schema.ChatMessagePartTypeText) {
					if raw, mErr := json.Marshal(partMap); mErr != nil {
						global.GVA_LOG.Warn("多模态分片序列化失败，载荷可能丢失",
							zap.Error(mErr), zap.String("sessionID", sessionID), zap.String("partType", partType))
					} else if uErr := json.Unmarshal(raw, &part); uErr != nil {
						global.GVA_LOG.Warn("多模态分片反序列化失败，载荷可能丢失",
							zap.Error(uErr), zap.String("sessionID", sessionID), zap.String("partType", partType))
					}
				}
				parts = append(parts, part)

				if partType == "text" {
					if text != "" {
						textParts = append(textParts, text)
					}
				} else {
					textOnly = false
				}
			}

			// 兜底：库里存量的「有 type 无载荷」脏分片降级成文本，否则这个会话每轮都会失败
			parts = agent_builder.SanitizeMediaParts(parts, "openai-history:"+sessionID)

			if len(parts) > 0 {
				if textOnly {
					message.Content = strings.Join(textParts, "\n")
				} else {
					message.MultiContent = parts
				}
			}
		}

		if message.Content == "" && len(message.MultiContent) == 0 {
			if content, ok := getStringFromMap(rawMessage, "content"); ok && content != "" {
				message.Content = content
			}
		}

		if message.Content == "" && len(message.MultiContent) == 0 {
			continue
		}

		history = append(history, message)
	}

	return sanitizeSchemaMessages(history), nil
}

func (s *OpenAIChatService) ensureSessionForOpenAI(sessionID string, agentUUID string) error {
	var session model.AgentSession
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}
	parsedAgentUUID, err := agentuuid.Parse(agentUUID, "agentUUID")
	if err != nil {
		return err
	}

	if err := global.GVA_DB.Where("session_id = ? AND is_debug = ? AND is_anonymous = ?", sessionUUID, false, false).First(&session).Error; err != nil {
		return err
	}

	if session.AgentUUID == nil || *session.AgentUUID == uuid.Nil {
		return fmt.Errorf("session has no associated agent")
	}
	if *session.AgentUUID != parsedAgentUUID {
		return fmt.Errorf("session belongs to another agent")
	}

	return nil
}

// generateTempSessionID 生成临时会话ID
func generateTempSessionID() string {
	return "temp_" + uuid.New().String()
}

// generateChatCompletionID 生成聊天完成ID
func generateChatCompletionID() string {
	return "chatcmpl-" + uuid.New().String()[:8]
}

// convertOpenAIMessagesToSchema 将OpenAI消息格式转换为内部schema格式
// 复用 agent_builder 中的消息创建逻辑
func (s *OpenAIChatService) convertOpenAIMessagesToSchema(messages []OpenAIMessage) []*schema.Message {
	result := make([]*schema.Message, len(messages))
	for i, msg := range messages {
		switch msg.Role {
		case "assistant":
			// 使用 agent_builder 的助手消息创建函数
			result[i] = agent_builder.CreateAssistantMessage(msg.Content)
		case "system":
			// 系统消息直接创建（复用 BuildSystemPrompt 的逻辑）
			result[i] = &schema.Message{
				Role:    schema.System,
				Content: msg.Content,
			}
		case "user":
			fallthrough
		default:
			// 用户消息直接创建（因为OpenAI格式只有纯文本）
			result[i] = &schema.Message{
				Role:    schema.User,
				Content: msg.Content,
			}
		}
	}
	return result
}

// createAnonymousSession 创建匿名会话（用于API密钥访问）
func (s *OpenAIChatService) createAnonymousSession(ginCtx *gin.Context, req request.AgentSessionCreate) (string, error) {
	uuidStr := uuid.New()
	uuidStrStr := uuidStr.String()
	agentUUID, err := agentuuid.ParseOptional(req.AgentUUID, "agentUUID")
	if err != nil {
		return "", err
	}
	tenantID, orgID, err := resolveAgentEnterpriseScope(agentUUID)
	if err != nil {
		return "", err
	}

	as := &model.AgentSession{
		SessionID:   &uuidStr,
		CreatedBy:   nil, // 匿名用户
		AgentUUID:   agentUUID,
		IsAnonymous: true,
		TenantID:    &tenantID,
		OrgID:       &orgID,
	}
	createErr := global.GVA_DB.Create(as).Error
	return uuidStrStr, createErr
}

// sendErrorResponse 发送错误响应
func (s *OpenAIChatService) sendErrorResponse(c *gin.Context, statusCode int, code, errorType, message string) {
	errorResp := OpenAIErrorResponse{
		Error: OpenAIError{
			Message: message,
			Type:    errorType,
			Code:    code,
		},
	}
	c.JSON(statusCode, errorResp)
}

// 辅助函数

func maskApiKey(apiKey string) string {
	if len(apiKey) <= 10 {
		return "sk-****"
	}
	return apiKey[:7] + "****...****" + apiKey[len(apiKey)-4:]
}

func stringPtr(s string) *string {
	return &s
}

// detectToolType 检测工具类型
func detectToolType(toolName string) string {
	toolName = strings.ToLower(toolName)
	if strings.Contains(toolName, "knowledge") || strings.Contains(toolName, "search") {
		return "knowledge_base"
	}
	if strings.Contains(toolName, "image") || strings.Contains(toolName, "generate") {
		return "image_generator"
	}
	if strings.Contains(toolName, "mcp") {
		return "mcp_server"
	}
	return "other"
}
