package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"go.uber.org/zap"
)

type userMemoryApi struct{}

// GetMyUserMemory 获取我的全局记忆
// @Tags AgentUserMemory
// @Summary 获取当前用户的全局记忆（类 Claude Memory，单文档）
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=model.UserMemory,msg=string} "获取成功"
// @Router /agent/getMyUserMemory [get]
func (a *userMemoryApi) GetMyUserMemory(c *gin.Context) {
	memory, err := serviceUserMemory.GetMyMemory(c)
	if err != nil {
		global.GVA_LOG.Error("获取用户记忆失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithData(memory, c)
}

// SaveUserMemory 保存我的全局记忆
// @Tags AgentUserMemory
// @Summary 保存当前用户的全局记忆（整篇覆盖内容和/或切换开关）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SaveUserMemory true "记忆内容/开关"
// @Success 200 {object} response.Response{data=model.UserMemory,msg=string} "保存成功"
// @Router /agent/saveUserMemory [put]
func (a *userMemoryApi) SaveUserMemory(c *gin.Context) {
	var info request.SaveUserMemory
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	memory, err := serviceUserMemory.SaveMyMemory(c, info)
	if err != nil {
		global.GVA_LOG.Error("保存用户记忆失败!", zap.Error(err))
		response.FailWithMessage("保存失败:"+err.Error(), c)
		return
	}
	response.OkWithData(memory, c)
}

// DeleteUserMemory 清空我的全局记忆
// @Tags AgentUserMemory
// @Summary 清空当前用户的全局记忆
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{msg=string} "清空成功"
// @Router /agent/deleteUserMemory [delete]
func (a *userMemoryApi) DeleteUserMemory(c *gin.Context) {
	if err := serviceUserMemory.DeleteMyMemory(c); err != nil {
		global.GVA_LOG.Error("清空用户记忆失败!", zap.Error(err))
		response.FailWithMessage("清空失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("已清空", c)
}
