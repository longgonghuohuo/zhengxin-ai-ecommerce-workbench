package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service"
)

type QaApi struct{}

// CreateQaItem 创建QA问答
// @Tags KB-QA
// @Summary 创建QA问答
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateQaItemRequest true "创建QA问答"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /knowledge/qa/createQaItem [post]
func (a *QaApi) CreateQaItem(c *gin.Context) {
	var req request.CreateQaItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := service.ServiceGroupApp.QaService.CreateQaItem(c, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("创建成功", c)
}

// UpdateQaItem 更新QA问答
// @Tags KB-QA
// @Summary 更新QA问答
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateQaItemRequest true "更新QA问答"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /knowledge/qa/updateQaItem [put]
func (a *QaApi) UpdateQaItem(c *gin.Context) {
	var req request.UpdateQaItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := service.ServiceGroupApp.QaService.UpdateQaItem(c, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// DeleteQaItem 删除QA问答
// @Tags KB-QA
// @Summary 删除QA问答
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "QA问答ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /knowledge/qa/deleteQaItem [delete]
func (a *QaApi) DeleteQaItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil {
		response.FailWithMessage("QA问答ID格式错误", c)
		return
	}

	if err := service.ServiceGroupApp.QaService.DeleteQaItem(c, uint(id)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// GetQaItem 获取QA问答详情
// @Tags KB-QA
// @Summary 获取QA问答详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "QA问答ID"
// @Success 200 {object} response.Response{data=model.QaItem} "获取成功"
// @Router /knowledge/qa/getQaItem [get]
func (a *QaApi) GetQaItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil {
		response.FailWithMessage("QA问答ID格式错误", c)
		return
	}

	qaItem, err := service.ServiceGroupApp.QaService.GetQaItem(c, uint(id))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(qaItem, c)
}

// GetQaItemList 获取QA问答列表
// @Tags KB-QA
// @Summary 获取QA问答列表
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.GetQaItemListRequest true "查询参数"
// @Success 200 {object} response.Response{data=response.PageResult} "获取成功"
// @Router /knowledge/qa/getQaItemList [get]
func (a *QaApi) GetQaItemList(c *gin.Context) {
	var req request.GetQaItemListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := service.ServiceGroupApp.QaService.GetQaItemList(c, req)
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

// ImportQaCsv 导入QA CSV
// @Tags KB-QA
// @Summary 导入QA CSV
// @Security ApiKeyAuth
// @Accept multipart/form-data
// @Produce application/json
// @Param knowledgeBaseID formData int true "知识库ID"
// @Param file formData file true "CSV文件"
// @Success 200 {object} response.Response{data=request.ImportQaCsvResult} "导入成功"
// @Router /knowledge/qa/importQaCsv [post]
func (a *QaApi) ImportQaCsv(c *gin.Context) {
	knowledgeBaseID, err := strconv.ParseUint(c.PostForm("knowledgeBaseID"), 10, 64)
	if err != nil {
		response.FailWithMessage("知识库ID格式错误", c)
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.FailWithMessage("请上传CSV文件", c)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		response.FailWithMessage("打开CSV文件失败", c)
		return
	}
	defer file.Close()

	result, err := service.ServiceGroupApp.QaService.ImportQaCsv(c, uint(knowledgeBaseID), file)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

// DownloadQaTemplate 下载QA导入模板
// @Tags KB-QA
// @Summary 下载QA导入模板
// @Security ApiKeyAuth
// @Produce text/csv
// @Success 200 {file} file "CSV模板文件"
// @Router /knowledge/qa/downloadQaTemplate [get]
func (a *QaApi) DownloadQaTemplate(c *gin.Context) {
	buf, err := service.ServiceGroupApp.QaService.GenerateQaTemplate()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=qa_knowledge_import_template.csv")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}

// ExportQaCsv 导出QA CSV
// @Tags KB-QA
// @Summary 导出QA CSV
// @Security ApiKeyAuth
// @Produce text/csv
// @Param knowledgeBaseID query int true "知识库ID"
// @Success 200 {file} file "QA CSV文件"
// @Router /knowledge/qa/exportQaCsv [get]
func (a *QaApi) ExportQaCsv(c *gin.Context) {
	var req request.ExportQaCsvRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	buf, fileName, err := service.ServiceGroupApp.QaService.ExportQaCsv(c, req.KnowledgeBaseID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}
