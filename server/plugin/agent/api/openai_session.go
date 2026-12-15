package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

type OpenAISessionApi struct{}

// GetSessionsList 获取会话列表
// @Tags OpenAI Compatible
// @Summary 获取会话列表
// @Description 通过API密钥获取会话列表，兼容OpenAI格式
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer API_KEY"
// @Param limit query int false "限制返回数量，默认20，最大100"
// @Param offset query int false "偏移量，默认0"
// @Success 200 {object} service.OpenAISessionListResponse "成功"
// @Failure 401 {object} service.OpenAIErrorResponse "API密钥无效"
// @Failure 500 {object} service.OpenAIErrorResponse "服务器错误"
// @Router /agent/v1/getSessionsList [get]
func (a *OpenAISessionApi) GetSessionsList(c *gin.Context) {
	// 从中间件获取允许的Agent列表
	allowedAgents, err := a.getAllowedAgents(c)
	if err != nil {
		a.sendErrorResponse(c, 401, "unauthorized", "invalid_request_error", err.Error())
		return
	}

	// 解析查询参数
	var req service.OpenAISessionListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		a.sendErrorResponse(c, 400, "invalid_request", "invalid_request_error", fmt.Sprintf("Invalid request parameters: %v", err))
		return
	}

	// 调用服务
	result, err := service.OpenAISession.GetSessionList(c, req, allowedAgents)
	if err != nil {
		global.GVA_LOG.Error("获取会话列表失败", zap.Error(err))
		a.sendErrorResponse(c, 500, "internal_error", "internal_server_error", fmt.Sprintf("Failed to get sessions: %v", err))
		return
	}

	c.JSON(200, result)
}

// GetSessionMessagesList 获取会话消息历史列表
// @Tags OpenAI Compatible
// @Summary 获取会话消息历史列表
// @Description 通过API密钥获取指定会话的消息历史，兼容OpenAI格式
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer API_KEY"
// @Param session_id query string true "会话ID"
// @Param limit query int false "限制返回数量，默认50，最大100"
// @Param order query string false "排序方式：asc或desc，默认asc"
// @Param after query string false "游标分页，返回此ID之后的消息"
// @Param before query string false "游标分页，返回此ID之前的消息"
// @Success 200 {object} service.OpenAIMessageListResponse "成功"
// @Failure 401 {object} service.OpenAIErrorResponse "API密钥无效"
// @Failure 404 {object} service.OpenAIErrorResponse "会话不存在"
// @Failure 500 {object} service.OpenAIErrorResponse "服务器错误"
// @Router /agent/v1/getSessionMessagesList [get]
func (a *OpenAISessionApi) GetSessionMessagesList(c *gin.Context) {
	// 从中间件获取允许的Agent列表
	allowedAgents, err := a.getAllowedAgents(c)
	if err != nil {
		a.sendErrorResponse(c, 401, "unauthorized", "invalid_request_error", err.Error())
		return
	}

	// 获取会话ID
	sessionID := c.Query("session_id")
	if sessionID == "" {
		a.sendErrorResponse(c, 400, "invalid_request", "invalid_request_error", "Session ID is required")
		return
	}

	// 解析查询参数
	var req service.OpenAIMessageHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		a.sendErrorResponse(c, 400, "invalid_request", "invalid_request_error", fmt.Sprintf("Invalid request parameters: %v", err))
		return
	}

	// 调用服务
	result, err := service.OpenAISession.GetMessageHistory(c, sessionID, req, allowedAgents)
	if err != nil {
		global.GVA_LOG.Error("获取消息历史失败", zap.Error(err), zap.String("sessionID", sessionID))
		if err.Error() == "session not found" {
			a.sendErrorResponse(c, 404, "not_found", "invalid_request_error", "Session not found")
		} else if err.Error() == "access denied: session belongs to unauthorized agent" {
			a.sendErrorResponse(c, 403, "forbidden", "invalid_request_error", "Access denied to this session")
		} else {
			a.sendErrorResponse(c, 500, "internal_error", "internal_server_error", fmt.Sprintf("Failed to get messages: %v", err))
		}
		return
	}

	c.JSON(200, result)
}

// UpdateSession 更新会话
// @Tags OpenAI Compatible
// @Summary 更新会话
// @Description 通过API密钥更新指定会话，兼容OpenAI格式
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer API_KEY"
// @Param data body service.OpenAISessionUpdateRequest true "更新请求"
// @Success 200 {object} service.OpenAISessionResponse "成功"
// @Failure 401 {object} service.OpenAIErrorResponse "API密钥无效"
// @Failure 404 {object} service.OpenAIErrorResponse "会话不存在"
// @Failure 500 {object} service.OpenAIErrorResponse "服务器错误"
// @Router /agent/v1/updateSession [post]
func (a *OpenAISessionApi) UpdateSession(c *gin.Context) {
	// 从中间件获取允许的Agent列表
	allowedAgents, err := a.getAllowedAgents(c)
	if err != nil {
		a.sendErrorResponse(c, 401, "unauthorized", "invalid_request_error", err.Error())
		return
	}

	// 解析请求体
	var req service.OpenAISessionUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		a.sendErrorResponse(c, 400, "invalid_request", "invalid_request_error", fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	// 验证会话ID
	if req.SessionID == "" {
		a.sendErrorResponse(c, 400, "invalid_request", "invalid_request_error", "Session ID is required")
		return
	}

	// 调用服务
	err = service.OpenAISession.UpdateSession(c, req.SessionID, req, allowedAgents)
	if err != nil {
		global.GVA_LOG.Error("更新会话失败", zap.Error(err), zap.String("sessionID", req.SessionID))
		if err.Error() == "session not found" {
			a.sendErrorResponse(c, 404, "not_found", "invalid_request_error", "Session not found")
		} else if err.Error() == "access denied: session belongs to unauthorized agent" {
			a.sendErrorResponse(c, 403, "forbidden", "invalid_request_error", "Access denied to this session")
		} else {
			a.sendErrorResponse(c, 500, "internal_error", "internal_server_error", fmt.Sprintf("Failed to update session: %v", err))
		}
		return
	}

	// 返回更新后的会话信息（简化版）
	response := service.OpenAISessionResponse{
		ID:     req.SessionID,
		Object: "session",
		Title:  req.Title,
	}

	c.JSON(200, response)
}

// DeleteSession 删除会话
// @Tags OpenAI Compatible
// @Summary 删除会话
// @Description 通过API密钥删除指定会话，兼容OpenAI格式
// @Accept application/json
// @Produce application/json
// @Param Authorization header string true "Bearer API_KEY"
// @Param data body service.OpenAISessionDeleteRequest true "删除请求"
// @Success 200 {object} map[string]interface{} "成功"
// @Failure 401 {object} service.OpenAIErrorResponse "API密钥无效"
// @Failure 404 {object} service.OpenAIErrorResponse "会话不存在"
// @Failure 500 {object} service.OpenAIErrorResponse "服务器错误"
// @Router /agent/v1/deleteSession [delete]
func (a *OpenAISessionApi) DeleteSession(c *gin.Context) {
	// 从中间件获取允许的Agent列表
	allowedAgents, err := a.getAllowedAgents(c)
	if err != nil {
		a.sendErrorResponse(c, 401, "unauthorized", "invalid_request_error", err.Error())
		return
	}

	// 解析请求体
	var req service.OpenAISessionDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		a.sendErrorResponse(c, 400, "invalid_request", "invalid_request_error", fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	// 验证会话ID
	if req.SessionID == "" {
		a.sendErrorResponse(c, 400, "invalid_request", "invalid_request_error", "Session ID is required")
		return
	}

	// 调用服务
	err = service.OpenAISession.DeleteSession(c, req.SessionID, allowedAgents)
	if err != nil {
		global.GVA_LOG.Error("删除会话失败", zap.Error(err), zap.String("sessionID", req.SessionID))
		if err.Error() == "session not found" {
			a.sendErrorResponse(c, 404, "not_found", "invalid_request_error", "Session not found")
		} else if err.Error() == "access denied: session belongs to unauthorized agent" {
			a.sendErrorResponse(c, 403, "forbidden", "invalid_request_error", "Access denied to this session")
		} else {
			a.sendErrorResponse(c, 500, "internal_error", "internal_server_error", fmt.Sprintf("Failed to delete session: %v", err))
		}
		return
	}

	// 返回删除成功响应
	response := map[string]interface{}{
		"id":      req.SessionID,
		"object":  "session.deleted",
		"deleted": true,
	}

	c.JSON(200, response)
}

// getAllowedAgents 从上下文中获取允许的Agent列表
func (a *OpenAISessionApi) getAllowedAgents(c *gin.Context) ([]uuid.UUID, error) {
	allowedAgents, exists := c.Get("allowed_agents")
	if !exists {
		return nil, fmt.Errorf("API key validation failed")
	}

	allowedUUIDs, ok := allowedAgents.([]uuid.UUID)
	if !ok {
		return nil, fmt.Errorf("failed to parse allowed agents")
	}

	return allowedUUIDs, nil
}

// sendErrorResponse 发送OpenAI格式的错误响应
func (a *OpenAISessionApi) sendErrorResponse(c *gin.Context, statusCode int, code, errorType, message string) {
	errorResp := service.OpenAIErrorResponse{
		Error: service.OpenAIError{
			Message: message,
			Type:    errorType,
			Code:    code,
		},
	}
	c.JSON(statusCode, errorResp)
}
