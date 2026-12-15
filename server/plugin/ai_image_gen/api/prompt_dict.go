package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type PromptDictApi struct{}

// CreatePromptDictWord 创建词典词条
// @Tags		提示词词典
// @Summary	创建词典词条
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		data	body		request.CreatePromptDictWordRequest	true	"词条信息"
// @Success	200		{object}	response.Response{data=model.PromptDictWord}	"创建成功"
// @Router		/aiImageGen/promptDict/create [post]
func (a *PromptDictApi) CreatePromptDictWord(c *gin.Context) {
	var req request.CreatePromptDictWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userId := utils.GetUserID(c)
	word, err := service.ServiceGroupApp.PromptDictWordService.Create(&req, &userId)
	if err != nil {
		global.GVA_LOG.Error("创建词典词条失败", zap.Error(err))
		response.FailWithMessage("创建失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(word, "创建成功", c)
}

// UpdatePromptDictWord 更新词典词条
// @Tags		提示词词典
// @Summary	更新词典词条
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		data	body		request.UpdatePromptDictWordRequest	true	"词条信息"
// @Success	200		{object}	response.Response{msg=string}	"更新成功"
// @Router		/aiImageGen/promptDict/update [put]
func (a *PromptDictApi) UpdatePromptDictWord(c *gin.Context) {
	var req request.UpdatePromptDictWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.ServiceGroupApp.PromptDictWordService.Update(&req); err != nil {
		global.GVA_LOG.Error("更新词典词条失败", zap.Error(err))
		response.FailWithMessage("更新失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// DeletePromptDictWord 删除词典词条
// @Tags		提示词词典
// @Summary	删除词典词条
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		id	query		int		true	"词条ID"
// @Success	200	{object}	response.Response{msg=string}	"删除成功"
// @Router		/aiImageGen/promptDict/delete [delete]
func (a *PromptDictApi) DeletePromptDictWord(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID", c)
		return
	}
	if err := service.ServiceGroupApp.PromptDictWordService.Delete(uint(id)); err != nil {
		global.GVA_LOG.Error("删除词典词条失败", zap.Error(err))
		response.FailWithMessage("删除失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// GetPromptDictWord 获取单个词典词条
// @Tags		提示词词典
// @Summary	获取单个词典词条
// @Security	ApiKeyAuth
// @Produce	application/json
// @Param		id	query		int		true	"词条ID"
// @Success	200	{object}	response.Response{data=model.PromptDictWord}	"获取成功"
// @Router		/aiImageGen/promptDict/get [get]
func (a *PromptDictApi) GetPromptDictWord(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil {
		response.FailWithMessage("无效的ID", c)
		return
	}
	word, err := service.ServiceGroupApp.PromptDictWordService.GetByID(uint(id))
	if err != nil {
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(word, "获取成功", c)
}

// GetPromptDictWordList 获取词典词条列表（分页）
// @Tags		提示词词典
// @Summary	获取词典词条列表
// @Security	ApiKeyAuth
// @Produce	application/json
// @Param		keyword		query		string	false	"关键词"
// @Param		subType		query		string	false	"类型"
// @Param		dir			query		string	false	"分类"
// @Param		page		query		int		false	"页码"
// @Param		pageSize	query		int		false	"每页数量"
// @Success	200			{object}	response.Response{data=response.PageResult}	"获取成功"
// @Router		/aiImageGen/promptDict/list [get]
func (a *PromptDictApi) GetPromptDictWordList(c *gin.Context) {
	var req request.PromptDictWordSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := service.ServiceGroupApp.PromptDictWordService.GetList(&req)
	if err != nil {
		global.GVA_LOG.Error("获取词典词条列表失败", zap.Error(err))
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     result.List,
		Total:    result.Total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetAllPromptDictWords 获取全部启用词条（供编辑器查词）
// @Tags		提示词词典
// @Summary	获取全部词典词条
// @Security	ApiKeyAuth
// @Produce	application/json
// @Success	200	{object}	response.Response{data=[]model.PromptDictWord}	"获取成功"
// @Router		/aiImageGen/promptDict/all [get]
func (a *PromptDictApi) GetAllPromptDictWords(c *gin.Context) {
	list, err := service.ServiceGroupApp.PromptDictWordService.GetAll()
	if err != nil {
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(list, "获取成功", c)
}

// GetPromptDictTree 获取词典分类树
// @Tags		提示词词典
// @Summary	获取词典分类树
// @Security	ApiKeyAuth
// @Produce	application/json
// @Success	200	{object}	response.Response{data=[]response.PromptDictTreeNode}	"获取成功"
// @Router		/aiImageGen/promptDict/tree [get]
func (a *PromptDictApi) GetPromptDictTree(c *gin.Context) {
	tree, err := service.ServiceGroupApp.PromptDictWordService.GetTree()
	if err != nil {
		response.FailWithMessage("获取失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(tree, "获取成功", c)
}

// BatchImportPromptDict 批量导入词典
// @Tags		提示词词典
// @Summary	批量导入词典
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		data	body		request.BatchImportPromptDictRequest	true	"导入数据"
// @Success	200		{object}	response.Response{data=response.BatchImportPromptDictResponse}	"导入成功"
// @Router		/aiImageGen/promptDict/batchImport [post]
func (a *PromptDictApi) BatchImportPromptDict(c *gin.Context) {
	var req request.BatchImportPromptDictRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userId := utils.GetUserID(c)
	result, err := service.ServiceGroupApp.PromptDictWordService.BatchImport(&req, &userId)
	if err != nil {
		global.GVA_LOG.Error("批量导入词典失败", zap.Error(err))
		response.FailWithMessage("导入失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(result, "导入成功", c)
}

// TranslatePrompt 翻译提示词（最佳努力）
// @Tags		提示词词典
// @Summary	翻译提示词
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		data	body		request.TranslatePromptRequest	true	"翻译请求"
// @Success	200		{object}	response.Response{data=response.TranslatePromptResponse}	"翻译成功"
// @Router		/aiImageGen/promptDict/translate [post]
func (a *PromptDictApi) TranslatePrompt(c *gin.Context) {
	var req request.TranslatePromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := service.ServiceGroupApp.PromptTranslateService.Translate(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(result, "翻译成功", c)
}

// ExpandPrompts 母提示词批量繁殖
// @Tags		提示词词典
// @Summary	把母提示词扩写成 N 条变体提示词
// @Security	ApiKeyAuth
// @accept		application/json
// @Produce	application/json
// @Param		data	body		object	true	"母提示词/数量/指令"
// @Success	200		{object}	response.Response{data=object}	"扩写成功"
// @Router		/aiImageGen/promptDict/expandPrompts [post]
func (a *PromptDictApi) ExpandPrompts(c *gin.Context) {
	var req struct {
		MasterPrompt string `json:"masterPrompt"`
		Instruction  string `json:"instruction"`
		Count        int    `json:"count"`
		ForVideo     bool   `json:"forVideo"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	prompts, err := service.ServiceGroupApp.PromptTranslateService.ExpandPrompts(req.MasterPrompt, req.Instruction, req.Count, req.ForVideo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"prompts": prompts}, c)
}
