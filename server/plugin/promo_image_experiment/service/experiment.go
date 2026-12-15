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
	"gorm.io/gorm"
)

type ExperimentService struct{}

func (s *ExperimentService) CreateExperiment(ctx context.Context, req modelRequest.CreateExperimentRequest, ownerID, orgID uint) (*model.Experiment, error) {
	if ownerID == 0 || orgID == 0 {
		return nil, errors.New("缺少用户或组织信息")
	}
	if _, err := Service.ProductService.FindProduct(ctx, req.ProductID, orgID); err != nil {
		return nil, err
	}

	experiment, err := buildExperiment(req, ownerID, orgID)
	if err != nil {
		return nil, err
	}
	if err := global.GVA_DB.WithContext(ctx).Create(experiment).Error; err != nil {
		return nil, fmt.Errorf("创建实验失败: %w", err)
	}
	return experiment, nil
}

func buildExperiment(req modelRequest.CreateExperimentRequest, ownerID, orgID uint) (*model.Experiment, error) {
	conditions, err := marshalJSON(req.Conditions)
	if err != nil {
		return nil, fmt.Errorf("序列化经营条件失败: %w", err)
	}
	judgement, err := marshalJSON(req.Judgement)
	if err != nil {
		return nil, fmt.Errorf("序列化运营判断失败: %w", err)
	}

	windowStart, err := parseTimeInput(req.WindowStart)
	if err != nil {
		return nil, fmt.Errorf("解析实验开始时间失败: %w", err)
	}
	windowEnd, err := parseTimeInput(req.WindowEnd)
	if err != nil {
		return nil, fmt.Errorf("解析实验结束时间失败: %w", err)
	}
	if windowStart != nil && windowEnd != nil && !windowEnd.After(*windowStart) {
		return nil, errors.New("实验结束时间必须晚于开始时间")
	}

	minDays := req.MinDays
	if minDays <= 0 {
		minDays = model.MinDaysDefault
	}
	orgIDCopy, productIDCopy := orgID, req.ProductID
	return &model.Experiment{
		OrgID: &orgIDCopy, OwnerID: ownerID, ProductID: &productIDCopy,
		Name: strings.TrimSpace(req.Name), Hypothesis: strings.TrimSpace(req.Hypothesis),
		WindowStart: windowStart, WindowEnd: windowEnd, MinDays: minDays,
		Conditions: conditions, Judgement: judgement,
		Status: model.ExperimentStatusDraft,
	}, nil
}

func (s *ExperimentService) UpdateExperiment(ctx context.Context, req modelRequest.UpdateExperimentRequest, orgID uint) (*model.Experiment, error) {
	existing, err := s.FindExperiment(ctx, req.ID, orgID)
	if err != nil {
		return nil, err
	}
	if existing.Status == model.ExperimentStatusSettled {
		return nil, errors.New("已结单的实验不可修改，结论必须保持可追溯")
	}

	draft, err := buildExperiment(req.CreateExperimentRequest, existing.OwnerID, orgID)
	if err != nil {
		return nil, err
	}
	result := global.GVA_DB.WithContext(ctx).Model(&model.Experiment{}).
		Where("id = ? AND org_id = ?", req.ID, orgID).
		Updates(map[string]any{
			"product_id": draft.ProductID, "name": draft.Name, "hypothesis": draft.Hypothesis,
			"window_start": draft.WindowStart, "window_end": draft.WindowEnd, "min_days": draft.MinDays,
			"conditions": draft.Conditions, "judgement": draft.Judgement,
		})
	if result.Error != nil {
		return nil, fmt.Errorf("更新实验失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("实验不存在或无权修改: id=%d", req.ID)
	}
	return s.FindExperiment(ctx, req.ID, orgID)
}

func (s *ExperimentService) FindExperiment(ctx context.Context, id, orgID uint) (*model.Experiment, error) {
	var experiment model.Experiment
	if err := global.GVA_DB.WithContext(ctx).
		Where("id = ? AND org_id = ?", id, orgID).First(&experiment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("实验不存在: id=%d", id)
		}
		return nil, fmt.Errorf("查询实验失败: %w", err)
	}
	return &experiment, nil
}

func (s *ExperimentService) GetExperimentList(ctx context.Context, req modelRequest.ExperimentListSearch, orgID uint) ([]model.Experiment, int64, error) {
	experiments := make([]model.Experiment, 0)
	var total int64

	query := global.GVA_DB.WithContext(ctx).Model(&model.Experiment{}).Where("org_id = ?", orgID)
	if req.ProductID > 0 {
		query = query.Where("product_id = ?", req.ProductID)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.Verdict != "" {
		// 证据库按判定筛选：只要该实验有任一版本落在这个判定上就算命中。
		query = query.Where("EXISTS (SELECT 1 FROM promo_image_variants v WHERE v.experiment_id = promo_image_experiments.id AND v.deleted_at IS NULL AND v.verdict = ?)", req.Verdict)
	}
	if err := query.Count(&total).Error; err != nil {
		return experiments, 0, fmt.Errorf("统计实验失败: %w", err)
	}
	if err := query.Scopes(req.Paginate()).Order("created_at DESC").Find(&experiments).Error; err != nil {
		return experiments, 0, fmt.Errorf("查询实验列表失败: %w", err)
	}
	return experiments, total, nil
}

// DeleteExperiment 只允许删草稿。已经产生过判定的实验属于证据资产，只追加不删除。
func (s *ExperimentService) DeleteExperiment(ctx context.Context, id, orgID uint) error {
	experiment, err := s.FindExperiment(ctx, id, orgID)
	if err != nil {
		return err
	}
	if experiment.Status != model.ExperimentStatusDraft {
		return fmt.Errorf("只有草稿状态的实验可以删除，当前状态为 %s；失败与无结论同样是证据，不删除", experiment.Status)
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("experiment_id = ? AND org_id = ?", id, orgID).Delete(&model.Variant{}).Error; err != nil {
			return fmt.Errorf("删除实验版本失败: %w", err)
		}
		result := tx.Where("id = ? AND org_id = ?", id, orgID).Delete(&model.Experiment{})
		if result.Error != nil {
			return fmt.Errorf("删除实验失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("实验不存在或无权删除: id=%d", id)
		}
		return nil
	})
}

// CheckExperimentPower 是开测前的功效预检。
func (s *ExperimentService) CheckExperimentPower(req modelRequest.CheckExperimentPowerRequest) (model.ExperimentPowerCheck, error) {
	required, err := RequiredUVPerArm(req.BaselineUctr, req.MdePt)
	if err != nil {
		return model.ExperimentPowerCheck{}, err
	}
	projected := req.ProjectedTotalUV / float64(req.ArmCount)
	detectable, err := DetectableLiftPt(req.BaselineUctr, projected)
	if err != nil {
		return model.ExperimentPowerCheck{}, err
	}

	check := model.ExperimentPowerCheck{
		BaselineUctr: req.BaselineUctr, MdePt: req.MdePt,
		RequiredUVPerArm: required, ProjectedUVPerArm: projected,
		DetectableLiftPt: detectable, ArmCount: req.ArmCount,
	}
	if projected >= float64(required) {
		check.Verdict = model.PowerVerdictOK
		check.Note = fmt.Sprintf(
			"每组预计可得 %.0f 曝光 UV，达到检出 %.1fpt 所需的 %d，这一轮能得出结论。",
			projected, req.MdePt, required)
		return check, nil
	}

	check.Verdict = model.PowerVerdictUnderpowered
	suggestion := "把版本数降到 2 个（对照 + 1 个挑战者），或延长投放周期把曝光做够"
	if req.ArmCount <= 2 {
		suggestion = "延长投放周期，或换一个流量更大的 SKU 做这轮验证"
	}
	check.Note = fmt.Sprintf(
		"每组预计只有 %.0f 曝光 UV，检出 %.1fpt 需要 %d，这一轮大概率测不出结果——按当前设计实际只能检出 %.1fpt 以上的差异。建议：%s。",
		projected, req.MdePt, required, detectable, suggestion)
	return check, nil
}

// SettleExperiment 结单判定。
//
// 判定顺序即纪律，任何一步都不允许跳过：
//  1. 必须有对照组，否则无从比较；
//  2. 必须跑满最短观察期，不按短期峰值宣布胜负；
//  3. Bonferroni 分母取本实验内已回填数据的挑战者数量——结单是按实验做的决策，
//     比较族就是这一轮的几个版本；跨实验的复现由证据库的复现次数把关。
func (s *ExperimentService) SettleExperiment(ctx context.Context, id, orgID uint) (*model.Experiment, error) {
	experiment, err := s.FindExperiment(ctx, id, orgID)
	if err != nil {
		return nil, err
	}
	if experiment.Status == model.ExperimentStatusSettled {
		return nil, errors.New("该实验已结单，如需重判请先说明理由并新建一轮")
	}

	variants, err := loadVariants(ctx, id, orgID)
	if err != nil {
		return nil, err
	}
	control := findControl(variants)
	if control == nil {
		return nil, errors.New("该实验没有对照组，无法做任何比较")
	}
	if control.ImpressionUV <= 0 {
		return nil, errors.New("对照组尚未回填真实曝光数据，不能结单")
	}
	if err := checkMinDays(experiment); err != nil {
		return nil, err
	}

	challengers := make([]*model.Variant, 0, len(variants))
	for _, variant := range variants {
		if variant.Role != model.VariantRoleControl && variant.ImpressionUV > 0 {
			challengers = append(challengers, variant)
		}
	}
	if len(challengers) == 0 {
		return nil, errors.New("没有任何实验组回填了真实数据，不能结单")
	}

	alpha := BonferroniAlpha(model.AlphaBase, len(challengers))
	powerCheck := unmarshalJSON(experiment.PowerCheck, model.ExperimentPowerCheck{})
	requiredUV := powerCheck.RequiredUVPerArm
	if requiredUV <= 0 {
		// 没做过预检时按默认期望提升现算一个门槛，好让「样本不足」这条理由有依据。
		if fallback, err := RequiredUVPerArm(control.Uctr, model.DefaultMdePt); err == nil {
			requiredUV = fallback
		}
	}

	controlGuardrail := guardrailOf(control)
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, challenger := range challengers {
			comparison := CompareProportions(
				Proportion{Successes: challenger.ClickUV, Trials: challenger.ImpressionUV},
				Proportion{Successes: control.ClickUV, Trials: control.ImpressionUV},
			)
			guardrail := EvaluateGuardrail(guardrailOf(challenger), controlGuardrail)
			outcome := DecideVerdict(VerdictInput{
				Comparison: comparison, Alpha: alpha, Guardrail: guardrail,
				UvPerArmMin: minFloat(challenger.ImpressionUV, control.ImpressionUV),
				RequiredUV:  requiredUV, MinDaysMet: true, MetricsFilled: true,
			})

			updates := map[string]any{
				"uctr": comparison.UctrTreatment, "lift_pt": comparison.LiftPt,
				"z_score": comparison.ZScore, "p_value": comparison.PValue,
				"guardrail_result": guardrail, "verdict": outcome.Verdict,
				"verdict_reason": truncate(outcome.Reason, 500),
				"status":         model.VariantStatusSettled,
			}
			result := tx.Model(&model.Variant{}).
				Where("id = ? AND org_id = ?", challenger.ID, orgID).Updates(updates)
			if result.Error != nil {
				return fmt.Errorf("写入版本判定失败: variantId=%d %w", challenger.ID, result.Error)
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("写入版本判定失败: variantId=%d 更新行数为 0", challenger.ID)
			}
		}

		controlUpdates := map[string]any{
			"uctr": control.ClickUV / control.ImpressionUV, "guardrail_result": controlGuardrailStatus(controlGuardrail),
			"verdict": model.VerdictPending, "verdict_reason": "对照组是比较基准，本身不参与判定",
			"status": model.VariantStatusSettled,
		}
		if err := tx.Model(&model.Variant{}).
			Where("id = ? AND org_id = ?", control.ID, orgID).Updates(controlUpdates).Error; err != nil {
			return fmt.Errorf("写入对照组结算状态失败: %w", err)
		}

		now := time.Now()
		experimentResult := tx.Model(&model.Experiment{}).
			Where("id = ? AND org_id = ? AND status <> ?", id, orgID, model.ExperimentStatusSettled).
			Updates(map[string]any{
				"status": model.ExperimentStatusSettled, "settled_at": &now,
				"comparison_count": len(challengers),
			})
		if experimentResult.Error != nil {
			return fmt.Errorf("更新实验结算状态失败: %w", experimentResult.Error)
		}
		if experimentResult.RowsAffected == 0 {
			return errors.New("更新实验结算状态失败: 实验已被其它请求结单")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	refreshBaseline(ctx, experiment.ProductID, orgID, control.ClickUV/control.ImpressionUV)
	return s.FindExperiment(ctx, id, orgID)
}

// checkMinDays 拦住「按单日峰值宣布胜负」。
func checkMinDays(experiment *model.Experiment) error {
	if experiment.WindowStart == nil {
		return errors.New("实验没有开始时间，无法判断是否跑满最短观察期")
	}
	deadline := experiment.WindowStart.AddDate(0, 0, experiment.MinDays)
	if remaining := int(time.Until(deadline).Hours()/24) + 1; time.Now().Before(deadline) {
		return fmt.Errorf("还差 %d 天到最短观察期（%d 天），不按单日或短期峰值宣布胜负", remaining, experiment.MinDays)
	}
	return nil
}

func loadVariants(ctx context.Context, experimentID, orgID uint) ([]*model.Variant, error) {
	variants := make([]*model.Variant, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("experiment_id = ? AND org_id = ?", experimentID, orgID).
		Order("position ASC").Find(&variants).Error; err != nil {
		return nil, fmt.Errorf("查询实验版本失败: %w", err)
	}
	return variants, nil
}

func findControl(variants []*model.Variant) *model.Variant {
	for _, variant := range variants {
		if variant.Role == model.VariantRoleControl {
			return variant
		}
	}
	return nil
}

func guardrailOf(variant *model.Variant) GuardrailMetrics {
	return GuardrailMetrics{
		AddToCartRate: variant.AddToCartRate, ConversionRate: variant.ConversionRate, GMV: variant.GMV,
	}
}

func controlGuardrailStatus(metrics GuardrailMetrics) string {
	if metrics.collected() {
		return model.GuardrailPass
	}
	return model.GuardrailMissing
}

func parseTimeInput(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return &parsed, nil
		}
	}
	return nil, fmt.Errorf("无法识别的时间格式: %s", raw)
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func truncate(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}
