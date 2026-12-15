package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model/response"
	viralService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type ViralVideoReplicatorAPI struct{}

// GetConfig 获取爆款短视频复刻配置
// @Tags 爆款短视频复刻
// @Summary 获取输入限制、视频模型与封装能力
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=response.Config,msg=string} "插件配置"
// @Router /viralVideoReplicator/getConfig [get]
func (a *ViralVideoReplicatorAPI) GetConfig(c *gin.Context) {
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

// CreateTask 创建爆款短视频复刻分析任务
// @Tags 爆款短视频复刻
// @Summary 校验输入并创建不触发付费生成的复刻计划
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateTaskRequest true "视频、参考图与替换目标"
// @Success 200 {object} response.Response{data=model.Task,msg=string} "创建成功"
// @Router /viralVideoReplicator/createTask [post]
func (a *ViralVideoReplicatorAPI) CreateTask(c *gin.Context) {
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
		global.GVA_LOG.Error("创建爆款短视频复刻任务失败", zap.Error(err), zap.Uint("companyId", actor.CompanyID), zap.Uint("userId", actor.UserID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "复刻方案已生成，请确认后再调用付费模型", c)
}

// ConfirmTask 确认并开始付费视频生成
// @Tags 爆款短视频复刻
// @Summary 持久化用户确认并创建真实 AI 视频子任务
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.ConfirmTaskRequest true "任务ID与确认提示词"
// @Success 200 {object} response.Response{data=model.Task,msg=string} "已提交生成"
// @Router /viralVideoReplicator/confirmTask [post]
func (a *ViralVideoReplicatorAPI) ConfirmTask(c *gin.Context) {
	var req modelRequest.ConfirmTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.ConfirmTask(c.Request.Context(), req, actor)
	if err != nil {
		global.GVA_LOG.Error("确认爆款短视频复刻任务失败", zap.Error(err), zap.Uint("taskId", req.ID), zap.Uint("companyId", actor.CompanyID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "已确认并提交真实视频生成", c)
}

// GetTaskDetail 获取任务详情
// @Tags 爆款短视频复刻
// @Summary 获取企业范围内的计划、生成进度、成片和 QA
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "任务ID"
// @Success 200 {object} response.Response{data=response.TaskDetail,msg=string} "任务详情"
// @Router /viralVideoReplicator/getTaskDetail [get]
func (a *ViralVideoReplicatorAPI) GetTaskDetail(c *gin.Context) {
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

// GetTaskList 获取任务历史
// @Tags 爆款短视频复刻
// @Summary 分页获取当前企业的视频复刻历史
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.TaskSearch true "分页与状态"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "任务列表"
// @Router /viralVideoReplicator/getTaskList [get]
func (a *ViralVideoReplicatorAPI) GetTaskList(c *gin.Context) {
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
	response.OkWithData(modelResponse.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, c)
}

// RetryTask 重置失败任务
// @Tags 爆款短视频复刻
// @Summary 安全恢复既有输出/子任务，只有模型明确失败时才重置到待确认
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.TaskIDRequest true "任务ID"
// @Success 200 {object} response.Response{data=model.Task,msg=string} "已重置"
// @Router /viralVideoReplicator/retryTask [post]
func (a *ViralVideoReplicatorAPI) RetryTask(c *gin.Context) {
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
		response.FailWithMessage(err.Error(), c)
		return
	}
	message := "失败任务已重置，请重新确认后再生成"
	if task.Status == "generating" {
		message = "已恢复监控既有视频子任务，不会重复创建付费生成"
	} else if task.Status == "finalizing" {
		message = "已复用既有模型输出并恢复封装，不会重复创建付费生成"
	}
	response.OkWithDetailed(task, message, c)
}

// DeleteTask 删除终态任务
// @Tags 爆款短视频复刻
// @Summary 删除当前用户可管理的终态记录
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.TaskIDRequest true "任务ID"
// @Success 200 {object} response.Response{msg=string} "已删除"
// @Router /viralVideoReplicator/deleteTask [delete]
func (a *ViralVideoReplicatorAPI) DeleteTask(c *gin.Context) {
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
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("任务记录已删除，不自动删除输入媒体与已生成文件", c)
}

func currentActor(c *gin.Context) (viralService.Actor, bool) {
	actor, err := viralService.ResolveActor(utils.GetUserID(c), utils.GetOrgId(c), utils.GetUserAuthorityId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return viralService.Actor{}, false
	}
	return actor, true
}
