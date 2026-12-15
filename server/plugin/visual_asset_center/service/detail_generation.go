package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
	vacRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/request"
	vacResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/response"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DetailGenerationService struct{}

const maxInFlightDetailGenerationsPerCompany = 3

func (s *DetailGenerationService) GetConfig(ctx context.Context) vacResponse.DetailGenerationConfig {
	result := vacResponse.DetailGenerationConfig{MaxProductImages: 6}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		result.UnavailableReason = "请先在模型管理中配置默认图片模型"
		return result
	}
	if err := validateDetailImageModel(imageModel); err != nil {
		result.UnavailableReason = err.Error()
		return result
	}
	result.Available = true
	result.ModelName = imageModel.DisplayName
	if result.ModelName == "" {
		result.ModelName = imageModel.Name
	}
	return result
}

func (s *DetailGenerationService) Create(ctx context.Context, req vacRequest.CreateDetailGenerationRequest, actor Actor) (*vacModel.DetailGeneration, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或Redis/Asynq未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	if len(req.ProductAssetIDs) < 1 || len(req.ProductAssetIDs) > 6 || req.ReferenceAssetID == 0 {
		return nil, fmt.Errorf("产品图数量必须为1-6张且参考图不能为空")
	}
	if _, err := Service.Product.findProduct(ctx, req.ProductID, actor); err != nil {
		return nil, err
	}
	var section vacModel.DetailSection
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND product_id = ? AND org_id = ?", req.SectionID, req.ProductID, actor.CompanyID).First(&section).Error; err != nil {
		return nil, fmt.Errorf("目标详情页区块不存在或无权访问: %w", err)
	}
	if req.SKUID != nil {
		var sku vacModel.SKU
		if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND product_id = ? AND org_id = ?", *req.SKUID, req.ProductID, actor.CompanyID).First(&sku).Error; err != nil {
			return nil, fmt.Errorf("SKU不存在或不属于当前商品: %w", err)
		}
	}
	seen := make(map[uint]struct{}, len(req.ProductAssetIDs)+1)
	for _, assetID := range append(append([]uint{}, req.ProductAssetIDs...), req.ReferenceAssetID) {
		if _, duplicate := seen[assetID]; duplicate {
			return nil, fmt.Errorf("产品图和参考图不能重复: assetId=%d", assetID)
		}
		seen[assetID] = struct{}{}
		if _, err := mediaService.Service.Asset.FindAsset(assetID, actor.CompanyID); err != nil {
			return nil, fmt.Errorf("生成素材不可用: assetId=%d: %w", assetID, err)
		}
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return nil, fmt.Errorf("请先在模型管理中配置默认图片模型: %w", err)
	}
	if err := validateDetailImageModel(imageModel); err != nil {
		return nil, err
	}
	task := vacModel.DetailGeneration{
		OrgID: uintPointer(actor.CompanyID), SourceOrgID: uintPointer(actor.SourceOrgID), ProductID: req.ProductID,
		SKUID: req.SKUID, SectionID: req.SectionID, OwnerID: actor.UserID,
		ProductAssetIDs: jsonValue(req.ProductAssetIDs, "[]"), ReferenceAssetID: req.ReferenceAssetID,
		Status: vacModel.GenerationStatusQueued, Prompt: buildDetailPrompt(len(req.ProductAssetIDs), req.Prompt), QueueVersion: 1,
	}
	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var inFlight int64
		if err := tx.Model(&vacModel.DetailGeneration{}).
			Where("org_id = ? AND status IN ?", actor.CompanyID, []string{vacModel.GenerationStatusQueued, vacModel.GenerationStatusProcessing}).
			Count(&inFlight).Error; err != nil {
			return fmt.Errorf("检查在途详情图任务失败: %w", err)
		}
		if inFlight >= maxInFlightDetailGenerationsPerCompany {
			return fmt.Errorf("当前公司已有 %d 个详情图任务在处理中，请稍后再试", inFlight)
		}
		if err := tx.Create(&task).Error; err != nil {
			return fmt.Errorf("创建详情图生成任务失败: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if err := enqueueDetailGeneration(&task); err != nil {
		markDetailGenerationEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return &task, nil
}

func (s *DetailGenerationService) GetList(ctx context.Context, req vacRequest.DetailGenerationSearch, actor Actor) ([]vacModel.DetailGeneration, int64, error) {
	list := make([]vacModel.DetailGeneration, 0)
	if err := validateActor(actor); err != nil {
		return list, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&vacModel.DetailGeneration{}).Where("org_id = ? AND product_id = ?", actor.CompanyID, req.ProductID)
	if req.SectionID != nil {
		db = db.Where("section_id = ?", *req.SectionID)
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return list, 0, fmt.Errorf("统计详情图生成任务失败: %w", err)
	}
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return list, 0, fmt.Errorf("查询详情图生成任务失败: %w", err)
	}
	return list, total, nil
}

func (s *DetailGenerationService) Retry(ctx context.Context, id uint, actor Actor) (*vacModel.DetailGeneration, error) {
	var task vacModel.DetailGeneration
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&task).Error; err != nil {
			return fmt.Errorf("详情图生成任务不存在或无权重试: %w", err)
		}
		if !actor.CanEdit(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以重试")
		}
		if task.Status != vacModel.GenerationStatusFailed {
			return fmt.Errorf("当前任务状态不允许重试: %s", task.Status)
		}
		if err := tx.Model(&task).Updates(map[string]any{
			"status": vacModel.GenerationStatusQueued, "error_message": "", "finished_at": nil,
			"queue_version": gorm.Expr("queue_version + 1"),
		}).Error; err != nil {
			return fmt.Errorf("重置详情图生成任务失败: %w", err)
		}
		return tx.Where("id = ?", task.ID).First(&task).Error
	})
	if err != nil {
		return nil, err
	}
	if err := enqueueDetailGeneration(&task); err != nil {
		markDetailGenerationEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return &task, nil
}

func (s *DetailGenerationService) Handle(ctx context.Context, queued *asynq.Task) error {
	payload, err := decodeDetailGenerationPayload(queued)
	if err != nil {
		return err
	}
	task, done, err := claimDetailGeneration(ctx, payload.ID)
	if err != nil || done {
		return err
	}
	if err := s.execute(ctx, task); err != nil {
		markDetailGenerationFailure(ctx, task.ID, err)
		return err
	}
	return nil
}

func (s *DetailGenerationService) execute(ctx context.Context, task *vacModel.DetailGeneration) error {
	if task == nil || task.OrgID == nil || task.SourceOrgID == nil {
		return fmt.Errorf("详情图生成任务身份无效")
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, *task.OrgID); err != nil {
		return err
	}
	if task.GeneratedVersionID != nil {
		return markDetailGenerationSucceeded(ctx, task.ID, task.GeneratedAssetID, task.GeneratedVersionID)
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return fmt.Errorf("读取默认图片模型失败: %w", err)
	}
	if err := validateDetailImageModel(imageModel); err != nil {
		return err
	}
	modelID := imageModel.ID
	if err := global.GVA_DB.WithContext(ctx).Model(task).Updates(map[string]any{"model_id": &modelID, "model_name": imageModel.Name}).Error; err != nil {
		return fmt.Errorf("记录详情图生成模型失败: %w", err)
	}
	productAssetIDs := make([]uint, 0)
	if err := json.Unmarshal(task.ProductAssetIDs, &productAssetIDs); err != nil {
		return fmt.Errorf("解析产品素材ID失败: %w", err)
	}
	inputs := make([]detailImageInput, 0, len(productAssetIDs)+1)
	for _, assetID := range productAssetIDs {
		content, err := mediaService.Service.Asset.GetAssetDelivery(ctx, assetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取产品素材失败: assetId=%d: %w", assetID, err)
		}
		inputs = append(inputs, detailImageInput{Content: content.Content, MIMEType: content.MIMEType, Filename: content.Filename})
	}
	reference, err := mediaService.Service.Asset.GetAssetDelivery(ctx, task.ReferenceAssetID, *task.OrgID)
	if err != nil {
		return fmt.Errorf("读取参考详情图失败: assetId=%d: %w", task.ReferenceAssetID, err)
	}
	inputs = append(inputs, detailImageInput{Content: reference.Content, MIMEType: reference.MIMEType, Filename: reference.Filename})
	generated, mimeType, err := generateDetailImage(ctx, imageModel, inputs, task.Prompt)
	if err != nil {
		return err
	}
	assetID, err := registerGeneratedDetailAsset(generated, mimeType, task)
	if err != nil {
		return err
	}
	actor := Actor{UserID: task.OwnerID, SourceOrgID: *task.SourceOrgID, CompanyID: *task.OrgID}
	version, err := Service.AssetVersion.CreateAssetVersion(ctx, vacRequest.CreateAssetVersionRequest{
		ProductID: task.ProductID, SKUID: task.SKUID, SectionID: uintPointer(task.SectionID), MediaAssetID: assetID,
		AssetType: vacModel.AssetTypeDetail, Source: vacModel.AssetSourceAIGenerated,
		Title: fmt.Sprintf("AI详情图 #%d", task.ID), Note: "由企业视觉资产中心AI生成，进入草稿版本等待启用。",
	}, actor)
	if err != nil {
		return fmt.Errorf("生成图创建详情页素材版本失败: %w", err)
	}
	return markDetailGenerationSucceeded(ctx, task.ID, uintPointer(assetID), uintPointer(version.ID))
}

func claimDetailGeneration(ctx context.Context, id uint) (*vacModel.DetailGeneration, bool, error) {
	var task vacModel.DetailGeneration
	done := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&task).Error; err != nil {
			return fmt.Errorf("领取详情图生成任务失败: %w", err)
		}
		if task.Status == vacModel.GenerationStatusSucceeded {
			done = true
			return nil
		}
		if task.Status != vacModel.GenerationStatusQueued && task.Status != vacModel.GenerationStatusProcessing {
			return fmt.Errorf("详情图生成任务状态不可执行: %s", task.Status)
		}
		now := time.Now()
		if err := tx.Model(&task).Updates(map[string]any{
			"status": vacModel.GenerationStatusProcessing, "started_at": &now, "finished_at": nil, "error_message": "",
		}).Error; err != nil {
			return fmt.Errorf("更新详情图任务处理状态失败: %w", err)
		}
		task.Status = vacModel.GenerationStatusProcessing
		return nil
	})
	return &task, done, err
}

func registerGeneratedDetailAsset(content []byte, mimeType string, task *vacModel.DetailGeneration) (uint, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("files", fmt.Sprintf("detail-generation-%d%s", task.ID, detailImageExtension(mimeType)))
	if err != nil {
		return 0, fmt.Errorf("创建生成图上传字段失败: %w", err)
	}
	if _, err := part.Write(content); err != nil {
		return 0, fmt.Errorf("写入生成图上传字段失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return 0, fmt.Errorf("关闭生成图上传表单失败: %w", err)
	}
	request, err := http.NewRequest(http.MethodPost, "/", &body)
	if err != nil {
		return 0, fmt.Errorf("创建生成图上传请求失败: %w", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(24 << 20); err != nil {
		return 0, fmt.Errorf("解析生成图上传表单失败: %w", err)
	}
	if request.MultipartForm == nil {
		return 0, fmt.Errorf("生成图上传表单为空")
	}
	defer func() {
		if err := request.MultipartForm.RemoveAll(); err != nil {
			global.GVA_LOG.Warn("清理详情图生成临时文件失败", zap.Error(err), zap.Uint("taskId", task.ID))
		}
	}()
	result, err := mediaService.Service.Asset.UploadAssetsWithSource(request.MultipartForm.File["files"], nil, task.OwnerID, *task.OrgID, *task.SourceOrgID)
	if err != nil {
		return 0, fmt.Errorf("生成图写入企业素材库失败: %w", err)
	}
	if len(result.Items) != 1 || result.Items[0].Asset == nil || (result.Items[0].Error != "" && !result.Items[0].Duplicate) {
		return 0, fmt.Errorf("企业素材库未返回有效生成图")
	}
	asset := result.Items[0].Asset
	metadata := jsonValue(map[string]any{
		"source": "visual_asset_center", "detailGenerationId": task.ID,
		"productId": task.ProductID, "sectionId": task.SectionID, "referenceAssetId": task.ReferenceAssetID,
	}, "{}")
	if err := mediaService.Service.Asset.UpdateAssetAIMetadata(asset.ID, *task.OrgID,
		fmt.Sprintf("企业视觉资产中心详情图生成任务 #%d", task.ID),
		datatypes.JSON([]byte(`["AI生成","详情页"]`)), metadata); err != nil {
		global.GVA_LOG.Warn("详情生成图已入库但元数据更新失败", zap.Error(err), zap.Uint("assetId", asset.ID), zap.Uint("taskId", task.ID))
	}
	return asset.ID, nil
}

func markDetailGenerationSucceeded(ctx context.Context, id uint, assetID, versionID *uint) error {
	now := time.Now()
	result := global.GVA_DB.WithContext(ctx).Model(&vacModel.DetailGeneration{}).Where("id = ?", id).Updates(map[string]any{
		"generated_asset_id": assetID, "generated_version_id": versionID, "status": vacModel.GenerationStatusSucceeded,
		"error_message": "", "finished_at": &now,
	})
	if result.Error != nil {
		return fmt.Errorf("完成详情图生成任务失败: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("完成详情图生成任务失败: 更新行数为%d", result.RowsAffected)
	}
	return nil
}

func buildDetailPrompt(productCount int, custom string) string {
	prompt := fmt.Sprintf(`你是资深电商详情页视觉设计师。输入共%d张图片：前%d张是同一商品的产品图，最后1张是参考详情图。
以产品图中的真实商品为唯一主体，严格保持商品外形、结构、材质、颜色和关键细节；只学习参考图的构图、镜头、光影、版式节奏和信息层级，重新设计一张1024x1536竖版中文电商详情图。
不得复制参考图中的商品、品牌、商标、人物或不属于本商品的文字；无法确认的参数不要编造。`, productCount+1, productCount)
	if value := strings.TrimSpace(custom); value != "" {
		prompt += "\n用户补充要求：" + value
	}
	return prompt
}
