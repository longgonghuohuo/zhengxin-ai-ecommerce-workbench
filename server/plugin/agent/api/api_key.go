package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type ApiKeyApi struct{}

// CreateApiKey 创建API密钥
// @Tags Agent API Key
// @Summary 创建API密钥
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateApiKeyRequest true "创建API密钥请求"
// @Success 200 {object} response.Response{data=response.CreateApiKeyResponse} "创建成功"
// @Router /agent/createApiKey [post]
func (a *ApiKeyApi) CreateApiKey(c *gin.Context) {
	var req request.CreateApiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if len(req.AllowedAgents) == 0 {
		response.FailWithMessage("allowedAgents不能为空", c)
		return
	}
	if err := service.ApiKey.ValidateAgentAccessForAPIKey(c, req.AllowedAgents); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	result, err := service.ApiKey.CreateApiKey(
		c.Request.Context(), req, sys_utils.GetUserID(c), sys_utils.GetTenantId(c), sys_utils.GetOrgId(c),
	)
	if err != nil {
		global.GVA_LOG.Error("创建API密钥失败", zap.Error(err))
		response.FailWithMessage("创建失败: "+err.Error(), c)
		return
	}

	response.OkWithData(result, c)
}

// GetApiKeyList 获取API密钥列表
// @Tags Agent API Key
// @Summary 获取API密钥列表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.GetApiKeysRequest true "获取API密钥列表请求"
// @Success 200 {object} response.Response{data=response.GetApiKeysResponse} "获取成功"
// @Router /agent/getApiKeyList [get]
func (a *ApiKeyApi) GetApiKeyList(c *gin.Context) {
	var req request.GetApiKeysRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if !orgService.Organizational.IsSuperAdmin(c) {
		visibleAgentUUIDs, err := serviceAgent.ListAccessibleAgentUUIDs(c)
		if err != nil {
			global.GVA_LOG.Error("获取可访问Agent列表失败", zap.Error(err))
			response.FailWithMessage("获取失败: "+err.Error(), c)
			return
		}
		req.VisibleAgentUUIDs = visibleAgentUUIDs
		req.RestrictVisibleAgents = true
	}

	result, err := service.ApiKey.GetApiKeyList(c.Request.Context(), req, sys_utils.GetTenantId(c))
	if err != nil {
		global.GVA_LOG.Error("获取API密钥列表失败", zap.Error(err))
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}

	response.OkWithData(result, c)
}

// UpdateApiKey 更新API密钥
// @Tags Agent API Key
// @Summary 更新API密钥
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateApiKeyRequest true "更新API密钥请求"
// @Success 200 {object} response.Response "更新成功"
// @Router /agent/updateApiKey [put]
func (a *ApiKeyApi) UpdateApiKey(c *gin.Context) {
	var req request.UpdateApiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.ApiKey.EnsureApiKeyManageable(c, req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err := service.ApiKey.UpdateApiKey(c.Request.Context(), req, sys_utils.GetTenantId(c))
	if err != nil {
		global.GVA_LOG.Error("更新API密钥失败", zap.Error(err))
		response.FailWithMessage("更新失败: "+err.Error(), c)
		return
	}

	response.OkWithMessage("更新成功", c)
}

// DeleteApiKey 删除API密钥
// @Tags Agent API Key
// @Summary 删除API密钥
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.DeleteApiKeyRequest true "删除API密钥请求"
// @Success 200 {object} response.Response "删除成功"
// @Router /agent/deleteApiKey [delete]
func (a *ApiKeyApi) DeleteApiKey(c *gin.Context) {
	var req request.DeleteApiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.ApiKey.EnsureApiKeyManageable(c, req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err := service.ApiKey.DeleteApiKey(c.Request.Context(), req.ID, sys_utils.GetTenantId(c))
	if err != nil {
		global.GVA_LOG.Error("删除API密钥失败", zap.Error(err))
		response.FailWithMessage("删除失败: "+err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}
