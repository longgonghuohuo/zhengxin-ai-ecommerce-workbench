package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type StyleCloneAPI struct{}

// AnalyzeReference 联合拆解多张参考图
// @Tags     风格复制批量出图
// @Summary  逐图取证并跨图求同为风格维度表格
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body     request.AnalyzeReferenceRequest                              true "3-8 张参考图"
// @Success  200  {object} commonResponse.Response{data=response.AnalyzeReferenceResponse} "拆解成功"
// @Router   /styleClone/analyzeReference [post]
func (a *StyleCloneAPI) AnalyzeReference(c *gin.Context) {
	var req request.AnalyzeReferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	data, err := analyzeService.AnalyzeReference(
		c.Request.Context(), &req, utils.GetUserID(c), utils.GetOrgId(c),
	)
	if err != nil {
		global.GVA_LOG.Error("联合拆解参考图失败", zap.Int("imageCount", len(req.NormalizedImageURLs())), zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(data, "拆解成功", c)
}

// AnalyzeProduct 识别产品品类、使用关系与展示策略
// @Tags     风格复制批量出图
// @Summary  识别产品语义并生成可信展示策略
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body     request.AnalyzeProductRequest                              true "1-5 张产品事实图"
// @Success  200  {object} commonResponse.Response{data=response.AnalyzeProductResponse} "识别成功"
// @Router   /styleClone/analyzeProduct [post]
func (a *StyleCloneAPI) AnalyzeProduct(c *gin.Context) {
	var req request.AnalyzeProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	data, err := productService.AnalyzeProduct(
		c.Request.Context(), &req, utils.GetUserID(c), utils.GetOrgId(c),
	)
	if err != nil {
		global.GVA_LOG.Error("识别产品语义失败", zap.Int("imageCount", len(req.NormalizedImageURLs())), zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(data, "产品识别成功", c)
}

// CreateStyleTable 保存风格表格
// @Tags     风格复制批量出图
// @Summary  保存拆解结果到表格库
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body     request.CreateStyleTableRequest                  true "表格内容"
// @Success  200  {object} commonResponse.Response{data=model.StyleTable} "保存成功"
// @Router   /styleClone/createStyleTable [post]
func (a *StyleCloneAPI) CreateStyleTable(c *gin.Context) {
	var req request.CreateStyleTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	data, err := tableService.Create(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("保存风格表格失败", zap.String("name", req.Name), zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(data, "保存成功", c)
}

// GetStyleTableList 获取风格表格列表
// @Tags     风格复制批量出图
// @Summary  获取风格表格库列表
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query    request.StyleTableSearchRequest                       true "分页与关键词"
// @Success  200  {object} commonResponse.Response{data=commonResponse.PageResult} "获取成功"
// @Router   /styleClone/getStyleTableList [get]
func (a *StyleCloneAPI) GetStyleTableList(c *gin.Context) {
	var req request.StyleTableSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	rows, total, err := tableService.List(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("查询风格表格列表失败", zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(commonResponse.PageResult{
		List: rows, Total: total, Page: req.Page, PageSize: req.PageSize,
	}, "获取成功", c)
}

// GetStyleTable 获取风格表格详情
// @Tags     风格复制批量出图
// @Summary  获取单个风格表格
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id  query    int                                             true "表格ID"
// @Success  200 {object} commonResponse.Response{data=model.StyleTable} "获取成功"
// @Router   /styleClone/getStyleTable [get]
func (a *StyleCloneAPI) GetStyleTable(c *gin.Context) {
	id, err := parseIDQuery(c)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	data, svcErr := tableService.Get(id, utils.GetUserID(c), utils.GetOrgId(c))
	if svcErr != nil {
		commonResponse.FailWithMessage(svcErr.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(data, "获取成功", c)
}

// DeleteStyleTable 删除风格表格
// @Tags     风格复制批量出图
// @Summary  删除风格表格
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id  query    int                     true "表格ID"
// @Success  200 {object} commonResponse.Response "删除成功"
// @Router   /styleClone/deleteStyleTable [delete]
func (a *StyleCloneAPI) DeleteStyleTable(c *gin.Context) {
	id, err := parseIDQuery(c)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if svcErr := tableService.Delete(id, utils.GetUserID(c), utils.GetOrgId(c)); svcErr != nil {
		global.GVA_LOG.Error("删除风格表格失败", zap.Uint("id", id), zap.Error(svcErr))
		commonResponse.FailWithMessage(svcErr.Error(), c)
		return
	}
	commonResponse.OkWithMessage("删除成功", c)
}

// BatchGenerate 批量出图
// @Tags     风格复制批量出图
// @Summary  按风格批量生成产品图
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body     request.BatchGenerateRequest                              true "出图参数"
// @Success  200  {object} commonResponse.Response{data=response.BatchGenerateResponse} "已下发"
// @Router   /styleClone/batchGenerate [post]
func (a *StyleCloneAPI) BatchGenerate(c *gin.Context) {
	var req request.BatchGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	data, err := batchService.BatchGenerate(&req, utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("批量出图下发失败", zap.Uint("styleTableId", req.StyleTableID), zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(data, "已下发出图任务", c)
}

// GetTaskStatus 查询出图任务进度
// @Tags     风格复制批量出图
// @Summary  查询本次下发的出图任务进度
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.TaskStatusRequest true "任务ID列表"
// @Success  200 {object} commonResponse.Response{data=response.TaskStatusResponse} "查询成功"
// @Router   /styleClone/getTaskStatus [post]
func (a *StyleCloneAPI) GetTaskStatus(c *gin.Context) {
	var req request.TaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	data, err := taskService.Get(req.TaskIDs, utils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("查询出图任务进度失败", zap.Any("taskIds", req.TaskIDs), zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(data, c)
}

// parseIDQuery 统一解析 id 查询参数。仓库规范禁止路径参数 :id，一律走 query。
func parseIDQuery(c *gin.Context) (uint, error) {
	raw := c.Query("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, errInvalidID
	}
	return uint(id), nil
}

// GetStylePresetList 获取官方风格预设
// @Tags     风格复制批量出图
// @Summary  获取已发布的只读官方预设及参考图与规则
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Success  200 {object} commonResponse.Response{data=[]model.StylePreset} "获取成功"
// @Router   /styleClone/getStylePresetList [get]
func (a *StyleCloneAPI) GetStylePresetList(c *gin.Context) {
	rows, err := presetService.List()
	if err != nil {
		global.GVA_LOG.Error("查询官方风格预设失败", zap.Uint("userID", utils.GetUserID(c)), zap.Error(err))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(rows, c)
}
