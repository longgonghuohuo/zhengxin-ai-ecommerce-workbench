package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/request"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const operationsAnalysisTeamVersion = 1

func (s *TeamService) GetProjectList(ctx context.Context, orgID, userID uint) ([]agentService.ManagedProjectSnapshot, error) {
	if err := s.ensureDefaultProject(ctx, orgID, userID); err != nil {
		return nil, err
	}
	projects, err := agentService.Service.ManagedProject.List(ctx, orgID)
	if err != nil || len(projects) == 0 {
		return projects, err
	}
	defaultIndex := 0
	for i := range projects {
		if projects[i].ID < projects[defaultIndex].ID {
			defaultIndex = i
		}
	}
	projects[defaultIndex].IsDefault = true
	return projects, nil
}
func (s *TeamService) CreateProject(ctx context.Context, orgID, userID uint, req request.CreateProject) (agentService.ManagedProjectSnapshot, error) {
	var project agentService.ManagedProjectSnapshot
	preferredModelID, err := defaultAnalysisModel(ctx)
	if err != nil {
		return project, fmt.Errorf("创建运营分析项目失败: %w", err)
	}

	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", 90426, int64(orgID)).Error; err != nil {
				return err
			}
		}
		var err error
		project, err = s.createProjectTeam(ctx, tx, orgID, userID, req, preferredModelID, nil, true)
		return err
	})
	return project, err
}

func (s *TeamService) CopyProject(ctx context.Context, orgID, userID uint, req request.CopyProject) (agentService.ManagedProjectSnapshot, error) {
	var copied agentService.ManagedProjectSnapshot
	if err := requireOrg(orgID); err != nil {
		return copied, err
	}
	if userID == 0 {
		return copied, errors.New("请先登录")
	}
	if req.SourceProjectID == 0 {
		return copied, errors.New("请选择要复制的项目")
	}

	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", 90430, int64(req.SourceProjectID)).Error; err != nil {
				return fmt.Errorf("锁定源运营分析项目失败: %w", err)
			}
		}

		var sourceProject agentModel.Project
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND org_id = ? AND managed_by = ?", req.SourceProjectID, orgID, "operations_analysis").
			First(&sourceProject).Error; err != nil {
			return fmt.Errorf("源项目不存在或无权访问: %w", err)
		}

		sourceMembers := make([]model.Member, 0, len(roles)+1)
		if err := memberScope(tx.Clauses(clause.Locking{Strength: "UPDATE"}), orgID, req.SourceProjectID).
			Order("id ASC").Find(&sourceMembers).Error; err != nil {
			return fmt.Errorf("读取源项目成员失败: %w", err)
		}
		ordered, err := orderedCopyMembers(sourceMembers)
		if err != nil {
			return fmt.Errorf("源项目成员配置损坏: %w", err)
		}

		snapshots := make([]agentService.ManagedAgentSnapshot, 0, len(ordered))
		for _, member := range ordered {
			if member.AgentID == nil {
				return fmt.Errorf("源项目成员关联缺失: memberKey=%s", member.MemberKey)
			}
			agent, err := agentService.Service.ManagedAgent.Get(ctx, tx, orgID, *member.AgentID)
			if err != nil {
				return fmt.Errorf("读取源项目成员失败: memberKey=%s: %w", member.MemberKey, err)
			}
			if agent.ModelID == nil {
				return fmt.Errorf("源项目成员未配置模型: memberKey=%s", member.MemberKey)
			}
			llm, err := mmService.Service.ModelService.GetModel(ctx, *agent.ModelID)
			if err != nil {
				return fmt.Errorf("读取源项目成员模型失败: memberKey=%s: %w", member.MemberKey, err)
			}
			if err := agent_builder.ValidateManagedModel(llm, agent.RequiresVision); err != nil {
				return fmt.Errorf("源项目成员模型不可用: memberKey=%s: %w", member.MemberKey, err)
			}
			snapshots = append(snapshots, agent)
		}

		copied, err = agentService.Service.ManagedProject.Create(ctx, tx, orgID, userID, req.Name, req.Description)
		if err != nil {
			return fmt.Errorf("创建项目副本失败: %w", err)
		}

		experts := make([]string, 0, len(snapshots)-1)
		var leaderModelID *uint
		for i, sourceMember := range ordered {
			sourceAgent := snapshots[i]
			memberKey := sourceMember.MemberKey
			if strings.HasPrefix(memberKey, customMemberPrefix) {
				memberKey = newCustomMemberKey()
			}
			created, err := agentService.Service.ManagedAgent.Create(
				ctx, tx, orgID, userID, sourceAgent.Name, sourceAgent.Description, sourceAgent.RequiresVision, sourceAgent.ModelID,
			)
			if err != nil {
				return fmt.Errorf("创建项目副本成员失败: memberKey=%s: %w", sourceMember.MemberKey, err)
			}
			if err := agentService.Service.ManagedAgent.Update(ctx, tx, orgID, userID, created.ID, sourceAgent.SystemPrompt, sourceAgent.ModelID); err != nil {
				return fmt.Errorf("复制项目成员配置失败: memberKey=%s: %w", sourceMember.MemberKey, err)
			}
			if err := tx.Create(&model.Member{OrgID: &orgID, ProjectID: &copied.ID, MemberKey: memberKey, AgentID: &created.ID}).Error; err != nil {
				return fmt.Errorf("创建项目副本成员映射失败: memberKey=%s: %w", memberKey, err)
			}
			if err := agentService.Service.ManagedProject.BindAgent(ctx, tx, orgID, copied.ID, created.ID, memberKey); err != nil {
				return fmt.Errorf("绑定项目副本成员失败: memberKey=%s: %w", memberKey, err)
			}
			if memberKey == "leader" {
				leaderModelID = sourceAgent.ModelID
				if err := agentService.Service.ManagedProject.SetLeader(ctx, tx, orgID, copied.ID, sourceAgent.SystemPrompt, sourceAgent.ModelID); err != nil {
					return fmt.Errorf("复制项目组长配置失败: %w", err)
				}
			} else {
				experts = append(experts, created.UUID)
			}
		}
		if err := agentService.Service.ManagedProject.SetTeam(ctx, tx, orgID, copied.ID, experts, leaderModelID); err != nil {
			return fmt.Errorf("同步项目副本专家列表失败: %w", err)
		}
		if err := agentService.Service.ManagedProject.SetTeamVersion(ctx, tx, orgID, copied.ID, operationsAnalysisTeamVersion); err != nil {
			return fmt.Errorf("标记项目副本成员版本失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return agentService.ManagedProjectSnapshot{}, err
	}
	return copied, nil
}

func orderedCopyMembers(rows []model.Member) ([]model.Member, error) {
	byKey := make(map[string]model.Member, len(rows))
	custom := make([]model.Member, 0)
	for _, row := range rows {
		if _, exists := byKey[row.MemberKey]; exists {
			return nil, fmt.Errorf("成员角色重复: memberKey=%s", row.MemberKey)
		}
		byKey[row.MemberKey] = row
		if strings.HasPrefix(row.MemberKey, customMemberPrefix) {
			custom = append(custom, row)
			continue
		}
		if _, err := findRole(row.MemberKey); err != nil {
			return nil, fmt.Errorf("未知成员角色: memberKey=%s", row.MemberKey)
		}
	}
	if len(custom) > customMemberLimit {
		return nil, fmt.Errorf("自定义成员超过上限: got=%d limit=%d", len(custom), customMemberLimit)
	}

	ordered := make([]model.Member, 0, len(rows))
	leader, ok := byKey[leaderRole.Key]
	if !ok {
		return nil, fmt.Errorf("缺少固定成员: memberKey=%s", leaderRole.Key)
	}
	ordered = append(ordered, leader)
	for _, role := range roles {
		if member, ok := byKey[role.Key]; ok {
			ordered = append(ordered, member)
		}
	}
	ordered = append(ordered, custom...)
	return ordered, nil
}

func newCustomMemberKey() string {
	return customMemberPrefix + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
}

func (s *TeamService) ensureDefaultProject(ctx context.Context, orgID, userID uint) error {
	if err := requireOrg(orgID); err != nil {
		return err
	}
	if userID == 0 {
		return errors.New("请先登录")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", 90429, int64(orgID)).Error; err != nil {
				return fmt.Errorf("锁定默认运营分析项目失败: %w", err)
			}
		}
		var count int64
		if err := tx.Model(&agentModel.Project{}).Where("org_id = ? AND managed_by = ?", orgID, "operations_analysis").Count(&count).Error; err != nil {
			return fmt.Errorf("检查默认运营分析项目失败: %w", err)
		}
		if count > 0 {
			return nil
		}
		preferredModelID, err := defaultAnalysisModel(ctx)
		if err != nil {
			return fmt.Errorf("创建默认运营分析项目失败: %w", err)
		}
		templatePrompts, err := loadDefaultProjectPrompts(ctx, tx)
		if err != nil {
			return fmt.Errorf("创建默认运营分析项目失败: %w", err)
		}
		_, err = s.createProjectTeam(ctx, tx, orgID, userID, request.CreateProject{
			Name: defaultProjectName, Description: defaultProjectDescription,
		}, preferredModelID, templatePrompts, true)
		return err
	})
}

func (s *TeamService) createProjectTeam(ctx context.Context, tx *gorm.DB, orgID, userID uint, req request.CreateProject, modelID *uint, templatePrompts map[string]string, adoptLegacy bool) (agentService.ManagedProjectSnapshot, error) {
	selectedRoles, err := selectedProjectRoles(req.MemberKeys)
	if err != nil {
		return agentService.ManagedProjectSnapshot{}, err
	}
	project, err := agentService.Service.ManagedProject.Create(ctx, tx, orgID, userID, req.Name, req.Description)
	if err != nil {
		return project, err
	}
	experts := make([]string, 0, len(roles))
	var leaderModelID *uint
	for _, r := range append([]role{leaderRole}, selectedRoles...) {
		var a agentService.ManagedAgentSnapshot
		adopted := false
		if adoptLegacy {
			old := make([]model.Member, 0)
			if err := memberScope(tx, orgID, 0).Where("member_key = ?", r.Key).Limit(1).Find(&old).Error; err != nil {
				return project, err
			}
			if len(old) > 0 {
				if old[0].AgentID == nil {
					return project, fmt.Errorf("旧项目成员关联缺失: memberKey=%s", r.Key)
				}
				a, err = agentService.Service.ManagedAgent.Get(ctx, tx, orgID, *old[0].AgentID)
				if err != nil {
					return project, err
				}
				if err := tx.Model(&model.Member{}).Where("id = ?", old[0].ID).Update("project_id", project.ID).Error; err != nil {
					return project, err
				}
				adopted = true
			}
		}
		if !adopted {
			a, err = agentService.Service.ManagedAgent.Create(ctx, tx, orgID, userID, r.Name, r.Description, r.Vision, modelID)
			if err != nil {
				return project, err
			}
			if prompt, ok := templatePrompts[r.Key]; ok {
				if err := agentService.Service.ManagedAgent.Update(ctx, tx, orgID, userID, a.ID, prompt, modelID); err != nil {
					return project, err
				}
				a.SystemPrompt = prompt
			}
			if err := tx.Create(&model.Member{OrgID: &orgID, ProjectID: &project.ID, MemberKey: r.Key, AgentID: &a.ID}).Error; err != nil {
				return project, err
			}
		}
		if err := agentService.Service.ManagedProject.BindAgent(ctx, tx, orgID, project.ID, a.ID, r.Key); err != nil {
			return project, err
		}
		if r.Key == "leader" {
			leaderModelID = a.ModelID
			if err := agentService.Service.ManagedProject.SetLeader(ctx, tx, orgID, project.ID, a.SystemPrompt, a.ModelID); err != nil {
				return project, err
			}
		} else {
			experts = append(experts, a.UUID)
		}
	}
	if err := agentService.Service.ManagedProject.SetTeam(ctx, tx, orgID, project.ID, experts, leaderModelID); err != nil {
		return project, err
	}
	if err := agentService.Service.ManagedProject.SetTeamVersion(ctx, tx, orgID, project.ID, operationsAnalysisTeamVersion); err != nil {
		return project, err
	}
	return project, nil
}

func selectedProjectRoles(keys *[]string) ([]role, error) {
	if keys == nil {
		return append([]role(nil), roles...), nil
	}
	requested := make(map[string]struct{}, len(*keys))
	for _, key := range *keys {
		if key == "leader" {
			return nil, errors.New("组长由系统自动配置，无需传入")
		}
		if _, exists := requested[key]; exists {
			return nil, fmt.Errorf("初始成员重复: memberKey=%s", key)
		}
		if _, err := findRole(key); err != nil {
			return nil, fmt.Errorf("未知初始成员: memberKey=%s", key)
		}
		requested[key] = struct{}{}
	}
	selected := make([]role, 0, len(requested))
	for _, r := range roles {
		if _, ok := requested[r.Key]; ok {
			selected = append(selected, r)
		}
	}
	return selected, nil
}
func (s *TeamService) UpdateProject(ctx context.Context, orgID, userID uint, req request.UpdateProject) error {
	return agentService.Service.ManagedProject.Update(ctx, orgID, userID, req.ProjectID, req.Name, req.Description, req.Status)
}
func (s *TeamService) CreateConversation(ctx context.Context, orgID, tenantID, userID uint, req request.MemberQuery) (string, error) {
	m, err := getMember(ctx, global.GVA_DB, orgID, req.MemberKey, req.ProjectID)
	if err != nil {
		return "", err
	}
	a, err := agentService.Service.ManagedAgent.Get(ctx, global.GVA_DB, orgID, *m.AgentID)
	if err != nil {
		return "", err
	}
	return agentService.Service.ManagedProject.CreateConversation(ctx, orgID, tenantID, userID, req.ProjectID, a.UUID)
}
func (s *TeamService) GetConversations(ctx context.Context, orgID, tenantID, userID uint, req request.MemberQuery) ([]agentService.ManagedConversation, error) {
	m, err := getMember(ctx, global.GVA_DB, orgID, req.MemberKey, req.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("读取会话成员失败: %w", err)
	}
	a, err := agentService.Service.ManagedAgent.Get(ctx, global.GVA_DB, orgID, *m.AgentID)
	if err != nil {
		return nil, err
	}
	return agentService.Service.ManagedProject.Conversations(ctx, orgID, tenantID, userID, req.ProjectID, a.UUID)
}
