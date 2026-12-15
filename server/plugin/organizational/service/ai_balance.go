package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
)

var ErrOrgPointsDepleted = errors.New("组织积分已用完，请充值后再使用 AI 功能")

// RequirePositiveAIBalance 在外部 AI 调用前校验实际付费公司的余额。
// 返回付费公司节点 ID，调用方可继续用于后续真实用量结算。
func (s *pointTransactionService) RequirePositiveAIBalance(ctx context.Context, orgNodeID uint) (uint, error) {
	if orgNodeID == 0 {
		return 0, fmt.Errorf("检查组织积分失败: 缺少组织上下文")
	}
	billingOrgID, err := resolveAICompanyNode(ctx, orgNodeID)
	if err != nil {
		return 0, fmt.Errorf("检查组织积分失败: %w", err)
	}
	balance, err := s.GetOrgPointsBalance(ctx, billingOrgID)
	if err != nil {
		return 0, fmt.Errorf("检查组织积分失败: %w", err)
	}
	if balance <= 0 {
		return billingOrgID, ErrOrgPointsDepleted
	}
	return billingOrgID, nil
}

// resolveAICompanyNode 从当前组织向上寻找最近的公司节点。
// 部门余额通常为 0，AI 计费必须使用其所属公司账户。
func resolveAICompanyNode(ctx context.Context, orgNodeID uint) (uint, error) {
	visited := make(map[uint]bool)
	for current, depth := orgNodeID, 0; current != 0 && depth < 64; depth++ {
		if visited[current] {
			return 0, fmt.Errorf("组织层级存在循环: orgID=%d", current)
		}
		visited[current] = true

		var node model.Organizational
		if err := global.GVA_DB.WithContext(ctx).Select("id", "type", "parent_id").First(&node, current).Error; err != nil {
			return 0, fmt.Errorf("查询组织节点 %d 失败: %w", current, err)
		}
		if node.Type != nil && *node.Type == 1 {
			return node.ID, nil
		}
		current = node.ParentID
	}
	return 0, fmt.Errorf("组织节点 %d 未归属任何公司", orgNodeID)
}

// RequirePositiveAIBalance 是供其它插件调用的统一门面。
func RequirePositiveAIBalance(ctx context.Context, orgNodeID uint) (uint, error) {
	return PointTransactionService.RequirePositiveAIBalance(ctx, orgNodeID)
}
