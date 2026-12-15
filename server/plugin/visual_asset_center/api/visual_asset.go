package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	vacRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/request"
	vacService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

type VisualAssetAPI struct{}

// CreateProduct 创建商品
// @Tags 企业视觉资产中心
// @Summary 创建商品并初始化九个详情页业务区块
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateProductRequest true "商品信息"
// @Success 200 {object} response.Response{data=model.Product} "创建成功"
// @Router /visualAssetCenter/createProduct [post]
func (a *VisualAssetAPI) CreateProduct(c *gin.Context) {
	var req vacRequest.CreateProductRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	product, err := productService.CreateProduct(c.Request.Context(), req, actor)
	respond(c, product, "商品已创建", err)
}

// UpdateProduct 更新商品
// @Tags 企业视觉资产中心
// @Summary 更新本公司商品
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateProductRequest true "商品信息"
// @Success 200 {object} response.Response{data=model.Product} "更新成功"
// @Router /visualAssetCenter/updateProduct [put]
func (a *VisualAssetAPI) UpdateProduct(c *gin.Context) {
	var req vacRequest.UpdateProductRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	product, err := productService.UpdateProduct(c.Request.Context(), req, actor)
	respond(c, product, "商品已更新", err)
}

// DeleteProduct 删除商品
// @Tags 企业视觉资产中心
// @Summary 公司管理员删除无素材版本的商品
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "商品ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /visualAssetCenter/deleteProduct [delete]
func (a *VisualAssetAPI) DeleteProduct(c *gin.Context) {
	var req vacRequest.IDRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := productService.DeleteProduct(c.Request.Context(), req.ID, actor); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("商品已删除", c)
}

// GetProductList 获取商品列表
// @Tags 企业视觉资产中心
// @Summary 分页获取当前公司商品
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.ProductSearch true "分页与筛选"
// @Success 200 {object} response.Response{data=response.PageResult} "商品列表"
// @Router /visualAssetCenter/getProductList [get]
func (a *VisualAssetAPI) GetProductList(c *gin.Context) {
	var req vacRequest.ProductSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	list, total, err := productService.GetProductList(c.Request.Context(), req, actor)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	page, pageSize := normalizedPage(req.Page, req.PageSize)
	commonResponse.OkWithData(commonResponse.PageResult{List: list, Total: total, Page: page, PageSize: pageSize}, c)
}

// GetProductDetail 获取商品详情
// @Tags 企业视觉资产中心
// @Summary 获取商品、SKU和详情页区块
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query uint true "商品ID"
// @Success 200 {object} response.Response{data=response.ProductDetail} "商品详情"
// @Router /visualAssetCenter/getProductDetail [get]
func (a *VisualAssetAPI) GetProductDetail(c *gin.Context) {
	id, ok := queryID(c, "id")
	if !ok {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	detail, err := productService.GetProductDetail(c.Request.Context(), id, actor)
	respond(c, detail, "", err)
}

// CreateSKU 创建SKU
// @Tags 企业视觉资产中心
// @Summary 给商品创建可选SKU
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateSKURequest true "SKU信息"
// @Success 200 {object} response.Response{data=model.SKU} "创建成功"
// @Router /visualAssetCenter/createSKU [post]
func (a *VisualAssetAPI) CreateSKU(c *gin.Context) {
	var req vacRequest.CreateSKURequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	item, err := productService.CreateSKU(c.Request.Context(), req, actor)
	respond(c, item, "SKU已创建", err)
}

// UpdateSKU 更新SKU
// @Tags 企业视觉资产中心
// @Summary 更新商品SKU
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateSKURequest true "SKU信息"
// @Success 200 {object} response.Response{data=model.SKU} "更新成功"
// @Router /visualAssetCenter/updateSKU [put]
func (a *VisualAssetAPI) UpdateSKU(c *gin.Context) {
	var req vacRequest.UpdateSKURequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	item, err := productService.UpdateSKU(c.Request.Context(), req, actor)
	respond(c, item, "SKU已更新", err)
}

// DeleteSKU 删除SKU
// @Tags 企业视觉资产中心
// @Summary 公司管理员删除无素材版本的SKU
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "SKU ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /visualAssetCenter/deleteSKU [delete]
func (a *VisualAssetAPI) DeleteSKU(c *gin.Context) {
	var req vacRequest.IDRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := productService.DeleteSKU(c.Request.Context(), req.ID, actor); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("SKU已删除", c)
}

// CreateSection 创建详情页区块
// @Tags 企业视觉资产中心
// @Summary 创建自定义详情页业务区块
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateSectionRequest true "区块信息"
// @Success 200 {object} response.Response{data=model.DetailSection} "创建成功"
// @Router /visualAssetCenter/createSection [post]
func (a *VisualAssetAPI) CreateSection(c *gin.Context) {
	var req vacRequest.CreateSectionRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	item, err := productService.CreateSection(c.Request.Context(), req, actor)
	respond(c, item, "区块已创建", err)
}

// UpdateSection 更新详情页区块
// @Tags 企业视觉资产中心
// @Summary 更新详情页区块名称和排序
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateSectionRequest true "区块信息"
// @Success 200 {object} response.Response{data=model.DetailSection} "更新成功"
// @Router /visualAssetCenter/updateSection [put]
func (a *VisualAssetAPI) UpdateSection(c *gin.Context) {
	var req vacRequest.UpdateSectionRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	item, err := productService.UpdateSection(c.Request.Context(), req, actor)
	respond(c, item, "区块已更新", err)
}

// DeleteSection 删除详情页区块
// @Tags 企业视觉资产中心
// @Summary 公司管理员删除无素材版本的自定义区块
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "区块ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /visualAssetCenter/deleteSection [delete]
func (a *VisualAssetAPI) DeleteSection(c *gin.Context) {
	var req vacRequest.IDRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := productService.DeleteSection(c.Request.Context(), req.ID, actor); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("区块已删除", c)
}

// CreateAssetVersion 创建素材版本
// @Tags 企业视觉资产中心
// @Summary 把公司素材关联为商品主图或详情图版本
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateAssetVersionRequest true "素材版本信息"
// @Success 200 {object} response.Response{data=model.AssetVersion} "创建成功"
// @Router /visualAssetCenter/createAssetVersion [post]
func (a *VisualAssetAPI) CreateAssetVersion(c *gin.Context) {
	var req vacRequest.CreateAssetVersionRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	item, err := assetVersionService.CreateAssetVersion(c.Request.Context(), req, actor)
	respond(c, item, "素材版本已创建", err)
}

// GetAssetVersionList 获取素材版本列表
// @Tags 企业视觉资产中心
// @Summary 分页获取商品素材版本和媒体信息
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.AssetVersionSearch true "分页与筛选"
// @Success 200 {object} response.Response{data=response.PageResult} "素材版本列表"
// @Router /visualAssetCenter/getAssetVersionList [get]
func (a *VisualAssetAPI) GetAssetVersionList(c *gin.Context) {
	var req vacRequest.AssetVersionSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	list, total, err := assetVersionService.GetAssetVersionList(c.Request.Context(), req, actor)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	page, pageSize := normalizedPage(req.Page, req.PageSize)
	commonResponse.OkWithData(commonResponse.PageResult{List: list, Total: total, Page: page, PageSize: pageSize}, c)
}

// SetAssetVersionStatus 切换素材版本状态
// @Tags 企业视觉资产中心
// @Summary 启用素材版本或归档版本
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.SetAssetVersionStatusRequest true "版本状态"
// @Success 200 {object} response.Response{data=model.AssetVersion} "更新成功"
// @Router /visualAssetCenter/setAssetVersionStatus [post]
func (a *VisualAssetAPI) SetAssetVersionStatus(c *gin.Context) {
	var req vacRequest.SetAssetVersionStatusRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	item, err := assetVersionService.SetAssetVersionStatus(c.Request.Context(), req.ID, req.Status, actor)
	respond(c, item, "素材版本状态已更新", err)
}

// DeleteAssetVersion 删除素材版本
// @Tags 企业视觉资产中心
// @Summary 公司管理员删除未被引用的非启用素材版本
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "素材版本ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /visualAssetCenter/deleteAssetVersion [delete]
func (a *VisualAssetAPI) DeleteAssetVersion(c *gin.Context) {
	var req vacRequest.IDRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := assetVersionService.DeleteAssetVersion(c.Request.Context(), req.ID, actor); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("素材版本已删除", c)
}

// CreatePublication 创建投放记录
// @Tags 企业视觉资产中心
// @Summary 记录素材版本的平台投放信息
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreatePublicationRequest true "投放信息"
// @Success 200 {object} response.Response{data=model.AssetPublication} "创建成功"
// @Router /visualAssetCenter/createPublication [post]
func (a *VisualAssetAPI) CreatePublication(c *gin.Context) {
	var req vacRequest.CreatePublicationRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	item, err := publicationService.CreatePublication(c.Request.Context(), req, actor)
	respond(c, item, "投放记录已创建", err)
}

// GetPublicationList 获取投放记录
// @Tags 企业视觉资产中心
// @Summary 获取商品素材版本的投放历史
// @Security ApiKeyAuth
// @Produce application/json
// @Param productId query uint true "商品ID"
// @Success 200 {object} response.Response{data=[]model.AssetPublication} "投放列表"
// @Router /visualAssetCenter/getPublicationList [get]
func (a *VisualAssetAPI) GetPublicationList(c *gin.Context) {
	productID, ok := queryID(c, "productId")
	if !ok {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	list, err := publicationService.GetPublicationList(c.Request.Context(), productID, actor)
	respond(c, list, "", err)
}

// DeletePublication 删除投放记录
// @Tags 企业视觉资产中心
// @Summary 公司管理员删除投放记录
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "投放记录ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /visualAssetCenter/deletePublication [delete]
func (a *VisualAssetAPI) DeletePublication(c *gin.Context) {
	var req vacRequest.IDRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	if err := publicationService.DeletePublication(c.Request.Context(), req.ID, actor); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("投放记录已删除", c)
}

// ImportMetrics 导入经营指标
// @Tags 企业视觉资产中心
// @Summary 导入CSV或Excel曝光点击订单GMV数据
// @Security ApiKeyAuth
// @accept multipart/form-data
// @Produce application/json
// @Param file formData file true "CSV或XLSX指标文件"
// @Success 200 {object} response.Response{data=response.MetricImportResult} "导入结果"
// @Router /visualAssetCenter/importMetrics [post]
func (a *VisualAssetAPI) ImportMetrics(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		commonResponse.FailWithMessage("读取指标文件失败: "+err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	result, err := metricService.ImportMetrics(c.Request.Context(), file, actor)
	respond(c, result, "指标导入完成", err)
}

// DownloadMetricTemplate 下载指标模板
// @Tags 企业视觉资产中心
// @Summary 下载经营指标CSV导入模板
// @Security ApiKeyAuth
// @Produce text/csv
// @Success 200 {file} binary "CSV模板"
// @Router /visualAssetCenter/downloadMetricTemplate [get]
func (a *VisualAssetAPI) DownloadMetricTemplate(c *gin.Context) {
	if _, ok := currentActor(c); !ok {
		return
	}
	c.Header("Content-Disposition", `attachment; filename="visual-asset-metrics-template.csv"`)
	c.Data(http.StatusOK, "text/csv; charset=utf-8", append([]byte("\xef\xbb\xbf"), vacService.MetricTemplateCSV()...))
}

// GetClosedLoop 获取主图闭环
// @Tags 企业视觉资产中心
// @Summary 按主图版本比较AI预测和真实经营结果
// @Security ApiKeyAuth
// @Produce application/json
// @Param productId query uint true "商品ID"
// @Success 200 {object} response.Response{data=response.ClosedLoop} "闭环结果"
// @Router /visualAssetCenter/getClosedLoop [get]
func (a *VisualAssetAPI) GetClosedLoop(c *gin.Context) {
	productID, ok := queryID(c, "productId")
	if !ok {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	result, err := metricService.GetClosedLoop(c.Request.Context(), productID, actor)
	respond(c, result, "", err)
}

// GetDetailGenerationConfig 获取详情图生成配置
// @Tags 企业视觉资产中心
// @Summary 获取详情图生成模型可用状态
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=response.DetailGenerationConfig} "生成配置"
// @Router /visualAssetCenter/getDetailGenerationConfig [get]
func (a *VisualAssetAPI) GetDetailGenerationConfig(c *gin.Context) {
	if _, ok := currentActor(c); !ok {
		return
	}
	commonResponse.OkWithData(generationService.GetConfig(c.Request.Context()), c)
}

// CreateDetailGeneration 创建详情图生成任务
// @Tags 企业视觉资产中心
// @Summary 按商品图和参考图异步生成目标区块草稿版本
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.CreateDetailGenerationRequest true "生成参数"
// @Success 200 {object} response.Response{data=model.DetailGeneration} "创建成功"
// @Router /visualAssetCenter/createDetailGeneration [post]
func (a *VisualAssetAPI) CreateDetailGeneration(c *gin.Context) {
	var req vacRequest.CreateDetailGenerationRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := generationService.Create(c.Request.Context(), req, actor)
	respond(c, task, "详情图生成任务已提交", err)
}

// GetDetailGenerationList 获取详情图生成任务
// @Tags 企业视觉资产中心
// @Summary 分页获取商品详情图生成历史
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.DetailGenerationSearch true "分页与筛选"
// @Success 200 {object} response.Response{data=response.PageResult} "生成任务列表"
// @Router /visualAssetCenter/getDetailGenerationList [get]
func (a *VisualAssetAPI) GetDetailGenerationList(c *gin.Context) {
	var req vacRequest.DetailGenerationSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	list, total, err := generationService.GetList(c.Request.Context(), req, actor)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	page, pageSize := normalizedPage(req.Page, req.PageSize)
	commonResponse.OkWithData(commonResponse.PageResult{List: list, Total: total, Page: page, PageSize: pageSize}, c)
}

// RetryDetailGeneration 重试详情图生成任务
// @Tags 企业视觉资产中心
// @Summary 重试失败的详情图生成任务
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.IDRequest true "生成任务ID"
// @Success 200 {object} response.Response{data=model.DetailGeneration} "重试成功"
// @Router /visualAssetCenter/retryDetailGeneration [post]
func (a *VisualAssetAPI) RetryDetailGeneration(c *gin.Context) {
	var req vacRequest.IDRequest
	if !bindJSON(c, &req) {
		return
	}
	actor, ok := currentActor(c)
	if !ok {
		return
	}
	task, err := generationService.Retry(c.Request.Context(), req.ID, actor)
	respond(c, task, "详情图生成任务已重新提交", err)
}

func currentActor(c *gin.Context) (vacService.Actor, bool) {
	actor, err := vacService.ResolveActor(utils.GetUserID(c), utils.GetOrgId(c), utils.GetUserAuthorityId(c))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return vacService.Actor{}, false
	}
	return actor, true
}

func bindJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return false
	}
	return true
}

func queryID(c *gin.Context, name string) (uint, bool) {
	value, err := strconv.ParseUint(c.Query(name), 10, 64)
	if err != nil || value == 0 {
		commonResponse.FailWithMessage(name+" 无效", c)
		return 0, false
	}
	return uint(value), true
}

func respond(c *gin.Context, data any, message string, err error) {
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if message == "" {
		commonResponse.OkWithData(data, c)
		return
	}
	commonResponse.OkWithDetailed(data, message, c)
}

func normalizedPage(page, pageSize int) (int, int) {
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
