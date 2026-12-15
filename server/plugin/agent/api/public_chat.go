package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

var PublicChat = new(publicChatApi)

type publicChatApi struct{}

// GetPublicAgentInfo 获取公开Agent信息
// @Tags PublicAgent
// @Summary 获取公开Agent信息
// @Accept application/json
// @Produce application/json
// @Param shareCode query string true "分享码（Agent UUID）"
// @Success 200 {object} response.Response{data=model.Agent} "获取成功"
// @Router /agent/public/getAgentInfo [get]
func (a *publicChatApi) GetPublicAgentInfo(c *gin.Context) {
	shareCode := c.Query("shareCode")
	if shareCode == "" {
		response.FailWithMessage("shareCode不能为空", c)
		return
	}

	agent, share, err := service.PublicChat.GetPublicAgentInfo(shareCode)
	if err != nil {
		global.GVA_LOG.Error("获取公开Agent信息失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 返回安全的Agent信息（不包含敏感配置）
	var safeLLM gin.H
	if agent.LLM != nil {
		safeLLM = gin.H{
			"displayName":              agent.LLM.DisplayName,
			"reasoning":                agent.LLM.Reasoning,
			"reasoningEffortSupported": agent.LLM.ReasoningEffortSupported,
			"thinkingTypeSupported":    agent.LLM.ThinkingTypeSupported,
			"claudeEffortSupported":    agent.LLM.ClaudeEffortSupported,
		}
	}

	resp := agentResponse.PublicAgentInfoResponse{
		UUID:             agent.UUID.String(),
		ShareCode:        shareCode,
		LLM:              safeLLM,
		RequiresPassword: share != nil && share.RequirePassword(),
		Unlocked:         share == nil || !share.RequirePassword(),
		Variables:        agent.Variables,
	}
	if agent.Name != nil {
		resp.Name = *agent.Name
	}
	if agent.Avatar != nil {
		resp.Avatar = *agent.Avatar
	}

	response.OkWithData(resp, c)
}

// VerifyShareAccess 校验对外访问（口令门）
// @Tags PublicAgent
// @Summary 校验对外访问口令/有效期
// @Accept application/json
// @Produce application/json
// @Param data body request.VerifyShareAccessRequest true "校验请求"
// @Success 200 {object} response.Response "校验通过"
// @Router /agent/public/verifyAccess [post]
func (a *publicChatApi) VerifyShareAccess(c *gin.Context) {
	var req request.VerifyShareAccessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if _, _, err := service.Service.AgentShare.ValidateAccess(req.ShareCode, req.Password); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("校验通过", c)
}

// CreatePublicSession 匿名用户创建会话
// @Tags PublicAgent
// @Summary 匿名用户创建会话
// @Accept application/json
// @Produce application/json
// @Param data body request.PublicCreateSessionRequest true "创建会话请求"
// @Success 200 {object} response.Response{data=string} "创建成功，返回sessionID"
// @Router /agent/public/createSession [post]
func (a *publicChatApi) CreatePublicSession(c *gin.Context) {
	var req request.PublicCreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	sessionID, err := service.PublicChat.CreatePublicSession(req)
	if err != nil {
		global.GVA_LOG.Error("创建公开会话失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(gin.H{"sessionID": sessionID}, c)
}

// GetPublicSessions 获取匿名用户会话列表
// @Tags PublicAgent
// @Summary 获取匿名用户会话列表
// @Accept application/json
// @Produce application/json
// @Param shareCode query string true "分享码（Agent UUID）"
// @Param endUserID query string true "匿名用户ID"
// @Success 200 {object} response.Response{data=[]model.AgentSession} "获取成功"
// @Router /agent/public/getSessions [get]
func (a *publicChatApi) GetPublicSessions(c *gin.Context) {
	shareCode := c.Query("shareCode")
	endUserID := c.Query("endUserID")

	if shareCode == "" || endUserID == "" {
		response.FailWithMessage("shareCode和endUserID不能为空", c)
		return
	}

	req := request.PublicGetSessionsRequest{
		ShareCode: shareCode,
		EndUserID: endUserID,
	}

	sessions, err := service.PublicChat.GetPublicSessions(req)
	if err != nil {
		global.GVA_LOG.Error("获取会话列表失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(sessions, c)
}

// GetPublicMessages 获取会话消息历史
// @Tags PublicAgent
// @Summary 获取会话消息历史
// @Accept application/json
// @Produce application/json
// @Param sessionID query string true "会话ID"
// @Param endUserID query string true "匿名用户ID"
// @Success 200 {object} response.Response{data=[]model.AgentMessage} "获取成功"
// @Router /agent/public/getMessages [get]
func (a *publicChatApi) GetPublicMessages(c *gin.Context) {
	sessionID := c.Query("sessionID")
	endUserID := c.Query("endUserID")

	if sessionID == "" || endUserID == "" {
		response.FailWithMessage("sessionID和endUserID不能为空", c)
		return
	}

	req := request.PublicGetMessagesRequest{
		SessionID: sessionID,
		EndUserID: endUserID,
	}

	messages, err := service.PublicChat.GetPublicMessages(req)
	if err != nil {
		global.GVA_LOG.Error("获取消息历史失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(messages, c)
}

// PublicChat 公开聊天（匿名用户）
// @Tags PublicAgent
// @Summary 公开聊天（匿名用户）
// @Accept application/json
// @Produce text/event-stream
// @Param data body request.PublicChatRequest true "聊天请求"
// @Success 200 {object} response.Response{data=string}
// @Router /agent/public/chat [post]
func (a *publicChatApi) Chat(c *gin.Context) {
	var req request.PublicChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if req.SessionID == "" {
		response.FailWithMessage("sessionID不能为空", c)
		return
	}
	if req.EndUserID == "" {
		response.FailWithMessage("endUserID不能为空", c)
		return
	}
	if req.Content == nil || len(req.Content) == 0 {
		response.FailWithMessage("content不能为空", c)
		return
	}

	service.PublicAgentSSEHandler(c, req)
}

// GetSharedSession 获取分享的会话详情（公开访问，只读）
// @Tags PublicAgent
// @Summary 获取分享的会话详情
// @Accept application/json
// @Produce application/json
// @Param token query string true "分享令牌"
// @Success 200 {object} response.Response{data=agentResponse.SharedSessionResponse} "获取成功"
// @Router /agent/public/getSharedSession [get]
func (a *publicChatApi) GetSharedSession(c *gin.Context) {
	token := c.Query("token")

	if token == "" {
		response.FailWithMessage("token不能为空", c)
		return
	}

	session, agent, err := service.AgentSession.GetSharedSessionByToken(token)
	if err != nil {
		global.GVA_LOG.Error("获取分享会话失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 构造响应
	result := agentResponse.SharedSessionResponse{
		SessionID: session.SessionID.String(),
		Title:     "",
		Agent: agentResponse.SharedAgentInfo{
			UUID:   agent.UUID.String(),
			Name:   "",
			Avatar: "",
		},
		Messages:  session.Message,
		CreatedAt: session.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	if session.Title != nil {
		result.Title = *session.Title
	}
	if agent.Name != nil {
		result.Agent.Name = *agent.Name
	}
	if agent.Avatar != nil {
		result.Agent.Avatar = *agent.Avatar
	}
	// 分享者昵称（用于前端「Shared by xxx」）：按会话创建者查询
	if session.CreatedBy != nil {
		result.SharedBy = service.PublicChat.GetSharedByNickName(*session.CreatedBy)
	}

	response.OkWithData(result, c)
}
