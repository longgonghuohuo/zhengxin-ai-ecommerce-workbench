package service

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	orgAccess "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
)

func operationAPIPath(operation string) (string, error) {
	switch operation {
	case model.OperationGarmentExtract:
		return "/apparelVisual/createApparelTask", nil
	case model.OperationGarmentSwap:
		return "/apparelVisual/createApparelTask", nil
	case model.OperationPoseChange:
		return "/apparelVisual/createApparelTask", nil
	default:
		return "", fmt.Errorf("未知的服饰操作类型: %s", operation)
	}
}

func (s *TaskService) requireOperationAccess(ctx context.Context, actor Actor, operation string) error {
	key, err := operationAPIPath(operation)
	if err != nil {
		return err
	}
	check := s.requireCompanyAPI
	if check == nil {
		check = orgAccess.RequireCompanyAPI
	}
	return check(ctx, actor.UserID, actor.SourceOrgID, actor.CompanyID, key)
}

func (s *TaskService) requireSavedAccess(ctx context.Context, task *model.Task) error {
	if task == nil || task.OrgID == nil || task.SourceOrgID == nil {
		return fmt.Errorf("服饰任务缺少保存的公司或来源组织身份")
	}
	return s.requireOperationAccess(ctx, Actor{UserID: task.OwnerID, SourceOrgID: *task.SourceOrgID, CompanyID: *task.OrgID}, task.Operation)
}

func IsAccessDenied(err error) bool { return orgAccess.IsBusinessAccessDenied(err) }
