package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ReserveAIPoints debits the exact configured image price before a provider call.
// The company lock also serializes ordinary points operations and concurrent
// reservations. Even a zero-price call receives an idempotency record.
func ReserveAIPoints(ctx context.Context, orgID, userID uint, resourceKey, attemptKey, modelName string, points int) error {
	return reserveAIPoints(ctx, orgID, userID, resourceKey, attemptKey, modelName, points, "image")
}

// ReserveAITextPoints reserves the maximum text/vision request cost without
// recording an image or inventing token usage before the provider responds.
func ReserveAITextPoints(ctx context.Context, orgID, userID uint, resourceKey, attemptKey, modelName string, points int) error {
	return reserveAIPoints(ctx, orgID, userID, resourceKey, attemptKey, modelName, points, "token")
}

func reserveAIPoints(ctx context.Context, orgID, userID uint, resourceKey, attemptKey, modelName string, points int, unit string) error {
	if orgID == 0 || userID == 0 || resourceKey == "" || attemptKey == "" || points < 0 {
		return fmt.Errorf("AI 费用预留参数无效")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var org model.Organizational
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&org, orgID).Error; err != nil {
			return err
		}
		var existing int64
		if err := tx.Model(&model.AIPointsReservation{}).Where("org_id = ? AND (attempt_key = ? OR (resource_key = ? AND state <> ?))", orgID, attemptKey, resourceKey, "refunded").Count(&existing).Error; err != nil {
			return err
		}
		if existing != 0 {
			return fmt.Errorf("本结果已有调用或费用预留记录，请核对原任务后处理，禁止重复调用")
		}
		if org.PointsBalance < points {
			return fmt.Errorf("企业余额不足：本次需要 %d 分，当前 %d 分", points, org.PointsBalance)
		}
		var member model.MemberPoints
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("org_node_id = ? AND user_id = ?", orgID, userID).First(&member).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if member.PointsLimit > 0 && member.PointsUsed+points > member.PointsLimit {
			return fmt.Errorf("成员个人积分配额不足")
		}
		reservation := model.AIPointsReservation{OrgID: orgID, UserID: userID, ResourceKey: resourceKey, AttemptKey: attemptKey, ModelName: modelName, Points: points, Unit: unit, State: "reserved"}
		if err := tx.Create(&reservation).Error; err != nil {
			return err
		}
		if points == 0 {
			return nil
		}
		if err := changeReservedBalance(tx, &org, &reservation, -points, "AI费用预留"); err != nil {
			return err
		}
		return PointTransactionService.recordMemberUsage(tx, orgID, userID, points)
	})
}

// SettleAIPoints must run in the same transaction as the successful result write.
// It never debits again. An interrupted success transaction leaves a reservation
// that can be refunded, instead of a free succeeded result.
func SettleAIPoints(tx *gorm.DB, orgID uint, attemptKey string) error {
	updated := tx.Model(&model.AIPointsReservation{}).Where("org_id = ? AND attempt_key = ? AND state = ?", orgID, attemptKey, "reserved").Update("state", "settled")
	if updated.Error != nil {
		return updated.Error
	}
	if updated.RowsAffected != 1 {
		return fmt.Errorf("AI 费用预留不存在或已经结算")
	}
	return nil
}

// SettleAIPointsAmount finalizes an actual text/vision cost inside the caller's
// success transaction. It returns unused reserved balance and personal quota,
// and records the provider's actual usage even when no price adjustment is due.
func SettleAIPointsAmount(tx *gorm.DB, orgID uint, attemptKey string, actualPoints, promptTokens, completionTokens int) error {
	if tx == nil || orgID == 0 || attemptKey == "" || actualPoints < 0 || promptTokens < 0 || completionTokens < 0 {
		return fmt.Errorf("AI实际费用结算参数无效")
	}
	var org model.Organizational
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&org, orgID).Error; err != nil {
		return err
	}
	var reservation model.AIPointsReservation
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("org_id = ? AND attempt_key = ?", orgID, attemptKey).First(&reservation).Error; err != nil {
		return err
	}
	if reservation.State != "reserved" {
		return fmt.Errorf("AI费用预留不存在或已经结算")
	}
	if actualPoints > reservation.Points {
		return fmt.Errorf("AI实际费用 %d 分超过预留 %d 分，需要核对", actualPoints, reservation.Points)
	}
	difference := reservation.Points - actualPoints
	if err := changeReservedBalanceWithUsage(tx, &org, &reservation, difference, "AI实际费用结算", &promptTokens, &completionTokens); err != nil {
		return err
	}
	if difference > 0 {
		if err := refundReservedMemberUsage(tx, orgID, reservation.UserID, difference); err != nil {
			return err
		}
	}
	updated := tx.Model(&reservation).Where("state = ?", "reserved").Updates(map[string]any{"state": "settled", "points": actualPoints})
	if updated.Error != nil {
		return updated.Error
	}
	if updated.RowsAffected != 1 {
		return fmt.Errorf("AI费用预留不存在或已经结算")
	}
	return nil
}

// RefundAIPoints is idempotent and is also safe after successful settlement.
// Call it with an independent bounded context when the request was canceled.
func RefundAIPoints(ctx context.Context, orgID uint, attemptKey string) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var org model.Organizational
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&org, orgID).Error; err != nil {
			return err
		}
		var reservation model.AIPointsReservation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("org_id = ? AND attempt_key = ?", orgID, attemptKey).First(&reservation).Error; err != nil {
			return err
		}
		if reservation.State != "reserved" {
			return nil
		}
		if reservation.Points > 0 {
			if err := changeReservedBalance(tx, &org, &reservation, reservation.Points, "AI失败退回"); err != nil {
				return err
			}
			if err := refundReservedMemberUsage(tx, orgID, reservation.UserID, reservation.Points); err != nil {
				return err
			}
		}
		return tx.Model(&reservation).Update("state", "refunded").Error
	})
}

func changeReservedBalance(tx *gorm.DB, org *model.Organizational, reservation *model.AIPointsReservation, amount int, kind string) error {
	return changeReservedBalanceWithUsage(tx, org, reservation, amount, kind, nil, nil)
}

func refundReservedMemberUsage(tx *gorm.DB, orgID, userID uint, points int) error {
	return tx.Model(&model.MemberPoints{}).Where("org_node_id = ? AND user_id = ?", orgID, userID).
		Update("points_used", gorm.Expr("CASE WHEN points_used >= ? THEN points_used - ? ELSE 0 END", points, points)).Error
}

func changeReservedBalanceWithUsage(tx *gorm.DB, org *model.Organizational, reservation *model.AIPointsReservation, amount int, kind string, promptTokens, completionTokens *int) error {
	before, after := org.PointsBalance, org.PointsBalance+amount
	if err := tx.Model(org).Update("points_balance", after).Error; err != nil {
		return err
	}
	source, operatorType, operatorID := "visual_generation", "user", strconv.FormatUint(uint64(reservation.UserID), 10)
	unit, quantity := reservation.Unit, float64(1)
	if unit == "" {
		unit = "image"
	}
	if unit == "token" {
		quantity = 0
		if promptTokens != nil {
			quantity += float64(*promptTokens)
		}
		if completionTokens != nil {
			quantity += float64(*completionTokens)
		}
	}
	remarks := reservation.ResourceKey + "（预留成功后确认结算，失败退回；中断待核对）"
	return tx.Create(&model.PointTransaction{OrgNodeId: &reservation.OrgID, TransactionType: &kind, PointsChanged: &amount, BalanceBeforeTransaction: &before, BalanceAfterTransaction: &after, Source: &source, Remarks: &remarks, RelatedOrderId: &reservation.AttemptKey, OperatorType: &operatorType, OperatorId: &operatorID, ModelName: &reservation.ModelName, InputTokens: promptTokens, OutputTokens: completionTokens, Unit: &unit, Quantity: &quantity}).Error
}
