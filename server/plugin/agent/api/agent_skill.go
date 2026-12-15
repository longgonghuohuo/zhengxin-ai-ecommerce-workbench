package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

var serviceAgentSkill = service.Service.AgentSkill

type AgentSkillApi struct{}

// CreateAgentSkill 创建技能
// @Tags     Agent技能管理
// @Summary  创建Agent技能
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateAgentSkill true "技能信息"
// @Success  200 {object} response.Response{data=model.AgentSkill} "创建成功"
// @Router   /agent/skill/createAgentSkill [post]
func (a *AgentSkillApi) CreateAgentSkill(c *gin.Context) {
	var req request.CreateAgentSkill
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	result, err := serviceAgentSkill.CreateAgentSkill(c, &req)
	if err != nil {
		global.GVA_LOG.Error("创建技能失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(result, "创建成功", c)
}

// DeleteAgentSkill 删除技能
// @Tags     Agent技能管理
// @Summary  删除Agent技能
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.DeleteAgentSkill true "技能ID"
// @Success  200 {object} response.Response "删除成功"
// @Router   /agent/skill/deleteAgentSkill [delete]
func (a *AgentSkillApi) DeleteAgentSkill(c *gin.Context) {
	var req request.DeleteAgentSkill
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	if err := serviceAgentSkill.DeleteAgentSkill(c, req.ID); err != nil {
		global.GVA_LOG.Error("删除技能失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// DeleteAgentSkillByIds 批量删除技能
// @Tags     Agent技能管理
// @Summary  批量删除Agent技能
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.AgentSkillIDs true "技能ID列表"
// @Success  200 {object} response.Response "删除成功"
// @Router   /agent/skill/deleteAgentSkillByIds [delete]
func (a *AgentSkillApi) DeleteAgentSkillByIds(c *gin.Context) {
	var req request.AgentSkillIDs
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	if err := serviceAgentSkill.DeleteAgentSkillByIds(c, req.IDs); err != nil {
		global.GVA_LOG.Error("批量删除技能失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// AssignAgentSkillCategory 批量归类技能
// @Tags     Agent技能管理
// @Summary  批量设置Agent技能的一级分类
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.AssignAgentSkillCategory true "技能ID列表与目标分类(categoryID=0 清空)"
// @Success  200 {object} response.Response "归类成功"
// @Router   /agent/skill/assignAgentSkillCategory [put]
func (a *AgentSkillApi) AssignAgentSkillCategory(c *gin.Context) {
	var req request.AssignAgentSkillCategory
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	updated, err := serviceAgentSkill.AssignAgentSkillCategory(c, &req)
	if err != nil {
		global.GVA_LOG.Error("批量归类技能失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage(fmt.Sprintf("已归类 %d 个技能", updated), c)
}

// UpdateAgentSkill 更新技能
// @Tags     Agent技能管理
// @Summary  更新Agent技能
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateAgentSkill true "技能信息"
// @Success  200 {object} response.Response "更新成功"
// @Router   /agent/skill/updateAgentSkill [put]
func (a *AgentSkillApi) UpdateAgentSkill(c *gin.Context) {
	var req request.UpdateAgentSkill
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	if err := serviceAgentSkill.UpdateAgentSkill(c, &req); err != nil {
		global.GVA_LOG.Error("更新技能失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("更新成功", c)
}

// GetAgentSkill 获取单个技能
// @Tags     Agent技能管理
// @Summary  获取单个Agent技能
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    id query uint true "技能ID"
// @Success  200 {object} response.Response{data=model.AgentSkill} "获取成功"
// @Router   /agent/skill/getAgentSkill [get]
func (a *AgentSkillApi) GetAgentSkill(c *gin.Context) {
	var req request.DeleteAgentSkill
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	result, err := serviceAgentSkill.GetAgentSkill(c, req.ID)
	if err != nil {
		global.GVA_LOG.Error("获取技能失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(result, "获取成功", c)
}

// GetAgentSkillList 获取技能列表
// @Tags     Agent技能管理
// @Summary  获取Agent技能列表（分页）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data query request.AgentSkillSearch true "搜索参数"
// @Success  200 {object} response.Response{data=response.PageResult} "获取成功"
// @Router   /agent/skill/getAgentSkillList [get]
func (a *AgentSkillApi) GetAgentSkillList(c *gin.Context) {
	var req request.AgentSkillSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	list, total, err := serviceAgentSkill.GetAgentSkillList(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取技能列表失败", zap.Error(err))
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

// GetAllAgentSkills 获取全部技能
// @Tags     Agent技能管理
// @Summary  获取全部Agent技能（不分页）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Success  200 {object} response.Response{data=[]model.AgentSkill} "获取成功"
// @Router   /agent/skill/getAllAgentSkills [get]
func (a *AgentSkillApi) GetAllAgentSkills(c *gin.Context) {
	list, err := serviceAgentSkill.GetAllAgentSkills(c)
	if err != nil {
		global.GVA_LOG.Error("获取全部技能失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(list, "获取成功", c)
}
