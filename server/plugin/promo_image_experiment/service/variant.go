package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model/request"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type VariantService struct{}

// CreateVariant 把一张已有素材登记为实验版本。
//
// 典型用途是登记对照组——当前线上那张图，它通常不是裂变产出的。
// 挑战者一般走 ImportFissionPlans 从裂变方案导入。
func (s *VariantService) CreateVariant(ctx context.Context, req modelRequest.CreateVariantRequest, ownerID, orgID uint) (*model.Variant, error) {
	experiment, err := Service.ExperimentService.FindExperiment(ctx, req.ExperimentID, orgID)
	if err != nil {
		return nil, err
	}
	if experiment.Status == model.ExperimentStatusSettled {
		return nil, errors.New("已结单的实验不能再加版本")
	}
	if err := validateSingleVariable(req.Role, req.ChangedElement, req.FixedElements); err != nil {
		return nil, err
	}

	fixed, err := marshalJSON(nonNilStrings(req.FixedElements))
	if err != nil {
		return nil, fmt.Errorf("序列化固定项失败: %w", err)
	}
	variant := model.Variant{
		OrgID: ptrUint(orgID), OwnerID: ownerID, ExperimentID: req.ExperimentID,
		Label: strings.TrimSpace(req.Label), Role: req.Role, AssetID: req.AssetID,
		ChangedElement: req.ChangedElement, ChangedDetail: strings.TrimSpace(req.ChangedDetail),
		FixedElements: fixed, EvidenceLevel: model.EvidenceLevelCompound,
		Status: model.VariantStatusDraft, Verdict: model.VerdictPending,
		GuardrailResult: model.GuardrailMissing,
	}
	if req.SingleVariable {
		variant.EvidenceLevel = model.EvidenceLevelSingle
	}

	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureSingleControl(tx, req.ExperimentID, req.Role); err != nil {
			return err
		}
		position, err := nextPosition(tx, req.ExperimentID)
		if err != nil {
			return err
		}
		variant.Position = position
		if err := tx.Create(&variant).Error; err != nil {
			return fmt.Errorf("创建实验版本失败: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return &variant, nil
}

// FillVariantMetrics 回填平台真实数据。
// 这是唯一能让一个版本脱离 pending 的入口——裂变生成的图自己走不到这一步。
func (s *VariantService) FillVariantMetrics(ctx context.Context, req modelRequest.FillVariantMetricsRequest, orgID uint) (*model.Variant, error) {
	if req.ClickUV > req.ImpressionUV {
		return nil, fmt.Errorf("点击 UV(%g) 不能超过曝光 UV(%g)", req.ClickUV, req.ImpressionUV)
	}
	variant, err := s.FindVariant(ctx, req.ID, orgID)
	if err != nil {
		return nil, err
	}
	experiment, err := Service.ExperimentService.FindExperiment(ctx, variant.ExperimentID, orgID)
	if err != nil {
		return nil, err
	}
	if experiment.Status == model.ExperimentStatusSettled {
		return nil, errors.New("已结单的实验不能再改数据，如需修正请新建一轮并说明理由")
	}

	now := time.Now()
	result := global.GVA_DB.WithContext(ctx).Model(&model.Variant{}).
		Where("id = ? AND org_id = ?", req.ID, orgID).
		Updates(map[string]any{
			"impression_pv": req.ImpressionPV, "impression_uv": req.ImpressionUV,
			"click_pv": req.ClickPV, "click_uv": req.ClickUV,
			"add_to_cart_rate": req.AddToCartRate, "conversion_rate": req.ConversionRate, "gmv": req.GMV,
			"uctr": req.ClickUV / req.ImpressionUV, "metric_source": "manual", "metric_filled_at": &now,
			"status": model.VariantStatusInTest,
		})
	if result.Error != nil {
		return nil, fmt.Errorf("回填真实数据失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("版本不存在或无权修改: id=%d", req.ID)
	}

	if experiment.Status == model.ExperimentStatusDraft {
		if err := global.GVA_DB.WithContext(ctx).Model(&model.Experiment{}).
			Where("id = ? AND org_id = ? AND status = ?", experiment.ID, orgID, model.ExperimentStatusDraft).
			Update("status", model.ExperimentStatusRunning).Error; err != nil {
			logWarn("实验状态未能切换到进行中", zap.Uint("experimentId", experiment.ID), zap.String("error", err.Error()))
		}
	}
	return s.FindVariant(ctx, req.ID, orgID)
}

func (s *VariantService) FindVariant(ctx context.Context, id, orgID uint) (*model.Variant, error) {
	var variant model.Variant
	if err := global.GVA_DB.WithContext(ctx).
		Where("id = ? AND org_id = ?", id, orgID).First(&variant).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("实验版本不存在: id=%d", id)
		}
		return nil, fmt.Errorf("查询实验版本失败: %w", err)
	}
	return &variant, nil
}

func (s *VariantService) GetVariantList(ctx context.Context, experimentID, orgID uint) ([]model.Variant, error) {
	variants := make([]model.Variant, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("experiment_id = ? AND org_id = ?", experimentID, orgID).
		Order("position ASC").Find(&variants).Error; err != nil {
		return variants, fmt.Errorf("查询实验版本列表失败: %w", err)
	}
	return variants, nil
}

// DeleteVariant 只允许删还没有真实数据的版本。
// 一旦回填过平台数据，它就是证据的一部分，不能删。
func (s *VariantService) DeleteVariant(ctx context.Context, id, orgID uint) error {
	variant, err := s.FindVariant(ctx, id, orgID)
	if err != nil {
		return err
	}
	if variant.ImpressionUV > 0 {
		return errors.New("该版本已回填真实数据，属于证据的一部分，不能删除")
	}
	result := global.GVA_DB.WithContext(ctx).
		Where("id = ? AND org_id = ?", id, orgID).Delete(&model.Variant{})
	if result.Error != nil {
		return fmt.Errorf("删除实验版本失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("版本不存在或无权删除: id=%d", id)
	}
	return nil
}

// validateSingleVariable 是「一张候选图只承担一个主假设」的守门人。
func validateSingleVariable(role, changedElement string, fixedElements []string) error {
	if role == model.VariantRoleControl {
		if changedElement != "" {
			return errors.New("对照组是比较基准，不能带改动项")
		}
		return nil
	}
	if changedElement == "" {
		return errors.New("实验组必须写明本轮测的唯一一项，否则日后无论输赢都无法归因")
	}
	if _, ok := model.AllowedChangedElements[changedElement]; !ok {
		return fmt.Errorf("不支持的改动项: %s", changedElement)
	}
	if len(nonNilStrings(fixedElements)) == 0 {
		return errors.New("必须列出保持不变的项，否则这就是一次复合变化，得不到可归因的结论")
	}
	return nil
}

func ensureSingleControl(tx *gorm.DB, experimentID uint, role string) error {
	if role != model.VariantRoleControl {
		return nil
	}
	var existing int64
	if err := tx.Model(&model.Variant{}).
		Where("experiment_id = ? AND role = ?", experimentID, model.VariantRoleControl).
		Count(&existing).Error; err != nil {
		return fmt.Errorf("检查对照组失败: %w", err)
	}
	if existing > 0 {
		return errors.New("该实验已有对照组，一个实验只能有一个比较基准")
	}
	return nil
}

func nextPosition(tx *gorm.DB, experimentID uint) (int, error) {
	var maxPosition *int
	if err := tx.Model(&model.Variant{}).Where("experiment_id = ?", experimentID).
		Select("MAX(position)").Scan(&maxPosition).Error; err != nil {
		return 0, fmt.Errorf("计算版本序号失败: %w", err)
	}
	if maxPosition == nil {
		return 1, nil
	}
	return *maxPosition + 1, nil
}

func nonNilStrings(values []string) []string {
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return cleaned
}

func ptrUint(value uint) *uint {
	return &value
}
