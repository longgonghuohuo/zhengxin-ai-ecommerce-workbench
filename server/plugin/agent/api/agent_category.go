package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	agentPermission "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/permission"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	sysUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

var serviceAgentCategory = service.Service.AgentCategory

type AgentCategoryApi struct{}

// GetAgentCategoryList 获取智能体一级分类
// @Tags Agent分类管理
// @Summary 获取智能体一级分类
// @Security ApiKeyAuth
// @Produce application/json
// @Param includeDisabled query bool false "是否包含停用分类，仅分类管理员生效"
// @Success 200 {object} response.Response{data=[]model.AgentCategory} "获取成功"
// @Router /agent/category/getAgentCategoryList [get]
func (a *AgentCategoryApi) GetAgentCategoryList(c *gin.Context) {
	includeDisabled, _ := strconv.ParseBool(c.Query("includeDisabled"))
	includeDisabled = includeDisabled && agentPermission.CanManageAgentCategories(sysUtils.GetUserAuthorityId(c))
	list, err := serviceAgentCategory.GetAgentCategoryList(includeDisabled)
	if err != nil {
		global.GVA_LOG.Error("获取智能体分类失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(list, "获取成功", c)
}

// CreateAgentCategory 创建智能体一级分类
// @Tags Agent分类管理
// @Summary 创建智能体一级分类
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateAgentCategory true "分类信息"
// @Success 200 {object} response.Response{data=model.AgentCategory} "创建成功"
// @Router /agent/category/createAgentCategory [post]
func (a *AgentCategoryApi) CreateAgentCategory(c *gin.Context) {
	if !requireAgentCategoryAdmin(c) {
		return
	}
	var info request.CreateAgentCategory
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	category, err := serviceAgentCategory.CreateAgentCategory(info, sysUtils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("创建智能体分类失败", zap.String("categoryKey", info.Key), zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(category, "创建成功", c)
}

// UpdateAgentCategory 更新智能体一级分类
// @Tags Agent分类管理
// @Summary 更新智能体一级分类
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateAgentCategory true "分类信息"
// @Success 200 {object} response.Response "更新成功"
// @Router /agent/category/updateAgentCategory [put]
func (a *AgentCategoryApi) UpdateAgentCategory(c *gin.Context) {
	if !requireAgentCategoryAdmin(c) {
		return
	}
	var info request.UpdateAgentCategory
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := serviceAgentCategory.UpdateAgentCategory(info, sysUtils.GetUserID(c)); err != nil {
		global.GVA_LOG.Error("更新智能体分类失败", zap.Uint("categoryID", info.ID), zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// DeleteAgentCategory 删除智能体一级分类
// @Tags Agent分类管理
// @Summary 删除未被智能体使用的一级分类
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "分类ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /agent/category/deleteAgentCategory [delete]
func (a *AgentCategoryApi) DeleteAgentCategory(c *gin.Context) {
	if !requireAgentCategoryAdmin(c) {
		return
	}
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil || id == 0 {
		response.FailWithMessage("分类ID无效", c)
		return
	}
	if err := serviceAgentCategory.DeleteAgentCategory(uint(id)); err != nil {
		global.GVA_LOG.Error("删除智能体分类失败", zap.Uint64("categoryID", id), zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// ReorderAgentCategories 调整智能体一级分类顺序
// @Tags Agent分类管理
// @Summary 调整智能体一级分类顺序
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.ReorderAgentCategories true "分类ID顺序"
// @Success 200 {object} response.Response "排序成功"
// @Router /agent/category/reorderAgentCategories [put]
func (a *AgentCategoryApi) ReorderAgentCategories(c *gin.Context) {
	if !requireAgentCategoryAdmin(c) {
		return
	}
	var info request.ReorderAgentCategories
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := serviceAgentCategory.ReorderAgentCategories(info.IDs, sysUtils.GetUserID(c)); err != nil {
		global.GVA_LOG.Error("调整智能体分类顺序失败", zap.Int("categoryCount", len(info.IDs)), zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("排序成功", c)
}

// AssignAgentCategory 批量设置智能体一级分类
// @Tags Agent分类管理
// @Summary 批量设置智能体一级分类
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.AssignAgentCategory true "智能体UUID与目标分类，categoryID=0表示清空"
// @Success 200 {object} response.Response{data=agentResponse.AssignAgentCategoryResult} "归类成功"
// @Router /agent/category/assignAgentCategory [put]
func (a *AgentCategoryApi) AssignAgentCategory(c *gin.Context) {
	if !requireAgentCategoryAdmin(c) {
		return
	}
	var info request.AssignAgentCategory
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	updated, err := serviceAgentCategory.AssignAgentCategory(info, sysUtils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error(
			"批量设置智能体分类失败",
			zap.Int("agentCount", len(info.AgentUUIDs)),
			zap.Uint("categoryID", info.CategoryID),
			zap.Uint("userID", sysUtils.GetUserID(c)),
			zap.Error(err),
		)
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(agentResponse.AssignAgentCategoryResult{Updated: updated}, "归类成功", c)
}

func requireAgentCategoryAdmin(c *gin.Context) bool {
	if agentPermission.CanManageAgentCategories(sysUtils.GetUserAuthorityId(c)) {
		return true
	}
	response.FailWithMessage("当前角色无智能体分类管理权限", c)
	return false
}
