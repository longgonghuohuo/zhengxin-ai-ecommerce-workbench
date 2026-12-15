package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	agentRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"go.uber.org/zap"
)

type auditApi struct{}

// GetSessionAuditList 获取会话审计列表
// @Tags AgentAudit
// @Summary 获取会话审计列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.SessionAuditSearch true "审计查询参数"
// @Success 200 {object} commonResponse.Response{data=commonResponse.PageResult} "获取成功"
// @Router /agent/audit/getSessionAuditList [get]
func (a *auditApi) GetSessionAuditList(c *gin.Context) {
	var req agentRequest.SessionAuditSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := serviceAudit.GetSessionAuditList(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取会话审计列表失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithDetailed(commonResponse.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetSessionAuditDetail 获取会话审计详情
// @Tags AgentAudit
// @Summary 获取会话审计详情
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param sessionID query string true "会话ID"
// @Success 200 {object} commonResponse.Response{data=response.SessionAuditDetail} "获取成功"
// @Router /agent/audit/getSessionAuditDetail [get]
func (a *auditApi) GetSessionAuditDetail(c *gin.Context) {
	sessionID := c.Query("sessionID")
	if sessionID == "" {
		commonResponse.FailWithMessage("sessionID不能为空", c)
		return
	}

	detail, err := serviceAudit.GetSessionAuditDetail(c, sessionID)
	if err != nil {
		global.GVA_LOG.Error("获取会话审计详情失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithData(detail, c)
}

// CreateSessionShare 创建会话分享
// @Tags AgentAudit
// @Summary 创建会话分享
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SessionShareCreateRequest true "创建分享请求"
// @Success 200 {object} commonResponse.Response{data=response.SessionShareItem} "创建成功"
// @Router /agent/audit/createSessionShare [post]
func (a *auditApi) CreateSessionShare(c *gin.Context) {
	var req agentRequest.SessionShareCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	item, err := serviceAudit.CreateSessionShare(c, req)
	if err != nil {
		global.GVA_LOG.Error("创建会话分享失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithData(item, c)
}

// GetSessionShareList 获取会话分享记录
// @Tags AgentAudit
// @Summary 获取会话分享记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.SessionShareSearch true "分享记录查询参数"
// @Success 200 {object} commonResponse.Response{data=commonResponse.PageResult} "获取成功"
// @Router /agent/audit/getSessionShareList [get]
func (a *auditApi) GetSessionShareList(c *gin.Context) {
	var req agentRequest.SessionShareSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := serviceAudit.GetSessionShareList(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取会话分享记录失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithDetailed(commonResponse.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetMySessionShareList 获取我的会话分享记录
// @Tags AgentAudit
// @Summary 获取我的会话分享记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.SessionShareSearch true "我的分享记录查询参数"
// @Success 200 {object} commonResponse.Response{data=commonResponse.PageResult} "获取成功"
// @Router /agent/audit/getMySessionShareList [get]
func (a *auditApi) GetMySessionShareList(c *gin.Context) {
	var req agentRequest.SessionShareSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := serviceAudit.GetMySessionShareList(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取我的会话分享记录失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithDetailed(commonResponse.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetAgentSessionShareList 获取指定智能体的会话分享记录（嵌入编辑页）
// @Tags AgentAudit
// @Summary 获取指定智能体的会话分享记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.SessionShareSearch true "分享记录查询参数(需带 agentUUID)"
// @Success 200 {object} commonResponse.Response{data=commonResponse.PageResult} "获取成功"
// @Router /agent/audit/getAgentSessionShareList [get]
func (a *auditApi) GetAgentSessionShareList(c *gin.Context) {
	var req agentRequest.SessionShareSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := serviceAudit.GetAgentSessionShareList(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取智能体会话分享记录失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithDetailed(commonResponse.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// RevokeAgentSessionShare 撤销指定智能体下的会话分享（角色感知）
// @Tags AgentAudit
// @Summary 撤销会话分享(角色感知)
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SessionShareRevokeRequest true "撤销分享请求"
// @Success 200 {object} commonResponse.Response{msg=string} "撤销成功"
// @Router /agent/audit/revokeAgentSessionShare [post]
func (a *auditApi) RevokeAgentSessionShare(c *gin.Context) {
	var req agentRequest.SessionShareRevokeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	if err := serviceAudit.RevokeAgentSessionShare(c, req.ID); err != nil {
		global.GVA_LOG.Error("撤销会话分享失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithMessage("撤销成功", c)
}

// RevokeSessionShare 撤销会话分享
// @Tags AgentAudit
// @Summary 撤销会话分享
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SessionShareRevokeRequest true "撤销分享请求"
// @Success 200 {object} commonResponse.Response{msg=string} "撤销成功"
// @Router /agent/audit/revokeSessionShare [post]
func (a *auditApi) RevokeSessionShare(c *gin.Context) {
	var req agentRequest.SessionShareRevokeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	if err := serviceAudit.RevokeSessionShare(c, req.ID); err != nil {
		global.GVA_LOG.Error("撤销会话分享失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithMessage("撤销成功", c)
}

// RevokeMySessionShare 撤销我的会话分享
// @Tags AgentAudit
// @Summary 撤销我的会话分享
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SessionShareRevokeRequest true "撤销分享请求"
// @Success 200 {object} commonResponse.Response{msg=string} "撤销成功"
// @Router /agent/audit/revokeMySessionShare [post]
func (a *auditApi) RevokeMySessionShare(c *gin.Context) {
	var req agentRequest.SessionShareRevokeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	if err := serviceAudit.RevokeMySessionShare(c, req.ID); err != nil {
		global.GVA_LOG.Error("撤销我的会话分享失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithMessage("撤销成功", c)
}
