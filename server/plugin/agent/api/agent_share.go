package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

type agentShareApi struct{}

// CreateAgentShare 创建对外发布凭证
// @Tags     Agent对外发布
// @Summary  创建对外发布凭证
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateAgentShareRequest true "发布信息"
// @Success  200  {object} response.Response{data=response.AgentShareItem} "创建成功"
// @Router   /agent/share/createAgentShare [post]
func (a *agentShareApi) CreateAgentShare(c *gin.Context) {
	var req request.CreateAgentShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	item, err := service.Service.AgentShare.CreateShare(c, req)
	if err != nil {
		global.GVA_LOG.Error("创建对外发布凭证失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(item, c)
}

// UpdateAgentShare 更新对外发布凭证
// @Tags     Agent对外发布
// @Summary  更新对外发布凭证
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateAgentShareRequest true "发布信息"
// @Success  200  {object} response.Response "更新成功"
// @Router   /agent/share/updateAgentShare [put]
func (a *agentShareApi) UpdateAgentShare(c *gin.Context) {
	var req request.UpdateAgentShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.Service.AgentShare.UpdateShare(c, req); err != nil {
		global.GVA_LOG.Error("更新对外发布凭证失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// RevokeAgentShare 停用对外发布凭证（链接立即失效）
// @Tags     Agent对外发布
// @Summary  停用对外发布凭证
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.AgentShareIDRequest true "凭证ID"
// @Success  200  {object} response.Response "停用成功"
// @Router   /agent/share/revokeAgentShare [post]
func (a *agentShareApi) RevokeAgentShare(c *gin.Context) {
	var req request.AgentShareIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.Service.AgentShare.RevokeShare(c, req.ID); err != nil {
		global.GVA_LOG.Error("停用对外发布凭证失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已停用", c)
}

// DeleteAgentShare 删除对外发布凭证
// @Tags     Agent对外发布
// @Summary  删除对外发布凭证
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.AgentShareIDRequest true "凭证ID"
// @Success  200  {object} response.Response "删除成功"
// @Router   /agent/share/deleteAgentShare [delete]
func (a *agentShareApi) DeleteAgentShare(c *gin.Context) {
	var req request.AgentShareIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.Service.AgentShare.DeleteShare(c, req.ID); err != nil {
		global.GVA_LOG.Error("删除对外发布凭证失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// GetAgentShareList 获取某智能体的对外发布凭证列表
// @Tags     Agent对外发布
// @Summary  获取对外发布凭证列表
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    agentUUID query string true "Agent UUID"
// @Success  200  {object} response.PageResult "获取成功"
// @Router   /agent/share/getAgentShareList [get]
func (a *agentShareApi) GetAgentShareList(c *gin.Context) {
	var req request.AgentShareSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := service.Service.AgentShare.ListShares(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取对外发布凭证列表失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(response.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, c)
}
