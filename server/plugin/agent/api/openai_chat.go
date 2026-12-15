package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

type OpenAIChatApi struct{}

// ChatCompletions 处理OpenAI兼容的聊天完成请求
// @Tags OpenAI
// @Summary OpenAI兼容的聊天完成接口
// @Description 提供与OpenAI chat.completions API兼容的聊天接口
// @Accept json
// @Produce text/event-stream
// @Param Authorization header string true "Bearer {API_KEY}"
// @Param request body service.OpenAIChatRequest true "聊天请求"
// @Success 200 {string} string "SSE流式响应"
// @Failure 400 {object} service.OpenAIErrorResponse "请求错误"
// @Failure 401 {object} service.OpenAIErrorResponse "认证失败"
// @Failure 403 {object} service.OpenAIErrorResponse "权限不足"
// @Failure 500 {object} service.OpenAIErrorResponse "服务器错误"
// @Router /agent/v1/chat/completions [post]
func (api *OpenAIChatApi) ChatCompletions(c *gin.Context) {
	// 从中间件获取API密钥
	apiKey, exists := c.Get("api_key")
	if !exists {
		api.sendErrorResponse(c, 401, "missing_api_key", "invalid_request_error", "Missing or invalid API key")
		return
	}

	apiKeyStr, ok := apiKey.(string)
	if !ok {
		api.sendErrorResponse(c, 401, "invalid_api_key", "invalid_request_error", "Invalid API key format")
		return
	}

	// 解析请求体
	var req service.OpenAIChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		global.GVA_LOG.Error("解析OpenAI聊天请求失败", zap.Error(err))
		api.sendErrorResponse(c, 400, "invalid_request", "invalid_request_error",
			fmt.Sprintf("Invalid request format: %v", err))
		return
	}

	// 验证必填字段
	if req.Model == "" {
		api.sendErrorResponse(c, 400, "missing_model", "invalid_request_error", "Missing required parameter: model")
		return
	}

	if len(req.Messages) == 0 {
		api.sendErrorResponse(c, 400, "missing_messages", "invalid_request_error", "Missing required parameter: messages")
		return
	}

	// 验证消息格式
	for i, msg := range req.Messages {
		if msg.Role == "" {
			api.sendErrorResponse(c, 400, "missing_role", "invalid_request_error",
				fmt.Sprintf("Missing role in message %d", i))
			return
		}
		if msg.Content == "" {
			api.sendErrorResponse(c, 400, "missing_content", "invalid_request_error",
				fmt.Sprintf("Missing content in message %d", i))
			return
		}
		// 验证角色有效性
		if msg.Role != "user" && msg.Role != "assistant" && msg.Role != "system" {
			api.sendErrorResponse(c, 400, "invalid_role", "invalid_request_error",
				fmt.Sprintf("Invalid role '%s' in message %d. Must be 'user', 'assistant', or 'system'", msg.Role, i))
			return
		}
	}

	// 记录请求日志
	global.GVA_LOG.Info("处理OpenAI聊天请求",
		zap.String("model", req.Model),
		zap.Int("messageCount", len(req.Messages)),
		zap.String("sessionID", req.SessionID),
		zap.String("apiKey", maskApiKey(apiKeyStr)))

	// 调用服务层处理
	service.OpenAIChat.ChatCompletions(c, req, apiKeyStr)
}

// sendErrorResponse 发送OpenAI格式的错误响应
func (api *OpenAIChatApi) sendErrorResponse(c *gin.Context, statusCode int, code, errorType, message string) {
	errorResp := service.OpenAIErrorResponse{
		Error: service.OpenAIError{
			Message: message,
			Type:    errorType,
			Code:    code,
		},
	}
	c.JSON(statusCode, errorResp)
}

// maskApiKey 遮蔽API密钥用于日志记录
func maskApiKey(apiKey string) string {
	if len(apiKey) <= 10 {
		return "****"
	}
	return apiKey[:7] + "****...****" + apiKey[len(apiKey)-4:]
}
