package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

var WecomBot = new(wecomBotApi)

type wecomBotApi struct{}

// HandleWecomVerify 企微接收消息回调-URL验证(公开,GET)
// @Tags WecomBot
// @Summary 企微机器人回调URL验证
// @Param bot query string true "回调令牌"
// @Router /agent/wecom/callback [get]
func (a *wecomBotApi) HandleWecomVerify(c *gin.Context) {
	res, err := service.WecomBot.Verify(c)
	if err != nil {
		global.GVA_LOG.Error("企微回调验证失败", zap.Error(err))
		c.String(http.StatusBadRequest, "")
		return
	}
	c.String(http.StatusOK, res)
}

// HandleWecomNotify 企微接收消息回调-事件通知(公开,POST)
// @Tags WecomBot
// @Summary 企微机器人回调通知
// @Param bot query string true "回调令牌"
// @Router /agent/wecom/callback [post]
func (a *wecomBotApi) HandleWecomNotify(c *gin.Context) {
	if err := service.WecomBot.Notify(c); err != nil {
		// 仍返回 200 空 ack：避免企微重试风暴；问题靠日志排查
		global.GVA_LOG.Error("企微回调处理失败", zap.Error(err))
	}
	c.String(http.StatusOK, "")
}

// CreateWecomBot 创建企微机器人绑定
// @Tags WecomBot
// @Summary 创建企微机器人绑定
// @Security ApiKeyAuth
// @Param data body request.CreateWecomBotRequest true "绑定信息"
// @Success 200 {object} response.Response{data=agentResponse.WecomBotResponse,msg=string} "创建成功"
// @Router /agent/wecom/bot/createWecomBot [post]
func (a *wecomBotApi) CreateWecomBot(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req request.CreateWecomBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID := sys_utils.GetUserID(c)
	bot, err := service.WecomBot.Create(req, &userID)
	if err != nil {
		global.GVA_LOG.Error("创建企微机器人绑定失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(agentResponse.NewWecomBotResponse(bot), c)
}

// UpdateWecomBot 更新企微机器人绑定
// @Tags WecomBot
// @Summary 更新企微机器人绑定
// @Security ApiKeyAuth
// @Param data body request.UpdateWecomBotRequest true "绑定信息"
// @Success 200 {object} response.Response{data=agentResponse.WecomBotResponse,msg=string} "更新成功"
// @Router /agent/wecom/bot/updateWecomBot [post]
func (a *wecomBotApi) UpdateWecomBot(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req request.UpdateWecomBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	bot, err := service.WecomBot.Update(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(agentResponse.NewWecomBotResponse(bot), c)
}

// DeleteWecomBot 删除企微机器人绑定
// @Tags WecomBot
// @Summary 删除企微机器人绑定
// @Security ApiKeyAuth
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/wecom/bot/deleteWecomBot [post]
func (a *wecomBotApi) DeleteWecomBot(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req struct {
		ID uint `json:"ID" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.WecomBot.Delete(req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// GetWecomBotList 获取企微机器人绑定列表
// @Tags WecomBot
// @Summary 企微机器人绑定列表
// @Security ApiKeyAuth
// @Success 200 {object} response.Response{data=[]agentResponse.WecomBotResponse,msg=string} "获取成功"
// @Router /agent/wecom/bot/getWecomBotList [get]
func (a *wecomBotApi) GetWecomBotList(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req request.ListWecomBotRequest
	_ = c.ShouldBindQuery(&req)
	list, err := service.WecomBot.List(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	out := make([]agentResponse.WecomBotResponse, 0, len(list))
	for i := range list {
		out = append(out, agentResponse.NewWecomBotResponse(&list[i]))
	}
	response.OkWithData(out, c)
}

// GetWecomBot 获取单个企微机器人绑定
// @Tags WecomBot
// @Summary 企微机器人绑定详情
// @Security ApiKeyAuth
// @Success 200 {object} response.Response{data=agentResponse.WecomBotResponse,msg=string} "获取成功"
// @Router /agent/wecom/bot/getWecomBot [get]
func (a *wecomBotApi) GetWecomBot(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req struct {
		ID uint `form:"ID" binding:"required"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	bot, err := service.WecomBot.Get(req.ID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(agentResponse.NewWecomBotResponse(bot), c)
}

// TestWecomBot 连通自测
// @Tags WecomBot
// @Summary 企微机器人连通自测
// @Security ApiKeyAuth
// @Success 200 {object} response.Response{msg=string} "连通正常"
// @Router /agent/wecom/bot/testWecomBot [post]
func (a *wecomBotApi) TestWecomBot(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req struct {
		ID uint `json:"ID" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.WecomBot.Test(c.Request.Context(), req.ID); err != nil {
		response.FailWithMessage("连通失败："+err.Error(), c)
		return
	}
	response.OkWithMessage("连通正常", c)
}
