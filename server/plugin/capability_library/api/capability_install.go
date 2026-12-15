package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	"go.uber.org/zap"
)

type CapabilityInstallApi struct{}

// GetCapabilityInstallCatalog 获取安装目录
// @Tags     智能体能力库
// @Summary  获取脱敏安装目录(不含母版正文与内部备注,带当前组织已安装标记)
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.InstallCatalogSearch true "分页与筛选"
// @Success  200 {object} response.PageResult{list=[]response.CapabilityCatalogItem} "获取成功"
// @Router   /capabilityLibrary/getCapabilityInstallCatalog [get]
func (a *CapabilityInstallApi) GetCapabilityInstallCatalog(c *gin.Context) {
	var search request.InstallCatalogSearch
	if err := c.ShouldBindQuery(&search); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := capabilityInstallService.GetInstallCatalog(c, search)
	if err != nil {
		global.GVA_LOG.Error("获取安装目录失败", zap.Error(err))
		response.FailWithMessage("获取安装目录失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     search.Page,
		PageSize: search.PageSize,
	}, "获取成功", c)
}

// InstallCapabilityAsset 安装能力资产
// @Tags     智能体能力库
// @Summary  把一项能力资产安装到当前登录组织(agent型→企业智能体,skill型→团队技能)
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.InstallCapabilityAsset true "资产UUID"
// @Success  200 {object} response.Response{data=response.InstallCapabilityResult} "安装成功"
// @Router   /capabilityLibrary/installCapabilityAsset [post]
func (a *CapabilityInstallApi) InstallCapabilityAsset(c *gin.Context) {
	var req request.InstallCapabilityAsset
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := capabilityInstallService.InstallCapabilityAsset(c, req)
	if err != nil {
		global.GVA_LOG.Error("安装能力资产失败", zap.String("assetUUID", req.AssetUUID), zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

// GetCapabilityInstallModules 获取安装目录业务模块列表
// @Tags     智能体能力库
// @Summary  获取安装目录的业务模块列表(脱敏货架筛选下拉)
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=[]string} "获取成功"
// @Router   /capabilityLibrary/getCapabilityInstallModules [get]
func (a *CapabilityInstallApi) GetCapabilityInstallModules(c *gin.Context) {
	modules, err := capabilityInstallService.GetInstallModules(c)
	if err != nil {
		global.GVA_LOG.Error("获取安装目录模块失败", zap.Error(err))
		response.FailWithMessage("获取模块列表失败: "+err.Error(), c)
		return
	}
	response.OkWithData(modules, c)
}
