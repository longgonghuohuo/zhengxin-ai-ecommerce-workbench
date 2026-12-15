package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/request"
	avService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
	"net/http"
)

type ApparelVisualAPI struct{}

// GetApparelOperationList 获取服饰原子操作清单
// @Tags     服饰饰品
// @Summary  下发操作契约与生图可用状态，供前端渲染上传槽
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=response.OperationCatalog,msg=string} "操作契约"
// @Router   /apparelVisual/getApparelOperationList [get]
func (a *ApparelVisualAPI) GetApparelOperationList(c *gin.Context) {
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	catalog, err := taskService.ListOperations(c.Request.Context(), actor)
	if err != nil {
		failWithBusinessError(c, err)
		return
	}
	response.OkWithData(catalog, c)
}

// CreateApparelTask 创建服饰生图任务
// @Tags     服饰饰品
// @Summary  按原子操作与角色素材创建异步生图任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateApparelTaskRequest true "操作类型、角色素材与补充说明"
// @Success  200 {object} response.Response{data=model.Task,msg=string} "创建成功"
// @Router   /apparelVisual/createApparelTask [post]
func (a *ApparelVisualAPI) CreateApparelTask(c *gin.Context) {
	var req modelRequest.CreateApparelTaskRequest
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
		global.GVA_LOG.Error("创建服饰生图任务失败", zap.Error(err),
			zap.String("operation", req.Operation), zap.Uint("companyId", actor.CompanyID),
			zap.Uint("sourceOrgId", actor.SourceOrgID), zap.Uint("userId", actor.UserID))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithDetailed(task, "创建成功", c)
}

// GetApparelTaskList 获取服饰生图任务列表
// @Tags     服饰饰品
// @Summary  分页查询当前企业的服饰生图任务
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.ApparelTaskSearch true "分页与筛选条件"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "任务列表"
// @Router   /apparelVisual/getApparelTaskList [get]
func (a *ApparelVisualAPI) GetApparelTaskList(c *gin.Context) {
	var search modelRequest.ApparelTaskSearch
	if err := c.ShouldBindQuery(&search); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	list, total, err := taskService.GetTaskList(c.Request.Context(), search, actor)
	if err != nil {
		global.GVA_LOG.Error("查询服饰生图任务列表失败", zap.Error(err),
			zap.Uint("companyId", actor.CompanyID), zap.Uint("userId", actor.UserID))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: list, Total: total,
		Page: search.Page, PageSize: search.PageSize,
	}, "获取成功", c)
}

// FindApparelTask 获取服饰生图任务详情
// @Tags     服饰饰品
// @Summary  返回任务、输入素材与全部结果槽位
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.ApparelTaskIDRequest true "任务ID"
// @Success  200 {object} response.Response{data=response.TaskDetail,msg=string} "任务详情"
// @Router   /apparelVisual/findApparelTask [get]
func (a *ApparelVisualAPI) FindApparelTask(c *gin.Context) {
	var req modelRequest.ApparelTaskIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	detail, err := taskService.FindTask(c.Request.Context(), req.ID, actor)
	if err != nil {
		failWithBusinessError(c, err)
		return
	}
	response.OkWithData(detail, c)
}

// RetryApparelResult 重试单个服饰生图结果
// @Tags     服饰饰品
// @Summary  仅重跑失败或已取消的槽位，不重跑整个任务
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.RetryApparelResultRequest true "结果ID"
// @Success  200 {object} response.Response{msg=string} "已重新排队"
// @Router   /apparelVisual/retryApparelResult [post]
func (a *ApparelVisualAPI) RetryApparelResult(c *gin.Context) {
	var req modelRequest.RetryApparelResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := taskService.RetryResult(c.Request.Context(), req.ResultID, actor); err != nil {
		global.GVA_LOG.Error("重试服饰生图结果失败", zap.Error(err),
			zap.Uint("resultId", req.ResultID), zap.Uint("companyId", actor.CompanyID), zap.Uint("userId", actor.UserID))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithMessage("已重新排队", c)
}

// CancelApparelTask 取消服饰生图任务
// @Tags     服饰饰品
// @Summary  取消任务中尚未开始的槽位，执行中的槽位等其自然结束
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ApparelTaskIDRequest true "任务ID"
// @Success  200 {object} response.Response{msg=string} "已取消"
// @Router   /apparelVisual/cancelApparelTask [post]
func (a *ApparelVisualAPI) CancelApparelTask(c *gin.Context) {
	var req modelRequest.ApparelTaskIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		failWithBusinessError(c, err)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := taskService.CancelTask(c.Request.Context(), req.ID, actor); err != nil {
		global.GVA_LOG.Error("取消服饰生图任务失败", zap.Error(err),
			zap.Uint("taskId", req.ID), zap.Uint("companyId", actor.CompanyID), zap.Uint("userId", actor.UserID))
		failWithBusinessError(c, err)
		return
	}
	response.OkWithMessage("已取消", c)
}

func currentActor(c *gin.Context) (avService.Actor, bool) {
	actor, err := avService.ResolveActor(utils.GetUserID(c), utils.GetOrgId(c), utils.GetUserAuthorityId(c))
	if err != nil {
		failWithBusinessError(c, err)
		return avService.Actor{}, false
	}
	return actor, true
}

func failWithBusinessError(c *gin.Context, err error) {
	if avService.IsAccessDenied(err) {
		c.JSON(http.StatusForbidden, response.Response{Code: response.ERROR, Data: map[string]any{}, Msg: err.Error()})
		return
	}
	response.FailWithMessage(err.Error(), c)
}
