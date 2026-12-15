package api

import (
	"fmt"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type LowAngleAPI struct{}

func fail(c *gin.Context, err error) {
	global.GVA_LOG.Warn("低角度广告图请求失败", zap.Error(err), zap.Uint("userId", utils.GetUserID(c)), zap.Uint("orgId", utils.GetOrgId(c)), zap.String("path", c.FullPath()))
	response.FailWithMessage(err.Error(), c)
}

// GetConfig 获取低角度时尚广告照片插件配置
// @Tags 低角度时尚广告照片
// @Summary 获取模型、队列就绪状态与品类选项
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=response.Config} "配置"
// @Router /lowAngleFashion/getConfig [get]
func (a *LowAngleAPI) GetConfig(c *gin.Context) {
	response.OkWithData(taskService.GetConfig(c.Request.Context()), c)
}

// CreateTask 创建低角度时尚广告照片任务
// @Tags 低角度时尚广告照片
// @Summary 用同一商品的 1–4 张参考图创建一张低角度广告图任务
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateTaskRequest true "参考图与要求"
// @Success 200 {object} response.Response{data=model.Task} "任务"
// @Router /lowAngleFashion/createTask [post]
func (a *LowAngleAPI) CreateTask(c *gin.Context) {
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

// GetTaskDetail 获取低角度广告图任务详情
// @Tags 低角度时尚广告照片
// @Summary 读取当前组织当前用户的任务、识别与核对结果
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "任务ID"
// @Success 200 {object} response.Response{data=model.Task} "任务"
// @Router /lowAngleFashion/getTaskDetail [get]
func (a *LowAngleAPI) GetTaskDetail(c *gin.Context) {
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

// GetTaskList 获取低角度广告图生成记录
// @Tags 低角度时尚广告照片
// @Summary 分页读取当前组织当前用户的生成历史
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.TaskSearch true "分页"
// @Success 200 {object} response.Response{data=response.PageResult} "分页历史"
// @Router /lowAngleFashion/getTaskList [get]
func (a *LowAngleAPI) GetTaskList(c *gin.Context) {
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

// UploadProducts 上传商品参考图
// @Tags 低角度时尚广告照片
// @Summary 上传并授予本人素材访问权限
// @Security ApiKeyAuth
// @Accept multipart/form-data
// @Produce application/json
// @Param files formData file true "商品图片"
// @Success 200 {object} response.Response{data=[]response.Asset} "素材列表"
// @Router /lowAngleFashion/uploadProducts [post]
func (a *LowAngleAPI) UploadProducts(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 81<<20)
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
			global.GVA_LOG.Warn("清理低角度广告图上传文件失败", zap.Error(err))
		}
	}()
	assets, err := taskService.UploadProducts(c.Request.Context(), form.File["files"], utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(assets, c)
}

// GetAsset 读取低角度广告图相关图片
// @Tags 低角度时尚广告照片
// @Summary 读取当前组织当前用户上传或生成的图片
// @Security ApiKeyAuth
// @Produce image/png
// @Param id query uint true "素材ID"
// @Param download query bool false "是否下载"
// @Success 200 {file} binary "图片"
// @Router /lowAngleFashion/getAsset [get]
func (a *LowAngleAPI) GetAsset(c *gin.Context) {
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

// PublishShowcase 把成功结果设为效果案例
// @Tags 低角度时尚广告照片
// @Summary 将本人一条成功任务的原图与成品登记为跨组织可见的效果案例（仅超管）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.PublishShowcaseRequest true "任务ID与标题"
// @Success 200 {object} response.Response{data=model.Task} "已回写案例ID的任务"
// @Router /lowAngleFashion/publishShowcase [post]
func (a *LowAngleAPI) PublishShowcase(c *gin.Context) {
	var r req.PublishShowcaseRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		fail(c, err)
		return
	}
	task, err := taskService.PublishShowcase(c.Request.Context(), r, utils.GetUserID(c), utils.GetOrgId(c), utils.GetUserAuthorityId(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithData(task, c)
}
