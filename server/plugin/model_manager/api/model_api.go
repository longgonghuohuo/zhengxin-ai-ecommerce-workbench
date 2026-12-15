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

type ModelApi struct{}

var (
	_ modelResponse.ModelResponse
	_ modelResponse.AllModelResponse
)

// CreateModel 创建模型
// @Tags     Model
// @Summary  创建模型
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    data body request.CreateModelRequest true "模型信息"
// @Success  200 {object} response.Response{data=modelResponse.ModelResponse,msg=string} "创建成功"
// @Router   /MM/model/create [post]
func (a *ModelApi) CreateModel(c *gin.Context) {
	ctx := c.Request.Context()

	var req request.CreateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	m := model.Model{
		ProviderId:   req.ProviderId,
		Name:         req.Name,
		DisplayName:  req.DisplayName,
		ModelType:    req.ModelType,
		Status:       req.Status,
		GroupName:    req.GroupName,
		Vision:       req.Vision,
		WebSearch:    req.WebSearch,
		FunctionCall: req.FunctionCall,
		Reasoning:    req.Reasoning,
		Modalities:   req.Modalities,
		InputPrice:   req.InputPrice,
		OutputPrice:  req.OutputPrice,
		HourPrice:    req.HourPrice,
		ImagePrice:   req.ImagePrice,
		SecondPrice:  req.SecondPrice,
		PagePrice:    req.PagePrice,
	}

	if err := serviceModel.CreateModel(ctx, &m); err != nil {
		global.GVA_LOG.Error("创建模型失败!", zap.Error(err))
		response.FailWithMessage("创建失败: "+err.Error(), c)
		return
	}

	savedModel, err := serviceModel.GetModel(ctx, m.ID)
	if err != nil {
		global.GVA_LOG.Warn("创建后获取模型详情失败，返回基础信息", zap.Error(err), zap.Uint("modelID", m.ID))
		response.OkWithData(m, c)
		return
	}

	response.OkWithData(mmService.BuildModelResponse(savedModel, true), c)
}

// UpdateModel 更新模型
// @Tags     Model
// @Summary  更新模型
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateModelRequest true "模型信息"
// @Success  200 {object} response.Response{data=modelResponse.ModelResponse,msg=string} "更新成功"
// @Router   /MM/model/update [put]
func (a *ModelApi) UpdateModel(c *gin.Context) {
	ctx := c.Request.Context()

	var req request.UpdateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	m := model.Model{
		ProviderId:   req.ProviderId,
		Name:         req.Name,
		DisplayName:  req.DisplayName,
		ModelType:    req.ModelType,
		Status:       req.Status,
		GroupName:    req.GroupName,
		Vision:       req.Vision,
		WebSearch:    req.WebSearch,
		FunctionCall: req.FunctionCall,
		Reasoning:    req.Reasoning,
		Modalities:   req.Modalities,
		InputPrice:   req.InputPrice,
		OutputPrice:  req.OutputPrice,
		HourPrice:    req.HourPrice,
		ImagePrice:   req.ImagePrice,
		SecondPrice:  req.SecondPrice,
		PagePrice:    req.PagePrice,
	}
	m.ID = req.ID

	if err := serviceModel.UpdateModel(ctx, &m); err != nil {
		global.GVA_LOG.Error("更新模型失败!", zap.Error(err))
		response.FailWithMessage("更新失败: "+err.Error(), c)
		return
	}

	savedModel, err := serviceModel.GetModel(ctx, m.ID)
	if err != nil {
		global.GVA_LOG.Warn("更新后获取模型详情失败，返回基础信息", zap.Error(err), zap.Uint("modelID", m.ID))
		response.OkWithData(m, c)
		return
	}

	response.OkWithData(mmService.BuildModelResponse(savedModel, true), c)
}

// DeleteModel 删除模型
// @Tags     Model
// @Summary  删除模型
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    id query uint true "模型ID"
// @Success  200 {object} response.Response{msg=string} "删除成功"
// @Router   /MM/model/delete [delete]
func (a *ModelApi) DeleteModel(c *gin.Context) {
	ctx := c.Request.Context()

	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID参数", c)
		return
	}

	if err := serviceModel.DeleteModel(ctx, uint(id)); err != nil {
		global.GVA_LOG.Error("删除模型失败!", zap.Error(err))
		response.FailWithMessage("删除失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// SetTypeStatus 按服务商+模型类型批量启停
// @Tags     Model
// @Summary  批量启停某服务商在某模态下的所有模型(模态相互独立)
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    data body request.SetTypeStatusRequest true "服务商ID/模型类型/目标状态"
// @Success  200 {object} response.Response{msg=string} "操作成功"
// @Router   /MM/model/setTypeStatus [put]
func (a *ModelApi) SetTypeStatus(c *gin.Context) {
	ctx := c.Request.Context()

	var req request.SetTypeStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := serviceModel.SetTypeStatus(ctx, req.ProviderId, req.ModelType, req.Status); err != nil {
		global.GVA_LOG.Error("批量启停模型失败!", zap.Error(err))
		response.FailWithMessage("操作失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("操作成功", c)
}

// TestModel 在线测试单个模型是否可用
// @Tags     Model
// @Summary  测试模型可用性
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query uint true "模型ID"
// @Success  200 {object} response.Response{data=modelResponse.CheckProviderResponse} "测试结果"
// @Router   /MM/model/test [get]
func (a *ModelApi) TestModel(c *gin.Context) {
	ctx := c.Request.Context()
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID参数", c)
		return
	}
	res, err := serviceModel.TestModel(ctx, uint(id))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(res, c)
}

// GetModelList 获取模型列表
// @Tags     Model
// @Summary  获取模型列表（可按服务商筛选）
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    data query request.ModelSearch true "分页参数及筛选条件"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router   /MM/model/list [get]
func (a *ModelApi) GetModelList(c *gin.Context) {
	ctx := c.Request.Context()

	var pageInfo request.ModelSearch
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := serviceModel.GetModelList(ctx, pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取模型列表失败!", zap.Error(err))
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// GetAllModelList 获取所有启用的模型
// @Tags     Model
// @Summary  获取所有启用的模型（用于前台选择）
// @Security ApiKeyAuth
// @Accept   application/json
// @Produce  application/json
// @Param    modelType query string false "模型类型筛选"
// @Success  200 {object} response.Response{data=[]modelResponse.AllModelResponse,msg=string} "获取成功"
// @Router   /MM/model/all [get]
func (a *ModelApi) GetAllModelList(c *gin.Context) {
	ctx := c.Request.Context()

	var info request.AllModelSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, err := serviceModel.GetAllModels(ctx, info)
	if err != nil {
		global.GVA_LOG.Error("获取所有模型失败!", zap.Error(err))
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(list, "获取成功", c)
}
