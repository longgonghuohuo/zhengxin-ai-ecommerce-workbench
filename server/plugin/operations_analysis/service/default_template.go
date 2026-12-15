package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model"
	"gorm.io/gorm"
)

const (
	defaultProjectName        = "商品运营分析"
	defaultProjectDescription = "通过组长接收商品资料，组织市场、主图、详情、SKU 和评价分析员协作。"
)

// loadDefaultProjectPrompts copies only the six configured instructions from
// the earliest complete canonical project. Business prompts stay in the Nuwa
// database and never enter the source repository or deployment artifact.
func loadDefaultProjectPrompts(ctx context.Context, tx *gorm.DB) (map[string]string, error) {
	projects := make([]agentModel.Project, 0)
	if err := tx.Where("managed_by = ? AND name = ?", "operations_analysis", defaultProjectName).Order("id ASC").Find(&projects).Error; err != nil {
		return nil, fmt.Errorf("读取运营分析默认模板项目失败: %w", err)
	}
	for _, project := range projects {
		if project.OrgID == nil {
			continue
		}
		prompts := make(map[string]string, len(roles)+1)
		complete := true
		for _, r := range append([]role{leaderRole}, roles...) {
			var member model.Member
			if err := memberScope(tx, *project.OrgID, project.ID).Where("member_key = ?", r.Key).First(&member).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					complete = false
					break
				}
				return nil, fmt.Errorf("读取默认模板成员失败: projectID=%d memberKey=%s: %w", project.ID, r.Key, err)
			}
			if member.AgentID == nil {
				complete = false
				break
			}
			agent, err := agentService.Service.ManagedAgent.Get(ctx, tx, *project.OrgID, *member.AgentID)
			if err != nil {
				return nil, fmt.Errorf("读取默认模板指令失败: projectID=%d memberKey=%s: %w", project.ID, r.Key, err)
			}
			if strings.TrimSpace(agent.SystemPrompt) == "" {
				complete = false
				break
			}
			prompts[r.Key] = agent.SystemPrompt
		}
		if complete {
			return prompts, nil
		}
	}
	return nil, errors.New("尚未找到已完整配置的“商品运营分析”默认模板项目")
}
