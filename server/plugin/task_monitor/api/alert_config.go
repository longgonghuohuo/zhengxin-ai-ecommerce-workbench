package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/request"
)

// AlertConfigApi 任务失败告警配置接口
type AlertConfigApi struct{}

// GetAlertConfig 获取告警配置
// @Tags     任务监控-告警设置
// @Summary  获取任务失败告警配置
// @Description 返回单行配置；不存在时自动创建默认配置后返回
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=model.AlertConfig} "告警配置"
// @Router   /taskMonitor/getAlertConfig [get]
func (a *AlertConfigApi) GetAlertConfig(c *gin.Context) {
	cfg, err := alertConfigService.GetAlertConfig()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(cfg, c)
}

// UpdateAlertConfig 更新告警配置
// @Tags     任务监控-告警设置
// @Summary  更新任务失败告警配置
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateAlertConfigRequest true "告警配置"
// @Success  200  {object} response.Response{data=model.AlertConfig,msg=string} "更新成功"
// @Router   /taskMonitor/updateAlertConfig [post]
func (a *AlertConfigApi) UpdateAlertConfig(c *gin.Context) {
	var req request.UpdateAlertConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	cfg, err := alertConfigService.UpdateAlertConfig(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(cfg, "更新成功", c)
}

// ListNotificationChannels 获取告警渠道列表
// @Tags     任务监控-告警设置
// @Summary  获取告警渠道列表
// @Description 复用 notification 渠道，供前端渠道多选用，仅返回 name/type/enabled
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=[]response.NotificationChannelItem} "渠道列表"
// @Router   /taskMonitor/listNotificationChannels [get]
func (a *AlertConfigApi) ListNotificationChannels(c *gin.Context) {
	list, err := alertConfigService.ListNotificationChannels()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}
