package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/model/request"
	sysUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type WorkspaceRoleTaskApi struct{}

// GetWorkspaceRoleTaskList 获取岗位工作模板列表
// @Tags 企业 AI 工作台
// @Summary 按角色列出岗位工作模板（管理员）
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.WorkspaceRoleTaskSearch true "筛选参数"
// @Success 200 {object} response.Response{data=[]model.WorkspaceRoleTask} "获取成功"
// @Router /enterpriseWorkspace/getWorkspaceRoleTaskList [get]
func (a *WorkspaceRoleTaskApi) GetWorkspaceRoleTaskList(c *gin.Context) {
	var req request.WorkspaceRoleTaskSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	list, err := roleTaskService.GetWorkspaceRoleTaskList(req)
	if err != nil {
		global.GVA_LOG.Error("查询岗位工作模板失败", zap.Error(err),
			zap.Uint("userID", sysUtils.GetUserID(c)), zap.Uint("authorityID", req.AuthorityID))
		response.FailWithMessage("获取模板失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(list, "获取成功", c)
}

// CreateWorkspaceRoleTask 创建岗位工作模板
// @Tags 企业 AI 工作台
// @Summary 新建岗位工作模板（管理员）
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateWorkspaceRoleTaskRequest true "模板内容"
// @Success 200 {object} response.Response{data=model.WorkspaceRoleTask} "创建成功"
// @Router /enterpriseWorkspace/createWorkspaceRoleTask [post]
func (a *WorkspaceRoleTaskApi) CreateWorkspaceRoleTask(c *gin.Context) {
	var req request.CreateWorkspaceRoleTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	userID := sysUtils.GetUserID(c)
	task, err := roleTaskService.CreateWorkspaceRoleTask(req.WorkspaceRoleTaskInput, userID)
	if err != nil {
		global.GVA_LOG.Error("创建岗位工作模板失败", zap.Error(err),
			zap.Uint("userID", userID), zap.Uint("authorityID", req.AuthorityID), zap.String("title", req.Title))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "创建成功", c)
}

// UpdateWorkspaceRoleTask 更新岗位工作模板
// @Tags 企业 AI 工作台
// @Summary 更新岗位工作模板（管理员）
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateWorkspaceRoleTaskRequest true "模板内容"
// @Success 200 {object} response.Response{data=model.WorkspaceRoleTask} "更新成功"
// @Router /enterpriseWorkspace/updateWorkspaceRoleTask [put]
func (a *WorkspaceRoleTaskApi) UpdateWorkspaceRoleTask(c *gin.Context) {
	var req request.UpdateWorkspaceRoleTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	userID := sysUtils.GetUserID(c)
	task, err := roleTaskService.UpdateWorkspaceRoleTask(req.ID, req.WorkspaceRoleTaskInput, userID)
	if err != nil {
		global.GVA_LOG.Error("更新岗位工作模板失败", zap.Error(err),
			zap.Uint("userID", userID), zap.Uint("taskID", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "更新成功", c)
}

// DeleteWorkspaceRoleTask 删除岗位工作模板
// @Tags 企业 AI 工作台
// @Summary 删除岗位工作模板（管理员）
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.DeleteWorkspaceRoleTaskRequest true "模板 ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /enterpriseWorkspace/deleteWorkspaceRoleTask [delete]
func (a *WorkspaceRoleTaskApi) DeleteWorkspaceRoleTask(c *gin.Context) {
	var req request.DeleteWorkspaceRoleTaskRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := roleTaskService.DeleteWorkspaceRoleTask(req.ID); err != nil {
		global.GVA_LOG.Error("删除岗位工作模板失败", zap.Error(err),
			zap.Uint("userID", sysUtils.GetUserID(c)), zap.Uint("taskID", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}
