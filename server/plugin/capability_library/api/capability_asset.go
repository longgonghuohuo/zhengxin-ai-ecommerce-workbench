package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	sysUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type CapabilityAssetApi struct{}

// CreateCapabilityAsset 创建能力资产
// @Tags 智能体能力库
// @Summary 创建公共提示词或Skill母版
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateCapabilityAssetRequest true "能力资产"
// @Success 200 {object} response.Response "创建成功"
// @Router /capabilityLibrary/createCapabilityAsset [post]
func (a *CapabilityAssetApi) CreateCapabilityAsset(c *gin.Context) {
	var req request.CreateCapabilityAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	asset, err := capabilityAssetService.CreateCapabilityAsset(req, sysUtils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("创建能力资产失败", zap.Error(err), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(asset, "创建成功", c)
}

// UpdateCapabilityAsset 更新能力资产
// @Tags 智能体能力库
// @Summary 更新公共提示词或Skill母版
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateCapabilityAssetRequest true "能力资产"
// @Success 200 {object} response.Response "更新成功"
// @Router /capabilityLibrary/updateCapabilityAsset [put]
func (a *CapabilityAssetApi) UpdateCapabilityAsset(c *gin.Context) {
	var req request.UpdateCapabilityAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	asset, err := capabilityAssetService.UpdateCapabilityAsset(req, sysUtils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("更新能力资产失败", zap.Error(err), zap.Uint("assetID", req.ID), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(asset, "更新成功", c)
}

// DeleteCapabilityAsset 删除能力资产
// @Tags 智能体能力库
// @Summary 软删除能力资产
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CapabilityAssetIDRequest true "能力资产ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /capabilityLibrary/deleteCapabilityAsset [delete]
func (a *CapabilityAssetApi) DeleteCapabilityAsset(c *gin.Context) {
	var req request.CapabilityAssetIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := capabilityAssetService.DeleteCapabilityAsset(req.ID); err != nil {
		global.GVA_LOG.Error("删除能力资产失败", zap.Error(err), zap.Uint("assetID", req.ID), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// FindCapabilityAsset 获取能力资产
// @Tags 智能体能力库
// @Summary 按ID获取能力资产详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "能力资产ID"
// @Success 200 {object} response.Response "获取成功"
// @Router /capabilityLibrary/findCapabilityAsset [get]
func (a *CapabilityAssetApi) FindCapabilityAsset(c *gin.Context) {
	var req request.CapabilityAssetIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	asset, err := capabilityAssetService.FindCapabilityAsset(req.ID)
	if err != nil {
		global.GVA_LOG.Error("查询能力资产失败", zap.Error(err), zap.Uint("assetID", req.ID), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(asset, "获取成功", c)
}

// GetCapabilityAssetList 获取能力资产列表
// @Tags 智能体能力库
// @Summary 分页筛选能力资产
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.CapabilityAssetSearch true "筛选参数"
// @Success 200 {object} response.Response "获取成功"
// @Router /capabilityLibrary/getCapabilityAssetList [get]
func (a *CapabilityAssetApi) GetCapabilityAssetList(c *gin.Context) {
	var req request.CapabilityAssetSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	} else if req.PageSize > 100 {
		req.PageSize = 100
	}
	list, total, err := capabilityAssetService.GetCapabilityAssetList(req)
	if err != nil {
		global.GVA_LOG.Error("查询能力资产列表失败", zap.Error(err), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, "获取成功", c)
}

// GetCapabilityFilters 获取能力筛选项
// @Tags 智能体能力库
// @Summary 获取模块场景平台标签和类型计数
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response "获取成功"
// @Router /capabilityLibrary/getCapabilityFilters [get]
func (a *CapabilityAssetApi) GetCapabilityFilters(c *gin.Context) {
	filters, err := capabilityAssetService.GetCapabilityFilters()
	if err != nil {
		global.GVA_LOG.Error("查询能力筛选项失败", zap.Error(err), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(filters, "获取成功", c)
}

// ImportCapabilityAssets 导入能力资产
// @Tags 智能体能力库
// @Summary 批量导入提示词或Skill
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.ImportCapabilityAssetsRequest true "导入数据"
// @Success 200 {object} response.Response "导入成功"
// @Router /capabilityLibrary/importCapabilityAssets [post]
func (a *CapabilityAssetApi) ImportCapabilityAssets(c *gin.Context) {
	var req request.ImportCapabilityAssetsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	result, err := capabilityAssetService.ImportCapabilityAssets(req, sysUtils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("导入能力资产失败", zap.Error(err), zap.Int("assetCount", len(req.Assets)), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(result, "导入成功", c)
}
