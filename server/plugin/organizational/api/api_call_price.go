package api

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var ApiCallPrice = new(apiCallPrice)

type apiCallPrice struct{}

// guard 仅超管可管理平台级接口计费配置（价格全局统一，不分组织）。
func (a *apiCallPrice) guard(c *gin.Context) bool {
	if !serviceOrganizational.IsSuperAdmin(c) {
		response.FailWithMessage("无权操作接口计费配置", c)
		return false
	}
	return true
}

// GetApiCallPriceList 获取第三方接口计价列表
//	@Tags		ApiCallPrice
//	@Summary	获取第三方接口计价列表
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=object}	"获取成功"
//	@Router		/org/getApiCallPriceList [get]
func (a *apiCallPrice) GetApiCallPriceList(c *gin.Context) {
	if !a.guard(c) {
		return
	}
	list, err := serviceOrganizational.ListApiCallPrices()
	if err != nil {
		global.GVA_LOG.Error("获取接口计价列表失败", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

// UpsertApiCallPrice 新增/更新第三方接口计价
//	@Tags		ApiCallPrice
//	@Summary	新增/更新第三方接口计价
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		service.ApiCallPrice	true	"计价配置"
//	@Success	200		{object}	response.Response		"操作成功"
//	@Router		/org/upsertApiCallPrice [post]
func (a *apiCallPrice) UpsertApiCallPrice(c *gin.Context) {
	if !a.guard(c) {
		return
	}
	var in service.ApiCallPrice
	if err := c.ShouldBindJSON(&in); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	saved, err := serviceOrganizational.UpsertApiCallPrice(in)
	if err != nil {
		response.FailWithMessage("保存失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(saved, "保存成功", c)
}

// DeleteApiCallPrice 删除第三方接口计价
//	@Tags		ApiCallPrice
//	@Summary	删除第三方接口计价
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		object	true	"id"
//	@Success	200		{object}	response.Response	"删除成功"
//	@Router		/org/deleteApiCallPrice [post]
func (a *apiCallPrice) DeleteApiCallPrice(c *gin.Context) {
	if !a.guard(c) {
		return
	}
	var body struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceOrganizational.DeleteApiCallPrice(body.ID); err != nil {
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// SyncApiCallCatalog 同步接口目录：把各插件已登记但计价表还没有的场景以「停用+0价」补进来
//	@Tags		ApiCallPrice
//	@Summary	同步接口目录到计价表
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=object}	"同步成功"
//	@Router		/org/syncApiCallCatalog [post]
func (a *apiCallPrice) SyncApiCallCatalog(c *gin.Context) {
	if !a.guard(c) {
		return
	}
	added, err := serviceOrganizational.SyncApiCallCatalog()
	if err != nil {
		response.FailWithMessage("同步失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"added": added}, "已同步接口目录", c)
}
