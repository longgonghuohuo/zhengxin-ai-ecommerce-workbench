package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

var serviceAgentTag = service.Service.AgentTag

type AgentTagApi struct{}

// CreateAgentTag 创建标签
// @Tags     Agent标签管理
// @Summary  创建Agent标签
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateAgentTag true "标签信息"
// @Success  200 {object} response.Response{data=model.AgentTag} "创建成功"
// @Router   /agent/tag/createAgentTag [post]
func (a *AgentTagApi) CreateAgentTag(c *gin.Context) {
	var req request.CreateAgentTag
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	tag, err := serviceAgentTag.CreateAgentTag(c, &req)
	if err != nil {
		global.GVA_LOG.Error("创建标签失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(tag, "创建成功", c)
}

// DeleteAgentTag 删除标签
// @Tags     Agent标签管理
// @Summary  删除Agent标签
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.DeleteAgentTag true "标签ID"
// @Success  200 {object} response.Response "删除成功"
// @Router   /agent/tag/deleteAgentTag [delete]
func (a *AgentTagApi) DeleteAgentTag(c *gin.Context) {
	var req request.DeleteAgentTag
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	if err := serviceAgentTag.DeleteAgentTag(c, req.ID); err != nil {
		global.GVA_LOG.Error("删除标签失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// DeleteAgentTagByIds 批量删除标签
// @Tags     Agent标签管理
// @Summary  批量删除Agent标签
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.AgentTagIDs true "标签ID列表"
// @Success  200 {object} response.Response "删除成功"
// @Router   /agent/tag/deleteAgentTagByIds [delete]
func (a *AgentTagApi) DeleteAgentTagByIds(c *gin.Context) {
	var req request.AgentTagIDs
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	if err := serviceAgentTag.DeleteAgentTagByIds(c, req.IDs); err != nil {
		global.GVA_LOG.Error("批量删除标签失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// UpdateAgentTag 更新标签
// @Tags     Agent标签管理
// @Summary  更新Agent标签
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateAgentTag true "标签信息"
// @Success  200 {object} response.Response "更新成功"
// @Router   /agent/tag/updateAgentTag [put]
func (a *AgentTagApi) UpdateAgentTag(c *gin.Context) {
	var req request.UpdateAgentTag
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	if err := serviceAgentTag.UpdateAgentTag(c, &req); err != nil {
		global.GVA_LOG.Error("更新标签失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("更新成功", c)
}

// GetAgentTag 获取单个标签
// @Tags     Agent标签管理
// @Summary  获取单个Agent标签
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    id query uint true "标签ID"
// @Success  200 {object} response.Response{data=model.AgentTag} "获取成功"
// @Router   /agent/tag/getAgentTag [get]
func (a *AgentTagApi) GetAgentTag(c *gin.Context) {
	var req request.DeleteAgentTag
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	tag, err := serviceAgentTag.GetAgentTag(c, req.ID)
	if err != nil {
		global.GVA_LOG.Error("获取标签失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(tag, "获取成功", c)
}

// GetAgentTagList 获取标签列表
// @Tags     Agent标签管理
// @Summary  获取Agent标签列表（分页）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data query request.AgentTagSearch true "搜索参数"
// @Success  200 {object} response.Response{data=response.PageResult} "获取成功"
// @Router   /agent/tag/getAgentTagList [get]
func (a *AgentTagApi) GetAgentTagList(c *gin.Context) {
	var req request.AgentTagSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	list, total, err := serviceAgentTag.GetAgentTagList(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取标签列表失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetAllAgentTags 获取所有标签
// @Tags     Agent标签管理
// @Summary  获取所有Agent标签（不分页）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Success  200 {object} response.Response{data=[]model.AgentTag} "获取成功"
// @Router   /agent/tag/getAllAgentTags [get]
func (a *AgentTagApi) GetAllAgentTags(c *gin.Context) {
	list, err := serviceAgentTag.GetAllAgentTags(c)
	if err != nil {
		global.GVA_LOG.Error("获取标签列表失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(list, "获取成功", c)
}
