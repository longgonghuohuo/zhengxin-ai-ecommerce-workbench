package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type BuyerShowPhotographerAPI struct{}

// GetConfig 获取买家秀摄影师配置
// @Tags     AI真实买家秀摄影师
// @Summary  获取素材限制、拍摄场景、固定输出规格和模型可用状态
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=response.Config,msg=string} "插件配置"
// @Router   /buyerShowPhotographer/getConfig [get]
func (a *BuyerShowPhotographerAPI) GetConfig(c *gin.Context) {
	response.OkWithData(taskService.GetConfig(c.Request.Context()), c)
}

// CreateTask 创建买家秀生成任务
// @Tags     AI真实买家秀摄影师
// @Summary  按商品图和拍摄场景创建固定四张异步生成任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateTaskRequest true "商品图、拍摄场景和补充要求"
// @Success  200 {object} response.Response{data=model.Task,msg=string} "创建成功"
// @Router   /buyerShowPhotographer/createTask [post]
func (a *BuyerShowPhotographerAPI) CreateTask(c *gin.Context) {
	var req modelRequest.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	task, err := taskService.CreateTask(c.Request.Context(), req, userID, orgID)
	if err != nil {
		global.GVA_LOG.Error("创建买家秀任务失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("userId", userID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "4 张买家秀生成任务已提交", c)
}

// GetTaskDetail 获取买家秀任务详情
// @Tags     AI真实买家秀摄影师
// @Summary  获取当前用户任务的商品图、进度和四张结果
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query uint true "任务ID"
// @Success  200 {object} response.Response{data=response.TaskDetail,msg=string} "任务详情"
// @Router   /buyerShowPhotographer/getTaskDetail [get]
func (a *BuyerShowPhotographerAPI) GetTaskDetail(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	detail, err := taskService.GetTaskDetail(c.Request.Context(), req.ID, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(detail, c)
}

// GetTaskList 获取买家秀生成历史
// @Tags     AI真实买家秀摄影师
// @Summary  分页获取当前组织当前用户的生成历史
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.TaskSearch true "分页与状态筛选"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "任务列表"
// @Router   /buyerShowPhotographer/getTaskList [get]
func (a *BuyerShowPhotographerAPI) GetTaskList(c *gin.Context) {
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
	list, total, err := taskService.GetTaskList(c.Request.Context(), req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(response.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, c)
}

// RetryTask 重试买家秀任务
// @Tags     AI真实买家秀摄影师
// @Summary  只重新提交失败槽位并保留已成功结果
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskIDRequest true "任务ID"
// @Success  200 {object} response.Response{data=model.Task,msg=string} "重试成功"
// @Router   /buyerShowPhotographer/retryTask [post]
func (a *BuyerShowPhotographerAPI) RetryTask(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	task, err := taskService.RetryTask(c.Request.Context(), req.ID, userID, orgID)
	if err != nil {
		global.GVA_LOG.Error("重试买家秀任务失败", zap.Error(err), zap.Uint("taskId", req.ID), zap.Uint("orgId", orgID), zap.Uint("userId", userID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(task, "任务已重新提交", c)
}

// DeleteTask 删除买家秀任务
// @Tags     AI真实买家秀摄影师
// @Summary  删除当前用户的已结束任务但保留素材库图片
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskIDRequest true "任务ID"
// @Success  200 {object} response.Response{msg=string} "删除成功"
// @Router   /buyerShowPhotographer/deleteTask [delete]
func (a *BuyerShowPhotographerAPI) DeleteTask(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	if err := taskService.DeleteTask(c.Request.Context(), req.ID, userID, orgID); err != nil {
		global.GVA_LOG.Error("删除买家秀任务失败", zap.Error(err), zap.Uint("taskId", req.ID), zap.Uint("orgId", orgID), zap.Uint("userId", userID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("任务记录已删除，素材库图片已保留", c)
}
