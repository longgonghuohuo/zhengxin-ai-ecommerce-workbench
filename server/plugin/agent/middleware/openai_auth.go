package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

// OpenAIAuthMiddleware OpenAI API密钥认证中间件
func OpenAIAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从Authorization头获取API密钥
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			sendAuthError(c, "missing_authorization", "Missing Authorization header")
			c.Abort()
			return
		}

		// 检查Bearer格式
		if !strings.HasPrefix(authHeader, "Bearer ") {
			sendAuthError(c, "invalid_authorization_format", "Authorization header must be in format: Bearer {API_KEY}")
			c.Abort()
			return
		}

		// 提取API密钥
		apiKey := strings.TrimPrefix(authHeader, "Bearer ")
		apiKey = strings.TrimSpace(apiKey)

		if apiKey == "" {
			sendAuthError(c, "missing_api_key", "Missing API key in Authorization header")
			c.Abort()
			return
		}

		// 验证API密钥格式
		if !strings.HasPrefix(apiKey, "nuwa-") {
			sendAuthError(c, "invalid_api_key_format", "API key must start with 'nuwa-'")
			c.Abort()
			return
		}

		// 验证API密钥并获取允许的Agent列表
		allowedAgents, err := service.ApiKey.ValidateApiKey(c.Request.Context(), apiKey)
		if err != nil {
			global.GVA_LOG.Warn("API密钥验证失败",
				zap.String("apiKeyPrefix", apiKey[:min(len(apiKey), 12)]),
				zap.Error(err))
			sendAuthError(c, "invalid_api_key", "Invalid API key")
			c.Abort()
			return
		}

		// 记录认证成功
		global.GVA_LOG.Debug("OpenAI API密钥认证成功",
			zap.String("apiKeyPrefix", apiKey[:min(len(apiKey), 12)]),
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
			zap.Int("allowedAgentsCount", len(allowedAgents)))

		// 将API密钥和允许的Agent列表存储到上下文中
		c.Set("api_key", apiKey)
		c.Set("allowed_agents", allowedAgents)

		// 继续处理请求
		c.Next()
	}
}

// sendAuthError 发送认证错误响应
func sendAuthError(c *gin.Context, code, message string) {
	errorResp := service.OpenAIErrorResponse{
		Error: service.OpenAIError{
			Message: message,
			Type:    "invalid_request_error",
			Code:    code,
		},
	}
	c.JSON(http.StatusUnauthorized, errorResp)
}

// min 返回两个整数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
