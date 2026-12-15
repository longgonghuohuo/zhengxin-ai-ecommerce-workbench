package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/request"
)

// ScheduleApi 定时任务管理接口
type ScheduleApi struct{}

// ListScheduledTasks 获取定时任务列表
// @Tags     任务监控-定时任务
// @Summary  获取定时任务列表
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=[]model.ScheduledTask} "定时任务列表"
// @Router   /taskMonitor/listScheduledTasks [get]
func (a *ScheduleApi) ListScheduledTasks(c *gin.Context) {
	list, err := scheduleService.List()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// ListSchedulerEntries 获取运行中的全部定时任务（含各插件代码硬注册的）
// @Tags     任务监控-定时任务
// @Summary  获取运行中的全部定时任务
// @Description 来自 asynq Inspector，覆盖各插件代码注册 + 本平台 DB 管理的定时任务
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=[]response.SchedulerEntryItem} "定时任务条目列表"
// @Router   /taskMonitor/listSchedulerEntries [get]
func (a *ScheduleApi) ListSchedulerEntries(c *gin.Context) {
	list, err := scheduleService.ListLiveEntries()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// ClearTaskError 清除某 task type 的报错记录
// @Tags     任务监控-定时任务
// @Summary  清除任务报错记录
// @Description 修复后调用，让该 task type 的「最近报错」恢复为空
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ClearTaskErrorRequest true "task type"
// @Success  200  {object} response.Response{msg=string} "清除成功"
// @Router   /taskMonitor/clearTaskError [post]
func (a *ScheduleApi) ClearTaskError(c *gin.Context) {
	var req request.ClearTaskErrorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := scheduleService.ClearTaskError(req.Type); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已清除", c)
}

// CreateScheduledTask 创建定时任务
// @Tags     任务监控-定时任务
// @Summary  创建定时任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateScheduledTaskRequest true "定时任务信息"
// @Success  200  {object} response.Response{data=model.ScheduledTask,msg=string} "创建成功"
// @Router   /taskMonitor/createScheduledTask [post]
func (a *ScheduleApi) CreateScheduledTask(c *gin.Context) {
	var req request.CreateScheduledTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	t, err := scheduleService.Create(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(t, "创建成功", c)
}

// UpdateScheduledTask 更新定时任务
// @Tags     任务监控-定时任务
// @Summary  更新定时任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateScheduledTaskRequest true "定时任务信息"
// @Success  200  {object} response.Response{data=model.ScheduledTask,msg=string} "更新成功"
// @Router   /taskMonitor/updateScheduledTask [post]
func (a *ScheduleApi) UpdateScheduledTask(c *gin.Context) {
	var req request.UpdateScheduledTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	t, err := scheduleService.Update(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(t, "更新成功", c)
}

// DeleteScheduledTask 删除定时任务
// @Tags     任务监控-定时任务
// @Summary  删除定时任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.IDRequest true "记录 ID"
// @Success  200  {object} response.Response{msg=string} "删除成功"
// @Router   /taskMonitor/deleteScheduledTask [post]
func (a *ScheduleApi) DeleteScheduledTask(c *gin.Context) {
	var req request.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := scheduleService.Delete(req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// ToggleScheduledTask 启停定时任务
// @Tags     任务监控-定时任务
// @Summary  启停定时任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ToggleScheduledTaskRequest true "id, enabled"
// @Success  200  {object} response.Response{data=model.ScheduledTask,msg=string} "操作成功"
// @Router   /taskMonitor/toggleScheduledTask [post]
func (a *ScheduleApi) ToggleScheduledTask(c *gin.Context) {
	var req request.ToggleScheduledTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	t, err := scheduleService.Toggle(req.ID, req.Enabled)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(t, "操作成功", c)
}
