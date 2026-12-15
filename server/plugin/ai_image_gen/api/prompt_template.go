package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type PromptTemplateApi struct{}

// CreatePromptTemplate 创建提示词模板
// @Tags		提示词库
// @Summary	创建提示词模板
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		data	body		request.CreatePromptTemplateRequest	true	"模板信息"
// @Success	200		{object}	response.Response{msg=string}	"创建成功"
// @Router		/aiImageGen/promptTemplate/create [post]
func (a *PromptTemplateApi) CreatePromptTemplate(c *gin.Context) {
	var req request.CreatePromptTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	userId := utils.GetUserID(c)
	template, err := service.ServiceGroupApp.PromptTemplateService.Create(&req, &userId)
	if err != nil {
		global.GVA_LOG.Error("创建提示词模板失败", zap.Error(err))
		response.FailWithMessage("创建失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(template, "创建成功", c)
}

// UpdatePromptTemplate 更新提示词模板
// @Tags		提示词库
// @Summary	更新提示词模板
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		data	body		request.UpdatePromptTemplateRequest	true	"模板信息"
// @Success	200		{object}	response.Response{msg=string}	"更新成功"
// @Router		/aiImageGen/promptTemplate/update [put]
func (a *PromptTemplateApi) UpdatePromptTemplate(c *gin.Context) {
	var req request.UpdatePromptTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	userId := utils.GetUserID(c)
	if err := service.ServiceGroupApp.PromptTemplateService.Update(&req, userId); err != nil {
		global.GVA_LOG.Error("更新提示词模板失败", zap.Error(err))
		response.FailWithMessage("更新失败: "+err.Error(), c)
		return
	}

	response.OkWithMessage("更新成功", c)
}

// DeletePromptTemplate 删除提示词模板
// @Tags		提示词库
// @Summary	删除提示词模板
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		id	query		int		true	"模板ID"
// @Success	200	{object}	response.Response{msg=string}	"删除成功"
// @Router		/aiImageGen/promptTemplate/delete [delete]
func (a *PromptTemplateApi) DeletePromptTemplate(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID", c)
		return
	}

	userId := utils.GetUserID(c)
	if err := service.ServiceGroupApp.PromptTemplateService.Delete(uint(id), userId); err != nil {
		global.GVA_LOG.Error("删除提示词模板失败", zap.Error(err))
		response.FailWithMessage("删除失败: "+err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// GetPromptTemplate 获取单个提示词模板
// @Tags		提示词库
// @Summary	获取单个提示词模板
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		id	query		int		true	"模板ID"
// @Success	200	{object}	response.Response{data=model.PromptTemplate}	"获取成功"
// @Router		/aiImageGen/promptTemplate/get [get]
func (a *PromptTemplateApi) GetPromptTemplate(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID", c)
		return
	}

	userId := utils.GetUserID(c)
	template, err := service.ServiceGroupApp.PromptTemplateService.GetByID(uint(id), userId)
	if err != nil {
		global.GVA_LOG.Error("获取提示词模板失败", zap.Error(err))
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(template, "获取成功", c)
}

// GetPromptTemplateList 获取提示词模板列表
// @Tags		提示词库
// @Summary	获取提示词模板列表
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		keyword		query		string	false	"关键词"
// @Param		category	query		string	false	"分类"
// @Param		page		query		int		false	"页码"
// @Param		pageSize	query		int		false	"每页数量"
// @Success	200			{object}	response.Response{data=response.PromptTemplateListResponse}	"获取成功"
// @Router		/aiImageGen/promptTemplate/list [get]
func (a *PromptTemplateApi) GetPromptTemplateList(c *gin.Context) {
	var req request.PromptTemplateSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	userId := utils.GetUserID(c)
	result, err := service.ServiceGroupApp.PromptTemplateService.GetList(&req, userId)
	if err != nil {
		global.GVA_LOG.Error("获取提示词模板列表失败", zap.Error(err))
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     result.List,
		Total:    result.Total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetAllPromptTemplates 获取所有提示词模板（不分页）
// @Tags		提示词库
// @Summary	获取所有提示词模板
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Success	200	{object}	response.Response{data=[]model.PromptTemplate}	"获取成功"
// @Router		/aiImageGen/promptTemplate/all [get]
func (a *PromptTemplateApi) GetAllPromptTemplates(c *gin.Context) {
	userId := utils.GetUserID(c)
	list, err := service.ServiceGroupApp.PromptTemplateService.GetAll(userId)
	if err != nil {
		global.GVA_LOG.Error("获取所有提示词模板失败", zap.Error(err))
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(list, "获取成功", c)
}
