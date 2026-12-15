package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type SchemeApi struct{}

// ListSchemeScenes 获取策划场景选项
//
//	@Tags		视觉策划
//	@Summary	获取策划场景选项
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=[]map[string]string}	"获取成功"
//	@Router		/aiImageGen/scheme/listSchemeScenes [get]
func (a *SchemeApi) ListSchemeScenes(c *gin.Context) {
	response.OkWithData(service.ServiceGroupApp.SchemeService.SceneOptions(), c)
}

// CreateSchemePlan 发起视觉策划
//
//	@Tags		视觉策划
//	@Summary	发起视觉策划(异步产出N条方案)
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.CreateSchemePlanRequest					true	"策划参数"
//	@Success	200		{object}	response.Response{data=model.AigSchemePlan}		"提交成功"
//	@Router		/aiImageGen/scheme/createSchemePlan [post]
func (a *SchemeApi) CreateSchemePlan(c *gin.Context) {
	var req request.CreateSchemePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	plan, err := service.ServiceGroupApp.SchemeService.CreatePlan(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("发起视觉策划失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(plan, "策划已提交", c)
}

// FindSchemePlan 获取策划批次详情
//
//	@Tags		视觉策划
//	@Summary	获取策划批次详情(含全部方案)
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		id	query		uint										true	"批次ID"
//	@Success	200	{object}	response.Response{data=model.AigSchemePlan}	"获取成功"
//	@Router		/aiImageGen/scheme/findSchemePlan [get]
func (a *SchemeApi) FindSchemePlan(c *gin.Context) {
	var req request.GetSchemePlanRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	userID := utils.GetUserID(c)
	// 读详情时顺带把生图终态回写到方案卡，前端轮询这一个接口即可
	if err := service.ServiceGroupApp.SchemeService.SyncSchemeResults(req.ID, userID, orgID); err != nil {
		global.GVA_LOG.Warn("同步方案生图结果失败", zap.Error(err))
	}
	plan, err := service.ServiceGroupApp.SchemeService.GetPlan(req.ID, userID, orgID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(plan, c)
}

// GetSchemePlanList 策划批次列表
//
//	@Tags		视觉策划
//	@Summary	获取策划批次列表
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		data	query		request.SchemePlanSearchRequest	true	"查询参数"
//	@Success	200		{object}	response.Response{data=response.PageResult}	"获取成功"
//	@Router		/aiImageGen/scheme/getSchemePlanList [get]
func (a *SchemeApi) GetSchemePlanList(c *gin.Context) {
	var req request.SchemePlanSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := service.ServiceGroupApp.SchemeService.ListPlans(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("获取策划批次列表失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{
		"list":     list,
		"total":    total,
		"page":     req.Page,
		"pageSize": req.PageSize,
	}, c)
}

// DeleteSchemePlan 删除策划批次
//
//	@Tags		视觉策划
//	@Summary	删除策划批次
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		id	query		uint				true	"批次ID"
//	@Success	200	{object}	response.Response	"删除成功"
//	@Router		/aiImageGen/scheme/deleteSchemePlan [delete]
func (a *SchemeApi) DeleteSchemePlan(c *gin.Context) {
	var req request.DeleteSchemePlanRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.ServiceGroupApp.SchemeService.DeletePlan(req.ID, utils.GetUserID(c), utils.GetOrgId(c)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// UpdateScheme 修改单条方案
//
//	@Tags		视觉策划
//	@Summary	生图前修改方案正文
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.UpdateSchemeRequest	true	"方案内容"
//	@Success	200		{object}	response.Response			"更新成功"
//	@Router		/aiImageGen/scheme/updateScheme [put]
func (a *SchemeApi) UpdateScheme(c *gin.Context) {
	var req request.UpdateSchemeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.ServiceGroupApp.SchemeService.UpdateScheme(&req, utils.GetUserID(c), utils.GetOrgId(c)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// GenerateSchemes 勾选方案批量生图
//
//	@Tags		视觉策划
//	@Summary	勾选方案批量生图
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.GenerateSchemesRequest	true	"生图参数"
//	@Success	200		{object}	response.Response				"提交成功"
//	@Router		/aiImageGen/scheme/generateSchemes [post]
func (a *SchemeApi) GenerateSchemes(c *gin.Context) {
	var req request.GenerateSchemesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	count, err := service.ServiceGroupApp.SchemeService.GenerateSchemes(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("方案批量生图失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"submitted": count}, "已提交生图", c)
}

// PreviewAssembledPrompt 预览装配后的提示词
//
//	@Tags		视觉策划
//	@Summary	预览装配后的提示词(角色块+占位符替换)
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.AssemblePromptRequest	true	"装配参数"
//	@Success	200		{object}	response.Response				"预览成功"
//	@Router		/aiImageGen/scheme/previewAssembledPrompt [post]
func (a *SchemeApi) PreviewAssembledPrompt(c *gin.Context) {
	var req request.AssemblePromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	assembled, err := service.ServiceGroupApp.PromptTemplateService.BuildPrompt(req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{
		"prompt":    assembled.Prompt,
		"imageUrls": assembled.ImageUrls,
		"roleBlock": assembled.RoleBlock,
	}, c)
}
