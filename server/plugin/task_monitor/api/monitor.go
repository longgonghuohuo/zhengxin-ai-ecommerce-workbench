package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/request"
)

// MonitorApi 任务监控（队列/任务）相关接口
type MonitorApi struct{}

// GetQueueOverview 获取队列总览
// @Tags     任务监控
// @Summary  获取队列总览
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=response.QueueOverview} "队列指标总览"
// @Router   /taskMonitor/getQueueOverview [get]
func (a *MonitorApi) GetQueueOverview(c *gin.Context) {
	overview, err := monitorService.GetQueueOverview()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(overview, c)
}

// ListTasks 按队列+状态分页查询任务
// @Tags     任务监控
// @Summary  按队列+状态分页查询任务
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    queue     query    string false "队列名 critical/default/low"
// @Param    state     query    string false "任务状态 active/pending/scheduled/retry/archived/completed"
// @Param    page      query    int    false "页码"
// @Param    pageSize  query    int    false "每页大小"
// @Success  200  {object} response.Response{data=response.TaskListResult} "任务分页结果"
// @Router   /taskMonitor/listTasks [get]
func (a *MonitorApi) ListTasks(c *gin.Context) {
	var req request.ListTasksRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := monitorService.ListTasks(req.Queue, req.State, req.Page, req.PageSize)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

// GetTaskDetail 获取任务详情
// @Tags     任务监控
// @Summary  获取任务详情
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    queue   query    string true "队列名"
// @Param    taskId  query    string true "任务 ID"
// @Success  200  {object} response.Response{data=response.TaskItem} "任务详情"
// @Router   /taskMonitor/getTaskDetail [get]
func (a *MonitorApi) GetTaskDetail(c *gin.Context) {
	queue := c.Query("queue")
	taskID := c.Query("taskId")
	detail, err := monitorService.GetTaskDetail(queue, taskID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(detail, c)
}

// RunTask 立即重跑任务
// @Tags     任务监控
// @Summary  立即重跑任务（移入 pending）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskActionRequest true "queue, taskId"
// @Success  200  {object} response.Response{msg=string} "操作成功"
// @Router   /taskMonitor/runTask [post]
func (a *MonitorApi) RunTask(c *gin.Context) {
	var req request.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := monitorService.RunTask(req.Queue, req.TaskID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已重新入队", c)
}

// DeleteTask 删除任务
// @Tags     任务监控
// @Summary  删除任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskActionRequest true "queue, taskId"
// @Success  200  {object} response.Response{msg=string} "删除成功"
// @Router   /taskMonitor/deleteTask [post]
func (a *MonitorApi) DeleteTask(c *gin.Context) {
	var req request.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := monitorService.DeleteTask(req.Queue, req.TaskID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// ArchiveTask 归档任务
// @Tags     任务监控
// @Summary  归档任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskActionRequest true "queue, taskId"
// @Success  200  {object} response.Response{msg=string} "归档成功"
// @Router   /taskMonitor/archiveTask [post]
func (a *MonitorApi) ArchiveTask(c *gin.Context) {
	var req request.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := monitorService.ArchiveTask(req.Queue, req.TaskID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("归档成功", c)
}

// CancelTask 取消运行中任务
// @Tags     任务监控
// @Summary  取消运行中（active）任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskActionRequest true "taskId（queue 可省略）"
// @Success  200  {object} response.Response{msg=string} "取消成功"
// @Router   /taskMonitor/cancelTask [post]
func (a *MonitorApi) CancelTask(c *gin.Context) {
	var req request.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := monitorService.CancelTask(req.TaskID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("取消信号已发送", c)
}

// BatchTaskAction 批量任务操作
// @Tags     任务监控
// @Summary  批量任务操作（delete-all/archive-all/run-all）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.BatchTaskActionRequest true "queue, state, action"
// @Success  200  {object} response.Response{data=int,msg=string} "受影响数量"
// @Router   /taskMonitor/batchTaskAction [post]
func (a *MonitorApi) BatchTaskAction(c *gin.Context) {
	var req request.BatchTaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	affected, err := monitorService.BatchAction(req.Queue, req.State, req.Action)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(affected, "操作成功，受影响 "+strconv.Itoa(affected)+" 条", c)
}

// ListServers 获取 worker 服务存活列表
// @Tags     任务监控
// @Summary  获取 worker 服务存活列表
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=[]response.ServerInfoItem} "worker 服务列表"
// @Router   /taskMonitor/listServers [get]
func (a *MonitorApi) ListServers(c *gin.Context) {
	servers, err := monitorService.ListServers()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(servers, c)
}

// PauseQueue 暂停队列
// @Tags     任务监控
// @Summary  暂停队列
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.PauseQueueRequest true "queue"
// @Success  200  {object} response.Response{msg=string} "暂停成功"
// @Router   /taskMonitor/pauseQueue [post]
func (a *MonitorApi) PauseQueue(c *gin.Context) {
	var req request.PauseQueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := monitorService.PauseQueue(req.Queue); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已暂停队列", c)
}

// UnpauseQueue 恢复队列
// @Tags     任务监控
// @Summary  恢复队列
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.PauseQueueRequest true "queue"
// @Success  200  {object} response.Response{msg=string} "恢复成功"
// @Router   /taskMonitor/unpauseQueue [post]
func (a *MonitorApi) UnpauseQueue(c *gin.Context) {
	var req request.PauseQueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := monitorService.UnpauseQueue(req.Queue); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已恢复队列", c)
}

// EnqueueNow 立即入队一次任务
// @Tags     任务监控
// @Summary  立即入队一次任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.EnqueueNowRequest true "type, payload, queue"
// @Success  200  {object} response.Response{data=response.EnqueueNowResult,msg=string} "入队成功"
// @Router   /taskMonitor/enqueueNow [post]
func (a *MonitorApi) EnqueueNow(c *gin.Context) {
	var req request.EnqueueNowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := monitorService.EnqueueNow(req.Type, req.Payload, req.Queue)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(result, "已入队", c)
}

// ListTaskTypes 获取 task type 注册元数据
// @Tags     任务监控
// @Summary  获取已知 task type 注册元数据
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=[]response.TaskTypeMeta} "task type 列表"
// @Router   /taskMonitor/listTaskTypes [get]
func (a *MonitorApi) ListTaskTypes(c *gin.Context) {
	response.OkWithData(monitorService.ListTaskTypes(), c)
}
