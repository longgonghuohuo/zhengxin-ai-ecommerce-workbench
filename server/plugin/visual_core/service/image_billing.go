package service

import (
	"context"
	"fmt"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ImageCharge struct {
	orgID      uint
	attemptKey string
}

// ReserveImage charges the actual model's configured price, never merely checks
// for a positive balance. Resource and attempt keys come from persisted task IDs.
func ReserveImage(ctx context.Context, orgID, userID uint, resourceKey string, version int, imageModel mmModel.Model) (*ImageCharge, error) {
	points, err := mmService.ImagePointsForModel(ctx, imageModel.ID, imageModel.Name, 1)
	if err != nil {
		return nil, fmt.Errorf("计算图片费用失败: %w", err)
	}
	key := fmt.Sprintf("%s:v%d", resourceKey, version)
	if err := orgService.ReserveAIPoints(ctx, orgID, userID, resourceKey, key, imageModel.Name, points); err != nil {
		return nil, err
	}
	return &ImageCharge{orgID: orgID, attemptKey: key}, nil
}

// SaveSuccess commits the result and its settlement together. Rollback leaves
// neither a succeeded result nor a settled charge.
func (c *ImageCharge) SaveSuccess(ctx context.Context, save func(*gorm.DB) error) error {
	// Once the provider returned an image and it entered the media library, a
	// worker deadline must not discard that result or turn it into a free retry.
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	return global.GVA_DB.WithContext(saveCtx).Transaction(func(tx *gorm.DB) error {
		if err := orgService.SettleAIPoints(tx, c.orgID, c.attemptKey); err != nil {
			return err
		}
		return save(tx)
	})
}

// Release is deferred immediately after ReserveImage. Settled charges are a
// no-op; all ordinary failure/cancel paths refund. A crash remains a visible
// reserved record and blocks automatic or manual duplicate calls for that slot.
func (c *ImageCharge) Release() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := orgService.RefundAIPoints(ctx, c.orgID, c.attemptKey); err != nil {
		global.GVA_LOG.Error("图片费用预留退回失败，需要对账", zap.Uint("orgID", c.orgID), zap.String("attemptKey", c.attemptKey), zap.Error(err))
		go func() {
			if _, sendErr := notify.Send(notify.SendInput{Title: "图片费用预留需要对账", Content: fmt.Sprintf("orgID=%d attempt=%s error=%s", c.orgID, c.attemptKey, err), Level: notify.LevelError, DedupKey: "image-reservation:" + c.attemptKey, DedupWindowSec: 600}); sendErr != nil {
				global.GVA_LOG.Error("发送图片对账告警失败", zap.String("attemptKey", c.attemptKey), zap.Error(sendErr))
			}
		}()
	}
}
