package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/response"
	"go.uber.org/zap"
)

type DefaultApi struct{}

// SetDefault 设置默认模型
// @Tags      模型管理-默认配置
// @Summary   设置默认模型
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data body     request.SetDefaultRequest true "设置默认模型"
// @Success   200  {object} response.Response{msg=string} "设置成功"
// @Router    /MM/default/set [post]
func (a *DefaultApi) SetDefault(c *gin.Context) {
	var req request.SetDefaultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := serviceDefault.SetDefault(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("设置默认模型失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("设置成功", c)
}

// GetDefaults 获取所有默认模型配置
// @Tags      模型管理-默认配置
// @Summary   获取所有默认模型配置
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {object} response.Response{data=modelResponse.DefaultsResponse} "获取成功"
// @Router    /MM/default/list [get]
func (a *DefaultApi) GetDefaults(c *gin.Context) {
	var _ modelResponse.DefaultsResponse
	result, err := serviceDefault.GetDefaults(c.Request.Context())
	if err != nil {
		global.GVA_LOG.Error("获取默认配置失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(result, c)
}
