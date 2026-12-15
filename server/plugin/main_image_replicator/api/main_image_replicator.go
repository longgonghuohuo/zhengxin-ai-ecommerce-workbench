package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model/request"
	mirService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type MainImageReplicatorAPI struct{}

// GetConfig 获取主图视觉复刻配置
// @Tags     主图视觉复刻
// @Summary  获取素材限制、固定输出规格和模型可用状态
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=response.Config,msg=string} "插件配置"
// @Router   /mainImageReplicator/getConfig [get]
func (a *MainImageReplicatorAPI) GetConfig(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	config, err := taskService.GetConfig(c.Request.Context(), actor)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(config, c)
}

// CreateTask 创建主图视觉复刻任务
// @Tags     主图视觉复刻
// @Summary  按产品图和参考主图创建固定五张异步生成任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateTaskRequest true "产品图、参考图和补充要求"
// @Success  200 {object} response.Response{data=model.Task,msg=string} "创建成功"
// @Router   /mainImageReplicator/createTask [post]
func (a *MainImageReplicatorAPI) CreateTask(c *gin.Context) {
	var req modelRequest.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.CreateTask(c.Request.Context(), req, actor)
	if err != nil {
		global.GVA_LOG.Error("创建主图视觉复刻任务失败", zap.Error(err), zap.Uint("companyId", actor.CompanyID), zap.Uint("sourceOrgId", actor.SourceOrgID), zap.Uint("userId", actor.UserID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "五张主图生成任务已提交", c)
}

// GetTaskDetail 获取主图视觉复刻任务详情
// @Tags     主图视觉复刻
// @Summary  获取当前用户任务的素材、进度和五张结果
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query uint true "任务ID"
// @Success  200 {object} response.Response{data=response.TaskDetail,msg=string} "任务详情"
// @Router   /mainImageReplicator/getTaskDetail [get]
func (a *MainImageReplicatorAPI) GetTaskDetail(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	detail, err := taskService.GetTaskDetail(c.Request.Context(), req.ID, actor)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(detail, c)
}

// GetTaskList 获取主图视觉复刻历史
// @Tags     主图视觉复刻
// @Summary  分页获取当前组织当前用户的生成历史
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.TaskSearch true "分页与状态筛选"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "任务列表"
// @Router   /mainImageReplicator/getTaskList [get]
func (a *MainImageReplicatorAPI) GetTaskList(c *gin.Context) {
	var req modelRequest.TaskSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	list, total, err := taskService.GetTaskList(c.Request.Context(), req, actor)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(response.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, c)
}

// RetryTask 重试主图视觉复刻任务
// @Tags     主图视觉复刻
// @Summary  重试当前用户的失败任务并保留已成功结果
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskIDRequest true "任务ID"
// @Success  200 {object} response.Response{data=model.Task,msg=string} "重试成功"
// @Router   /mainImageReplicator/retryTask [post]
func (a *MainImageReplicatorAPI) RetryTask(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.RetryTask(c.Request.Context(), req.ID, actor)
	if err != nil {
		global.GVA_LOG.Error("重试主图视觉复刻任务失败", zap.Error(err), zap.Uint("taskId", req.ID), zap.Uint("companyId", actor.CompanyID), zap.Uint("userId", actor.UserID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "任务已重新提交", c)
}

// DeleteTask 删除主图视觉复刻任务
// @Tags     主图视觉复刻
// @Summary  删除当前用户的已结束任务但保留素材库图片
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskIDRequest true "任务ID"
// @Success  200 {object} response.Response{msg=string} "删除成功"
// @Router   /mainImageReplicator/deleteTask [delete]
func (a *MainImageReplicatorAPI) DeleteTask(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := taskService.DeleteTask(c.Request.Context(), req.ID, actor); err != nil {
		global.GVA_LOG.Error("删除主图视觉复刻任务失败", zap.Error(err), zap.Uint("taskId", req.ID), zap.Uint("companyId", actor.CompanyID), zap.Uint("userId", actor.UserID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("任务记录已删除，素材库图片已保留", c)
}

func currentActor(c *gin.Context) (mirService.Actor, bool) {
	actor, err := mirService.ResolveActor(utils.GetUserID(c), utils.GetOrgId(c), utils.GetUserAuthorityId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return mirService.Actor{}, false
	}
	return actor, true
}
