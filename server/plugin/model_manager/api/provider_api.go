package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/response"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
)

type ProviderApi struct{}

var (
	_ modelResponse.ProviderResponse
	_ modelResponse.CheckProviderResponse
)

// CreateModelProvider 创建服务商
// @Tags     ModelProvider
// @Summary  创建服务商
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    data body request.CreateProviderRequest true "服务商信息"
// @Success  200 {object} response.Response{data=modelResponse.ProviderResponse,msg=string} "创建成功"
// @Router   /MM/provider/create [post]
func (a *ProviderApi) CreateModelProvider(c *gin.Context) {
	ctx := c.Request.Context()

	var req request.CreateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	provider := model.ModelProvider{
		Name:      req.Name,
		Type:      req.Type,
		ApiKey:    req.ApiKey,
		ApiSecret: req.ApiSecret,
		BaseUrl:   req.BaseUrl,
		Status:    req.Status,
	}

	if err := serviceProvider.CreateProvider(ctx, &provider); err != nil {
		global.GVA_LOG.Error("创建服务商失败!", zap.Error(err))
		response.FailWithMessage("创建失败: "+err.Error(), c)
		return
	}

	savedProvider, err := serviceProvider.GetProvider(ctx, provider.ID)
	if err != nil {
		global.GVA_LOG.Warn("创建后获取服务商详情失败，返回基础信息", zap.Error(err), zap.Uint("providerID", provider.ID))
		response.OkWithData(mmService.BuildProviderResponse(provider, false), c)
		return
	}

	response.OkWithData(mmService.BuildProviderResponse(savedProvider, true), c)
}

// UpdateModelProvider 更新服务商
// @Tags     ModelProvider
// @Summary  更新服务商
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateProviderRequest true "服务商信息"
// @Success  200 {object} response.Response{data=modelResponse.ProviderResponse,msg=string} "更新成功"
// @Router   /MM/provider/update [put]
func (a *ProviderApi) UpdateModelProvider(c *gin.Context) {
	ctx := c.Request.Context()

	var req request.UpdateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	provider := model.ModelProvider{
		Name:    req.Name,
		Type:    req.Type,
		BaseUrl: req.BaseUrl,
		Status:  req.Status,
	}
	provider.ID = req.ID
	if req.ApiKey != nil {
		provider.ApiKey = *req.ApiKey
	}
	if req.ApiSecret != nil {
		provider.ApiSecret = *req.ApiSecret
	}

	if err := serviceProvider.UpdateProvider(ctx, &provider, req.ApiKey, req.ApiSecret, req.BalanceAlertEnabled, req.BalanceAlertThreshold, req.BillingMultiplier); err != nil {
		global.GVA_LOG.Error("更新服务商失败!", zap.Error(err))
		response.FailWithMessage("更新失败: "+err.Error(), c)
		return
	}

	savedProvider, err := serviceProvider.GetProvider(ctx, provider.ID)
	if err != nil {
		global.GVA_LOG.Warn("更新后获取服务商详情失败，返回基础信息", zap.Error(err), zap.Uint("providerID", provider.ID))
		response.OkWithData(mmService.BuildProviderResponse(provider, false), c)
		return
	}

	response.OkWithData(mmService.BuildProviderResponse(savedProvider, true), c)
}

// DeleteModelProvider 删除服务商
// @Tags     ModelProvider
// @Summary  删除服务商（级联删除关联模型）
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    id query uint true "服务商ID"
// @Success  200 {object} response.Response{msg=string} "删除成功"
// @Router   /MM/provider/delete [delete]
func (a *ProviderApi) DeleteModelProvider(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID参数", c)
		return
	}

	if err := serviceProvider.DeleteProvider(ctx, uint(id)); err != nil {
		global.GVA_LOG.Error("删除服务商失败!", zap.Error(err))
		response.FailWithMessage("删除失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// FindModelProvider 根据ID获取服务商详情
// @Tags     ModelProvider
// @Summary  根据ID获取服务商详情（不返回明文密钥）
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    id query uint true "服务商ID"
// @Success  200 {object} response.Response{data=modelResponse.ProviderResponse,msg=string} "查询成功"
// @Router   /MM/provider/find [get]
func (a *ProviderApi) FindModelProvider(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID参数", c)
		return
	}

	provider, err := serviceProvider.GetProvider(ctx, uint(id))
	if err != nil {
		global.GVA_LOG.Error("查询服务商失败!", zap.Error(err))
		response.FailWithMessage("查询失败: "+err.Error(), c)
		return
	}
	response.OkWithData(mmService.BuildProviderResponse(provider, true), c)
}

// GetModelProviderList 分页获取服务商列表
// @Tags     ModelProvider
// @Summary  分页获取服务商列表（不返回明文密钥）
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    data query request.ProviderSearch true "分页参数及筛选条件"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router   /MM/provider/list [get]
func (a *ProviderApi) GetModelProviderList(c *gin.Context) {
	ctx := c.Request.Context()

	var pageInfo request.ProviderSearch
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := serviceProvider.GetProviderList(ctx, pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取服务商列表失败!", zap.Error(err))
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     mmService.BuildProviderResponses(list, true),
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// CheckModelProvider 检测服务商连接
// @Tags     ModelProvider
// @Summary  检测服务商 API 连接是否正常
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    data body request.CheckProviderRequest true "检测参数"
// @Success  200 {object} response.Response{data=modelResponse.CheckProviderResponse,msg=string} "检测完成"
// @Router   /MM/provider/check [post]
func (a *ProviderApi) CheckModelProvider(c *gin.Context) {
	ctx := c.Request.Context()

	var req request.CheckProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	result, err := serviceProvider.CheckProvider(ctx, req)
	if err != nil {
		global.GVA_LOG.Error("检测服务商失败!", zap.Error(err))
		response.FailWithMessage("检测失败: "+err.Error(), c)
		return
	}

	response.OkWithData(result, c)
}

// GetProviderBalance 查询服务商账户余额
// @Tags     ModelProvider
// @Summary  查询服务商账户余额（仅部分支持余额接口的服务商）
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    id query uint true "服务商ID"
// @Success  200 {object} response.Response{data=modelResponse.ProviderBalanceResponse,msg=string} "查询完成"
// @Router   /MM/provider/balance [get]
func (a *ProviderApi) GetProviderBalance(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID参数", c)
		return
	}

	result, err := serviceProvider.QueryBalance(ctx, uint(id))
	if err != nil {
		global.GVA_LOG.Error("查询服务商余额失败!", zap.Error(err))
		response.FailWithMessage("查询失败: "+err.Error(), c)
		return
	}

	response.OkWithData(result, c)
}
