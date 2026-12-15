package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	"go.uber.org/zap"
)

type scheduledTaskApi struct{}

// ListScheduledTasks 我的周期任务列表
// @Tags     AgentScheduledTask
// @Summary  获取当前用户的周期任务列表(含未读计数)
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=[]model.AgentScheduledTask} "获取成功"
// @Router   /agent/listScheduledTasks [get]
func (a *scheduledTaskApi) ListScheduledTasks(c *gin.Context) {
	list, err := serviceScheduledTask.ListMine(c)
	if err != nil {
		global.GVA_LOG.Error("获取周期任务失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// SaveScheduledTask 创建/更新周期任务
// @Tags     AgentScheduledTask
// @Summary  创建或更新周期任务(ID>0 为更新)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.SaveScheduledTask true "任务信息"
// @Success  200 {object} response.Response{data=model.AgentScheduledTask} "保存成功"
// @Router   /agent/saveScheduledTask [post]
func (a *scheduledTaskApi) SaveScheduledTask(c *gin.Context) {
	var info request.SaveScheduledTask
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	task, err := serviceScheduledTask.Save(c, info)
	if err != nil {
		global.GVA_LOG.Error("保存周期任务失败!", zap.Error(err))
		response.FailWithMessage("保存失败:"+err.Error(), c)
		return
	}
	response.OkWithData(task, c)
}

// DeleteScheduledTask 删除周期任务
// @Tags     AgentScheduledTask
// @Summary  删除周期任务(专属会话保留)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ScheduledTaskID true "任务ID"
// @Success  200 {object} response.Response{msg=string} "删除成功"
// @Router   /agent/deleteScheduledTask [delete]
func (a *scheduledTaskApi) DeleteScheduledTask(c *gin.Context) {
	var info request.ScheduledTaskID
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceScheduledTask.Delete(c, info.ID); err != nil {
		global.GVA_LOG.Error("删除周期任务失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// RunScheduledTaskNow 立即运行一次
// @Tags     AgentScheduledTask
// @Summary  立即运行一次周期任务(异步执行,稍后在任务会话查看结果)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ScheduledTaskID true "任务ID"
// @Success  200 {object} response.Response{msg=string} "已触发"
// @Router   /agent/runScheduledTaskNow [post]
func (a *scheduledTaskApi) RunScheduledTaskNow(c *gin.Context) {
	var info request.ScheduledTaskID
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceScheduledTask.RunNow(c, info.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已触发运行，稍后在任务会话查看结果", c)
}

// GetScheduledTaskDetail 任务详情
// @Tags     AgentScheduledTask
// @Summary  获取周期任务详情(任务+最近运行记录)
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query int true "任务ID"
// @Success  200 {object} response.Response{data=agentResponse.ScheduledTaskDetail} "获取成功"
// @Router   /agent/getScheduledTaskDetail [get]
func (a *scheduledTaskApi) GetScheduledTaskDetail(c *gin.Context) {
	var info request.ScheduledTaskID
	if err := c.ShouldBindQuery(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	task, runs, err := serviceScheduledTask.Detail(c, info.ID)
	if err != nil {
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithData(agentResponse.ScheduledTaskDetail{Task: *task, Runs: runs}, c)
}

// ListScheduledTaskWorkFiles 工作文件夹文件列表
// @Tags     AgentScheduledTask
// @Summary  列出任务工作文件夹内的文件(沙箱离线返回空列表)
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query int true "任务ID"
// @Success  200 {object} response.Response{data=[]agentResponse.ScheduledTaskWorkFile} "获取成功"
// @Router   /agent/listScheduledTaskWorkFiles [get]
func (a *scheduledTaskApi) ListScheduledTaskWorkFiles(c *gin.Context) {
	var info request.ScheduledTaskID
	if err := c.ShouldBindQuery(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	files, err := serviceScheduledTask.WorkFiles(c, info.ID)
	if err != nil {
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithData(files, c)
}

// GetScheduledTaskWorkFileURL 工作文件预览/下载地址
// @Tags     AgentScheduledTask
// @Summary  取回工作文件并返回可访问 URL(用于预览/下载)
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id   query int    true "任务ID"
// @Param    name query string true "文件名"
// @Success  200 {object} response.Response{data=agentResponse.ScheduledTaskWorkFileURL} "获取成功"
// @Router   /agent/getScheduledTaskWorkFileURL [get]
func (a *scheduledTaskApi) GetScheduledTaskWorkFileURL(c *gin.Context) {
	var info request.ScheduledTaskWorkFile
	if err := c.ShouldBindQuery(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	url, err := serviceScheduledTask.WorkFileURL(c, info.ID, info.Name)
	if err != nil {
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithData(agentResponse.ScheduledTaskWorkFileURL{URL: url}, c)
}

// MarkScheduledTaskRead 清未读
// @Tags     AgentScheduledTask
// @Summary  标记周期任务已读(打开任务会话时调用)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ScheduledTaskID true "任务ID"
// @Success  200 {object} response.Response{msg=string} "已读"
// @Router   /agent/markScheduledTaskRead [post]
func (a *scheduledTaskApi) MarkScheduledTaskRead(c *gin.Context) {
	var info request.ScheduledTaskID
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceScheduledTask.MarkRead(c, info.ID); err != nil {
		response.FailWithMessage("操作失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("已读", c)
}
