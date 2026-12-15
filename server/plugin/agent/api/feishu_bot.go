package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

var FeishuBot = new(feishuBotApi)

type feishuBotApi struct{}

// HandleFeishuCallback 飞书事件订阅回调（公开，无 JWT）
// @Tags FeishuBot
// @Summary 飞书机器人事件回调
// @Accept application/json
// @Produce application/json
// @Param bot query string true "回调令牌"
// @Router /agent/feishu/callback [post]
func (a *feishuBotApi) HandleFeishuCallback(c *gin.Context) {
	// challenge 校验 / 解密 / 验签 / 事件路由全部由 service 内的飞书 SDK 分发器处理，
	// 并直接写回 HTTP 响应（不要再用统一响应包裹）。
	service.FeishuBot.HandleCallback(c)
}

// CreateFeishuBot 创建飞书机器人绑定
// @Tags FeishuBot
// @Summary 创建飞书机器人绑定
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateFeishuBotRequest true "绑定信息"
// @Success 200 {object} response.Response{data=agentResponse.FeishuBotResponse,msg=string} "创建成功"
// @Router /agent/feishu/bot/createFeishuBot [post]
func (a *feishuBotApi) CreateFeishuBot(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req request.CreateFeishuBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID := sys_utils.GetUserID(c)
	bot, err := service.FeishuBot.Create(req, &userID)
	if err != nil {
		global.GVA_LOG.Error("创建飞书机器人绑定失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(agentResponse.NewFeishuBotResponse(bot, service.FeishuBot.IsWSRunning(bot.ID)), c)
}

// UpdateFeishuBot 更新飞书机器人绑定
// @Tags FeishuBot
// @Summary 更新飞书机器人绑定
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateFeishuBotRequest true "绑定信息"
// @Success 200 {object} response.Response{data=agentResponse.FeishuBotResponse,msg=string} "更新成功"
// @Router /agent/feishu/bot/updateFeishuBot [post]
func (a *feishuBotApi) UpdateFeishuBot(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req request.UpdateFeishuBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	bot, err := service.FeishuBot.Update(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(agentResponse.NewFeishuBotResponse(bot, service.FeishuBot.IsWSRunning(bot.ID)), c)
}

// DeleteFeishuBot 删除飞书机器人绑定
// @Tags FeishuBot
// @Summary 删除飞书机器人绑定
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IDReq true "绑定ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/feishu/bot/deleteFeishuBot [post]
func (a *feishuBotApi) DeleteFeishuBot(c *gin.Context) {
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
	if err := service.FeishuBot.Delete(req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// GetFeishuBotList 获取飞书机器人绑定列表（可按 targetType/targetUUID 过滤）
// @Tags FeishuBot
// @Summary 飞书机器人绑定列表
// @Security ApiKeyAuth
// @Produce application/json
// @Param targetType query string false "目标类型 agent/project"
// @Param targetUUID query string false "目标UUID"
// @Success 200 {object} response.Response{data=[]agentResponse.FeishuBotResponse,msg=string} "获取成功"
// @Router /agent/feishu/bot/getFeishuBotList [get]
func (a *feishuBotApi) GetFeishuBotList(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req request.ListFeishuBotRequest
	_ = c.ShouldBindQuery(&req)
	list, err := service.FeishuBot.List(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	out := make([]agentResponse.FeishuBotResponse, 0, len(list))
	for i := range list {
		out = append(out, agentResponse.NewFeishuBotResponse(&list[i], service.FeishuBot.IsWSRunning(list[i].ID)))
	}
	response.OkWithData(out, c)
}

// GetFeishuBot 获取单个飞书机器人绑定
// @Tags FeishuBot
// @Summary 飞书机器人绑定详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param ID query uint true "绑定ID"
// @Success 200 {object} response.Response{data=agentResponse.FeishuBotResponse,msg=string} "获取成功"
// @Router /agent/feishu/bot/getFeishuBot [get]
func (a *feishuBotApi) GetFeishuBot(c *gin.Context) {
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
	bot, err := service.FeishuBot.Get(req.ID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(agentResponse.NewFeishuBotResponse(bot, service.FeishuBot.IsWSRunning(bot.ID)), c)
}

// TestFeishuBot 连通自测（用凭证换 tenant_access_token 并探活）
// @Tags FeishuBot
// @Summary 飞书机器人连通自测
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IDReq true "绑定ID"
// @Success 200 {object} response.Response{msg=string} "连通正常"
// @Router /agent/feishu/bot/testFeishuBot [post]
func (a *feishuBotApi) TestFeishuBot(c *gin.Context) {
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
	if err := service.FeishuBot.Test(c.Request.Context(), req.ID); err != nil {
		response.FailWithMessage("连通失败："+err.Error(), c)
		return
	}
	response.OkWithMessage("连通正常", c)
}
