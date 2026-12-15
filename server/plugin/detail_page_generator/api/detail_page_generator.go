package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model/request"
	dpgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
	"net/http"
)

type DetailPageGeneratorAPI struct{}

// GetConfig 获取详情页生成器配置
// @Tags     详情页生成器
// @Summary  获取素材数量限制和图片模型可用状态
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=response.Config,msg=string} "生成器配置"
// @Router   /detailPageGenerator/getConfig [get]
func (a *DetailPageGeneratorAPI) GetConfig(c *gin.Context) {
	if _, ok := currentActor(c); !ok {
		return
	}
	response.OkWithData(taskService.GetConfig(c.Request.Context()), c)
}

// CreateTask 创建详情页生成任务
// @Tags     详情页生成器
// @Summary  按产品图和参考详情页创建异步生成任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateTaskRequest true "产品图、参考图和补充要求"
// @Success  200 {object} response.Response{data=model.Task,msg=string} "创建成功"
// @Router   /detailPageGenerator/createTask [post]
func (a *DetailPageGeneratorAPI) CreateTask(c *gin.Context) {
	var req modelRequest.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.CreateTask(c.Request.Context(), req, actor)
	if err != nil {
		global.GVA_LOG.Error("创建详情页生成任务失败", zap.Error(err), zap.Uint("orgId", utils.GetOrgId(c)), zap.Uint("userId", utils.GetUserID(c)))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithDetailed(task, "生成任务已提交", c)
}

// GenerateSellingPoints AI帮写商品卖点
// @Tags     详情页生成器
// @Summary  读取产品图生成可编辑的卖点与要求文案
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.GenerateSellingPointsRequest true "产品图、平台、语言与补充说明"
// @Success  200 {object} response.Response{data=response.SellingPointsResult,msg=string} "生成成功"
// @Router   /detailPageGenerator/generateSellingPoints [post]
func (a *DetailPageGeneratorAPI) GenerateSellingPoints(c *gin.Context) {
	var req modelRequest.GenerateSellingPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	result, err := taskService.GenerateSellingPoints(c.Request.Context(), req, actor)
	if err != nil {
		global.GVA_LOG.Error("生成商品卖点失败", zap.Error(err), zap.Uint("orgId", utils.GetOrgId(c)), zap.Uint("userId", utils.GetUserID(c)))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithDetailed(result, "卖点已生成", c)
}

// RetryResult 重试单张详情图
// @Tags     详情页生成器
// @Summary  只重跑一个失败的生成结果，不影响已成功的图
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ResultIDRequest true "生成结果ID"
// @Success  200 {object} response.Response{data=model.Task,msg=string} "已重新提交"
// @Router   /detailPageGenerator/retryResult [post]
func (a *DetailPageGeneratorAPI) RetryResult(c *gin.Context) {
	var req modelRequest.ResultIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.RetryResult(c.Request.Context(), req.ID, actor)
	if err != nil {
		global.GVA_LOG.Error("重试详情图失败", zap.Error(err), zap.Uint("resultId", req.ID), zap.Uint("orgId", utils.GetOrgId(c)), zap.Uint("userId", utils.GetUserID(c)))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithDetailed(task, "已重新提交生成", c)
}

// GetTaskDetail 获取详情页生成任务详情
// @Tags     详情页生成器
// @Summary  获取任务素材、进度和生成结果
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query uint true "任务ID"
// @Success  200 {object} response.Response{data=response.TaskDetail,msg=string} "任务详情"
// @Router   /detailPageGenerator/getTaskDetail [get]
func (a *DetailPageGeneratorAPI) GetTaskDetail(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	detail, err := taskService.GetTaskDetail(c.Request.Context(), req.ID, actor)
	if err != nil {
		failWithBusinessError(c, err)
		return
	}
	response.OkWithData(detail, c)
}

// GetTaskList 获取详情页生成任务列表
// @Tags     详情页生成器
// @Summary  分页获取当前组织的详情页生成历史
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.TaskSearch true "分页与状态筛选"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "任务列表"
// @Router   /detailPageGenerator/getTaskList [get]
func (a *DetailPageGeneratorAPI) GetTaskList(c *gin.Context) {
	var req modelRequest.TaskSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		failWithBusinessError(c, err)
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
		failWithBusinessError(c, err)
		return
	}
	response.OkWithData(response.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, c)
}

// RetryTask 重试详情页生成任务
// @Tags     详情页生成器
// @Summary  重试失败任务并保留已成功结果
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskIDRequest true "任务ID"
// @Success  200 {object} response.Response{data=model.Task,msg=string} "重试成功"
// @Router   /detailPageGenerator/retryTask [post]
func (a *DetailPageGeneratorAPI) RetryTask(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := taskService.RetryTask(c.Request.Context(), req.ID, actor)
	if err != nil {
		global.GVA_LOG.Error("重试详情页生成任务失败", zap.Error(err), zap.Uint("taskId", req.ID), zap.Uint("orgId", utils.GetOrgId(c)))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithDetailed(task, "任务已重新提交", c)
}

// DeleteTask 删除详情页生成任务
// @Tags     详情页生成器
// @Summary  删除已结束任务但保留素材库图片
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskIDRequest true "任务ID"
// @Success  200 {object} response.Response{msg=string} "删除成功"
// @Router   /detailPageGenerator/deleteTask [delete]
func (a *DetailPageGeneratorAPI) DeleteTask(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := taskService.DeleteTask(c.Request.Context(), req.ID, actor); err != nil {
		global.GVA_LOG.Error("删除详情页生成任务失败", zap.Error(err), zap.Uint("taskId", req.ID), zap.Uint("orgId", utils.GetOrgId(c)))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithMessage("任务记录已删除，素材库图片已保留", c)
}

func currentActor(c *gin.Context) (dpgService.Actor, bool) {
	actor, err := dpgService.ResolveActor(utils.GetUserID(c), utils.GetOrgId(c), utils.GetUserAuthorityId(c))
	if err != nil {
		failWithBusinessError(c, err)
		return dpgService.Actor{}, false
	}
	return actor, true
}

func failWithBusinessError(c *gin.Context, err error) {
	if dpgService.IsAccessDenied(err) {
		c.JSON(http.StatusForbidden, response.Response{Code: response.ERROR, Data: map[string]any{}, Msg: err.Error()})
		return
	}
	response.FailWithMessage(err.Error(), c)
}
