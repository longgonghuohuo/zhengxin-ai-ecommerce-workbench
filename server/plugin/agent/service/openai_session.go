package service

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	"gorm.io/gorm"
)

type OpenAISessionService struct{}

var OpenAISession = new(OpenAISessionService)

// OpenAISessionListRequest OpenAI格式的会话列表请求
type OpenAISessionListRequest struct {
	Limit  int `json:"limit,omitempty" form:"limit"`   // 限制返回数量，默认20
	Offset int `json:"offset,omitempty" form:"offset"` // 偏移量，默认0
}

// OpenAISessionResponse OpenAI格式的会话响应
type OpenAISessionResponse struct {
	ID        string `json:"id"`
	Object    string `json:"object"`
	CreatedAt int64  `json:"created_at"`
	Title     string `json:"title,omitempty"`
	AgentID   string `json:"agent_id"`
	Metadata  struct {
		AgentUUID string `json:"agent_uuid"`
		AgentName string `json:"agent_name,omitempty"`
	} `json:"metadata"`
}

// OpenAISessionListResponse OpenAI格式的会话列表响应
type OpenAISessionListResponse struct {
	Object  string                  `json:"object"`
	Data    []OpenAISessionResponse `json:"data"`
	HasMore bool                    `json:"has_more"`
}

// OpenAISessionUpdateRequest OpenAI格式的会话更新请求
type OpenAISessionUpdateRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Title     string `json:"title" binding:"required"`
}

// OpenAISessionDeleteRequest OpenAI格式的会话删除请求
type OpenAISessionDeleteRequest struct {
	SessionID string `json:"session_id" binding:"required"`
}

// OpenAIMessageHistoryRequest OpenAI格式的消息历史请求
type OpenAIMessageHistoryRequest struct {
	Limit  int    `json:"limit,omitempty" form:"limit"`   // 限制返回数量，默认50
	Order  string `json:"order,omitempty" form:"order"`   // 排序方式：asc或desc，默认asc
	After  string `json:"after,omitempty" form:"after"`   // 游标分页，返回此ID之后的消息
	Before string `json:"before,omitempty" form:"before"` // 游标分页，返回此ID之前的消息
}

// OpenAIMessageResponse OpenAI格式的消息响应
type OpenAIMessageResponse struct {
	ID        string                 `json:"id"`
	Object    string                 `json:"object"`
	CreatedAt int64                  `json:"created_at"`
	ThreadID  string                 `json:"thread_id"` // 对应我们的session_id
	Role      string                 `json:"role"`
	Content   []OpenAIContentPart    `json:"content"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// OpenAIContentPart OpenAI格式的内容部分
type OpenAIContentPart struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// OpenAIMessageListResponse OpenAI格式的消息列表响应
type OpenAIMessageListResponse struct {
	Object  string                  `json:"object"`
	Data    []OpenAIMessageResponse `json:"data"`
	FirstID string                  `json:"first_id,omitempty"`
	LastID  string                  `json:"last_id,omitempty"`
	HasMore bool                    `json:"has_more"`
}

// GetSessionList 获取会话列表（通过API密钥认证）
func (s *OpenAISessionService) GetSessionList(c *gin.Context, req OpenAISessionListRequest, allowedAgents []uuid.UUID) (OpenAISessionListResponse, error) {
	// 设置默认值
	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 20
	}
	if req.Offset < 0 {
		req.Offset = 0
	}

	allSessions := make([]OpenAISessionResponse, 0)
	if len(allowedAgents) == 0 {
		return OpenAISessionListResponse{
			Object:  "list",
			Data:    allSessions,
			HasMore: false,
		}, nil
	}

	var sessions []model.AgentSession
	err := global.GVA_DB.Model(&model.AgentSession{}).
		Where("is_debug = ? AND is_anonymous = ?", false, false).
		Where("agent_uuid IN ?", allowedAgents).
		Order("updated_at DESC").
		Find(&sessions).Error
	if err != nil {
		return OpenAISessionListResponse{}, err
	}

	for _, session := range sessions {
		sessionID := ""
		if session.SessionID != nil {
			sessionID = session.SessionID.String()
		}

		title := "New Conversation"
		if session.Title != nil {
			title = *session.Title
		}

		sessionAgentUUID := agentuuid.String(session.AgentUUID)

		sessionResp := OpenAISessionResponse{
			ID:        sessionID,
			Object:    "thread",
			CreatedAt: session.CreatedAt.Unix(),
			Title:     title,
			AgentID:   sessionAgentUUID,
			Metadata: struct {
				AgentUUID string `json:"agent_uuid"`
				AgentName string `json:"agent_name,omitempty"`
			}{
				AgentUUID: sessionAgentUUID,
				AgentName: "",
			},
		}
		allSessions = append(allSessions, sessionResp)
	}

	// 应用分页
	start := req.Offset
	end := start + req.Limit
	if end > len(allSessions) {
		end = len(allSessions)
	}
	if start > len(allSessions) {
		start = len(allSessions)
	}

	paginatedSessions := allSessions[start:end]

	// 判断是否还有更多数据
	hasMore := end < len(allSessions)

	return OpenAISessionListResponse{
		Object:  "list",
		Data:    paginatedSessions,
		HasMore: hasMore,
	}, nil
}

// GetMessageHistory 获取消息历史（通过API密钥认证）
func (s *OpenAISessionService) GetMessageHistory(c *gin.Context, sessionID string, req OpenAIMessageHistoryRequest, allowedAgents []uuid.UUID) (OpenAIMessageListResponse, error) {
	// 验证会话ID格式
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return OpenAIMessageListResponse{}, fmt.Errorf("invalid session ID format")
	}

	// 验证会话是否属于允许的Agent
	_, err = s.getSessionForAllowedAgents(sessionUUID.String(), allowedAgents)
	if err != nil {
		return OpenAIMessageListResponse{}, err
	}

	// 设置默认值
	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 50
	}
	if req.Order == "" {
		req.Order = "asc"
	}

	// 获取消息历史（复用现有服务）
	messages, err := AgentMessage.GetAgentMessageHistoryRaw(c.Request.Context(), sessionID)
	if err != nil {
		return OpenAIMessageListResponse{}, err
	}

	// 转换为OpenAI格式
	data := make([]OpenAIMessageResponse, 0, len(messages))
	for _, msg := range messages {
		messageID, ok := getStringFromMap(msg, "messageID", "message_id")
		if !ok || messageID == "" {
			continue
		}

		role, ok := getStringFromMap(msg, "role")
		if !ok || role == "" {
			continue
		}

		// 处理内容
		var content []OpenAIContentPart
		if contentStr, ok := getStringFromMap(msg, "content"); ok && contentStr != "" {
			content = append(content, OpenAIContentPart{
				Type: "text",
				Text: contentStr,
			})
		}

		// 处理多部分内容
		if multiContent, ok := getSliceFromMap(msg, "multi_content", "multiContent"); ok {
			for _, part := range multiContent {
				if partMap, ok := part.(map[string]interface{}); ok {
					if partType, ok := partMap["type"].(string); ok && partType == "text" {
						if text, ok := partMap["text"].(string); ok && text != "" {
							content = append(content, OpenAIContentPart{
								Type: "text",
								Text: text,
							})
						}
					}
				}
			}
		}

		// 创建消息响应
		msgResp := OpenAIMessageResponse{
			ID:       messageID,
			Object:   "thread.message",
			ThreadID: sessionID,
			Role:     role,
			Content:  content,
		}

		// 解析创建时间
		if createdAtStr, ok := getStringFromMap(msg, "created_at", "CreatedAt", "createdAt"); ok {
			if createdAt, ok := parseFlexibleTime(createdAtStr); ok {
				msgResp.CreatedAt = createdAt.Unix()
			}
		}

		// 添加元数据
		metadata := make(map[string]interface{})
		if toolCalls, ok := getValueFromMap(msg, "tool_calls", "toolCalls"); ok && toolCalls != nil {
			metadata["tool_calls"] = toolCalls
		}
		if reasoningContent, ok := getValueFromMap(msg, "reasoning_content", "reasoningContent"); ok && reasoningContent != nil {
			metadata["reasoning_content"] = reasoningContent
		}
		if len(metadata) > 0 {
			msgResp.Metadata = metadata
		}

		data = append(data, msgResp)
	}

	// 应用排序
	if req.Order == "desc" {
		// 反转数组
		for i, j := 0, len(data)-1; i < j; i, j = i+1, j-1 {
			data[i], data[j] = data[j], data[i]
		}
	}

	// 应用分页
	start := 0
	end := len(data)

	// 处理游标分页
	if req.After != "" {
		for i, msg := range data {
			if msg.ID == req.After {
				start = i + 1
				break
			}
		}
	}
	if req.Before != "" {
		for i, msg := range data {
			if msg.ID == req.Before {
				end = i
				break
			}
		}
	}

	// 应用限制
	if start < end {
		if start+req.Limit < end {
			end = start + req.Limit
		}
		data = data[start:end]
	} else {
		data = []OpenAIMessageResponse{}
	}

	// 构建响应
	response := OpenAIMessageListResponse{
		Object:  "list",
		Data:    data,
		HasMore: end < len(messages),
	}

	if len(data) > 0 {
		response.FirstID = data[0].ID
		response.LastID = data[len(data)-1].ID
	}

	return response, nil
}

// UpdateSession 更新会话（通过API密钥认证）
func (s *OpenAISessionService) UpdateSession(c *gin.Context, sessionID string, req OpenAISessionUpdateRequest, allowedAgents []uuid.UUID) error {
	// 验证会话ID格式
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID format")
	}

	// 验证会话是否属于允许的Agent
	session, err := s.getSessionForAllowedAgents(sessionUUID.String(), allowedAgents)
	if err != nil {
		return err
	}
	if session.SessionID == nil {
		return fmt.Errorf("session not found")
	}

	return global.GVA_DB.Model(&model.AgentSession{}).
		Where("session_id = ?", *session.SessionID).
		Updates(map[string]interface{}{
			"title": req.Title,
		}).Error
}

// DeleteSession 删除会话（通过API密钥认证）
func (s *OpenAISessionService) DeleteSession(c *gin.Context, sessionID string, allowedAgents []uuid.UUID) error {
	// 验证会话ID格式
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID format")
	}

	// 验证会话是否属于允许的Agent
	session, err := s.getSessionForAllowedAgents(sessionUUID.String(), allowedAgents)
	if err != nil {
		return err
	}
	if session.SessionID == nil {
		return fmt.Errorf("session not found")
	}

	// 删除传播：删前快照 owner（不依赖软删/硬删），真正删掉了会话再打 stale 标记
	memOwners := UserMemory.CollectMemoryOwnersForSessions(c.Request.Context(), []uuid.UUID{*session.SessionID})
	tx := global.GVA_DB.Delete(&model.AgentSession{}, "session_id = ?", *session.SessionID)
	if tx.Error == nil && tx.RowsAffected > 0 {
		UserMemory.MarkOwnersStale(c.Request.Context(), memOwners)
	}
	return tx.Error
}

func (s *OpenAISessionService) getSessionForAllowedAgents(sessionID string, allowedAgents []uuid.UUID) (model.AgentSession, error) {
	var session model.AgentSession
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return session, err
	}

	err = global.GVA_DB.Where("session_id = ? AND is_debug = ? AND is_anonymous = ?", sessionUUID, false, false).First(&session).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return session, fmt.Errorf("session not found")
		}
		return session, err
	}

	if session.SessionID == nil {
		return session, fmt.Errorf("session not found")
	}

	if session.AgentUUID == nil || *session.AgentUUID == uuid.Nil {
		return session, fmt.Errorf("session has no associated agent")
	}

	if !containsUUID(allowedAgents, *session.AgentUUID) {
		return session, fmt.Errorf("access denied: session belongs to unauthorized agent")
	}

	return session, nil
}

func containsUUID(allowedAgents []uuid.UUID, target uuid.UUID) bool {
	for _, allowed := range allowedAgents {
		if allowed == target {
			return true
		}
	}
	return false
}

func getStringFromMap(data map[string]interface{}, keys ...string) (string, bool) {
	for _, key := range keys {
		value, ok := data[key]
		if !ok || value == nil {
			continue
		}
		str, ok := value.(string)
		if ok {
			return str, true
		}
	}
	return "", false
}

func getSliceFromMap(data map[string]interface{}, keys ...string) ([]interface{}, bool) {
	for _, key := range keys {
		value, ok := data[key]
		if !ok || value == nil {
			continue
		}
		slice, ok := value.([]interface{})
		if ok {
			return slice, true
		}
	}
	return nil, false
}

func getValueFromMap(data map[string]interface{}, keys ...string) (interface{}, bool) {
	for _, key := range keys {
		value, ok := data[key]
		if ok {
			return value, true
		}
	}
	return nil, false
}

func parseFlexibleTime(value string) (time.Time, bool) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999-07:00",
		"2006-01-02 15:04:05.999999",
		"2006-01-02 15:04:05",
	}

	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, true
		}
	}

	return time.Time{}, false
}
