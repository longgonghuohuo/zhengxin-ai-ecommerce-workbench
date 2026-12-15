package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	comResp "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	reqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type AiVideoApi struct{}

// CreateAiVideo 创建AI视频生成任务
//
//	@Tags		AI视频生成
//	@Summary	创建AI视频生成任务
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		reqModel.CreateAiVideoRequest	true	"任务信息"
//	@Success	200		{object}	comResp.Response				"创建成功"
//	@Router		/aiImageGen/aiVideo/createAiVideo [post]
func (a *AiVideoApi) CreateAiVideo(c *gin.Context) {
	var req reqModel.CreateAiVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		comResp.FailWithMessage(err.Error(), c)
		return
	}
	userId := utils.GetUserID(c)
	task, err := service.ServiceGroupApp.AiVideoService.CreateAiVideo(&req, userId, utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("创建视频任务失败", zap.Error(err))
		comResp.FailWithMessage("创建任务失败: "+err.Error(), c)
		return
	}
	comResp.OkWithDetailed(task, "创建成功", c)
}

// GetAiVideoList 获取视频任务列表
//
//	@Tags		AI视频生成
//	@Summary	获取AI视频生成任务列表
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		page		query		int										false	"页码"
//	@Param		pageSize	query		int										false	"每页数量"
//	@Success	200			{object}	comResp.Response{data=comResp.PageResult}	"获取成功"
//	@Router		/aiImageGen/aiVideo/getAiVideoList [get]
func (a *AiVideoApi) GetAiVideoList(c *gin.Context) {
	var req reqModel.AiVideoSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		comResp.FailWithMessage(err.Error(), c)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}
	userId := utils.GetUserID(c)
	list, total, err := service.ServiceGroupApp.AiVideoService.GetAiVideoList(&req, userId)
	if err != nil {
		global.GVA_LOG.Error("获取视频任务列表失败", zap.Error(err))
		comResp.FailWithMessage("获取任务列表失败: "+err.Error(), c)
		return
	}
	comResp.OkWithDetailed(comResp.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, "获取成功", c)
}

// GetAiVideo 获取单个视频任务
//
//	@Tags		AI视频生成
//	@Summary	获取单个AI视频生成任务
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		id	query		int					true	"任务ID"
//	@Success	200	{object}	comResp.Response	"获取成功"
//	@Router		/aiImageGen/aiVideo/getAiVideo [get]
func (a *AiVideoApi) GetAiVideo(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		comResp.FailWithMessage("无效的任务ID", c)
		return
	}
	userId := utils.GetUserID(c)
	task, err := service.ServiceGroupApp.AiVideoService.GetAiVideo(uint(id), userId)
	if err != nil {
		global.GVA_LOG.Error("获取视频任务失败", zap.Error(err))
		comResp.FailWithMessage("获取任务失败: "+err.Error(), c)
		return
	}
	comResp.OkWithDetailed(task, "获取成功", c)
}

// DeleteAiVideo 删除视频任务
//
//	@Tags		AI视频生成
//	@Summary	删除AI视频生成任务
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		id	query		int					true	"任务ID"
//	@Success	200	{object}	comResp.Response	"删除成功"
//	@Router		/aiImageGen/aiVideo/deleteAiVideo [delete]
func (a *AiVideoApi) DeleteAiVideo(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		comResp.FailWithMessage("无效的任务ID", c)
		return
	}
	userId := utils.GetUserID(c)
	if err := service.ServiceGroupApp.AiVideoService.DeleteAiVideo(uint(id), userId); err != nil {
		global.GVA_LOG.Error("删除视频任务失败", zap.Error(err))
		comResp.FailWithMessage("删除任务失败: "+err.Error(), c)
		return
	}
	comResp.OkWithMessage("删除成功", c)
}

// DeleteFailedAiVideos 清除当前用户所有失败的视频任务
//
//	@Tags		AI视频生成
//	@Summary	清除失败的AI视频任务
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Success	200	{object}	comResp.Response	"清除成功"
//	@Router		/aiImageGen/aiVideo/deleteFailedAiVideos [delete]
func (a *AiVideoApi) DeleteFailedAiVideos(c *gin.Context) {
	userId := utils.GetUserID(c)
	count, err := service.ServiceGroupApp.AiVideoService.DeleteFailedAiVideos(userId)
	if err != nil {
		global.GVA_LOG.Error("清除失败视频记录失败", zap.Error(err))
		comResp.FailWithMessage("清除失败记录失败: "+err.Error(), c)
		return
	}
	comResp.OkWithDetailed(gin.H{"deleted": count}, "清除成功", c)
}

// BatchDeleteAiVideos 按 id 批量删除视频任务（清理失效记录）
//
//	@Tags		AI视频生成
//	@Summary	批量删除AI视频任务
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		object				true	"任务ID列表"
//	@Success	200		{object}	comResp.Response	"删除成功"
//	@Router		/aiImageGen/aiVideo/batchDeleteAiVideos [post]
func (a *AiVideoApi) BatchDeleteAiVideos(c *gin.Context) {
	var body struct {
		Ids []uint `json:"ids" binding:"required,max=100"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		comResp.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	userId := utils.GetUserID(c)
	count, err := service.ServiceGroupApp.AiVideoService.BatchDeleteAiVideos(body.Ids, userId)
	if err != nil {
		global.GVA_LOG.Error("批量删除视频任务失败", zap.Error(err))
		comResp.FailWithMessage("批量删除失败: "+err.Error(), c)
		return
	}
	comResp.OkWithDetailed(gin.H{"deleted": count}, "删除成功", c)
}

// GetSupportedVideoModels 获取支持的视频模型列表
//
//	@Tags		AI视频生成
//	@Summary	获取支持的视频模型列表
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Success	200	{object}	comResp.Response	"获取成功"
//	@Router		/aiImageGen/aiVideo/getSupportedVideoModels [get]
func (a *AiVideoApi) GetSupportedVideoModels(c *gin.Context) {
	models := service.ServiceGroupApp.AiModelService.GetSupportedVideoModels()
	comResp.OkWithDetailed(models, "获取成功", c)
}
