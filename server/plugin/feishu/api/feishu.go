package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	feishu_response "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu/model/response"
	"go.uber.org/zap"
)

type feishu struct{}

// @Tags		Feishu
// @Summary	发送文字消息接口
// @Security	ApiKeyAuth
// @Produce	application/json
// @Param		data	body		feishu_response.TextFeishu	true	"发送文字消息的参数"
// @Success	200		{string}	string						"{"success":true,"data":{},"msg":"发送成功"}"
// @Router		/feishu/sendTextMessage [post]
func (s *feishu) SendTextMessage(c *gin.Context) {
	var textFeishu feishu_response.TextFeishu
	_ = c.ShouldBindJSON(&textFeishu)
	if err := serviceFeishu.SendTextMessage(textFeishu.Content); err != nil {
		global.GVA_LOG.Error("发送失败!", zap.Any("err", err))
		response.FailWithMessage("发送失败", c)
	} else {
		response.OkWithData("发送成功", c)
	}
}

// @Tags		Feishu
// @Summary	发送富文本消息接口
// @Security	ApiKeyAuth
// @Produce	application/json
// @Param		data	body		feishu_response.PostFeishu	true	"发送富文本消息的参数"
// @Success	200		{string}	string						"{"success":true,"data":{},"msg":"发送成功"}"
// @Router		/feishu/sendPostMessage [post]
func (s *feishu) SendPostMessage(c *gin.Context) {
	var postFeishu feishu_response.PostFeishu
	_ = c.ShouldBindJSON(&postFeishu)
	if err := serviceFeishu.SendPostMessage(postFeishu.Content); err != nil {
		global.GVA_LOG.Error("发送失败!", zap.Any("err", err))
		response.FailWithMessage("发送失败", c)
	} else {
		response.OkWithData("发送成功", c)
	}
}

// @Tags		Feishu
// @Summary	获取飞书配置接口
// @Security	ApiKeyAuth
// @Produce	application/json
// @Success	200	{object}	response.Response{data=feishu_response.ConfigRequest}	"获取成功"
// @Router		/feishu/getConfig [get]
func (s *feishu) GetConfig(c *gin.Context) {
	config := serviceFeishu.GetConfig()
	response.OkWithData(config, c)
}

// @Tags		Feishu
// @Summary	更新飞书配置接口
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		data	body		feishu_response.ConfigRequest	true	"更新飞书配置"
// @Success	200		{object}	response.Response	"更新成功"
// @Router		/feishu/updateConfig [put]
func (s *feishu) UpdateConfig(c *gin.Context) {
	var config feishu_response.ConfigRequest
	_ = c.ShouldBindJSON(&config)
	if err := serviceFeishu.UpdateConfig(config); err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Any("err", err))
		response.FailWithMessage("更新失败", c)
	} else {
		response.OkWithMessage("更新成功", c)
	}
}
