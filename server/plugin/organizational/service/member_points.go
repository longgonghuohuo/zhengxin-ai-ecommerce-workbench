package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SetMemberPointsLimit 设置成员个人消耗上限(0=不限)。
// 软删除安全：用 Unscoped 复活历史行，避免撞 (org_node_id,user_id) 唯一索引。
func (s *pointTransactionService) SetMemberPointsLimit(ctx context.Context, orgNodeId, userId uint, limit int) error {
	if limit < 0 {
		return errors.New("积分上限不能为负数")
	}
	if orgNodeId == 0 || userId == 0 {
		return errors.New("组织节点与成员不能为空")
	}

	var mp model.MemberPoints
	err := global.GVA_DB.WithContext(ctx).Unscoped().
		Where("org_node_id = ? AND user_id = ?", orgNodeId, userId).
		First(&mp).Error
	if err == nil {
		// 复活并更新上限（不动已用）
		return global.GVA_DB.WithContext(ctx).Unscoped().
			Model(&model.MemberPoints{}).
			Where("id = ?", mp.ID).
			Updates(map[string]interface{}{"points_limit": limit, "deleted_at": nil}).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	row := model.MemberPoints{OrgNodeId: &orgNodeId, UserId: &userId, PointsLimit: limit, PointsUsed: 0}
	return global.GVA_DB.WithContext(ctx).Create(&row).Error
}

// ResetMemberPointsUsed 重置成员已用积分为 0。
func (s *pointTransactionService) ResetMemberPointsUsed(ctx context.Context, orgNodeId, userId uint) error {
	if orgNodeId == 0 || userId == 0 {
		return errors.New("组织节点与成员不能为空")
	}
	return global.GVA_DB.WithContext(ctx).Unscoped().
		Model(&model.MemberPoints{}).
		Where("org_node_id = ? AND user_id = ?", orgNodeId, userId).
		Update("points_used", 0).Error
}

// GetMemberPointsList 列出某团队成员及其配额(上限/已用/剩余)。
func (s *pointTransactionService) GetMemberPointsList(ctx context.Context, orgNodeId uint) ([]response.MemberPointsItem, error) {
	db := global.GVA_DB.WithContext(ctx)

	// 1. 取该节点的成员
	var members []model.OrgOrganizationalUser
	if err := db.Preload("User").Preload("Authority").
		Where("org_id = ?", orgNodeId).Find(&members).Error; err != nil {
		return nil, err
	}

	// 2. 取该节点的配额行，按 userId 建索引
	var quotas []model.MemberPoints
	if err := db.Where("org_node_id = ?", orgNodeId).Find(&quotas).Error; err != nil {
		return nil, err
	}
	qmap := make(map[uint]model.MemberPoints, len(quotas))
	for _, q := range quotas {
		if q.UserId != nil {
			qmap[*q.UserId] = q
		}
	}

	// 3. 合并
	list := make([]response.MemberPointsItem, 0, len(members))
	for _, m := range members {
		if m.UserID == nil {
			continue
		}
		item := response.MemberPointsItem{UserId: *m.UserID, PointsRemaining: -1}
		if m.User != nil {
			item.UserName = m.User.Username
			item.NickName = m.User.NickName
		}
		if m.Authority != nil {
			item.AuthorityName = m.Authority.AuthorityName
		}
		if q, ok := qmap[*m.UserID]; ok {
			item.PointsLimit = q.PointsLimit
			item.PointsUsed = q.PointsUsed
			if q.PointsLimit > 0 {
				item.Limited = true
				item.PointsRemaining = q.PointsLimit - q.PointsUsed
			}
		}
		list = append(list, item)
	}
	return list, nil
}

// recordMemberUsage 在扣费事务内“只记账、不拦截”地累加成员已用量。
// 设计(修复审查 P1)：因 AI 消耗均为 best-effort 后置扣费(操作已完成),此处即便超过个人上限
// 也绝不返回业务错误——否则会回滚团队池扣费与流水,使超额成员获得免费且无审计的用量。
// 故始终累加 used(允许 used 超过 limit,前端以红色“剩 -N”展示超额),真正的硬拦截由
// 调用方在“操作发生前”调用 CheckMemberQuota 完成。仅在 DB 写入失败时返回 error。
// 无配额行视为不限上限,但仍建行记录用量(便于按人统计)。必须在调用方事务 tx 内执行。
func (s *pointTransactionService) recordMemberUsage(tx *gorm.DB, orgNodeId, userId uint, points int) error {
	var mp model.MemberPoints
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("org_node_id = ? AND user_id = ?", orgNodeId, userId).
		First(&mp).Error
	if err == nil {
		return tx.Model(&model.MemberPoints{}).
			Where("id = ?", mp.ID).
			Update("points_used", gorm.Expr("points_used + ?", points)).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	// 无配额行：不限上限，建行记录用量（OnConflict 兜并发，复活历史软删行）
	newRow := model.MemberPoints{OrgNodeId: &orgNodeId, UserId: &userId, PointsLimit: 0, PointsUsed: points}
	return tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "org_node_id"}, {Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"points_used": gorm.Expr("org_member_points.points_used + ?", points),
			"deleted_at":  nil,
		}),
	}).Create(&newRow).Error
}

// CheckMemberQuota 只读前置校验：成员本次消耗是否会超过个人上限。
// 这是“真正的硬拦截”入口——AI 消耗插件应在“执行操作之前”调用它，
// 返回 error 即应中止本次操作(而非事后 best-effort 扣费时再拦,那时已无法撤销操作)。
// 无配额行 / PointsLimit==0 视为不限,返回 nil。
func (s *pointTransactionService) CheckMemberQuota(ctx context.Context, orgNodeId, userId uint, points int) error {
	if orgNodeId == 0 || userId == 0 || points <= 0 {
		return nil
	}
	var mp model.MemberPoints
	err := global.GVA_DB.WithContext(ctx).
		Where("org_node_id = ? AND user_id = ?", orgNodeId, userId).
		First(&mp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil // 未设个人上限
	}
	if err != nil {
		return err
	}
	if mp.PointsLimit > 0 && mp.PointsUsed+points > mp.PointsLimit {
		return fmt.Errorf("成员个人积分配额不足：上限 %d，已用 %d，本次需 %d", mp.PointsLimit, mp.PointsUsed, points)
	}
	return nil
}
