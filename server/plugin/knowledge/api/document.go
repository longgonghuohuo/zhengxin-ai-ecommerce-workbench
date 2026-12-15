package api

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service"
	"go.uber.org/zap"
)

type DocumentApi struct{}

var DocumentApiApp = new(DocumentApi)

// UploadDocument 上传文档
// @Tags KB-KnowledgeBase
// @Summary 上传文档
// @Security ApiKeyAuth
// @Produce   application/json
// @Param data body request.UploadDocument true "上传文档信息"
// @Success 200 {object} response.Response{msg=string} "上传成功"
// @Router /knowledge/document/uploadDocument [post]
func (d *DocumentApi) UploadDocument(c *gin.Context) {
	var req request.UploadDocument
	if err := c.ShouldBindJSON(&req); err != nil {
		global.GVA_LOG.Error("请求参数解析失败", zap.Error(err))
		response.FailWithMessage("请求参数错误: "+err.Error(), c)
		return
	}

	err := service.ServiceGroupApp.DocumentService.UploadDocument(c, req)
	if err != nil {
		global.GVA_LOG.Error("上传文档失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("上传成功", c)
}

// GetDocumentList 获取文档列表
// @Tags KB-KnowledgeBase
// @Summary 获取文档列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.GetDocumentListRequest true "获取文档列表"
// @Success 200 {object} response.Response{data=[]model.Document,msg=string} "获取成功"
// @Router /knowledge/document/getDocumentList [get]
func (d *DocumentApi) GetDocumentList(c *gin.Context) {
	var req request.GetDocumentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := service.ServiceGroupApp.DocumentService.GetDocumentList(c, req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetDocumentDetail 获取文档详情
// @Tags KB-KnowledgeBase
// @Summary 获取文档详情
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id query int true "文档ID"
// @Success 200 {object} response.Response{data=model.Document,msg=string} "获取成功"
// @Router /knowledge/document/getDocumentDetail [get]
func (d *DocumentApi) GetDocumentDetail(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	document, err := service.ServiceGroupApp.DocumentService.GetDocumentDetail(c, uint(id))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(document, c)
}

// GetProcessStatus 获取文档处理状态
// @Tags KB-KnowledgeBase
// @Summary 获取文档处理状态
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id query int true "文档ID"
// @Success 200 {object} response.Response{data=map[string]interface{},msg=string} "获取成功"
// @Router /knowledge/document/getProcessStatus [get]
func (d *DocumentApi) GetProcessStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	document, err := service.ServiceGroupApp.DocumentService.GetDocumentProcessStatus(c, uint(id))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{
		"ID":               document.ID,
		"status":           document.ProcessStatus,
		"processingStatus": document.ProcessStatus,
		"errorMessage":     "",
		"lastUpdated":      document.UpdatedAt,
	}, c)
}

// ReprocessDocument 重新处理文档
// @Tags KB-KnowledgeBase
// @Summary 重新处理文档
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id query int true "文档ID"
// @Success 200 {object} response.Response{msg=string} "重新处理成功"
// @Router /knowledge/document/reprocessDocument [post]
func (d *DocumentApi) ReprocessDocument(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)

	err := service.ServiceGroupApp.DocumentService.ReprocessDocument(c, uint(id))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("重新处理成功", c)
}

// DeleteDocumentByIds 批量删除Document
// @Tags KB-KnowledgeBase
// @Summary 批量删除Document
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除Document"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /knowledge/document/deleteDocumentByIds [delete]
func (d *DocumentApi) DeleteDocumentByIds(c *gin.Context) {
	var req request.BatchDeleteDocumentsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err := service.ServiceGroupApp.DocumentService.BatchDeleteDocuments(c, req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// GetSplitterPresets 获取切割器预设配置
// @Tags KB-KnowledgeBase
// @Summary 获取切割器预设配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=[]request.SplitterPreset,msg=string} "获取成功"
// @Router /knowledge/document/getSplitterPresets [get]
func (d *DocumentApi) GetSplitterPresets(c *gin.Context) {
	var dbPresets []model.SplitterPreset

	// 从数据库获取启用的预设配置
	if err := global.GVA_DB.Where("is_active = ?", true).Order("is_system DESC, created_at ASC").Find(&dbPresets).Error; err != nil {
		global.GVA_LOG.Error("获取切割器预设失败", zap.Error(err))
		response.FailWithMessage("获取预设配置失败", c)
		return
	}

	// 转换为API响应格式
	presets := make([]request.SplitterPreset, len(dbPresets))
	for i, preset := range dbPresets {
		// 反序列化分隔符
		var separators []string
		if preset.Separators != "" {
			if err := json.Unmarshal([]byte(preset.Separators), &separators); err != nil {
				separators = []string{"\n\n", "\n", "。", "！", "？"}
			}
		}

		// 反序列化推荐文档类型
		var recommended []string
		if preset.Recommended != "" {
			if err := json.Unmarshal([]byte(preset.Recommended), &recommended); err != nil {
				recommended = []string{}
			}
		}

		presets[i] = request.SplitterPreset{
			Type:        preset.Type,
			Name:        preset.Name,
			Description: preset.Description,
			ChunkSize:   preset.ChunkSize,
			OverlapSize: preset.OverlapSize,
			Separators:  separators,
			Recommended: recommended,
		}
	}

	response.OkWithData(presets, c)
}
