package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mifModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model/response"
	"gorm.io/gorm"
)

// 本文件是与「爆款主图裂变」(main_image_fission) 的唯一衔接点。
//
// 分工：裂变负责「拆参考爆款图 + 出方案 + 规则校验 + 生图」，本插件负责
// 「把方案拉上测试台 + 功效预检 + 真实数据判定 + 证据沉淀」。
// 依赖是单向的：本插件只读裂变的表，从不写它，也从不被它引用。
//
// 之所以在导入时把 Inherited / Changed / ImagePrompt 快照下来，
// 是因为归因信息必须比裂变任务本身活得更久——裂变任务可以被删，证据不能残缺。

// ListFissionTasks 列出本组织可供导入的裂变任务（已经出过方案的）。
func (s *VariantService) ListFissionTasks(ctx context.Context, orgID uint, limit int) ([]modelResponse.FissionTaskOption, error) {
	options := make([]modelResponse.FissionTaskOption, 0)
	if limit <= 0 || limit > 100 {
		limit = 30
	}

	tasks := make([]mifModel.Task, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("org_id = ? AND status IN ?", orgID,
			[]string{mifModel.TaskStatusPlansReady, mifModel.TaskStatusGenerating, mifModel.TaskStatusCompleted}).
		Order("created_at DESC").Limit(limit).Find(&tasks).Error; err != nil {
		return options, fmt.Errorf("查询裂变任务失败: %w", err)
	}

	for _, task := range tasks {
		var ready int64
		if err := global.GVA_DB.WithContext(ctx).Model(&mifModel.Plan{}).
			Where("task_id = ? AND status = ? AND generated_asset_id IS NOT NULL",
				task.ID, mifModel.PlanStatusSucceeded).Count(&ready).Error; err != nil {
			return options, fmt.Errorf("统计裂变方案失败: taskId=%d %w", task.ID, err)
		}
		if ready == 0 {
			continue // 还没有出图的任务对测试台没有意义
		}
		options = append(options, modelResponse.FissionTaskOption{
			TaskID: task.ID, Direction: task.Direction, RulePack: task.RulePack,
			Status: task.Status, ReadyPlanCount: int(ready), CreatedAt: task.CreatedAt,
		})
	}
	return options, nil
}

// ListFissionPlans 列出某个裂变任务下已经成功出图的方案。
func (s *VariantService) ListFissionPlans(ctx context.Context, taskID, orgID uint) ([]modelResponse.FissionPlanOption, error) {
	options := make([]modelResponse.FissionPlanOption, 0)
	if err := ensureFissionTaskVisible(ctx, taskID, orgID); err != nil {
		return options, err
	}

	plans := make([]mifModel.Plan, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("task_id = ? AND org_id = ? AND status = ? AND generated_asset_id IS NOT NULL",
			taskID, orgID, mifModel.PlanStatusSucceeded).
		Order("position ASC").Find(&plans).Error; err != nil {
		return options, fmt.Errorf("查询裂变方案失败: %w", err)
	}

	for _, plan := range plans {
		options = append(options, modelResponse.FissionPlanOption{
			PlanID: plan.ID, Position: plan.Position, Title: plan.Title,
			NewFormula: plan.NewFormula, Inherited: plan.Inherited, Changed: plan.Changed,
			TargetsWeakness: plan.TargetsWeakness, GeneratedAssetID: *plan.GeneratedAssetID,
		})
	}
	return options, nil
}

// ImportFissionPlans 把选中的裂变方案变成实验版本。
//
// 单变量纪律在这里落地，而不是在裂变那一侧：
// 裂变的职责就是发散（一个方案同时改场景、文案、层级很正常），
// 收敛必须发生在上测试台之前——使用者要说清这一版到底在测哪一项，
// 说不清就记 compound，日后结论只能说「复合结构方向」。
func (s *VariantService) ImportFissionPlans(ctx context.Context, req modelRequest.ImportFissionPlansRequest, ownerID, orgID uint) (int, error) {
	experiment, err := Service.ExperimentService.FindExperiment(ctx, req.ExperimentID, orgID)
	if err != nil {
		return 0, err
	}
	if experiment.Status == model.ExperimentStatusSettled {
		return 0, errors.New("已结单的实验不能再加版本")
	}

	imported := 0
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range req.Plans {
			if err := validateSingleVariable(item.Role, item.ChangedElement, item.FixedElements); err != nil {
				return fmt.Errorf("方案 %d: %w", item.PlanID, err)
			}

			var plan mifModel.Plan
			if err := tx.Where("id = ? AND org_id = ?", item.PlanID, orgID).First(&plan).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("裂变方案不存在或无权访问: planId=%d", item.PlanID)
				}
				return fmt.Errorf("查询裂变方案失败: planId=%d %w", item.PlanID, err)
			}
			if plan.GeneratedAssetID == nil {
				return fmt.Errorf("裂变方案 %d 还没有出图，不能上测试台", item.PlanID)
			}

			var duplicate int64
			if err := tx.Model(&model.Variant{}).
				Where("experiment_id = ? AND source_plan_id = ?", req.ExperimentID, plan.ID).
				Count(&duplicate).Error; err != nil {
				return fmt.Errorf("检查重复导入失败: planId=%d %w", item.PlanID, err)
			}
			if duplicate > 0 {
				return fmt.Errorf("裂变方案 %d 已经在这轮实验里了，不能重复导入", item.PlanID)
			}

			if err := ensureSingleControl(tx, req.ExperimentID, item.Role); err != nil {
				return err
			}
			position, err := nextPosition(tx, req.ExperimentID)
			if err != nil {
				return err
			}
			fixed, err := marshalJSON(nonNilStrings(item.FixedElements))
			if err != nil {
				return fmt.Errorf("序列化固定项失败: %w", err)
			}

			evidence := model.EvidenceLevelCompound
			if item.SingleVariable {
				evidence = model.EvidenceLevelSingle
			}
			taskID := plan.TaskID
			variant := model.Variant{
				OrgID: ptrUint(orgID), OwnerID: ownerID, ExperimentID: req.ExperimentID,
				Position: position, Label: strings.TrimSpace(item.Label), Role: item.Role,
				AssetID: *plan.GeneratedAssetID, SourcePlanID: &plan.ID, SourceTaskID: &taskID,
				InheritedFromRef: plan.Inherited, ChangedFromRef: plan.Changed,
				SourceImagePrompt: plan.ImagePrompt,
				ChangedElement:    item.ChangedElement, ChangedDetail: strings.TrimSpace(item.ChangedDetail),
				FixedElements: fixed, EvidenceLevel: evidence,
				Status: model.VariantStatusDraft, Verdict: model.VerdictPending,
				GuardrailResult: model.GuardrailMissing,
			}
			if err := tx.Create(&variant).Error; err != nil {
				return fmt.Errorf("导入裂变方案失败: planId=%d %w", item.PlanID, err)
			}
			imported++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return imported, nil
}

func ensureFissionTaskVisible(ctx context.Context, taskID, orgID uint) error {
	var task mifModel.Task
	if err := global.GVA_DB.WithContext(ctx).
		Where("id = ? AND org_id = ?", taskID, orgID).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("裂变任务不存在或无权访问: taskId=%d", taskID)
		}
		return fmt.Errorf("查询裂变任务失败: %w", err)
	}
	return nil
}
