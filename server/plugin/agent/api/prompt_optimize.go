package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type promptOptimizerApi struct{}

// OptimizePrompt 优化提示词
// @Tags Agent
// @Summary 优化提示词
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.OptimizePromptRequest true "优化请求"
// @Success 200 {object} response.Response{data=response.OptimizePromptResponse} "优化成功"
// @Router /agent/promptOptimize/optimize [post]
func (a *promptOptimizerApi) OptimizePrompt(c *gin.Context) {
	var req request.OptimizePromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := service.PromptOptimizer.Optimize(c.Request.Context(), &req)
	if err != nil {
		global.GVA_LOG.Error("优化提示词失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

// IteratePrompt 迭代优化提示词
// @Tags Agent
// @Summary 迭代优化提示词
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IteratePromptRequest true "迭代请求"
// @Success 200 {object} response.Response{data=response.OptimizePromptResponse} "迭代成功"
// @Router /agent/promptOptimize/iterate [post]
func (a *promptOptimizerApi) IteratePrompt(c *gin.Context) {
	var req request.IteratePromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := service.PromptOptimizer.Iterate(c.Request.Context(), &req)
	if err != nil {
		global.GVA_LOG.Error("迭代提示词失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

// streamOptimize 通用流式处理：SSE 推送 delta / done / error
func streamPromptResult(c *gin.Context, run func(onDelta func(string)) (string, error)) {
	srw, ok := agent_builder.NewSSEResponseWriter(c.Writer)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	full, err := run(func(delta string) {
		srw.SendEventHelper(ctx, "", "delta", map[string]interface{}{"delta": delta})
	})
	if err != nil {
		srw.SendEventHelper(ctx, "", "error", map[string]interface{}{"error": err.Error()})
		return
	}
	srw.SendEventHelper(ctx, "", "done", map[string]interface{}{"optimizedPrompt": full})
}

// OptimizePromptStream 流式优化提示词 (SSE)
// @Tags Agent
// @Summary 流式优化提示词
// @Security ApiKeyAuth
// @Produce text/event-stream
// @Router /agent/promptOptimize/optimizeStream [post]
func (a *promptOptimizerApi) OptimizePromptStream(c *gin.Context) {
	var req request.OptimizePromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	streamPromptResult(c, func(onDelta func(string)) (string, error) {
		return service.PromptOptimizer.OptimizeStream(c.Request.Context(), &req, onDelta)
	})
}

// IteratePromptStream 流式迭代提示词 (SSE)
// @Tags Agent
// @Summary 流式迭代提示词
// @Security ApiKeyAuth
// @Produce text/event-stream
// @Router /agent/promptOptimize/iterateStream [post]
func (a *promptOptimizerApi) IteratePromptStream(c *gin.Context) {
	var req request.IteratePromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	streamPromptResult(c, func(onDelta func(string)) (string, error) {
		return service.PromptOptimizer.IterateStream(c.Request.Context(), &req, onDelta)
	})
}

// CompareTest 对比测试
// @Tags Agent
// @Summary 提示词对比测试
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CompareTestRequest true "对比测试请求"
// @Success 200 {object} response.Response{data=response.CompareTestResponse} "测试成功"
// @Router /agent/promptOptimize/compareTest [post]
func (a *promptOptimizerApi) CompareTest(c *gin.Context) {
	var req request.CompareTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := service.PromptOptimizer.CompareTest(c.Request.Context(), &req)
	if err != nil {
		global.GVA_LOG.Error("对比测试失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

// CompareTestStream 对比测试（流式，双栏并行）
// @Tags Agent
// @Summary 提示词对比测试(流式)
// @Security ApiKeyAuth
// @Produce text/event-stream
// @Router /agent/promptOptimize/compareTestStream [post]
func (a *promptOptimizerApi) CompareTestStream(c *gin.Context) {
	var req request.CompareTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	srw, ok := agent_builder.NewSSEResponseWriter(c.Writer)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := service.PromptOptimizer.CompareTestStream(ctx, &req,
		func(side, delta string) {
			srw.SendEventHelper(ctx, "", "delta", map[string]interface{}{"side": side, "delta": delta})
		},
		func(side, full string) {
			srw.SendEventHelper(ctx, "", "sideDone", map[string]interface{}{"side": side, "output": full})
		},
	)
	if err != nil {
		srw.SendEventHelper(ctx, "", "error", map[string]interface{}{"error": err.Error()})
		return
	}
	srw.SendEventHelper(ctx, "", "done", map[string]interface{}{})
}

// GetOptimizeTemplateList 获取优化模板列表
// @Tags Agent
// @Summary 获取优化模板列表
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=response.OptimizeTemplateListResponse} "获取成功"
// @Router /agent/promptOptimize/templateList [get]
func (a *promptOptimizerApi) GetOptimizeTemplateList(c *gin.Context) {
	var req request.OptimizeTemplateSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := service.PromptOptimizer.GetTemplateList(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

// GetEnabledOptimizeTemplates 获取全部启用模板（供下拉）
// @Tags Agent
// @Summary 获取全部启用优化模板
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=[]model.PromptOptimizeTemplate} "获取成功"
// @Router /agent/promptOptimize/enabledTemplates [get]
func (a *promptOptimizerApi) GetEnabledOptimizeTemplates(c *gin.Context) {
	list, err := service.PromptOptimizer.GetEnabledTemplates()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// CreateOptimizeTemplate 创建优化模板
// @Tags Agent
// @Summary 创建优化模板
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateOptimizeTemplateRequest true "模板"
// @Success 200 {object} response.Response{data=model.PromptOptimizeTemplate} "创建成功"
// @Router /agent/promptOptimize/createTemplate [post]
func (a *promptOptimizerApi) CreateOptimizeTemplate(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req request.CreateOptimizeTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID := utils.GetUserID(c)
	tpl, err := service.PromptOptimizer.CreateTemplate(&req, &userID)
	if err != nil {
		response.FailWithMessage("创建失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(tpl, "创建成功", c)
}

// UpdateOptimizeTemplate 更新优化模板
// @Tags Agent
// @Summary 更新优化模板
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateOptimizeTemplateRequest true "模板"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /agent/promptOptimize/updateTemplate [put]
func (a *promptOptimizerApi) UpdateOptimizeTemplate(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	var req request.UpdateOptimizeTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.PromptOptimizer.UpdateTemplate(&req); err != nil {
		response.FailWithMessage("更新失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// DeleteOptimizeTemplate 删除优化模板
// @Tags Agent
// @Summary 删除优化模板
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "模板ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/promptOptimize/deleteTemplate [delete]
func (a *promptOptimizerApi) DeleteOptimizeTemplate(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID", c)
		return
	}
	if err := service.PromptOptimizer.DeleteTemplate(uint(id)); err != nil {
		response.FailWithMessage("删除失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// CreateOptimizeFavorite 收藏优化结果
// @Tags Agent
// @Summary 收藏优化结果
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateOptimizeFavoriteRequest true "收藏"
// @Success 200 {object} response.Response{data=model.PromptOptimizeFavorite} "收藏成功"
// @Router /agent/promptOptimize/createFavorite [post]
func (a *promptOptimizerApi) CreateOptimizeFavorite(c *gin.Context) {
	var req request.CreateOptimizeFavoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID := utils.GetUserID(c)
	fav, err := service.PromptOptimizer.CreateFavorite(&req, &userID, utils.GetTenantId(c), utils.GetOrgId(c))
	if err != nil {
		response.FailWithMessage("收藏失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(fav, "收藏成功", c)
}

// GetOptimizeFavoriteList 获取我的收藏
// @Tags Agent
// @Summary 获取我的收藏
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=[]model.PromptOptimizeFavorite} "获取成功"
// @Router /agent/promptOptimize/favoriteList [get]
func (a *promptOptimizerApi) GetOptimizeFavoriteList(c *gin.Context) {
	userID := utils.GetUserID(c)
	list, err := service.PromptOptimizer.ListFavorites(userID, utils.GetTenantId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// DeleteOptimizeFavorite 删除收藏
// @Tags Agent
// @Summary 删除收藏
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "收藏ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/promptOptimize/deleteFavorite [delete]
func (a *promptOptimizerApi) DeleteOptimizeFavorite(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID", c)
		return
	}
	userID := utils.GetUserID(c)
	if err := service.PromptOptimizer.DeleteFavorite(uint(id), userID, utils.GetTenantId(c)); err != nil {
		response.FailWithMessage("删除失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}
