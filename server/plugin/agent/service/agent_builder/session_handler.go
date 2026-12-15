package agent_builder

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"go.uber.org/zap"
)

// SessionHandlerConfig 会话处理所需的配置
type SessionHandlerConfig struct {
	// 上下文
	Ctx context.Context
	// 会话ID（可能为空，表示需要创建新会话）
	SessionID string
	// 代理UUID
	AgentUUID string
	// SSE响应写入器
	Writer *SSEResponseWriter
	// Gin上下文，用于调用服务
	GinCtx *gin.Context
	// 创建会话的函数
	CreateSessionFunc func(*gin.Context, request.AgentSessionCreate) (string, error)
	// 获取会话历史的函数
	GetHistoryFunc func(*gin.Context, string, int) ([]*schema.Message, error)
	// 历史消息数量
	HistoryCount int
}

// SessionResult 会话处理结果
type SessionResult struct {
	// 会话ID
	SessionID string
	// 历史消息
	History []*schema.Message
	// 处理是否成功
	Success bool
	// 错误信息
	ErrorMsg string
}

// HandleSession 处理会话创建和历史记录获取
func HandleSession(config SessionHandlerConfig) SessionResult {
	result := SessionResult{
		SessionID: config.SessionID,
		Success:   true,
	}

	if config.HistoryCount <= 0 {
		config.HistoryCount = 10 // 默认获取10条历史记录
	}

	if result.SessionID == "" {
		// 创建新会话
		agentUUID := config.AgentUUID
		sessionCreateReq := request.AgentSessionCreate{
			AgentUUID: &agentUUID,
		}

		// 确保GinCtx不为空
		if config.GinCtx == nil {
			result.Success = false
			result.ErrorMsg = "创建会话失败: GinCtx为空"
			global.GVA_LOG.Error(result.ErrorMsg)
			config.Writer.SendEventHelper(config.Ctx, "", "error", SSEMessage{Error: result.ErrorMsg})
			return result
		}

		var createErr error
		result.SessionID, createErr = config.CreateSessionFunc(config.GinCtx, sessionCreateReq)

		if createErr != nil {
			result.Success = false
			result.ErrorMsg = fmt.Sprintf("创建会话失败: %v", createErr)
			config.Writer.SendEventHelper(config.Ctx, "", "error", SSEMessage{Error: result.ErrorMsg})
			return result
		}

		// 确认会话创建成功
		if result.SessionID == "" {
			result.Success = false
			result.ErrorMsg = "创建会话失败: 会话ID为空"
			global.GVA_LOG.Error(result.ErrorMsg)
			config.Writer.SendEventHelper(config.Ctx, "", "error", SSEMessage{Error: result.ErrorMsg})
			return result
		}

	} else {
		// 使用已有会话，获取历史记录
		history, err := config.GetHistoryFunc(config.GinCtx, result.SessionID, config.HistoryCount)
		if err != nil {
			result.Success = false
			result.ErrorMsg = fmt.Sprintf("获取会话历史失败: %v", err)
			global.GVA_LOG.Error("获取会话历史失败", zap.Error(err))
			config.Writer.SendEventHelper(config.Ctx, result.SessionID, "error", SSEMessage{Error: result.ErrorMsg})
			return result
		}

		// 处理历史消息中可能存在的file_url
		ProcessHistoryMessages(config.Ctx, history)
		result.History = history
	}

	return result
}

// ValidateSessionID 确保会话ID不为空，如果为空则创建新会话
func ValidateSessionID(
	ctx context.Context,
	ginCtx *gin.Context,
	sessionID string,
	agentUUID string,
	writer *SSEResponseWriter,
	createSessionFunc func(*gin.Context, request.AgentSessionCreate) (string, error),
) (string, bool) {
	if sessionID != "" {
		return sessionID, true
	}

	// 验证上下文
	if claims, exists := ginCtx.Get("claims"); exists {
		global.GVA_LOG.Info(fmt.Sprintf("ValidateSessionID - Claims exist: %v", claims))
	} else {
		global.GVA_LOG.Warn("ValidateSessionID - No claims in context, attempting to extract from request")
		// 尝试从请求头提取token并设置claims
		token := ginCtx.GetHeader("Authorization")
		if token != "" {
			// 这里应该有对token的处理逻辑
			global.GVA_LOG.Info(fmt.Sprintf("Found token in header: %s", token))
		}
	}

	// 创建新会话
	newSessionID, err := createSessionFunc(ginCtx, request.AgentSessionCreate{
		AgentUUID: &agentUUID,
	})

	if err != nil {
		writer.SendEventHelper(ctx, "", "error", SSEMessage{Error: fmt.Sprintf("创建会话失败: %v", err)})
		return "", false
	}

	if newSessionID == "" {
		writer.SendEventHelper(ctx, "", "error", SSEMessage{Error: "创建会话失败: 会话ID为空"})
		return "", false
	}

	return newSessionID, true
}

// GetSessionHistory 获取会话历史记录
func GetSessionHistory(
	ctx context.Context,
	ginCtx *gin.Context,
	sessionID string,
	count int,
	writer *SSEResponseWriter,
	getHistoryFunc func(*gin.Context, string, int) ([]*schema.Message, error),
) ([]*schema.Message, bool) {
	if count <= 0 {
		count = 10 // 默认获取10条历史记录
	}

	history, err := getHistoryFunc(ginCtx, sessionID, count)
	if err != nil {
		global.GVA_LOG.Error("获取会话历史失败", zap.Error(err))
		writer.SendEventHelper(ctx, sessionID, "error", SSEMessage{Error: fmt.Sprintf("获取会话历史失败: %v", err)})
		return nil, false
	}

	// 处理历史消息中可能存在的file_url
	ProcessHistoryMessages(ctx, history)
	return history, true
}
