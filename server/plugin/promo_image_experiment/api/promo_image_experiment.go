package api

import (
	"fmt"
	"io"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

// maxIntakeFileSize 单个进料文件上限。
const maxIntakeFileSize = 200 << 20

type PromoImageExperimentAPI struct{}

// CreateProduct 创建产品事实
// @Tags     推广图裂变实验
// @Summary  建立一个 SKU 的产品事实与禁用表达
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateProductRequest true "产品事实"
// @Success  200 {object} response.Response{data=model.Product,msg=string} "创建成功"
// @Router   /promoImageExperiment/createProduct [post]
func (a *PromoImageExperimentAPI) CreateProduct(c *gin.Context) {
	var req modelRequest.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	product, err := productService.CreateProduct(c.Request.Context(), req, userID, orgID)
	if err != nil {
		global.GVA_LOG.Error("创建产品事实失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("userId", userID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(product, "产品事实已保存", c)
}

// UpdateProduct 更新产品事实
// @Tags     推广图裂变实验
// @Summary  覆盖更新一个 SKU 的产品事实
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateProductRequest true "产品事实"
// @Success  200 {object} response.Response{data=model.Product,msg=string} "更新成功"
// @Router   /promoImageExperiment/updateProduct [post]
func (a *PromoImageExperimentAPI) UpdateProduct(c *gin.Context) {
	var req modelRequest.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	product, err := productService.UpdateProduct(c.Request.Context(), req, orgID)
	if err != nil {
		global.GVA_LOG.Error("更新产品事实失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("productId", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(product, "产品事实已更新", c)
}

// FindProduct 获取产品事实详情
// @Tags     推广图裂变实验
// @Summary  按 ID 获取产品事实
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query uint true "产品事实ID"
// @Success  200 {object} response.Response{data=model.Product,msg=string} "产品事实"
// @Router   /promoImageExperiment/findProduct [get]
func (a *PromoImageExperimentAPI) FindProduct(c *gin.Context) {
	var req modelRequest.ExperimentIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	product, err := productService.FindProduct(c.Request.Context(), req.ID, orgID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(product, c)
}

// GetProductList 获取产品事实列表
// @Tags     推广图裂变实验
// @Summary  分页查询本组织的产品事实
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.ProductListSearch true "分页与关键词"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "产品事实列表"
// @Router   /promoImageExperiment/getProductList [get]
func (a *PromoImageExperimentAPI) GetProductList(c *gin.Context) {
	var req modelRequest.ProductListSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	list, total, err := productService.GetProductList(c.Request.Context(), req, orgID)
	if err != nil {
		global.GVA_LOG.Error("查询产品事实列表失败", zap.Error(err), zap.Uint("orgId", orgID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: list, Total: total, Page: req.Page, PageSize: req.PageSize,
	}, "查询成功", c)
}

// CreateIntake 提交进料
// @Tags     推广图裂变实验
// @Summary  提交历史 A/B 表格、图片或文本，异步解析后等待人工确认
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Param    kind formData string true "excel images text metrics"
// @Param    productId formData uint false "产品事实ID"
// @Param    rawText formData string false "粘贴的文本"
// @Param    file formData file false "表格文件"
// @Success  200 {object} response.Response{data=model.Intake,msg=string} "已提交"
// @Router   /promoImageExperiment/createIntake [post]
func (a *PromoImageExperimentAPI) CreateIntake(c *gin.Context) {
	var req modelRequest.CreateIntakeRequest
	if err := c.ShouldBind(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	fileName, content, err := readIntakeFile(c)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	intake, err := intakeService.CreateIntake(c.Request.Context(), req, fileName, content, userID, orgID)
	if err != nil {
		global.GVA_LOG.Error("提交进料失败", zap.Error(err), zap.Uint("orgId", orgID), zap.String("kind", req.Kind))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(intake, "已收到，正在整理成表，稍后请确认数字", c)
}

func readIntakeFile(c *gin.Context) (string, []byte, error) {
	header, err := c.FormFile("file")
	if err != nil {
		return "", nil, nil // 没带文件是合法的，纯文本进料走这条路
	}
	if header.Size > maxIntakeFileSize {
		return "", nil, fmt.Errorf("文件超过 %d MB 上限", maxIntakeFileSize>>20)
	}
	opened, err := header.Open()
	if err != nil {
		return "", nil, fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer func() {
		if closeErr := opened.Close(); closeErr != nil {
			global.GVA_LOG.Warn("关闭上传文件失败", zap.Error(closeErr), zap.String("fileName", header.Filename))
		}
	}()

	content, err := io.ReadAll(io.LimitReader(opened, maxIntakeFileSize))
	if err != nil {
		return "", nil, fmt.Errorf("读取上传文件失败: %w", err)
	}
	return header.Filename, content, nil
}

// FindIntake 获取进料详情
// @Tags     推广图裂变实验
// @Summary  查看解析结果与数据质量问题清单
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query uint true "进料ID"
// @Success  200 {object} response.Response{data=model.Intake,msg=string} "进料详情"
// @Router   /promoImageExperiment/findIntake [get]
func (a *PromoImageExperimentAPI) FindIntake(c *gin.Context) {
	var req modelRequest.ExperimentIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	intake, err := intakeService.FindIntake(c.Request.Context(), req.ID, utils.GetOrgId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(intake, c)
}

// GetIntakeList 获取进料列表
// @Tags     推广图裂变实验
// @Summary  分页查询本组织的进料记录
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.IntakeListSearch true "分页与状态"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "进料列表"
// @Router   /promoImageExperiment/getIntakeList [get]
func (a *PromoImageExperimentAPI) GetIntakeList(c *gin.Context) {
	var req modelRequest.IntakeListSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	list, total, err := intakeService.GetIntakeList(c.Request.Context(), req, orgID)
	if err != nil {
		global.GVA_LOG.Error("查询进料列表失败", zap.Error(err), zap.Uint("orgId", orgID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: list, Total: total, Page: req.Page, PageSize: req.PageSize,
	}, "查询成功", c)
}

// ConfirmIntake 确认进料
// @Tags     推广图裂变实验
// @Summary  确认解析结果并正式写入实验与版本，数字必须过人眼
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ConfirmIntakeRequest true "进料ID与产品事实ID"
// @Success  200 {object} response.Response{msg=string} "已入库"
// @Router   /promoImageExperiment/confirmIntake [post]
func (a *PromoImageExperimentAPI) ConfirmIntake(c *gin.Context) {
	var req modelRequest.ConfirmIntakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	created, err := intakeService.ConfirmIntake(c.Request.Context(), req, userID, orgID)
	if err != nil {
		global.GVA_LOG.Error("确认进料失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("intakeId", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage(fmt.Sprintf("已入库 %d 个实验版本", created), c)
}

// CreateExperiment 创建实验
// @Tags     推广图裂变实验
// @Summary  建立一轮 A/B 实验，一轮只确认一个主假设
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateExperimentRequest true "实验信息"
// @Success  200 {object} response.Response{data=model.Experiment,msg=string} "创建成功"
// @Router   /promoImageExperiment/createExperiment [post]
func (a *PromoImageExperimentAPI) CreateExperiment(c *gin.Context) {
	var req modelRequest.CreateExperimentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	experiment, err := experimentService.CreateExperiment(c.Request.Context(), req, userID, orgID)
	if err != nil {
		global.GVA_LOG.Error("创建实验失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("userId", userID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(experiment, "实验已创建", c)
}

// UpdateExperiment 更新实验
// @Tags     推广图裂变实验
// @Summary  更新未结单实验的时间窗、经营条件与运营判断
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateExperimentRequest true "实验信息"
// @Success  200 {object} response.Response{data=model.Experiment,msg=string} "更新成功"
// @Router   /promoImageExperiment/updateExperiment [post]
func (a *PromoImageExperimentAPI) UpdateExperiment(c *gin.Context) {
	var req modelRequest.UpdateExperimentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	experiment, err := experimentService.UpdateExperiment(c.Request.Context(), req, orgID)
	if err != nil {
		global.GVA_LOG.Error("更新实验失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("experimentId", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(experiment, "实验已更新", c)
}

// FindExperiment 获取实验详情
// @Tags     推广图裂变实验
// @Summary  按 ID 获取实验
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query uint true "实验ID"
// @Success  200 {object} response.Response{data=model.Experiment,msg=string} "实验详情"
// @Router   /promoImageExperiment/findExperiment [get]
func (a *PromoImageExperimentAPI) FindExperiment(c *gin.Context) {
	var req modelRequest.ExperimentIDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	experiment, err := experimentService.FindExperiment(c.Request.Context(), req.ID, utils.GetOrgId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(experiment, c)
}

// GetExperimentList 获取实验列表
// @Tags     推广图裂变实验
// @Summary  分页查询实验，可按产品、状态与判定筛选
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.ExperimentListSearch true "分页与筛选"
// @Success  200 {object} response.Response{data=response.PageResult,msg=string} "实验列表"
// @Router   /promoImageExperiment/getExperimentList [get]
func (a *PromoImageExperimentAPI) GetExperimentList(c *gin.Context) {
	var req modelRequest.ExperimentListSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	list, total, err := experimentService.GetExperimentList(c.Request.Context(), req, orgID)
	if err != nil {
		global.GVA_LOG.Error("查询实验列表失败", zap.Error(err), zap.Uint("orgId", orgID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: list, Total: total, Page: req.Page, PageSize: req.PageSize,
	}, "查询成功", c)
}

// DeleteExperiment 删除实验
// @Tags     推广图裂变实验
// @Summary  只允许删除草稿；已产生判定的实验属于证据资产
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ExperimentIDRequest true "实验ID"
// @Success  200 {object} response.Response{msg=string} "删除成功"
// @Router   /promoImageExperiment/deleteExperiment [delete]
func (a *PromoImageExperimentAPI) DeleteExperiment(c *gin.Context) {
	var req modelRequest.ExperimentIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	if err := experimentService.DeleteExperiment(c.Request.Context(), req.ID, orgID); err != nil {
		global.GVA_LOG.Error("删除实验失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("experimentId", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("实验已删除", c)
}

// CheckExperimentPower 实验功效预检
// @Tags     推广图裂变实验
// @Summary  开测前算出这一轮能不能测出结果，样本不足时明确警告
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CheckExperimentPowerRequest true "基线点击率、期望提升、版本数与预计流量"
// @Success  200 {object} response.Response{data=model.ExperimentPowerCheck,msg=string} "预检结果"
// @Router   /promoImageExperiment/checkExperimentPower [post]
func (a *PromoImageExperimentAPI) CheckExperimentPower(c *gin.Context) {
	var req modelRequest.CheckExperimentPowerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	check, err := experimentService.CheckExperimentPower(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	message := "这一轮能得出结论"
	if check.Verdict == model.PowerVerdictUnderpowered {
		message = "这一轮大概率测不出结果"
	}
	response.OkWithDetailed(check, message, c)
}

// SettleExperiment 结单判定
// @Tags     推广图裂变实验
// @Summary  按真实回填数据判定五态，未满最短观察期拒绝结单
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ExperimentIDRequest true "实验ID"
// @Success  200 {object} response.Response{data=model.Experiment,msg=string} "已结单"
// @Router   /promoImageExperiment/settleExperiment [post]
func (a *PromoImageExperimentAPI) SettleExperiment(c *gin.Context) {
	var req modelRequest.ExperimentIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	experiment, err := experimentService.SettleExperiment(c.Request.Context(), req.ID, orgID)
	if err != nil {
		global.GVA_LOG.Error("实验结单失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("experimentId", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(experiment, "已结单，判定结果已写入证据库", c)
}

// CreateVariant 登记实验版本
// @Tags     推广图裂变实验
// @Summary  把一张已有素材登记为实验版本，实验组必须写明单变量与固定项
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateVariantRequest true "版本信息"
// @Success  200 {object} response.Response{data=model.Variant,msg=string} "登记成功"
// @Router   /promoImageExperiment/createVariant [post]
func (a *PromoImageExperimentAPI) CreateVariant(c *gin.Context) {
	var req modelRequest.CreateVariantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	variant, err := variantService.CreateVariant(c.Request.Context(), req, userID, orgID)
	if err != nil {
		global.GVA_LOG.Error("登记实验版本失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("experimentId", req.ExperimentID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(variant, "版本已登记", c)
}

// GetVariantList 获取实验版本列表
// @Tags     推广图裂变实验
// @Summary  按实验查询全部版本及其判定
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    experimentId query uint true "实验ID"
// @Success  200 {object} response.Response{data=[]model.Variant,msg=string} "版本列表"
// @Router   /promoImageExperiment/getVariantList [get]
func (a *PromoImageExperimentAPI) GetVariantList(c *gin.Context) {
	var req modelRequest.VariantListSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	list, err := variantService.GetVariantList(c.Request.Context(), req.ExperimentID, orgID)
	if err != nil {
		global.GVA_LOG.Error("查询实验版本列表失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("experimentId", req.ExperimentID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// FillVariantMetrics 回填真实数据
// @Tags     推广图裂变实验
// @Summary  回填平台真实曝光点击与守门指标，这是唯一能让版本脱离待定的入口
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.FillVariantMetricsRequest true "真实数据"
// @Success  200 {object} response.Response{data=model.Variant,msg=string} "已回填"
// @Router   /promoImageExperiment/fillVariantMetrics [post]
func (a *PromoImageExperimentAPI) FillVariantMetrics(c *gin.Context) {
	var req modelRequest.FillVariantMetricsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	variant, err := variantService.FillVariantMetrics(c.Request.Context(), req, orgID)
	if err != nil {
		global.GVA_LOG.Error("回填真实数据失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("variantId", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(variant, "真实数据已回填", c)
}

// GetFissionTaskOptions 获取可导入的裂变任务
// @Tags     推广图裂变实验
// @Summary  列出本组织已出图的「爆款主图裂变」任务，供选择导入
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    limit query int false "返回条数，默认30"
// @Success  200 {object} response.Response{data=[]response.FissionTaskOption,msg=string} "可导入任务"
// @Router   /promoImageExperiment/getFissionTaskOptions [get]
func (a *PromoImageExperimentAPI) GetFissionTaskOptions(c *gin.Context) {
	var req modelRequest.FissionTaskListSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	options, err := variantService.ListFissionTasks(c.Request.Context(), orgID, req.Limit)
	if err != nil {
		global.GVA_LOG.Error("查询可导入裂变任务失败", zap.Error(err), zap.Uint("orgId", orgID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(options, c)
}

// GetFissionPlanOptions 获取某个裂变任务下可导入的方案
// @Tags     推广图裂变实验
// @Summary  列出该裂变任务下已成功出图的方案及其继承项与变化项
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    taskId query uint true "裂变任务ID"
// @Success  200 {object} response.Response{data=[]response.FissionPlanOption,msg=string} "可导入方案"
// @Router   /promoImageExperiment/getFissionPlanOptions [get]
func (a *PromoImageExperimentAPI) GetFissionPlanOptions(c *gin.Context) {
	var req modelRequest.FissionPlanListSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	options, err := variantService.ListFissionPlans(c.Request.Context(), req.TaskID, orgID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(options, c)
}

// ImportFissionPlans 从裂变方案导入实验版本
// @Tags     推广图裂变实验
// @Summary  把裂变产出的候选图拉上测试台，导入时必须声明本轮测的唯一变量
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ImportFissionPlansRequest true "实验ID与要导入的方案"
// @Success  200 {object} response.Response{msg=string} "导入成功"
// @Router   /promoImageExperiment/importFissionPlans [post]
func (a *PromoImageExperimentAPI) ImportFissionPlans(c *gin.Context) {
	var req modelRequest.ImportFissionPlansRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID, orgID := utils.GetUserID(c), utils.GetOrgId(c)
	imported, err := variantService.ImportFissionPlans(c.Request.Context(), req, userID, orgID)
	if err != nil {
		global.GVA_LOG.Error("导入裂变方案失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("experimentId", req.ExperimentID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage(fmt.Sprintf("已导入 %d 个方案，回填真实数据后才能参与判定", imported), c)
}

// DeleteVariant 删除实验版本
// @Tags     推广图裂变实验
// @Summary  只允许删除还没有真实数据的版本
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.VariantIDRequest true "版本ID"
// @Success  200 {object} response.Response{msg=string} "删除成功"
// @Router   /promoImageExperiment/deleteVariant [delete]
func (a *PromoImageExperimentAPI) DeleteVariant(c *gin.Context) {
	var req modelRequest.VariantIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	orgID := utils.GetOrgId(c)
	if err := variantService.DeleteVariant(c.Request.Context(), req.ID, orgID); err != nil {
		global.GVA_LOG.Error("删除实验版本失败", zap.Error(err), zap.Uint("orgId", orgID), zap.Uint("variantId", req.ID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("版本已删除", c)
}
