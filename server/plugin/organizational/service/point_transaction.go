package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var PointTransactionService = new(pointTransactionService)

type pointTransactionService struct{}

// ErrPointsIdempotencyConflict means a caller reused an existing billing key
// with different debit semantics. The existing ledger remains authoritative and
// the conflicting request must not mutate either the balance or member usage.
var ErrPointsIdempotencyConflict = errors.New("积分扣减幂等键冲突")

func optionalStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optionalIntValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func optionalFloatValue(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

func sameDeductionSemantics(existing model.PointTransaction, req request.PointsRequest, operatorType, operatorID string) bool {
	return optionalIntValue(existing.PointsChanged) == -req.Points &&
		optionalStringValue(existing.TransactionType) == req.TransactionType &&
		optionalStringValue(existing.Remarks) == req.Remarks &&
		optionalStringValue(existing.OperatorType) == operatorType &&
		optionalStringValue(existing.OperatorId) == operatorID &&
		optionalStringValue(existing.ModelName) == req.ModelName &&
		optionalIntValue(existing.InputTokens) == req.InputTokens &&
		optionalIntValue(existing.OutputTokens) == req.OutputTokens &&
		optionalIntValue(existing.CachedTokens) == req.CachedTokens &&
		optionalFloatValue(existing.Quantity) == req.Quantity &&
		optionalStringValue(existing.Unit) == req.Unit
}

// checkExistingDeduction runs only after the organization row is locked. That
// database lock serializes all writers for one balance pool across processes, so
// two workers cannot both observe a missing ledger row and debit the same key.
func (s *pointTransactionService) checkExistingDeduction(tx *gorm.DB, req request.PointsRequest, operatorType, operatorID string) (bool, error) {
	if req.RelatedOrderId == "" {
		return false, nil
	}
	if req.Source == "" {
		return false, fmt.Errorf("%w: 已提供 relatedOrderId 但 source 为空", ErrPointsIdempotencyConflict)
	}
	rows := make([]model.PointTransaction, 0, 1)
	if err := tx.Unscoped().
		Where("org_node_id = ? AND source = ? AND related_order_id = ?", req.OrgNodeId, req.Source, req.RelatedOrderId).
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return false, fmt.Errorf("查询积分扣减幂等账失败: %w", err)
	}
	if len(rows) == 0 {
		return false, nil
	}
	if len(rows) != 1 || !sameDeductionSemantics(rows[0], req, operatorType, operatorID) {
		return true, fmt.Errorf("%w: org=%d source=%s relatedOrderId=%s", ErrPointsIdempotencyConflict, req.OrgNodeId, req.Source, req.RelatedOrderId)
	}
	return true, nil
}

// CreatePointTransaction 创建积分变动记录
func (s *pointTransactionService) CreatePointTransaction(ctx context.Context, pt *model.PointTransaction) (err error) {
	err = global.GVA_DB.Create(pt).Error
	return err
}

// DeletePointTransaction 删除积分变动记录
func (s *pointTransactionService) DeletePointTransaction(ctx context.Context, ID string) (err error) {
	err = global.GVA_DB.Delete(&model.PointTransaction{}, "id = ?", ID).Error
	return err
}

// DeletePointTransactionByIds 批量删除积分变动记录
func (s *pointTransactionService) DeletePointTransactionByIds(ctx context.Context, IDs []string) (err error) {
	err = global.GVA_DB.Delete(&[]model.PointTransaction{}, "id in ?", IDs).Error
	return err
}

// UpdatePointTransaction 更新积分变动记录
func (s *pointTransactionService) UpdatePointTransaction(ctx context.Context, pt model.PointTransaction) (err error) {
	err = global.GVA_DB.Model(&model.PointTransaction{}).Where("id = ?", pt.ID).Updates(&pt).Error
	return err
}

// GetPointTransaction 根据ID获取积分变动记录
func (s *pointTransactionService) GetPointTransaction(ctx context.Context, ID string) (pt model.PointTransaction, err error) {
	err = global.GVA_DB.Where("id = ?", ID).First(&pt).Error
	return
}

// GetPointTransactionInfoList 分页获取积分变动记录
func (s *pointTransactionService) GetPointTransactionInfoList(ctx context.Context, info request.PointTransactionSearch, orgNodeID uint) (list []model.PointTransaction, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&model.PointTransaction{})
	var pts []model.PointTransaction

	// 如果有条件搜索 下方会自动创建搜索语句
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}

	if orgNodeID != 0 {
		db = db.Where("org_node_id = ?", orgNodeID)
	} else {
		if info.OrgNodeId != nil && *info.OrgNodeId != 0 {
			db = db.Where("org_node_id = ?", *info.OrgNodeId)
		}
	}

	if info.TransactionType != nil && *info.TransactionType != "" {
		db = db.Where("transaction_type = ?", *info.TransactionType)
	}

	if info.OperatorId != nil && *info.OperatorId != "" {
		db = db.Where("operator_id = ?", *info.OperatorId)
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	// 按创建时间降序排序
	db = db.Order("created_at DESC")

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Find(&pts).Error
	return pts, total, err
}

// GetPointTransactionPublicDataSource 获取积分变动公共数据源
func (s *pointTransactionService) GetPointTransactionPublicDataSource(ctx context.Context) (res map[string][]map[string]any, err error) {
	res = make(map[string][]map[string]any)

	orgNodeId := make([]map[string]any, 0)
	global.GVA_DB.Table("org_org").Where("deleted_at IS NULL").Select("name as label,id as value").Scan(&orgNodeId)
	res["orgNodeId"] = orgNodeId
	return
}

// ModifyPoints 通用积分变动方法（使用请求结构体）
// 此方法允许通过统一的请求结构体来修改组织积分
// req: 包含所有必要参数的请求结构体
// isDeduct: 是否为扣除操作（true表示扣除，false表示增加）
func (s *pointTransactionService) ModifyPoints(ctx context.Context, req request.PointsRequest, isDeduct bool) error {
	if req.Points <= 0 {
		return errors.New("积分数量必须为正数")
	}

	// 根据操作类型确定实际积分变动值
	amount := req.Points
	if isDeduct {
		amount = -req.Points
	}

	// 格式化交易类型，添加插件名称前缀
	formattedTransactionType := fmt.Sprintf("%s", req.TransactionType)

	// 开启事务
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 1. 查询并“锁定”组织行(SELECT ... FOR UPDATE)，使同一团队池的并发扣费/充值串行化，
		//    杜绝「读-算-写」丢失更新与把余额扣成负数的竞态(余额守卫基于锁后真实值)。
		var org model.Organizational
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&org, req.OrgNodeId).Error; err != nil {
			return fmt.Errorf("组织节点(ID:%d)不存在: %w", req.OrgNodeId, err)
		}

		operatorIDStr := fmt.Sprintf("%d", req.OperatorID)
		operatorType := "plugin"
		if req.OperatorType != "" {
			operatorType = req.OperatorType
		}
		if isDeduct {
			exists, err := s.checkExistingDeduction(tx, req, operatorType, operatorIDStr)
			if err != nil {
				return err
			}
			if exists {
				return nil
			}
		}

		// 2. 计算新的积分余额
		currentBalance := org.PointsBalance
		newBalance := currentBalance + amount

		// 3. 检查余额是否足够（如果业务规则不允许负积分）
		if isDeduct && currentBalance < req.Points {
			return errors.New("组织积分不足")
		}

		// 4. 更新组织积分
		if err := tx.Model(&model.Organizational{}).Where("id = ?", req.OrgNodeId).Update("points_balance", newBalance).Error; err != nil {
			return fmt.Errorf("更新组织节点(ID:%d)积分失败: %w", req.OrgNodeId, err)
		}

		// 5. 创建交易记录
		sourceValue := req.Source

		// 默认操作者类型为"plugin"，如果请求中指定了，则使用请求中的值
		transaction := model.PointTransaction{
			OrgNodeId:                &req.OrgNodeId,
			TransactionType:          &formattedTransactionType,
			PointsChanged:            &amount,
			BalanceBeforeTransaction: &currentBalance,
			BalanceAfterTransaction:  &newBalance,
			Source:                   &sourceValue,
			Remarks:                  &req.Remarks,
			OperatorId:               &operatorIDStr,
			OperatorType:             &operatorType,
		}

		// 消费明细（AI 扣费透传，供账单展开）
		if req.ModelName != "" {
			transaction.ModelName = &req.ModelName
		}
		if req.InputTokens > 0 {
			transaction.InputTokens = &req.InputTokens
		}
		if req.OutputTokens > 0 {
			transaction.OutputTokens = &req.OutputTokens
		}
		if req.CachedTokens > 0 {
			transaction.CachedTokens = &req.CachedTokens
		}
		if req.Quantity > 0 {
			transaction.Quantity = &req.Quantity
		}
		if req.Unit != "" {
			transaction.Unit = &req.Unit
		}

		// 如果有相关订单ID，则设置
		if req.RelatedOrderId != "" {
			transaction.RelatedOrderId = &req.RelatedOrderId
		}

		if err := tx.Create(&transaction).Error; err != nil {
			return fmt.Errorf("创建积分交易记录失败: %w", err)
		}

		// 6. 成员个人用量记账：仅对“成员本人发起的扣费”累计(团队共享池 + 每人上限)。
		//    重要(修复审查 P1)：用量记账绝不因“超过个人上限”而 return error——否则会连带回滚
		//    上面已完成的团队池扣费与流水(第4/5步)。由于各 AI 插件是 best-effort 后置扣费、
		//    失败仅打日志不阻断,一旦在此回滚,超额成员反而获得“免费且无流水”的无限用量(与设计相反)。
		//    因此这里始终累加 used(允许并展示超额),硬性拦截改由前置 CheckMemberQuota 完成。
		if isDeduct && operatorType == "user" && req.OperatorID > 0 {
			if err := s.recordMemberUsage(tx, req.OrgNodeId, req.OperatorID, req.Points); err != nil {
				return err // 仅在真正的 DB 写入失败时回滚；配额超限不在此拦截
			}
		}

		return nil
	})
}

// AddPoints 给组织增加积分
func (s *pointTransactionService) AddPoints(ctx context.Context, req request.PointsRequest) error {
	return s.ModifyPoints(ctx, req, false)
}

// DeductPoints 从组织扣除积分
func (s *pointTransactionService) DeductPoints(ctx context.Context, req request.PointsRequest) error {
	return s.ModifyPoints(ctx, req, true)
}

// SystemAddPoints 系统充值积分
// 用于系统层面对组织进行积分充值操作
func (s *pointTransactionService) SystemAddPoints(ctx context.Context, req request.SystemPointsRequest) error {
	// 构建标准积分请求
	pointsReq := request.PointsRequest{
		OrgNodeId:       req.OrgNodeId,
		Points:          req.Points,
		TransactionType: "系统充值",
		Remarks:         req.Remarks,
		OperatorID:      req.OperatorID,
		OperatorType:    "system",
		Source:          "系统操作",
	}

	return s.AddPoints(ctx, pointsReq)
}

// SystemDeductPoints 系统扣除积分
// 用于系统层面对组织进行积分扣除操作
func (s *pointTransactionService) SystemDeductPoints(ctx context.Context, req request.SystemPointsRequest) error {
	// 构建标准积分请求
	pointsReq := request.PointsRequest{
		OrgNodeId:       req.OrgNodeId,
		Points:          req.Points,
		TransactionType: "系统扣除",
		Remarks:         req.Remarks,
		OperatorID:      req.OperatorID,
		OperatorType:    "system",
		Source:          "系统操作",
	}

	return s.DeductPoints(ctx, pointsReq)
}

// GetOrgPointsBalance 获取组织积分余额
func (s *pointTransactionService) GetOrgPointsBalance(ctx context.Context, orgNodeId uint) (balance int, err error) {
	var org model.Organizational
	err = global.GVA_DB.Select("points_balance").Where("id = ?", orgNodeId).First(&org).Error
	if err != nil {
		return 0, err
	}
	return org.PointsBalance, nil
}
