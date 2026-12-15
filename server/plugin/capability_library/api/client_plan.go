package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	sysUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type ClientPlanApi struct{}

// CreateClientPlan 创建客户方案
// @Tags 智能体能力库-客户方案
// @Summary 创建客户能力方案及适配稿
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateClientPlanRequest true "客户方案"
// @Success 200 {object} response.Response "创建成功"
// @Router /capabilityLibrary/createClientPlan [post]
func (a *ClientPlanApi) CreateClientPlan(c *gin.Context) {
	var req request.CreateClientPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	plan, err := clientPlanService.CreateClientPlan(req, sysUtils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("创建客户方案失败", zap.Error(err), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(plan, "创建成功", c)
}

// UpdateClientPlan 更新客户方案
// @Tags 智能体能力库-客户方案
// @Summary 更新客户能力方案及适配稿
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateClientPlanRequest true "客户方案"
// @Success 200 {object} response.Response "更新成功"
// @Router /capabilityLibrary/updateClientPlan [put]
func (a *ClientPlanApi) UpdateClientPlan(c *gin.Context) {
	var req request.UpdateClientPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	plan, err := clientPlanService.UpdateClientPlan(req, sysUtils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("更新客户方案失败", zap.Error(err), zap.Uint("planID", req.ID), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(plan, "更新成功", c)
}

// DeleteClientPlan 删除客户方案
// @Tags 智能体能力库-客户方案
// @Summary 软删除客户方案
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.ClientPlanIDRequest true "客户方案ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /capabilityLibrary/deleteClientPlan [delete]
func (a *ClientPlanApi) DeleteClientPlan(c *gin.Context) {
	var req request.ClientPlanIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := clientPlanService.DeleteClientPlan(req.ID); err != nil {
		global.GVA_LOG.Error("删除客户方案失败", zap.Error(err), zap.Uint("planID", req.ID), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// FindClientPlan 获取客户方案
// @Tags 智能体能力库-客户方案
// @Summary 获取客户方案详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "客户方案ID"
// @Success 200 {object} response.Response "获取成功"
// @Router /capabilityLibrary/findClientPlan [get]
func (a *ClientPlanApi) FindClientPlan(c *gin.Context) {
	var req request.ClientPlanIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	plan, err := clientPlanService.FindClientPlan(req.ID)
	if err != nil {
		global.GVA_LOG.Error("查询客户方案失败", zap.Error(err), zap.Uint("planID", req.ID), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(plan, "获取成功", c)
}

// GetClientPlanList 获取客户方案列表
// @Tags 智能体能力库-客户方案
// @Summary 分页获取客户方案
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.ClientPlanSearch true "筛选参数"
// @Success 200 {object} response.Response "获取成功"
// @Router /capabilityLibrary/getClientPlanList [get]
func (a *ClientPlanApi) GetClientPlanList(c *gin.Context) {
	var req request.ClientPlanSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	list, total, err := clientPlanService.GetClientPlanList(req)
	if err != nil {
		global.GVA_LOG.Error("查询客户方案列表失败", zap.Error(err), zap.Uint("userID", sysUtils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, "获取成功", c)
}
