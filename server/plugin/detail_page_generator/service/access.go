package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	orgAccess "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
)

// modeAPIPath selects the generation API checked against live role permissions.
// Reference replication retains its existing policy.
func modeAPIPath(mode string) (string, error) {
	switch normalizeMode(mode) {
	case model.ModeReference:
		return "", nil
	case model.ModeModule:
		return "/detailPageGenerator/createTask", nil
	case model.ModeProductSet:
		return "/detailPageGenerator/createTask", nil
	default:
		return "", fmt.Errorf("未知的生成模式: %s", mode)
	}
}

func (s *TaskService) requireModeAccess(ctx context.Context, actor Actor, mode string) error {
	key, err := modeAPIPath(mode)
	if err != nil {
		return err
	}
	if key == "" {
		return nil
	}
	check := s.requireCompanyAPI
	if check == nil {
		check = orgAccess.RequireCompanyAPI
	}
	return check(ctx, actor.UserID, actor.SourceOrgID, actor.CompanyID, key)
}

func (s *TaskService) requireSavedAccess(ctx context.Context, task *model.Task) error {
	if task == nil {
		return fmt.Errorf("任务不存在")
	}
	key, err := modeAPIPath(task.Mode)
	if err != nil {
		return err
	}
	if key == "" {
		return nil
	}
	if task.OrgID == nil || task.SourceOrgID == nil {
		return fmt.Errorf("任务缺少保存的公司或来源组织身份")
	}
	return s.requireModeAccess(ctx, Actor{UserID: task.OwnerID, SourceOrgID: *task.SourceOrgID, CompanyID: *task.OrgID}, task.Mode)
}

func sellingPointsMode(value string) (string, error) {
	mode := strings.TrimSpace(value)
	if mode == "" {
		mode = model.ModeModule
	}
	if mode != model.ModeModule && mode != model.ModeProductSet {
		return "", fmt.Errorf("AI 帮写仅支持服饰详情或套图模式")
	}
	return mode, nil
}

// IsAccessDenied preserves the authorization error chain for API and workers.
func IsAccessDenied(err error) bool { return orgAccess.IsBusinessAccessDenied(err) }
