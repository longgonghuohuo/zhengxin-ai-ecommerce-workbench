package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model/request"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type IntakeService struct{}

// CreateIntake 收下一次进料。
//
// 对话框负责收，这里只负责落库 + 投递解析任务。
// 解析结果不会直接入库——必须走 ConfirmIntake，由人过一眼数字才算数。
func (s *IntakeService) CreateIntake(ctx context.Context, req modelRequest.CreateIntakeRequest, fileName string, fileContent []byte, ownerID, orgID uint) (*model.Intake, error) {
	if ownerID == 0 || orgID == 0 {
		return nil, errors.New("缺少用户或组织信息")
	}
	if req.Kind == model.IntakeKindExcel {
		if len(fileContent) == 0 {
			return nil, errors.New("没有收到表格文件")
		}
		// 解析器只认 xlsx（zip 容器，magic 为 PK）。CSV 和老的 .xls 二进制格式都读不了，
		// 在这里挡掉，好过让用户等一轮异步任务再收到一句「打开表格失败」。
		if len(fileContent) < 2 || fileContent[0] != 'P' || fileContent[1] != 'K' {
			return nil, errors.New("只支持 .xlsx 格式的表格，CSV 与旧版 .xls 请先另存为 .xlsx")
		}
	}
	if req.Kind == model.IntakeKindText && strings.TrimSpace(req.RawText) == "" {
		return nil, errors.New("没有收到任何文本内容")
	}

	intake := model.Intake{
		OrgID: ptrUint(orgID), OwnerID: ownerID, ProductID: req.ProductID,
		Kind: req.Kind, RawFileName: fileName, RawFile: fileContent,
		RawText: req.RawText, Status: model.IntakeStatusParsing,
	}
	if err := global.GVA_DB.WithContext(ctx).Create(&intake).Error; err != nil {
		return nil, fmt.Errorf("创建进料记录失败: %w", err)
	}

	if req.Kind != model.IntakeKindExcel {
		// 非表格进料没有需要对账的数字，直接进入待确认，由前端展示原文让人核对。
		if err := global.GVA_DB.WithContext(ctx).Model(&model.Intake{}).
			Where("id = ?", intake.ID).Update("status", model.IntakeStatusAwaitingConfim).Error; err != nil {
			return nil, fmt.Errorf("更新进料状态失败: %w", err)
		}
		intake.Status = model.IntakeStatusAwaitingConfim
		return &intake, nil
	}

	if err := enqueueAsync(ParseIntakeTaskType, intake.ID, intake.QueueVersion, orgID, 6*time.Minute); err != nil {
		markIntakeFailed(intake.ID, orgID, err)
		return nil, err
	}
	return &intake, nil
}

func (s *IntakeService) FindIntake(ctx context.Context, id, orgID uint) (*model.Intake, error) {
	var intake model.Intake
	if err := global.GVA_DB.WithContext(ctx).
		Omit("raw_file").Where("id = ? AND org_id = ?", id, orgID).First(&intake).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("进料记录不存在: id=%d", id)
		}
		return nil, fmt.Errorf("查询进料记录失败: %w", err)
	}
	return &intake, nil
}

func (s *IntakeService) GetIntakeList(ctx context.Context, req modelRequest.IntakeListSearch, orgID uint) ([]model.Intake, int64, error) {
	intakes := make([]model.Intake, 0)
	var total int64

	// 原始文件可能有上百兆，列表一律不带它。
	query := global.GVA_DB.WithContext(ctx).Model(&model.Intake{}).Omit("raw_file").Where("org_id = ?", orgID)
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if err := query.Count(&total).Error; err != nil {
		return intakes, 0, fmt.Errorf("统计进料记录失败: %w", err)
	}
	if err := query.Scopes(req.Paginate()).Order("created_at DESC").Find(&intakes).Error; err != nil {
		return intakes, 0, fmt.Errorf("查询进料列表失败: %w", err)
	}
	return intakes, total, nil
}

// ConfirmIntake 是「数字必须过人眼」这条规矩的落点。
// 只有走过这个接口，解析结果才会变成真正的实验与版本记录。
func (s *IntakeService) ConfirmIntake(ctx context.Context, req modelRequest.ConfirmIntakeRequest, ownerID, orgID uint) (int, error) {
	intake, err := s.FindIntake(ctx, req.ID, orgID)
	if err != nil {
		return 0, err
	}
	if intake.Status != model.IntakeStatusAwaitingConfim {
		return 0, fmt.Errorf("当前进料状态为 %s，只有待确认的进料可以入库", intake.Status)
	}
	product, err := Service.ProductService.FindProduct(ctx, req.ProductID, orgID)
	if err != nil {
		return 0, err
	}

	parsed := unmarshalJSON(intake.ParsedResult, model.IntakeParsedResult{})
	if len(parsed.Experiments) == 0 {
		return 0, errors.New("这次进料没有解析出任何实验，无法入库")
	}

	created := 0
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, parsedExperiment := range parsed.Experiments {
			experiment := model.Experiment{
				OrgID: ptrUint(orgID), OwnerID: ownerID, ProductID: &product.ID,
				Name:        fallbackString(parsedExperiment.Name, "未命名实验"),
				Hypothesis:  fallbackString(parsedExperiment.Analysis, "由历史数据导入，未记录当时的主假设"),
				WindowStart: parsedExperiment.WindowStart, WindowEnd: parsedExperiment.WindowEnd,
				MinDays: model.MinDaysDefault, Status: model.ExperimentStatusRunning,
			}
			if err := tx.Create(&experiment).Error; err != nil {
				return fmt.Errorf("导入实验失败: name=%s %w", parsedExperiment.Name, err)
			}

			for position, parsedVariant := range parsedExperiment.Variants {
				variant := model.Variant{
					OrgID: ptrUint(orgID), OwnerID: ownerID, ExperimentID: experiment.ID,
					Position: position + 1, Label: parsedVariant.Label, Role: parsedVariant.Role,
					AssetID:      parsedVariant.AssetID,
					ImpressionPV: parsedVariant.ImpressionPV, ImpressionUV: parsedVariant.ImpressionUV,
					ClickPV: parsedVariant.ClickPV, ClickUV: parsedVariant.ClickUV,
					MetricSource: "import", Status: model.VariantStatusInTest,
					Verdict: model.VerdictPending, GuardrailResult: model.GuardrailMissing,
					// 历史导入的版本没有单变量声明——当时就没按单变量做，
					// 所以一律记 compound，结论只能说复合结构方向。
					EvidenceLevel: model.EvidenceLevelCompound, FixedElements: emptyJSONArray(),
				}
				if parsedVariant.ImpressionUV > 0 {
					variant.Uctr = parsedVariant.ClickUV / parsedVariant.ImpressionUV
					now := time.Now()
					variant.MetricFilledAt = &now
				}
				if err := tx.Create(&variant).Error; err != nil {
					return fmt.Errorf("导入实验版本失败: label=%s %w", parsedVariant.Label, err)
				}
				created++
			}
		}

		now := time.Now()
		result := tx.Model(&model.Intake{}).
			Where("id = ? AND org_id = ? AND status = ?", req.ID, orgID, model.IntakeStatusAwaitingConfim).
			Updates(map[string]any{
				"status": model.IntakeStatusConfirmed, "confirmed_by": ownerID,
				"confirmed_at": &now, "product_id": &product.ID,
			})
		if result.Error != nil {
			return fmt.Errorf("更新进料确认状态失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return errors.New("更新进料确认状态失败: 该进料已被其它请求处理")
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return created, nil
}

// HandleParseTask 解析表格：还原数据、还原图片、出问题清单，然后停下来等人确认。
func (s *IntakeService) HandleParseTask(ctx context.Context, task *asynq.Task) error {
	var payload asyncPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("解析进料任务失败: %w", err)
	}
	intake, err := claimIntake(ctx, payload.ID)
	if err != nil {
		return err
	}
	if intake == nil {
		return nil
	}

	if err := s.parse(ctx, intake); err != nil {
		markIntakeFailed(intake.ID, *intake.OrgID, err)
		logError("进料解析失败",
			zap.Uint("intakeId", intake.ID), zap.String("fileName", intake.RawFileName),
			zap.String("error", err.Error()))
		notifyFailure("推广图实验进料解析失败",
			fmt.Sprintf("intakeId=%d file=%s error=%s", intake.ID, intake.RawFileName, safeError(err)),
			fmt.Sprintf("promo-image-experiment:parse-fail:%d", intake.ID))
		return err
	}
	return nil
}

func (s *IntakeService) parse(ctx context.Context, intake *model.Intake) error {
	orgID := *intake.OrgID
	result, issues, media, err := ParseWorkbook(intake.RawFile)
	if err != nil {
		return err
	}

	collectionID, err := ensureCollection(ctx, intakeCollectionName, "推广图裂变实验导入的历史主图", orgID, intake.OwnerID)
	if err != nil {
		return err
	}

	// 图片按引用去重后统一入素材库，同一张图在多行里复用同一个 assetID。
	assetByRef := map[string]uint{}
	for ref, content := range media {
		asset, _, err := registerAsset(content, detectImageMIME(content), "promo-history", collectionID, intake.OwnerID, orgID)
		if err != nil {
			issues = append(issues, model.IntakeIssue{
				Kind: model.IssueUnmappedImage, Row: 0,
				Detail: fmt.Sprintf("图片 %s 写入素材库失败：%s", ref, err.Error()),
			})
			continue
		}
		assetByRef[ref] = asset.ID
	}
	for i := range result.Experiments {
		for j := range result.Experiments[i].Variants {
			if assetID, ok := assetByRef[result.Experiments[i].Variants[j].ImageRef]; ok {
				result.Experiments[i].Variants[j].AssetID = assetID
			}
		}
	}

	parsedJSON, err := marshalJSON(result)
	if err != nil {
		return fmt.Errorf("序列化解析结果失败: %w", err)
	}
	issuesJSON, err := marshalJSON(issues)
	if err != nil {
		return fmt.Errorf("序列化问题清单失败: %w", err)
	}

	updates := map[string]any{
		"parsed_result": parsedJSON, "issues": issuesJSON,
		"status": model.IntakeStatusAwaitingConfim, "error_message": "",
		"raw_file": nil, // 解析完就丢掉原始文件，避免大文件长期占库
	}
	if err := global.GVA_DB.WithContext(ctx).Model(&model.Intake{}).
		Where("id = ? AND org_id = ?", intake.ID, orgID).Updates(updates).Error; err != nil {
		return fmt.Errorf("保存解析结果失败: %w", err)
	}
	return nil
}

func claimIntake(ctx context.Context, id uint) (*model.Intake, error) {
	var intake model.Intake
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&intake).Error; err != nil {
			return fmt.Errorf("领取进料解析任务失败: %w", err)
		}
		if intake.Status != model.IntakeStatusParsing {
			intake.ID = 0
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if intake.ID == 0 || intake.OrgID == nil {
		return nil, nil
	}
	return &intake, nil
}

func markIntakeFailed(id, orgID uint, cause error) {
	if err := global.GVA_DB.Model(&model.Intake{}).Where("id = ? AND org_id = ?", id, orgID).
		Updates(map[string]any{
			"status": model.IntakeStatusFailed, "error_message": safeError(cause),
		}).Error; err != nil {
		logError("记录进料失败状态失败",
			zap.Uint("intakeId", id), zap.Uint("orgId", orgID), zap.String("error", err.Error()))
	}
}

// detectImageMIME 按文件头判断图片类型，不信任源表里的扩展名。
func detectImageMIME(content []byte) string {
	switch {
	case len(content) > 8 && string(content[1:4]) == "PNG":
		return "image/png"
	case len(content) > 12 && string(content[8:12]) == "WEBP":
		return "image/webp"
	default:
		return "image/jpeg"
	}
}

func fallbackString(value, fallback string) string {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		return truncate(trimmed, 250)
	}
	return fallback
}

func emptyJSONArray() []byte {
	return []byte("[]")
}
