package api

import (
	"strconv"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type KnowledgeBaseApi struct{}

var knowledgeBaseService = service.ServiceGroupApp.KnowledgeBaseService

// CreateKnowledgeBase 创建知识库
// @Tags KB-KnowledgeBase
// @Summary 创建知识库
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateKnowledgeBase true "创建知识库"
// @Success 200 {object} commonResponse.Response{msg=string} "创建成功"
// @Router /knowledge/createKnowledgeBase [post]
func (api *KnowledgeBaseApi) CreateKnowledgeBase(c *gin.Context) {
	var req request.CreateKnowledgeBase
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage("参数错误", c)
		return
	}

	// 调用service层方法创建知识库
	if err := knowledgeBaseService.CreateKnowledgeBase(c, req); err != nil {
		global.GVA_LOG.Error("创建知识库失败", zap.Error(err))
		commonResponse.FailWithMessage("创建知识库失败: "+err.Error(), c)
		return
	}

	commonResponse.OkWithMessage("创建成功", c)
}

// UpdateKnowledgeBase 更新知识库
// @Tags KB-KnowledgeBase
// @Summary 更新知识库
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateKnowledgeBase true "更新知识库"
// @Success 200 {object} commonResponse.Response{msg=string} "更新成功"
// @Router /knowledge/updateKnowledgeBase [put]
func (api *KnowledgeBaseApi) UpdateKnowledgeBase(c *gin.Context) {
	var req request.UpdateKnowledgeBase
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage("参数错误", c)
		return
	}

	// 调用service层方法更新知识库
	if err := knowledgeBaseService.UpdateKnowledgeBase(c, req); err != nil {
		global.GVA_LOG.Error("更新知识库失败", zap.Error(err))
		commonResponse.FailWithMessage("更新知识库失败: "+err.Error(), c)
		return
	}

	commonResponse.OkWithMessage("更新成功", c)
}

// DeleteKnowledgeBase 删除知识库
// @Tags KB-KnowledgeBase
// @Summary 删除知识库
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param id query uint true "知识库ID"
// @Success 200 {object} commonResponse.Response{msg=string} "删除成功"
// @Router /knowledge/deleteKnowledgeBase [delete]
func (api *KnowledgeBaseApi) DeleteKnowledgeBase(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		commonResponse.FailWithMessage("知识库ID格式错误", c)
		return
	}

	// 调用service层方法删除知识库
	if err := knowledgeBaseService.DeleteKnowledgeBase(c, uint(id)); err != nil {
		global.GVA_LOG.Error("删除知识库失败", zap.Error(err))
		commonResponse.FailWithMessage("删除知识库失败: "+err.Error(), c)
		return
	}

	commonResponse.OkWithMessage("删除成功", c)
}

// GetKnowledgeBase 获取知识库详情
// @Tags KB-KnowledgeBase
// @Summary 获取知识库详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "知识库ID"
// @Success 200 {object} commonResponse.Response{data=model.KnowledgeBase} "获取成功"
// @Router /knowledge/getKnowledgeBase [get]
func (a *KnowledgeBaseApi) GetKnowledgeBase(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	knowledgeBase, err := knowledgeBaseService.GetKnowledgeBase(c, uint(id))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithData(knowledgeBase, c)
}

// GetKnowledgeBaseList 获取知识库列表
// @Tags KB-KnowledgeBase
// @Summary 获取知识库列表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query request.KnowledgeBaseSearch false "查询参数"
// @Success 200 {object} commonResponse.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /knowledge/getKnowledgeBaseList [get]
// @Router /admin/knowledge/getKnowledgeBaseList [get]
func (api *KnowledgeBaseApi) GetKnowledgeBaseList(c *gin.Context) {
	var searchInfo request.KnowledgeBaseSearch
	err := c.ShouldBindQuery(&searchInfo)
	if err != nil {
		global.GVA_LOG.Error("参数绑定失败", zap.Error(err))
		commonResponse.FailWithMessage("参数错误", c)
		return
	}

	// 调用service层方法获取知识库列表
	list, total, err := knowledgeBaseService.GetKnowledgeBaseList(c, searchInfo)
	if err != nil {
		global.GVA_LOG.Error("获取知识库列表失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithDetailed(commonResponse.PageResult{
		List:     list,
		Total:    total,
		Page:     searchInfo.Page,
		PageSize: searchInfo.PageSize,
	}, "获取成功", c)
}

// RetrieveKnowledgeBase 检索知识库
// @Tags KB-KnowledgeBase
// @Summary 检索知识库
// @Security ApiKeyAuth
// @Produce application/json
// @Param data body request.RetrieveRequest true "检索请求"
// @Success 200 {object} commonResponse.Response{data=map[string]interface{}} "获取成功"
// @Router /knowledge/retrieveKnowledgeBase [post]
func (a *KnowledgeBaseApi) RetrieveKnowledgeBase(c *gin.Context) {
	var req request.RetrieveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage("参数错误", c)
		return
	}

	stats, err := knowledgeBaseService.Retrieve(c, &req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}

	commonResponse.OkWithData(stats, c)
}
