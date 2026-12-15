package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model/response"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	AnalysisPointsPerImage = 3
	GenerationPoints       = 20
	MaxTaskImages          = 10
	MaxTaskFileSizeMB      = 10
	AnalysisPromptVersion  = "main-image-ctr-v1"

	// 组织级在途上限:积分检查是前置只读的,真正扣费在模型调用之后,
	// 不限并发时余额 3 分也能并发烧掉上百次模型调用(billing_failed 收不回成本)。
	MaxInFlightTasksPerOrg       = 3
	MaxInFlightGenerationsPerOrg = 3
)

var platforms = []string{"淘宝", "天猫", "拼多多", "抖音", "小红书", "京东"}
var placements = []string{"搜索", "推荐", "直通车", "活动页", "信息流"}

type TaskService struct{}

func (s *TaskService) GetConfig(ctx context.Context) modelResponse.Config {
	config := modelResponse.Config{
		AnalysisPointsPerImage: AnalysisPointsPerImage,
		GenerationPoints:       GenerationPoints,
		MaxImages:              MaxTaskImages,
		MaxFileSizeMB:          MaxTaskFileSizeMB,
		Platforms:              append([]string(nil), platforms...),
		Placements:             append([]string(nil), placements...),
		Goal:                   model.GoalClickThroughRate,
	}
	visionModel, err := mmService.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil {
		config.AnalysisUnavailableReason = "请先在模型管理中设置默认视觉模型"
	} else if err := validateVisionModel(visionModel); err != nil {
		config.AnalysisUnavailableReason = err.Error()
	} else {
		config.AnalysisAvailable = true
		config.AnalysisModel = visionModel.DisplayName
		if config.AnalysisModel == "" {
			config.AnalysisModel = visionModel.Name
		}
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		config.GenerationUnavailableReason = "请先在模型管理中设置默认图片模型"
		return config
	}
	if err := validateImageEditModel(imageModel); err != nil {
		config.GenerationUnavailableReason = err.Error()
		return config
	}
	config.GenerationAvailable = true
	config.GenerationModel = imageModel.DisplayName
	if config.GenerationModel == "" {
		config.GenerationModel = imageModel.Name
	}
	return config
}

func (s *TaskService) CreateTask(ctx context.Context, req modelRequest.CreateTaskRequest, ownerID, orgID uint, sourceOrgIDs ...uint) (*model.Task, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或异步任务服务未初始化")
	}
	if ownerID == 0 || orgID == 0 {
		return nil, fmt.Errorf("用户或组织身份无效")
	}
	if req.Goal == "" {
		req.Goal = model.GoalClickThroughRate
	}
	if err := validateCreateTask(req); err != nil {
		return nil, err
	}
	visionModel, err := mmService.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil {
		return nil, fmt.Errorf("请先在模型管理中配置默认视觉模型: %w", err)
	}
	if err := validateVisionModel(visionModel); err != nil {
		return nil, err
	}
	if err := validateTaskAssets(req.AssetIDs, orgID); err != nil {
		return nil, err
	}
	points := AnalysisPointsPerImage * len(req.AssetIDs)
	if err := ensurePointsAvailable(ctx, orgID, ownerID, points); err != nil {
		return nil, err
	}

	sourceOrgID := orgID
	if len(sourceOrgIDs) > 0 && sourceOrgIDs[0] != 0 {
		sourceOrgID = sourceOrgIDs[0]
	}
	task := model.Task{
		OrgID: uintPointer(orgID), OwnerID: ownerID, Status: model.StatusQueued,
		SourceOrgID: uintPointer(sourceOrgID), ProductID: req.ProductID,
		ProductName: strings.TrimSpace(req.ProductName), ProductCategory: strings.TrimSpace(req.ProductCategory),
		Platform: req.Platform, ProductPrice: strings.TrimSpace(req.ProductPrice),
		TargetAudience: strings.TrimSpace(req.TargetAudience), SellingPoints: strings.TrimSpace(req.SellingPoints),
		UsageScene: strings.TrimSpace(req.UsageScene), Placement: req.Placement, Goal: req.Goal,
		ImageCount: len(req.AssetIDs), AnalysisPoints: points, BillingStatus: model.BillingPending,
		PromptVersion: AnalysisPromptVersion, QueueVersion: 1,
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var inFlight int64
		if err := tx.Model(&model.Task{}).
			Where("org_id = ? AND status IN ?", orgID, []string{model.StatusQueued, model.StatusProcessing}).
			Count(&inFlight).Error; err != nil {
			return fmt.Errorf("检查在途诊断任务失败: %w", err)
		}
		if inFlight >= MaxInFlightTasksPerOrg {
			return fmt.Errorf("当前组织已有 %d 个诊断任务在处理中，请稍后再试", inFlight)
		}
		if err := tx.Create(&task).Error; err != nil {
			return fmt.Errorf("创建诊断任务失败: %w", err)
		}
		images := make([]model.TaskImage, 0, len(req.AssetIDs))
		for index, assetID := range req.AssetIDs {
			var assetVersionID *uint
			if len(req.AssetVersionIDs) > 0 {
				assetVersionID = uintPointer(req.AssetVersionIDs[index])
			}
			images = append(images, model.TaskImage{
				TaskID: task.ID, AssetID: assetID, AssetVersionID: assetVersionID, Position: index + 1,
				Strengths: datatypes.JSON([]byte(`[]`)), Suggestions: datatypes.JSON([]byte(`[]`)),
				RawResult: datatypes.JSON([]byte(`{}`)),
			})
		}
		if err := tx.Create(&images).Error; err != nil {
			return fmt.Errorf("创建诊断图片记录失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := enqueueAnalysisTask(&task); err != nil {
		markTaskEnqueueFailed(task.ID, orgID, err)
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) GetTaskList(ctx context.Context, req modelRequest.TaskListSearch, orgID uint) ([]model.Task, int64, error) {
	if global.GVA_DB == nil || orgID == 0 {
		return nil, 0, fmt.Errorf("数据库或组织身份无效")
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).Where("org_id = ?", orgID)
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	if req.ProductID != nil {
		db = db.Where("product_id = ?", *req.ProductID)
	}
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		db = db.Where("product_name ILIKE ? OR product_category ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计诊断任务失败: %w", err)
	}
	list := make([]model.Task, 0)
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询诊断任务失败: %w", err)
	}
	return list, total, nil
}

func (s *TaskService) GetTaskDetail(ctx context.Context, id, orgID uint) (*modelResponse.TaskDetail, error) {
	if id == 0 || orgID == 0 {
		return nil, fmt.Errorf("任务ID或组织身份无效")
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, orgID).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("诊断任务不存在或无权访问: id=%d", id)
		}
		return nil, fmt.Errorf("查询诊断任务失败: %w", err)
	}
	images := make([]model.TaskImage, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("score DESC, position ASC").Find(&images).Error; err != nil {
		return nil, fmt.Errorf("查询诊断图片失败: %w", err)
	}
	generations := make([]model.Generation, 0)
	if len(images) > 0 {
		imageIDs := make([]uint, 0, len(images))
		for _, image := range images {
			imageIDs = append(imageIDs, image.ID)
		}
		if err := global.GVA_DB.WithContext(ctx).Where("task_image_id IN ? AND org_id = ?", imageIDs, orgID).
			Order("created_at DESC").Find(&generations).Error; err != nil {
			return nil, fmt.Errorf("查询生成记录失败: %w", err)
		}
	}
	return &modelResponse.TaskDetail{Task: task, Images: images, Generations: generations}, nil
}

func (s *TaskService) RetryTask(ctx context.Context, id, orgID uint) (*model.Task, error) {
	var task model.Task
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, orgID).First(&task).Error; err != nil {
			return fmt.Errorf("诊断任务不存在或无权重试: %w", err)
		}
		if task.Status != model.StatusFailed && task.Status != model.StatusBillingFailed {
			return fmt.Errorf("当前任务状态不允许重试: %s", task.Status)
		}
		updates := map[string]any{"queue_version": gorm.Expr("queue_version + 1"), "error_message": "", "finished_at": nil}
		if task.Status == model.StatusFailed {
			updates["status"] = model.StatusQueued
		} else {
			updates["status"] = model.StatusBillingFailed
		}
		if err := tx.Model(&task).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新诊断重试状态失败: %w", err)
		}
		return tx.Where("id = ?", task.ID).First(&task).Error
	})
	if err != nil {
		return nil, err
	}
	if err := enqueueAnalysisTask(&task); err != nil {
		markTaskEnqueueFailed(task.ID, orgID, err)
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id, orgID uint) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, orgID).First(&task).Error; err != nil {
			return fmt.Errorf("诊断任务不存在或无权删除: %w", err)
		}
		if task.Status == model.StatusQueued || task.Status == model.StatusProcessing {
			return fmt.Errorf("运行中的诊断任务不能删除")
		}
		if task.Status == model.StatusBillingFailed {
			return fmt.Errorf("诊断积分尚未结算，请先完成补扣费")
		}
		var imageIDs []uint
		if err := tx.Model(&model.TaskImage{}).Where("task_id = ?", task.ID).Pluck("id", &imageIDs).Error; err != nil {
			return fmt.Errorf("查询待删除诊断图片失败: %w", err)
		}
		if len(imageIDs) > 0 {
			var activeGenerations int64
			if err := tx.Model(&model.Generation{}).
				Where("task_image_id IN ? AND org_id = ? AND status IN ?", imageIDs, orgID,
					[]string{model.StatusQueued, model.StatusProcessing, model.StatusBillingFailed}).
				Count(&activeGenerations).Error; err != nil {
				return fmt.Errorf("检查生图任务状态失败: %w", err)
			}
			if activeGenerations > 0 {
				return fmt.Errorf("存在生成中或待结算的优化图片，暂不能删除诊断记录")
			}
			if err := tx.Where("task_image_id IN ? AND org_id = ?", imageIDs, orgID).Delete(&model.Generation{}).Error; err != nil {
				return fmt.Errorf("删除生图记录失败: %w", err)
			}
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&model.TaskImage{}).Error; err != nil {
			return fmt.Errorf("删除诊断图片失败: %w", err)
		}
		if err := tx.Delete(&task).Error; err != nil {
			return fmt.Errorf("删除诊断任务失败: %w", err)
		}
		return nil
	})
}

func validateCreateTask(req modelRequest.CreateTaskRequest) error {
	if len(req.AssetIDs) < 1 || len(req.AssetIDs) > MaxTaskImages {
		return fmt.Errorf("主图数量必须为 1-%d 张", MaxTaskImages)
	}
	if strings.TrimSpace(req.ProductName) == "" || strings.TrimSpace(req.ProductCategory) == "" ||
		strings.TrimSpace(req.SellingPoints) == "" {
		return fmt.Errorf("商品、类目和核心卖点不能为空")
	}
	if !containsString(platforms, req.Platform) || !containsString(placements, req.Placement) {
		return fmt.Errorf("销售平台或投放位置无效")
	}
	if req.Goal != model.GoalClickThroughRate {
		return fmt.Errorf("当前仅支持提升点击率目标")
	}
	seen := make(map[uint]struct{}, len(req.AssetIDs))
	if len(req.AssetVersionIDs) > 0 && len(req.AssetVersionIDs) != len(req.AssetIDs) {
		return fmt.Errorf("素材版本数量必须与诊断图片数量一致")
	}
	if req.ProductID == nil && len(req.AssetVersionIDs) > 0 {
		return fmt.Errorf("关联素材版本时必须同时关联商品")
	}
	for _, id := range req.AssetIDs {
		if id == 0 {
			return fmt.Errorf("素材ID无效")
		}
		if _, exists := seen[id]; exists {
			return fmt.Errorf("同一素材不能重复加入诊断: id=%d", id)
		}
		seen[id] = struct{}{}
	}
	return nil
}

func validateTaskAssets(assetIDs []uint, orgID uint) error {
	for _, id := range assetIDs {
		asset, err := mediaService.Service.Asset.FindAsset(id, orgID)
		if err != nil {
			return err
		}
		if !containsString([]string{"image/jpeg", "image/png", "image/webp"}, asset.MIMEType) || len(asset.AnalysisImage) == 0 {
			return fmt.Errorf("素材不可用于图片诊断: id=%d", id)
		}
		if asset.FileSize > int64(MaxTaskFileSizeMB)*1024*1024 {
			return fmt.Errorf("素材超过 %dMB 限制: %s", MaxTaskFileSizeMB, asset.OriginalFilename)
		}
		if asset.ProcessingStatus == mediaModel.ProcessingStatusFailed {
			return fmt.Errorf("素材处理失败，请重新上传或处理: id=%d", id)
		}
	}
	return nil
}

func ensurePointsAvailable(ctx context.Context, orgID, ownerID uint, points int) error {
	if err := orgService.PointTransactionService.CheckMemberQuota(ctx, orgID, ownerID, points); err != nil {
		return err
	}
	balance, err := orgService.PointTransactionService.GetOrgPointsBalance(ctx, orgID)
	if err != nil {
		return fmt.Errorf("读取组织积分失败: %w", err)
	}
	if balance < points {
		return fmt.Errorf("组织积分不足：余额 %d，本次需 %d", balance, points)
	}
	return nil
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func validateVisionModel(visionModel mmModel.Model) error {
	if strings.TrimSpace(visionModel.Name) == "" || strings.ToLower(strings.TrimSpace(visionModel.ModelType)) != "llm" {
		return fmt.Errorf("默认视觉模型配置无效")
	}
	if visionModel.Vision == nil || !*visionModel.Vision {
		return fmt.Errorf("默认视觉模型未启用 vision 能力: %s", visionModel.Name)
	}
	if strings.TrimSpace(visionModel.Provider.BaseUrl) == "" {
		return fmt.Errorf("视觉模型 BaseURL 未配置")
	}
	providerType := strings.ToLower(strings.TrimSpace(visionModel.Provider.Type))
	if providerType != "ollama" && strings.TrimSpace(visionModel.Provider.ApiKey) == "" {
		return fmt.Errorf("视觉模型 API Key 未配置")
	}
	return nil
}

func uintPointer(value uint) *uint { return &value }

func jsonValue(value any, fallback string) datatypes.JSON {
	content, err := json.Marshal(value)
	if err != nil {
		global.GVA_LOG.Warn("main_image_ctr JSON 序列化失败，使用兜底值", zap.Error(err))
		return datatypes.JSON([]byte(fallback))
	}
	return datatypes.JSON(content)
}
