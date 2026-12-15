package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

// validateProxyTarget 校验代理取图目标，防 SSRF：只允许 http/https 且非内网地址。
func validateProxyTarget(rawURL string) error {
	return service.ValidateImageURL(rawURL)
}

type AiImageApi struct{}

// CreateAiImage 创建AI图片生成任务
//
//	@Tags		AI图片生成
//	@Summary	创建AI图片生成任务
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.CreateAiImageRequest	true	"任务信息"
//	@Success	200		{object}	response.Response{msg=string}	"创建成功"
//	@Router		/aiImageGen/aiImage/createAiImage [post]
func (a *AiImageApi) CreateAiImage(c *gin.Context) {
	var req request.CreateAiImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 获取当前用户ID
	userId := utils.GetUserID(c)

	aiImage, err := service.ServiceGroupApp.AiImageService.CreateAiImage(&req, userId, utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("创建任务失败", zap.Error(err))
		response.FailWithMessage("创建任务失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(aiImage, "创建成功", c)
}

// GetAiImageList 获取AI图片生成任务列表
//
//	@Tags		AI图片生成
//	@Summary	获取AI图片生成任务列表
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		keyword		query		string										false	"关键词"
//	@Param		model		query		string										false	"模型名称"
//	@Param		action		query		string										false	"操作类型"
//	@Param		status		query		string										false	"状态"
//	@Param		page		query		int											false	"页码"
//	@Param		pageSize	query		int											false	"每页数量"
//	@Success	200			{object}	response.Response{data=response.PageResult}	"获取成功"
//	@Router		/aiImageGen/aiImage/getAiImageList [get]
func (a *AiImageApi) GetAiImageList(c *gin.Context) {
	var req request.AiImageSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	userId := utils.GetUserID(c)
	list, total, err := service.ServiceGroupApp.AiImageService.GetAiImageList(&req, userId)
	if err != nil {
		global.GVA_LOG.Error("获取任务列表失败", zap.Error(err))
		response.FailWithMessage("获取任务列表失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetAiImage 获取单个AI图片生成任务
//
//	@Tags		AI图片生成
//	@Summary	获取单个AI图片生成任务
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		id	query		int													true	"任务ID"
//	@Success	200	{object}	response.Response{data=response.AiImageResponse}	"获取成功"
//	@Router		/aiImageGen/aiImage/getAiImage [get]
func (a *AiImageApi) GetAiImage(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.FailWithMessage("无效的任务ID", c)
		return
	}

	userId := utils.GetUserID(c)
	aiImage, err := service.ServiceGroupApp.AiImageService.GetAiImage(uint(id), userId)
	if err != nil {
		global.GVA_LOG.Error("获取任务失败", zap.Error(err))
		response.FailWithMessage("获取任务失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(aiImage, "获取成功", c)
}

// DeleteAiImage 删除AI图片生成任务
//
//	@Tags		AI图片生成
//	@Summary	删除AI图片生成任务
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		id	query		int								true	"任务ID"
//	@Success	200	{object}	response.Response{msg=string}	"删除成功"
//	@Router		/aiImageGen/aiImage/deleteAiImage [delete]
func (a *AiImageApi) DeleteAiImage(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.FailWithMessage("无效的任务ID", c)
		return
	}

	userId := utils.GetUserID(c)
	if err := service.ServiceGroupApp.AiImageService.DeleteAiImage(uint(id), userId); err != nil {
		global.GVA_LOG.Error("删除任务失败", zap.Error(err))
		response.FailWithMessage("删除任务失败: "+err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// DeleteFailedAiImages 清除当前用户所有失败的图片任务
//
//	@Tags		AI图片生成
//	@Summary	清除失败的图片任务
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Success	200	{object}	response.Response	"清除成功"
//	@Router		/aiImageGen/aiImage/deleteFailedAiImages [delete]
func (a *AiImageApi) DeleteFailedAiImages(c *gin.Context) {
	userId := utils.GetUserID(c)
	count, err := service.ServiceGroupApp.AiImageService.DeleteFailedAiImages(userId)
	if err != nil {
		global.GVA_LOG.Error("清除失败记录失败", zap.Error(err))
		response.FailWithMessage("清除失败记录失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"deleted": count}, "清除成功", c)
}

// BatchDeleteAiImages 按 id 批量删除图片任务（清理失效/挂图记录）
//
//	@Tags		AI图片生成
//	@Summary	批量删除图片任务
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		object	true	"任务ID列表"
//	@Success	200		{object}	response.Response	"删除成功"
//	@Router		/aiImageGen/aiImage/batchDeleteAiImages [post]
func (a *AiImageApi) BatchDeleteAiImages(c *gin.Context) {
	var body struct {
		Ids []uint `json:"ids" binding:"required,max=100"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	userId := utils.GetUserID(c)
	count, err := service.ServiceGroupApp.AiImageService.BatchDeleteAiImages(body.Ids, userId)
	if err != nil {
		global.GVA_LOG.Error("批量删除图片任务失败", zap.Error(err))
		response.FailWithMessage("批量删除失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"deleted": count}, "删除成功", c)
}

// GetSupportedModels 获取支持的模型列表
//
//	@Tags		AI图片生成
//	@Summary	获取支持的模型列表
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=[]response.SupportedModel}	"获取成功"
//	@Router		/aiImageGen/aiImage/getSupportedModels [get]
func (a *AiImageApi) GetSupportedModels(c *gin.Context) {
	models := service.ServiceGroupApp.AiModelService.GetSupportedModels()
	response.OkWithDetailed(models, "获取成功", c)
}

// ProxyImage 代理获取图片（解决CORS问题）
//
//	@Tags		AI图片生成
//	@Summary	代理获取图片
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	image/png,image/jpeg,image/webp
//	@Param		url	query	string	true	"图片URL"
//	@Success	200	{file}	file	"图片数据"
//	@Router		/aiImageGen/aiImage/proxyImage [get]
func (a *AiImageApi) ProxyImage(c *gin.Context) {
	imageUrl := c.Query("url")
	if imageUrl == "" {
		response.FailWithMessage("图片URL不能为空", c)
		return
	}
	// 防 SSRF：只允许 http/https 公网地址
	if err := validateProxyTarget(imageUrl); err != nil {
		response.FailWithMessage("不允许的图片地址: "+err.Error(), c)
		return
	}

	// 创建HTTP客户端（不跟随到内网的重定向）
	client := external_api.NewSafeRemoteHTTPClient(30 * time.Second)

	// 请求图片
	req, err := http.NewRequest("GET", imageUrl, nil)
	if err != nil {
		global.GVA_LOG.Error("创建请求失败", zap.Error(err))
		response.FailWithMessage("创建请求失败", c)
		return
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		global.GVA_LOG.Error("请求图片失败", zap.Error(err))
		response.FailWithMessage("请求图片失败", c)
		return
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		global.GVA_LOG.Error("图片请求失败", zap.Int("status", resp.StatusCode))
		response.FailWithMessage("图片请求失败", c)
		return
	}

	// 只允许图片类型，避免被当作通用代理
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !strings.HasPrefix(contentType, "image/") {
		response.FailWithMessage("目标不是图片资源", c)
		return
	}

	// 读取图片数据（限制 ≤ 30MB）
	imageData, err := external_api.ReadAllLimited(resp.Body, external_api.MaxRemoteImageBytes)
	if err != nil {
		global.GVA_LOG.Error("读取图片数据失败", zap.Error(err))
		response.FailWithMessage("读取图片数据失败", c)
		return
	}
	if contentType == "" {
		contentType = "image/png"
	}
	c.Header("Content-Type", contentType)
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Cache-Control", "public, max-age=86400")

	// 返回图片数据
	c.Data(http.StatusOK, contentType, imageData)
}

// BatchCreateAiImage 批量创建AI图片生成任务
//
//	@Tags		AI图片生成
//	@Summary	批量创建AI图片生成任务
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.BatchCreateAiImageRequest	true	"批量任务信息"
//	@Success	200		{object}	response.Response{msg=string}		"创建成功"
//	@Router		/aiImageGen/aiImage/batchCreateAiImage [post]
func (a *AiImageApi) BatchCreateAiImage(c *gin.Context) {
	var req request.BatchCreateAiImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	userId := utils.GetUserID(c)
	results, err := service.ServiceGroupApp.AiImageService.BatchCreateAiImage(&req, userId, utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("批量创建任务失败", zap.Error(err))
		response.FailWithMessage("批量创建任务失败: "+err.Error(), c)
		return
	}

	response.OkWithDetailed(results, "创建成功", c)
}
