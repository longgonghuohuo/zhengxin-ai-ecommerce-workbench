package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model/request"
	mifService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type MainImageFissionAPI struct{}

// GetConfig 获取爆款主图裂变配置
// @Tags 爆款主图裂变
// @Summary 获取方案数量限制和默认模型可用状态
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=response.Config,msg=string} "插件配置"
// @Router /mainImageFission/getConfig [get]
func (a *MainImageFissionAPI) GetConfig(c *gin.Context) {
	if _, ok := currentActor(c); !ok {
		return
	}
	response.OkWithData(taskService.GetConfig(c.Request.Context()), c)
}

// CreateTask 创建爆款主图分析任务
// @Tags 爆款主图裂变
// @Summary 选择产品、参考图和可选代言人并创建异步分析任务
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateTaskRequest true "产品、参考图、可选代言人与规则包"
// @Success 200 {object} response.Response{data=model.Task,msg=string} "创建成功"
// @Router /mainImageFission/createTask [post]
func (a *MainImageFissionAPI) CreateTask(c *gin.Context) {
	var req modelRequest.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.CreateTask(c.Request.Context(), req, actor)
	if err != nil {
		global.GVA_LOG.Error("创建爆款主图分析任务失败", zap.Error(err), zap.Uint("productAssetId", req.ProductAssetID), zap.Uint("referenceAssetId", req.ReferenceAssetID), zap.Uint("orgId", utils.GetOrgId(c)), zap.Uint("userId", utils.GetUserID(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "分析任务已提交", c)
}

// GetTaskList 获取爆款主图裂变任务列表
// @Tags 爆款主图裂变
// @Summary 分页获取当前企业的历史任务
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.TaskSearch true "分页与状态筛选"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "任务列表"
// @Router /mainImageFission/getTaskList [get]
func (a *MainImageFissionAPI) GetTaskList(c *gin.Context) {
	var req modelRequest.TaskSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	list, total, err := taskService.GetTaskList(c.Request.Context(), req, actor)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(response.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, c)
}

// GetTaskDetail 获取爆款主图裂变任务详情
// @Tags 爆款主图裂变
// @Summary 获取分析、方案和生成素材
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "任务ID"
// @Success 200 {object} response.Response{data=response.TaskDetail,msg=string} "任务详情"
// @Router /mainImageFission/getTaskDetail [get]
func (a *MainImageFissionAPI) GetTaskDetail(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	detail, err := taskService.GetTaskDetail(c.Request.Context(), req.ID, actor)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(detail, c)
}

// CreatePlans 创建主图裂变方案
// @Tags 爆款主图裂变
// @Summary 按方向与数量异步扩展方案
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreatePlansRequest true "任务、方向和数量"
// @Success 200 {object} response.Response{data=model.Task,msg=string} "提交成功"
// @Router /mainImageFission/createPlans [post]
func (a *MainImageFissionAPI) CreatePlans(c *gin.Context) {
	var req modelRequest.CreatePlansRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.CreatePlans(c.Request.Context(), req, actor)
	if err != nil {
		global.GVA_LOG.Error("创建爆款主图方案失败", zap.Error(err), zap.Uint("taskId", req.TaskID), zap.Uint("orgId", utils.GetOrgId(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "方案扩展已提交", c)
}

// UpdatePlanBrief 更新方案设计简报
// @Tags 爆款主图裂变
// @Summary 编辑非生成中方案的文字块、场景、主体、构图和光线
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdatePlanBriefRequest true "方案设计简报"
// @Success 200 {object} response.Response{data=model.Plan,msg=string} "更新成功"
// @Router /mainImageFission/updatePlanBrief [post]
func (a *MainImageFissionAPI) UpdatePlanBrief(c *gin.Context) {
	var req modelRequest.UpdatePlanBriefRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	plan, err := taskService.UpdatePlanBrief(c.Request.Context(), req, actor)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(plan, "方案简报已更新", c)
}

// GeneratePlan 生成单个主图方案
// @Tags 爆款主图裂变
// @Summary 将单个方案提交到无自动重试的付费生成队列
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "方案ID"
// @Success 200 {object} response.Response{data=model.Plan,msg=string} "提交成功"
// @Router /mainImageFission/generatePlan [post]
func (a *MainImageFissionAPI) GeneratePlan(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	plan, err := taskService.GeneratePlan(c.Request.Context(), req.ID, actor)
	if err != nil {
		global.GVA_LOG.Error("提交爆款主图方案生成失败", zap.Error(err), zap.Uint("planId", req.ID), zap.Uint("orgId", utils.GetOrgId(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(plan, "方案已进入生成队列", c)
}

// GenerateAllPlans 批量生成主图方案
// @Tags 爆款主图裂变
// @Summary 提交任务下全部可生成方案
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "任务ID"
// @Success 200 {object} response.Response{data=[]model.Plan,msg=string} "提交成功"
// @Router /mainImageFission/generateAllPlans [post]
func (a *MainImageFissionAPI) GenerateAllPlans(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	plans, err := taskService.GenerateAllPlans(c.Request.Context(), req.ID, actor)
	if err != nil {
		global.GVA_LOG.Error("批量提交爆款主图方案失败", zap.Error(err), zap.Uint("taskId", req.ID), zap.Uint("orgId", utils.GetOrgId(c)))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(plans, "可生成方案已进入队列", c)
}

// RetryTask 重试失败的分析或方案扩展任务
// @Tags 爆款主图裂变
// @Summary 根据持久化阶段重试失败任务
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.RetryTaskRequest true "任务ID与可选分析模型"
// @Success 200 {object} response.Response{data=model.Task,msg=string} "重试成功"
// @Router /mainImageFission/retryTask [post]
func (a *MainImageFissionAPI) RetryTask(c *gin.Context) {
	var req modelRequest.RetryTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.RetryTask(c.Request.Context(), req.ID, actor, req.AnalysisModelID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "任务已重新提交", c)
}

// RetryPlan 重试失败的主图方案
// @Tags 爆款主图裂变
// @Summary 显式重试失败方案，不使用队列自动重试
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "方案ID"
// @Success 200 {object} response.Response{data=model.Plan,msg=string} "重试成功"
// @Router /mainImageFission/retryPlan [post]
func (a *MainImageFissionAPI) RetryPlan(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	plan, err := taskService.RetryPlan(c.Request.Context(), req.ID, actor)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(plan, "方案已重新提交", c)
}

// DeleteTask 删除爆款主图裂变任务
// @Tags 爆款主图裂变
// @Summary 删除已结束任务并保留素材库图片
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "任务ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /mainImageFission/deleteTask [delete]
func (a *MainImageFissionAPI) DeleteTask(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := taskService.DeleteTask(c.Request.Context(), req.ID, actor); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("任务记录已删除，素材库图片已保留", c)
}

func currentActor(c *gin.Context) (mifService.Actor, bool) {
	actor, err := mifService.ResolveActor(utils.GetUserID(c), utils.GetOrgId(c), utils.GetUserAuthorityId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return mifService.Actor{}, false
	}
	return actor, true
}
