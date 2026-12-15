package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	orgRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

const (
	imageBillingErrorPointsUnavailable  = "points_unavailable"
	imageBillingErrorDeductionFailed    = "deduction_failed"
	imageBillingErrorOutcomeUnknown     = "outcome_unknown"
	imageBillingErrorContextMissing     = "billing_context_missing"
	imageBillingErrorStatePersistFailed = "state_persist_failed"
	imageBillingErrorKeyConflict        = "idempotency_key_conflict"
	imageBillingErrorNotChargeable      = "not_chargeable"
	imageBillingUnknownAfter            = 5 * time.Minute
)

type imageBillingGateway interface {
	ImagePoints(ctx context.Context, modelID uint, modelName string, count int) (int, error)
	Deduct(ctx context.Context, req orgRequest.PointsRequest) error
	FindCharge(ctx context.Context, orgID uint, orderID string) (points int, found bool, err error)
}

type productionImageBillingGateway struct{}

func (productionImageBillingGateway) ImagePoints(ctx context.Context, modelID uint, modelName string, count int) (int, error) {
	return mmService.ImagePointsForModel(ctx, modelID, canonicalMediaModel(modelName), count)
}

func (productionImageBillingGateway) Deduct(_ context.Context, req orgRequest.PointsRequest) error {
	return orgService.Service.Organizational.DeductPoints(req)
}

func (productionImageBillingGateway) FindCharge(ctx context.Context, orgID uint, orderID string) (int, bool, error) {
	var rows []orgModel.PointTransaction
	if err := global.GVA_DB.WithContext(ctx).
		Select("points_changed").
		Where("org_node_id = ? AND related_order_id = ? AND source = ?", orgID, orderID, PointSourceImage).
		Find(&rows).Error; err != nil {
		return 0, false, err
	}
	points := 0
	foundDebit := false
	for i := range rows {
		if rows[i].PointsChanged != nil && *rows[i].PointsChanged < 0 {
			foundDebit = true
			points += -*rows[i].PointsChanged
		}
	}
	// A credit/refund or unrelated non-debit row with the same business key is not
	// proof that the original charge committed. Only immutable negative ledger rows
	// may reconcile an ambiguous debit as succeeded.
	return points, foundDebit, nil
}

type imageBillingError struct {
	code  string
	cause error
}

func (e *imageBillingError) Error() string { return "image billing failed: " + e.code }
func (e *imageBillingError) Unwrap() error { return e.cause }

func imageBillingFailureCode(err error) string {
	var target *imageBillingError
	if errors.As(err, &target) {
		return target.code
	}
	return imageBillingErrorOutcomeUnknown
}

func imageBillingOrderID(aiImageID uint) string {
	return fmt.Sprintf("ai-image:%d", aiImageID)
}

func imageBillingGatewayOrDefault(gateway imageBillingGateway) imageBillingGateway {
	if gateway == nil {
		return productionImageBillingGateway{}
	}
	return gateway
}

func calculateImageBillingSnapshot(ctx context.Context, aiImage *model.AiImage, count int, gateway imageBillingGateway) (int, int, error) {
	if count <= 0 {
		count = 1
	}
	modelID := uint(0)
	if aiImage != nil && aiImage.ModelID != nil {
		modelID = *aiImage.ModelID
	}
	modelName := ""
	if aiImage != nil {
		modelName = aiImage.Model
	}
	points, err := imageBillingGatewayOrDefault(gateway).ImagePoints(ctx, modelID, modelName, count)
	if err != nil {
		return count, 0, err
	}
	if points < 0 {
		return count, 0, errors.New("图片计费积分不能为负数")
	}
	return count, points, nil
}

// ensureImageBillingSnapshot durably freezes quantity and price before any debit.
// A zero quantity means legacy/unprepared; intended points may legitimately be zero.
func ensureImageBillingSnapshot(ctx context.Context, aiImage *model.AiImage, count int, gateway imageBillingGateway) error {
	if aiImage == nil || aiImage.ID == 0 {
		return errors.New("image billing task is unavailable")
	}
	if aiImage.BillingQuantity > 0 {
		return nil
	}
	quantity, points, err := calculateImageBillingSnapshot(ctx, aiImage, count, gateway)
	if err != nil {
		return err
	}
	claim := global.GVA_DB.WithContext(ctx).Model(&model.AiImage{}).
		Where("id = ? AND billing_quantity = 0", aiImage.ID).
		Updates(map[string]any{
			"billing_quantity":        quantity,
			"billing_intended_points": points,
		})
	if claim.Error != nil {
		return fmt.Errorf("保存图片计费快照失败: %w", claim.Error)
	}
	if claim.RowsAffected == 1 {
		aiImage.BillingQuantity = quantity
		aiImage.BillingIntendedPoints = points
		return nil
	}
	var stored model.AiImage
	if err := global.GVA_DB.WithContext(ctx).First(&stored, aiImage.ID).Error; err != nil {
		return fmt.Errorf("读取图片计费快照失败: %w", err)
	}
	if stored.BillingQuantity <= 0 {
		return errors.New("图片计费快照未能持久化")
	}
	aiImage.BillingQuantity = stored.BillingQuantity
	aiImage.BillingIntendedPoints = stored.BillingIntendedPoints
	return nil
}

func beginImageBillingAttempt(ctx context.Context, aiImage *model.AiImage) error {
	now := time.Now()
	if err := global.GVA_DB.WithContext(ctx).Model(&model.AiImage{}).Where("id = ?", aiImage.ID).
		Updates(map[string]any{
			"billing_status":       model.BillingProcessing,
			"billing_attempted_at": now,
			"billing_error_code":   "",
		}).Error; err != nil {
		return err
	}
	aiImage.BillingStatus = model.BillingProcessing
	aiImage.BillingAttemptedAt = &now
	aiImage.BillingErrorCode = ""
	return nil
}

func persistImageBillingOutcome(aiImage *model.AiImage, status string, points int, code string) error {
	if aiImage == nil || aiImage.ID == 0 {
		return errors.New("image billing task is unavailable")
	}
	updates := map[string]any{
		"billing_status":     status,
		"charged_points":     points,
		"billing_error_code": code,
		"billed_at":          nil,
	}
	var billedAt *time.Time
	if status == model.BillingSucceeded {
		now := time.Now()
		billedAt = &now
		updates["billed_at"] = billedAt
	}
	if err := global.GVA_DB.Model(&model.AiImage{}).Where("id = ?", aiImage.ID).Updates(updates).Error; err != nil {
		return err
	}
	aiImage.BillingStatus = status
	aiImage.ChargedPoints = points
	aiImage.BillingErrorCode = code
	aiImage.BilledAt = billedAt
	return nil
}

// settleImageBilling safely ensures the stable related-order debit. The
// organizational ledger serializes each organization row and treats an exact
// replay as success, so a crash after commit but before this task is updated can
// be recovered without charging twice.
func settleImageBilling(ctx context.Context, aiImage *model.AiImage, count int, gateway imageBillingGateway) error {
	gateway = imageBillingGatewayOrDefault(gateway)
	if aiImage == nil || aiImage.OrgID == nil || *aiImage.OrgID == 0 || aiImage.CreatedBy == nil {
		err := &imageBillingError{code: imageBillingErrorContextMissing, cause: errors.New("billing context missing")}
		if aiImage != nil {
			if persistErr := persistImageBillingOutcome(aiImage, model.BillingFailed, 0, err.code); persistErr != nil {
				return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
			}
		}
		return err
	}
	if aiImage.BillingStatus == model.BillingSucceeded {
		return nil
	}
	if err := ensureImageBillingSnapshot(ctx, aiImage, count, gateway); err != nil {
		billingErr := &imageBillingError{code: imageBillingErrorPointsUnavailable, cause: err}
		if persistErr := persistImageBillingOutcome(aiImage, model.BillingFailed, 0, billingErr.code); persistErr != nil {
			return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
		}
		return billingErr
	}
	count = aiImage.BillingQuantity
	points := aiImage.BillingIntendedPoints
	if points <= 0 {
		if err := persistImageBillingOutcome(aiImage, model.BillingSucceeded, 0, ""); err != nil {
			return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: err}
		}
		return nil
	}

	orderID := imageBillingOrderID(aiImage.ID)
	ledgerPoints, found, lookupErr := gateway.FindCharge(ctx, *aiImage.OrgID, orderID)
	if lookupErr != nil {
		billingErr := &imageBillingError{code: imageBillingErrorOutcomeUnknown, cause: lookupErr}
		if persistErr := persistImageBillingOutcome(aiImage, model.BillingUnknown, 0, billingErr.code); persistErr != nil {
			return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
		}
		return billingErr
	}
	if found {
		if ledgerPoints != points {
			billingErr := &imageBillingError{code: imageBillingErrorKeyConflict, cause: orgService.ErrPointsIdempotencyConflict}
			if persistErr := persistImageBillingOutcome(aiImage, model.BillingUnknown, ledgerPoints, billingErr.code); persistErr != nil {
				return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
			}
			return billingErr
		}
		if persistErr := persistImageBillingOutcome(aiImage, model.BillingSucceeded, ledgerPoints, ""); persistErr != nil {
			return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
		}
		return nil
	}
	if err := beginImageBillingAttempt(ctx, aiImage); err != nil {
		return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: err}
	}
	err := gateway.Deduct(ctx, orgRequest.PointsRequest{
		OrgNodeId:       *aiImage.OrgID,
		Points:          points,
		TransactionType: PointTxnImage,
		Remarks:         imageBillingRemarks(aiImage),
		OperatorID:      *aiImage.CreatedBy,
		OperatorType:    "user",
		Source:          PointSourceImage,
		RelatedOrderId:  orderID,
		ModelName:       aiImage.Model,
		Quantity:        float64(count),
		Unit:            "image",
	})
	if err == nil {
		if persistErr := persistImageBillingOutcome(aiImage, model.BillingSucceeded, points, ""); persistErr != nil {
			return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
		}
		return nil
	}

	ledgerPoints, found, lookupErr = gateway.FindCharge(ctx, *aiImage.OrgID, orderID)
	if lookupErr != nil {
		billingErr := &imageBillingError{code: imageBillingErrorOutcomeUnknown, cause: lookupErr}
		if persistErr := persistImageBillingOutcome(aiImage, model.BillingUnknown, 0, billingErr.code); persistErr != nil {
			return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
		}
		return billingErr
	}
	if found && ledgerPoints == points {
		if persistErr := persistImageBillingOutcome(aiImage, model.BillingSucceeded, ledgerPoints, ""); persistErr != nil {
			return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
		}
		return nil
	}
	if found {
		billingErr := &imageBillingError{code: imageBillingErrorKeyConflict, cause: orgService.ErrPointsIdempotencyConflict}
		if persistErr := persistImageBillingOutcome(aiImage, model.BillingUnknown, ledgerPoints, billingErr.code); persistErr != nil {
			return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
		}
		return billingErr
	}

	billingErr := &imageBillingError{code: imageBillingErrorDeductionFailed, cause: err}
	if persistErr := persistImageBillingOutcome(aiImage, model.BillingFailed, 0, billingErr.code); persistErr != nil {
		return &imageBillingError{code: imageBillingErrorStatePersistFailed, cause: persistErr}
	}
	return billingErr
}

// reconcileImageBilling is deliberately read-only with respect to the points ledger.
func reconcileImageBilling(ctx context.Context, aiImageID uint, gateway imageBillingGateway, now time.Time) error {
	gateway = imageBillingGatewayOrDefault(gateway)
	var aiImage model.AiImage
	if err := global.GVA_DB.WithContext(ctx).First(&aiImage, aiImageID).Error; err != nil {
		return err
	}
	if aiImage.BillingStatus != model.BillingProcessing && aiImage.BillingStatus != model.BillingUnknown {
		return nil
	}
	if aiImage.OrgID == nil || *aiImage.OrgID == 0 {
		return persistImageBillingOutcome(&aiImage, model.BillingFailed, 0, imageBillingErrorContextMissing)
	}
	points, found, err := gateway.FindCharge(ctx, *aiImage.OrgID, imageBillingOrderID(aiImage.ID))
	if err == nil && found && points > 0 {
		return persistImageBillingOutcome(&aiImage, model.BillingSucceeded, points, "")
	}
	oldEnough := aiImage.BillingAttemptedAt == nil || !aiImage.BillingAttemptedAt.Add(imageBillingUnknownAfter).After(now)
	if !oldEnough {
		return err
	}
	code := imageBillingErrorOutcomeUnknown
	if err != nil {
		code = imageBillingErrorOutcomeUnknown
	}
	return persistImageBillingOutcome(&aiImage, model.BillingUnknown, 0, code)
}

func recoverImageBilling(ctx context.Context, aiImageID uint, gateway imageBillingGateway, now time.Time) error {
	gateway = imageBillingGatewayOrDefault(gateway)
	var aiImage model.AiImage
	if err := global.GVA_DB.WithContext(ctx).First(&aiImage, aiImageID).Error; err != nil {
		return err
	}
	if aiImage.BillingStatus != model.BillingProcessing && aiImage.BillingStatus != model.BillingUnknown {
		return nil
	}
	if aiImage.Status != model.StatusCompleted && aiImage.Status != model.StatusUnknown {
		return nil
	}
	if aiImage.BillingAttemptedAt != nil && aiImage.BillingAttemptedAt.Add(imageBillingUnknownAfter).After(now) {
		return nil
	}
	return settleImageBilling(ctx, &aiImage, aiImage.BillingQuantity, gateway)
}

func (s *AiImageService) recoverStaleImageBillings(ctx context.Context, now time.Time) error {
	rows := make([]model.AiImage, 0, 100)
	cutoff := now.Add(-imageBillingUnknownAfter)
	if err := global.GVA_DB.WithContext(ctx).
		Where("status IN ? AND billing_status IN ? AND (billing_attempted_at IS NULL OR billing_attempted_at <= ?)",
			[]string{model.StatusCompleted, model.StatusUnknown},
			[]string{model.BillingProcessing, model.BillingUnknown}, cutoff).
		Order("id ASC").Limit(100).Find(&rows).Error; err != nil {
		return fmt.Errorf("查询待恢复图片计费失败: %w", err)
	}
	for i := range rows {
		if err := recoverImageBilling(ctx, rows[i].ID, s.billingGateway, now); err != nil {
			reportImageBillingFailure(&rows[i], err)
		}
	}
	return nil
}

// RecoverStaleImageBillingOnStartup closes the crash window between persisting
// BillingProcessing and recording the stable ledger debit.
func (s *AiImageService) RecoverStaleImageBillingOnStartup() {
	if err := s.recoverStaleImageBillings(context.Background(), time.Now()); err != nil {
		global.GVA_LOG.Warn("启动时恢复图片计费失败", zap.Error(err))
	}
}

func reportImageBillingFailure(aiImage *model.AiImage, err error) {
	if aiImage == nil || err == nil {
		return
	}
	code := imageBillingFailureCode(err)
	global.GVA_LOG.Warn("AI image billing did not reach a confirmed success state",
		zap.Uint("aiImageId", aiImage.ID), zap.String("billingCode", code))
	orgID := uint(0)
	if aiImage.OrgID != nil {
		orgID = *aiImage.OrgID
	}
	go func() {
		_, _ = notify.Send(notify.SendInput{
			Title:          "AI 图片计费异常",
			Content:        fmt.Sprintf("aiImageId=%d org=%d code=%s", aiImage.ID, orgID, code),
			Level:          notify.LevelError,
			DedupKey:       fmt.Sprintf("ai-image-billing-%d", aiImage.ID),
			DedupWindowSec: 600,
		})
	}()
}
