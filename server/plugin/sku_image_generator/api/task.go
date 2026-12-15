package api

import (
	"fmt"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type SKUAPI struct{}

func fail(c *gin.Context, err error) {
	global.GVA_LOG.Warn("SKU 请求失败", zap.Error(err), zap.Uint("userId", utils.GetUserID(c)), zap.Uint("orgId", utils.GetOrgId(c)), zap.String("path", c.FullPath()))
	response.FailWithMessage(err.Error(), c)
}

// GetConfig 获取 SKU 插件配置
// @Tags SKU图生成
// @Summary 获取模型与队列就绪状态
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response "配置"
// @Router /skuImageGenerator/getConfig [get]
func (a *SKUAPI) GetConfig(c *gin.Context) {
	response.OkWithData(taskService.GetConfig(c.Request.Context()), c)
}

// CreateTask 创建单张 SKU 图任务
// @Tags SKU图生成
// @Summary 创建包含全部产品参考图的独立单张生成任务
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateTaskRequest true "SKU信息与组成"
// @Success 200 {object} response.Response "任务"
// @Router /skuImageGenerator/createTask [post]
func (a *SKUAPI) CreateTask(c *gin.Context) {
	var r req.CreateTaskRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		fail(c, err)
		return
	}
	task, err := taskService.CreateTask(c.Request.Context(), r, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(task, c)
}

// GetTaskDetail 获取 SKU 任务详情
// @Tags SKU图生成
// @Summary 读取当前组织当前用户的 SKU 任务和核对结果
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "任务ID"
// @Success 200 {object} response.Response "任务"
// @Router /skuImageGenerator/getTaskDetail [get]
func (a *SKUAPI) GetTaskDetail(c *gin.Context) {
	var r req.IDRequest
	if err := c.ShouldBindQuery(&r); err != nil {
		fail(c, err)
		return
	}
	task, err := taskService.GetTaskDetail(c.Request.Context(), r.ID, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(task, c)
}

// GetTaskList 获取 SKU 生成记录
// @Tags SKU图生成
// @Summary 分页读取当前组织当前用户的生成历史
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.TaskSearch true "分页"
// @Success 200 {object} response.Response "分页历史"
// @Router /skuImageGenerator/getTaskList [get]
func (a *SKUAPI) GetTaskList(c *gin.Context) {
	var r req.TaskSearch
	if err := c.ShouldBindQuery(&r); err != nil {
		fail(c, err)
		return
	}
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 12
	}
	if r.PageSize > 50 {
		r.PageSize = 50
	}
	list, total, err := taskService.GetTaskList(c.Request.Context(), r, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(response.PageResult{List: list, Total: total, Page: r.Page, PageSize: r.PageSize}, c)
}

// UploadProducts 上传 SKU 产品图
// @Tags SKU图生成
// @Summary 上传并授予本人素材访问权限
// @Security ApiKeyAuth
// @Accept multipart/form-data
// @Produce application/json
// @Param files formData file true "产品图片"
// @Success 200 {object} response.Response "素材列表"
// @Router /skuImageGenerator/uploadProducts [post]
func (a *SKUAPI) UploadProducts(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 161<<20)
	if err := c.Request.ParseMultipartForm(24 << 20); err != nil {
		fail(c, fmt.Errorf("上传图片过大或格式错误: %w", err))
		return
	}
	form := c.Request.MultipartForm
	if form == nil {
		fail(c, fmt.Errorf("未收到图片"))
		return
	}
	defer func() {
		if err := form.RemoveAll(); err != nil {
			global.GVA_LOG.Warn("清理 SKU 上传文件失败", zap.Error(err))
		}
	}()
	assets, err := taskService.UploadProducts(c.Request.Context(), form.File["files"], utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(assets, c)
}

// GetAsset 读取 SKU 图片
// @Tags SKU图生成
// @Summary 读取当前组织当前用户上传或生成的 SKU 图片
// @Security ApiKeyAuth
// @Produce image/png
// @Param id query uint true "素材ID"
// @Param download query bool false "是否下载"
// @Success 200 {file} binary "图片"
// @Router /skuImageGenerator/getAsset [get]
func (a *SKUAPI) GetAsset(c *gin.Context) {
	var r req.AssetRequest
	if err := c.ShouldBindQuery(&r); err != nil {
		fail(c, err)
		return
	}
	d, err := taskService.GetAsset(c.Request.Context(), r.ID, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	disposition := "inline"
	if r.Download {
		disposition = "attachment"
	}
	c.Header("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": d.Filename}))
	c.Data(http.StatusOK, d.MIMEType, d.Content)
}
