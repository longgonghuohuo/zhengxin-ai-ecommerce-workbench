package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"go.uber.org/zap"
)

var AgentSession = new(as)

type as struct{}

// CreateAgentSession 创建会话
// @Tags AgentSession
// @Summary 创建会话
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.AgentSessionCreate true "创建会话"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /agent/session/CreateAgentSession [post]
func (a *as) CreateAgentSession(c *gin.Context) {
	var info request.AgentSessionCreate
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	sessionID, err := serviceAgentSession.CreateAgentSession(c, info)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"sessionID": sessionID}, c)
}

// DeleteAgentSession 删除会话
// @Tags AgentSession
// @Summary 删除会话
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.AgentSessionDelete true "删除会话"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/session/deleteAgentSession [delete]
func (a *as) DeleteAgentSession(c *gin.Context) {
	var info request.AgentSessionDelete
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = serviceAgentSession.DeleteAgentSession(c, info)
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// DeleteAgentSessionByIds 批量删除会话
// @Tags AgentSession
// @Summary 批量删除会话
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param IDs[] query []string true "会话ID数组" collectionFormat(multi)
// @Success 200 {object} response.Response{msg=string} "批量删除成功"
// @Router /agent/session/deleteAgentSessionByIDs [delete]
func (a *as) DeleteAgentSessionByIDs(c *gin.Context) {
	sessionIDs := c.QueryArray("sessionIDs[]")
	err := serviceAgentSession.DeleteAgentSessionByIds(c, sessionIDs)
	if err != nil {
		global.GVA_LOG.Error("批量删除失败!", zap.Error(err))
		response.FailWithMessage("批量删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("批量删除成功", c)
}

// UpdateAgentSession 更新会话
// @Tags AgentSession
// @Summary 更新会话
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param sessionID path string true "会话ID"
// @Param data body request.AgentSessionUpdate true "更新会话"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /agent/session/updateAgentSession [put]
func (a *as) UpdateAgentSession(c *gin.Context) {
	var info request.AgentSessionUpdate
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = serviceAgentSession.UpdateAgentSession(c, info)
	if err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// MarkSessionRead 清除会话的未读标记
// @Tags     AgentSession
// @Summary  标记会话已读
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    sessionID query string true "会话ID"
// @Success  200 {object} response.Response{msg=string} "已读"
// @Router   /agent/markSessionRead [put]
func (a *as) MarkSessionRead(c *gin.Context) {
	sid := c.Query("sessionID")
	if sid == "" {
		response.FailWithMessage("sessionID不能为空", c)
		return
	}
	if err := serviceAgentSession.MarkSessionRead(c, sid); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已读", c)
}

// GetAgentSession 用id查询会话
// @Tags AgentSession
// @Summary 用id查询会话
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param sessionID query string true "会话ID"
// @Success 200 {object} response.Response{data=model.AgentSession,msg=string} "查询成功"
// @Router /agent/session/getAgentSessionBySessionID [get]
func (a *as) GetAgentSession(c *gin.Context) {
	sessionID := c.Query("sessionID")
	if sessionID == "" {
		response.FailWithMessage("sessionID不能为空", c)
		return
	}

	reas, err := serviceAgentSession.GetAgentSessionBySessionID(c, sessionID)
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(reas, c)
}

// GetAgentSessionList 分页获取会话列表
// @Tags AgentSession
// @Summary 分页获取会话列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.AgentSessionSearch true "分页获取会话列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /agent/session/getAgentSessionList [get]
func (a *as) GetAgentSessionList(c *gin.Context) {
	var pageInfo request.AgentSessionSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := serviceAgentSession.GetAgentSessionInfoList(c, pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}
