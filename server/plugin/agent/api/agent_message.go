// Package api provides REST API handlers for the agent message service
package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"go.uber.org/zap"
)

var AgentMessage = new(amsg)

type amsg struct{}

// CreateAgentMessage 创建消息
// @Tags AgentMessage
// @Summary 创建消息
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AgentMessage true "创建消息"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /agent/message/createAgentMessage [post]
func (a *amsg) CreateAgentMessage(c *gin.Context) {
	var info model.AgentMessage
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// Call the service function with the required chat context.
	err = service.AgentMessage.CreateAgentMessage(c, &info)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("创建成功", c)

}

// DeleteAgentMessage 删除消息
// @Tags AgentMessage
// @Summary 删除消息
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.DeleteAgentMessageRequest true "消息ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/message/deleteAgentMessage [delete]
func (a *amsg) DeleteAgentMessage(c *gin.Context) {
	var req request.DeleteAgentMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.MessageID = c.Query("messageID")
		if req.MessageID == "" {
			response.FailWithMessage(err.Error(), c)
			return
		}
	}

	err := service.AgentMessage.DeleteAgentMessage(c, req.MessageID)
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// DeleteAgentMessageByIds 批量删除消息
// @Tags AgentMessage
// @Summary 批量删除消息
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param IDs[] query []string true "消息ID数组" collectionFormat(multi)
// @Success 200 {object} response.Response{msg=string} "批量删除成功"
// @Router /agent/message/deleteAgentMessageByIds [delete]
func (a *amsg) DeleteAgentMessageByIds(c *gin.Context) {
	IDs := c.QueryArray("IDs[]")
	err := service.AgentMessage.DeleteAgentMessageByIds(c, IDs)
	if err != nil {
		global.GVA_LOG.Error("批量删除失败!", zap.Error(err))
		response.FailWithMessage("批量删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("批量删除成功", c)
}

// UpdateAgentMessage 更新消息
// @Tags AgentMessage
// @Summary 更新消息
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id path string true "消息ID"
// @Param data body model.AgentMessage true "更新消息"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /agent/message/updateAgentMessage [put]
func (a *amsg) UpdateAgentMessage(c *gin.Context) {
	var info model.AgentMessage
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = service.AgentMessage.UpdateAgentMessage(c, info)
	if err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// GetAgentMessageList 分页获取消息列表
// @Tags AgentMessage
// @Summary 分页获取消息列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.AgentMessageSearch true "分页获取消息列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /agent/message/getAgentMessageList [get]
func (a *amsg) GetAgentMessageList(c *gin.Context) {
	var pageInfo request.AgentMessageSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := service.AgentMessage.GetAgentMessageInfoList(c, pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// GetAgentMessageChat
// @Summary ai问答助手，含调用知识库及问答
// @Description ai回答格式 {"role":"assistant","content":"对","response_meta":{}}，知识库及问答回答格式 {"role":"tool","content":"[{\"role\":\"document\",\"content\":\"使用coze做一个智能报表助手.pdf\",\"extra\":{\"id\":54,\"event\":\"create\"}},{\"role\":\"document\",\"content\":\"# 使用coze做一个智能报表助手\\n原文链接：https://developer.volcengine.com/articles/7388464144309026853\\n作者：前端小付\",\"extra\":{\"id\":54,\"event\":\"update\"}}]
// @Tags AgentMessage
// @Accept json
// @Produce json
// @Param sessionID query string true "session ID"
// @Success 200 {object} response.Response{data=object} "Success"
// @Router /agent/message/getMessageHistory [get]
func (a *amsg) GetAgentMessageHistory(c *gin.Context) {
	sessionID := c.Query("sessionID")
	if sessionID == "" {
		response.FailWithMessage("sessionID不能为空", c)
		return
	}

	if err := service.AgentSession.ValidateSessionAccess(c, sessionID, ""); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 使用service层的原始数据获取方法
	messages, err := service.AgentMessage.GetAgentMessageHistoryRaw(c, sessionID)
	if err != nil {
		global.GVA_LOG.Error("获取消息失败!", zap.Error(err))
		response.FailWithMessage("获取消息失败", c)
		return
	}

	response.OkWithData(messages, c)
}
