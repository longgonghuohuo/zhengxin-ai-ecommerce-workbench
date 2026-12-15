package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

type MainImageCTRAPI struct{}

// GetConfig 获取插件配置
// @Tags 主图CTR诊断
// @Summary 获取平台、投放位置与积分配置
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=response.Config} "配置"
// @Router /mainImageCTR/getConfig [get]
func (a *MainImageCTRAPI) GetConfig(c *gin.Context) {
	commonResponse.OkWithData(taskService.GetConfig(c.Request.Context()), c)
}

// CreateTask 创建诊断任务
// @Tags 主图CTR诊断
// @Summary 创建异步主图点击潜力诊断任务
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateTaskRequest true "商品与素材信息"
// @Success 200 {object} response.Response{data=model.Task} "创建成功"
// @Router /mainImageCTR/createTask [post]
func (a *MainImageCTRAPI) CreateTask(c *gin.Context) {
	var req modelRequest.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, sourceOrgID, ok := mainImageTenant(c)
	if !ok {
		return
	}
	task, err := taskService.CreateTask(c.Request.Context(), req, utils.GetUserID(c), companyID, sourceOrgID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(task, "诊断任务已创建", c)
}

// GetTaskList 获取诊断历史
// @Tags 主图CTR诊断
// @Summary 分页获取当前组织诊断任务
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.TaskListSearch true "分页与状态"
// @Success 200 {object} response.Response{data=response.PageResult} "任务列表"
// @Router /mainImageCTR/getTaskList [get]
func (a *MainImageCTRAPI) GetTaskList(c *gin.Context) {
	var req modelRequest.TaskListSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, ok := mainImageTenant(c)
	if !ok {
		return
	}
	list, total, err := taskService.GetTaskList(c.Request.Context(), req, companyID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	page, pageSize := normalizePage(req.Page, req.PageSize)
	commonResponse.OkWithData(commonResponse.PageResult{List: list, Total: total, Page: page, PageSize: pageSize}, c)
}

// GetTaskDetail 获取诊断详情
// @Tags 主图CTR诊断
// @Summary 获取任务、图片评分和生图记录
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "任务ID"
// @Success 200 {object} response.Response{data=response.TaskDetail} "任务详情"
// @Router /mainImageCTR/getTaskDetail [get]
func (a *MainImageCTRAPI) GetTaskDetail(c *gin.Context) {
	id, ok := queryUint(c, "id")
	if !ok {
		return
	}
	companyID, _, ok := mainImageTenant(c)
	if !ok {
		return
	}
	detail, err := taskService.GetTaskDetail(c.Request.Context(), id, companyID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(detail, c)
}

// RetryTask 重试诊断任务
// @Tags 主图CTR诊断
// @Summary 重试失败诊断或仅补扣积分
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.TaskIDRequest true "任务ID"
// @Success 200 {object} response.Response{data=model.Task} "已重试"
// @Router /mainImageCTR/retryTask [post]
func (a *MainImageCTRAPI) RetryTask(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, ok := mainImageTenant(c)
	if !ok {
		return
	}
	task, err := taskService.RetryTask(c.Request.Context(), req.ID, companyID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(task, "重试任务已入队", c)
}

// DeleteTask 删除诊断任务
// @Tags 主图CTR诊断
// @Summary 删除终态诊断记录但保留素材
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.TaskIDRequest true "任务ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /mainImageCTR/deleteTask [delete]
func (a *MainImageCTRAPI) DeleteTask(c *gin.Context) {
	var req modelRequest.TaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, ok := mainImageTenant(c)
	if !ok {
		return
	}
	if err := taskService.DeleteTask(c.Request.Context(), req.ID, companyID); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("删除成功", c)
}

// CreateGeneration 创建优化生图任务
// @Tags 主图CTR诊断
// @Summary 使用诊断原图和可编辑提示词创建生图任务
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateGenerationRequest true "诊断图片与提示词"
// @Success 200 {object} response.Response{data=model.Generation} "创建成功"
// @Router /mainImageCTR/createGeneration [post]
func (a *MainImageCTRAPI) CreateGeneration(c *gin.Context) {
	var req modelRequest.CreateGenerationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, ok := mainImageTenant(c)
	if !ok {
		return
	}
	generation, err := generationService.CreateGeneration(c.Request.Context(), req, utils.GetUserID(c), companyID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(generation, "生图任务已创建", c)
}

// RetryGeneration 重试优化生图任务
// @Tags 主图CTR诊断
// @Summary 重试失败生图或仅补扣积分
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.GenerationIDRequest true "生图任务ID"
// @Success 200 {object} response.Response{data=model.Generation} "已重试"
// @Router /mainImageCTR/retryGeneration [post]
func (a *MainImageCTRAPI) RetryGeneration(c *gin.Context) {
	var req modelRequest.GenerationIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, ok := mainImageTenant(c)
	if !ok {
		return
	}
	generation, err := generationService.RetryGeneration(c.Request.Context(), req.ID, companyID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(generation, "生图重试任务已入队", c)
}

func queryUint(c *gin.Context, key string) (uint, bool) {
	value, err := strconv.ParseUint(c.Query(key), 10, 64)
	if err != nil || value == 0 {
		commonResponse.FailWithMessage(key+" 无效", c)
		return 0, false
	}
	return uint(value), true
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func mainImageTenant(c *gin.Context) (uint, uint, bool) {
	sourceOrgID := utils.GetOrgId(c)
	userID := utils.GetUserID(c)
	if sourceOrgID == 0 || userID == 0 {
		commonResponse.FailWithMessage("用户或组织身份无效", c)
		return 0, 0, false
	}
	if utils.GetUserAuthorityId(c) != 888 && !orgService.Service.Organizational.IsNodeMember(sourceOrgID, userID) {
		commonResponse.FailWithMessage("当前用户不是登录组织成员", c)
		return 0, 0, false
	}
	companyID, err := orgService.Service.Organizational.ResolveCompanyID(sourceOrgID)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return 0, 0, false
	}
	return companyID, sourceOrgID, true
}
