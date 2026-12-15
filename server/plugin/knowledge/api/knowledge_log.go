package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service"
	"go.uber.org/zap"
)

type KnowledgeLogApi struct{}

var knowledgeLogService = service.ServiceGroupApp.KnowledgeLogService

// GetKnowledgeActivitySummary 获取知识库活动概览
// @Tags KB-KnowledgeBase
// @Summary 获取知识库活动概览
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.KnowledgeActivitySummaryRequest false "活动概览查询参数"
// @Success 200 {object} commonResponse.Response{data=response.KnowledgeActivitySummary,msg=string} "获取成功"
// @Router /knowledge/log/getKnowledgeActivitySummary [get]
func (a *KnowledgeLogApi) GetKnowledgeActivitySummary(c *gin.Context) {
	var req request.KnowledgeActivitySummaryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage("参数错误", c)
		return
	}

	summary, err := knowledgeLogService.GetKnowledgeActivitySummary(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取知识库活动概览失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithData(summary, c)
}

// GetKnowledgeActivityList 获取知识库活动日志列表
// @Tags KB-KnowledgeBase
// @Summary 获取知识库活动日志列表
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.KnowledgeActivityLogSearch false "活动日志查询参数"
// @Success 200 {object} commonResponse.Response{data=commonResponse.PageResult,msg=string} "获取成功"
// @Router /knowledge/log/getKnowledgeActivityList [get]
func (a *KnowledgeLogApi) GetKnowledgeActivityList(c *gin.Context) {
	var req request.KnowledgeActivityLogSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage("参数错误", c)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	list, total, err := knowledgeLogService.GetKnowledgeActivityList(c, req)
	if err != nil {
		global.GVA_LOG.Error("获取知识库活动日志失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithDetailed(commonResponse.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}
