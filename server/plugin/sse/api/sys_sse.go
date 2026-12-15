package api

import (
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/gin-gonic/gin"
)

// isInternalLink 校验通知跳转链接：只允许空值或单个 "/" 开头的站内路径，
// 拒绝任何 scheme（javascript:、https: 等）与协议相对 "//"，防止开放重定向/XSS。
func isInternalLink(link string) bool {
	if link == "" {
		return true
	}
	return strings.HasPrefix(link, "/") && !strings.HasPrefix(link, "//")
}

var SysSSE = new(Ss)

type Ss struct{}

// 正确引用service，遵循插件架构模式
// var sseService = service.Service.SSEService

// SSEConnect 建立SSE连接
//	@Tags			SSE
//	@Summary		建立SSE连接
//	@Description	建立服务器推送事件连接
//	@Accept			json
//	@Produce		text/event-stream
//	@Success		200	{string}	string	"SSE连接成功"
//	@Router			/sse/connect [get]
func (s *Ss) SSEConnect(c *gin.Context) {
	sseService.SSEHandler(c)
}

// SendNotification 发送通知
//	@Tags			SSE
//	@Summary		发送通知
//	@Description	向指定用户或所有用户发送通知
//	@Accept			json
//	@Produce		json
//	@Param			data	body		SendNotificationRequest			true	"通知信息"
//	@Success		200		{object}	response.Response{msg=string}	"发送成功"
//	@Router			/sse/notification [post]
func (s *Ss) SendNotification(c *gin.Context) {
	if !requireSSEAdmin(c) {
		return
	}

	var req SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if !isInternalLink(req.Link) {
		response.FailWithMessage("link 必须是以 / 开头的站内路径", c)
		return
	}

	// 修复UserID处理逻辑，支持0值表示广播
	userID := uint(0)
	if req.UserID != nil {
		userID = *req.UserID
	} else {
		userID = 0
	}

	sseService.SendNotification(userID, req.Title, req.Content, req.Type, req.Link)
	response.OkWithMessage("通知发送成功", c)
}

// GetSSEStatus 获取SSE连接状态
//	@Tags			SSE
//	@Summary		获取SSE连接状态
//	@Description	获取当前SSE连接数量等状态信息
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	response.Response{data=SSEStatusResponse}	"获取成功"
//	@Router			/sse/status [get]
func (s *Ss) GetSSEStatus(c *gin.Context) {
	if _, ok := requireSSEUser(c); !ok {
		return
	}

	connectedClients := sseService.GetConnectedClients()

	response.OkWithData(SSEStatusResponse{
		ConnectedClients: connectedClients,
		Status:           "running",
	}, c)
}

// SendTaskProgress 发送任务进度
//	@Tags			SSE
//	@Summary		发送任务进度
//	@Description	向指定用户发送任务进度更新
//	@Accept			json
//	@Produce		json
//	@Param			data	body		SendTaskProgressRequest			true	"任务进度信息"
//	@Success		200		{object}	response.Response{msg=string}	"发送成功"
//	@Router			/sse/task-progress [post]
func (s *Ss) SendTaskProgress(c *gin.Context) {
	if !requireSSEAdmin(c) {
		return
	}

	var req SendTaskProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	sseService.SendTaskProgress(req.UserID, req.TaskID, req.Progress, req.Status)
	response.OkWithMessage("任务进度发送成功", c)
}

// 请求结构体 - 修复UserID验证问题
type SendNotificationRequest struct {
	UserID  *uint  `json:"userID"` // 使用指针，移除required验证，支持nil和0
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	Type    string `json:"type" binding:"required"`
	Link    string `json:"link" binding:"max=512"` // 可选：点击通知跳转的站内路由
}

type SendTaskProgressRequest struct {
	UserID   uint   `json:"userID"` // 移除required验证，允许0值
	TaskID   string `json:"taskID" binding:"required"`
	Progress int    `json:"progress" binding:"min=0,max=100"`
	Status   string `json:"status" binding:"required"`
}

// 响应结构体
type SSEStatusResponse struct {
	ConnectedClients int    `json:"connectedClients"`
	Status           string `json:"status"`
}
