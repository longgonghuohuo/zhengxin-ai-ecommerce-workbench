package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/model/request"
	svc "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
)

// NotificationApi 通知中心接口
type NotificationApi struct{}

// ListChannels 获取通知渠道列表
// @Tags     通知中心
// @Summary  获取通知渠道列表
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=[]model.NotificationChannel} "渠道列表"
// @Router   /notification/listChannels [get]
func (a *NotificationApi) ListChannels(c *gin.Context) {
	list, err := notificationService.ListChannels()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// CreateChannel 创建通知渠道
// @Tags     通知中心
// @Summary  创建通知渠道
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateChannelRequest true "渠道信息"
// @Success  200  {object} response.Response{data=model.NotificationChannel,msg=string} "创建成功"
// @Router   /notification/createChannel [post]
func (a *NotificationApi) CreateChannel(c *gin.Context) {
	var req request.CreateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	ch, err := notificationService.CreateChannel(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(ch, "创建成功", c)
}

// UpdateChannel 更新通知渠道
// @Tags     通知中心
// @Summary  更新通知渠道
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateChannelRequest true "渠道信息"
// @Success  200  {object} response.Response{data=model.NotificationChannel,msg=string} "更新成功"
// @Router   /notification/updateChannel [post]
func (a *NotificationApi) UpdateChannel(c *gin.Context) {
	var req request.UpdateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	ch, err := notificationService.UpdateChannel(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(ch, "更新成功", c)
}

// DeleteChannel 删除通知渠道
// @Tags     通知中心
// @Summary  删除通知渠道
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.IDRequest true "渠道 ID"
// @Success  200  {object} response.Response{msg=string} "删除成功"
// @Router   /notification/deleteChannel [post]
func (a *NotificationApi) DeleteChannel(c *gin.Context) {
	var req request.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := notificationService.DeleteChannel(req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// ToggleChannel 启停通知渠道
// @Tags     通知中心
// @Summary  启停通知渠道
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ToggleChannelRequest true "id, enabled"
// @Success  200  {object} response.Response{data=model.NotificationChannel,msg=string} "操作成功"
// @Router   /notification/toggleChannel [post]
func (a *NotificationApi) ToggleChannel(c *gin.Context) {
	var req request.ToggleChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	ch, err := notificationService.ToggleChannel(req.ID, req.Enabled)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(ch, "操作成功", c)
}

// TestSend 给指定渠道发送一条测试消息
// @Tags     通知中心
// @Summary  发送测试消息
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.IDRequest true "渠道 ID"
// @Success  200  {object} response.Response{msg=string} "已发送"
// @Router   /notification/testSend [post]
func (a *NotificationApi) TestSend(c *gin.Context) {
	var req request.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := notificationService.TestSend(req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已发送", c)
}

// SendNotification 手动发送一条通知（调试用，扇出到所有启用渠道）
// @Tags     通知中心
// @Summary  手动发送通知
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.SendNotificationRequest true "通知内容"
// @Success  200  {object} response.Response{data=int,msg=string} "成功发送的渠道数"
// @Router   /notification/sendNotification [post]
func (a *NotificationApi) SendNotification(c *gin.Context) {
	var req request.SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	sent, err := notificationService.Send(svc.SendInput{
		Title:          req.Title,
		Content:        req.Content,
		Level:          req.Level,
		DedupKey:       req.DedupKey,
		DedupWindowSec: req.DedupWindowSec,
	})
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(sent, "已发送", c)
}

// ListLogs 分页获取通知记录
// @Tags     通知中心
// @Summary  分页获取通知记录
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    page      query int false "页码,默认 1"
// @Param    pageSize  query int false "每页条数,默认 10"
// @Success  200  {object} response.Response{data=object{list=[]model.NotificationLog,total=int,page=int,pageSize=int}} "通知记录分页"
// @Router   /notification/listLogs [get]
func (a *NotificationApi) ListLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	list, total, err := notificationService.ListLogs(page, pageSize)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if list == nil {
		list = []model.NotificationLog{}
	}
	response.OkWithData(gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}, c)
}
