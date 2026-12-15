package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mmRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/response"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
)

type TeamService struct{}
type role struct {
	Key, Name, Description string
	Vision                 bool
}

var roles = []role{
	{"market", "市场分析", "提供类目、竞品、销量、流量与推广数据，分析市场机会与价格带。", true},
	{"main_image", "主图分析", "上传商品主图，围绕画面与卖点展开分析。", true},
	{"detail", "详情分析", "上传详情页图片，分析内容表达与购买决策信息。", true},
	{"sku", "SKU 分析", "提供 SKU 图片、规格与价格，分析选购信息。", true},
	{"review", "评价分析", "粘贴用户评价，分析使用反馈与购买顾虑。", false},
}

var leaderRole = role{"leader", "组长", "识别资料、分配给对应成员，将分析结果带回主对话。", true}

const customMemberPrefix = "custom_"
const customMemberLimit = 20

func (s *TeamService) DeleteMember(ctx context.Context, orgID, userID uint, req request.DeleteMember) error {
	if err := requireOrg(orgID); err != nil {
		return err
	}
	if userID == 0 {
		return errors.New("请先登录")
	}
	if req.ProjectID == 0 || strings.TrimSpace(req.MemberKey) == "" {
		return errors.New("请选择要删除的项目成员")
	}
	if req.MemberKey == "leader" {
		return errors.New("组长是项目必需成员，不能删除")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", 90431, int64(req.ProjectID)).Error; err != nil {
				return fmt.Errorf("锁定运营分析项目失败: %w", err)
			}
		}
		var project agentModel.Project
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND org_id = ? AND managed_by = ?", req.ProjectID, orgID, "operations_analysis").
			First(&project).Error; err != nil {
			return fmt.Errorf("项目不存在或无权访问: %w", err)
		}
		if project.Status == nil || *project.Status != 1 {
			return errors.New("项目已归档，请先恢复")
		}
		var member model.Member
		if err := memberScope(tx.Clauses(clause.Locking{Strength: "UPDATE"}), orgID, req.ProjectID).
			Where("member_key = ?", req.MemberKey).First(&member).Error; err != nil {
			return fmt.Errorf("成员不存在或已删除: %w", err)
		}
		if member.AgentID == nil {
			return fmt.Errorf("项目成员关联缺失: memberKey=%s", req.MemberKey)
		}
		if err := agentService.Service.ManagedAgent.Detach(ctx, tx, orgID, userID, req.ProjectID, *member.AgentID); err != nil {
			return fmt.Errorf("移除成员绑定失败: memberKey=%s: %w", req.MemberKey, err)
		}
		result := tx.Where("id = ? AND org_id = ? AND project_id = ?", member.ID, orgID, req.ProjectID).Delete(&model.Member{})
		if result.Error != nil {
			return fmt.Errorf("删除项目成员映射失败: memberKey=%s: %w", req.MemberKey, result.Error)
		}
		if result.RowsAffected != 1 {
			return errors.New("成员不存在或已删除")
		}
		experts, err := projectExpertUUIDs(ctx, tx, orgID, req.ProjectID)
		if err != nil {
			return err
		}
		if err := agentService.Service.ManagedProject.SetTeam(ctx, tx, orgID, req.ProjectID, experts, project.LeaderLLMID); err != nil {
			return fmt.Errorf("同步项目专家列表失败: %w", err)
		}
		if project.ManagedTeamVersion < operationsAnalysisTeamVersion {
			if err := agentService.Service.ManagedProject.SetTeamVersion(ctx, tx, orgID, req.ProjectID, operationsAnalysisTeamVersion); err != nil {
				return fmt.Errorf("标记项目成员版本失败: %w", err)
			}
		}
		return nil
	})
}

func findRole(key string) (role, error) {
	if key == "leader" {
		return leaderRole, nil
	}
	for _, r := range roles {
		if r.Key == key {
			return r, nil
		}
	}
	return role{}, errors.New("无效的分析员")
}
func requireOrg(orgID uint) error {
	if orgID == 0 {
		return errors.New("请先选择有效组织")
	}
	return nil
}

func (s *TeamService) Initialize(ctx context.Context, orgID, userID uint) error {
	if err := requireOrg(orgID); err != nil {
		return err
	}
	if userID == 0 {
		return errors.New("请先登录")
	}
	// Defaults are optional at first setup; log missing configuration, never invent a key.
	preferredModelID, modelErr := defaultAnalysisModel(ctx)
	if modelErr != nil {
		global.GVA_LOG.Warn("运营分析默认 Claude Opus 4.7 未就绪，保留模型草稿", zap.Uint("orgID", orgID), zap.Error(modelErr))
	}

	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize initialization for this organization on PostgreSQL.
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", 90426, int64(orgID)).Error; err != nil {
				return err
			}
		}
		for _, r := range roles {
			var existing model.Member
			err := tx.Where("org_id = ? AND member_key = ?", orgID, r.Key).First(&existing).Error
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			a, err := agentService.Service.ManagedAgent.Create(ctx, tx, orgID, userID, r.Name, r.Description, r.Vision, preferredModelID)
			if err != nil {
				return err
			}
			if err := tx.Create(&model.Member{OrgID: &orgID, MemberKey: r.Key, AgentID: &a.ID}).Error; err != nil {
				return fmt.Errorf("初始化分析员映射失败: %w", err)
			}
		}
		return nil
	})
}
func (s *TeamService) GetTeam(ctx context.Context, orgID uint, projectIDs ...uint) ([]response.Member, error) {
	result := make([]response.Member, 0, len(roles)+1)
	if err := requireOrg(orgID); err != nil {
		return result, err
	}
	members := make([]model.Member, 0)
	projectID := firstProject(projectIDs)
	if projectID > 0 {
		if err := s.ensureProjectTeam(ctx, orgID, projectID); err != nil {
			return result, err
		}
		if _, err := agentService.Service.ManagedProject.Get(ctx, global.GVA_DB, orgID, projectID); err != nil {
			return result, err
		}
	}
	if err := memberScope(global.GVA_DB.WithContext(ctx), orgID, projectID).Order("id ASC").Find(&members).Error; err != nil {
		return result, err
	}
	byKey := map[string]model.Member{}
	for _, m := range members {
		byKey[m.MemberKey] = m
	}
	teamRoles := roles
	if projectID > 0 {
		teamRoles = append([]role{leaderRole}, roles...)
	}
	for _, r := range teamRoles {
		m, ok := byKey[r.Key]
		if !ok {
			continue
		}
		item, err := s.describe(ctx, orgID, m, r, false)
		if err != nil {
			return result, err
		}
		result = append(result, item)
	}
	if projectID > 0 {
		for _, m := range members {
			if !strings.HasPrefix(m.MemberKey, customMemberPrefix) {
				continue
			}
			item, err := s.describe(ctx, orgID, m, role{}, true)
			if err != nil {
				return result, err
			}
			result = append(result, item)
		}
	}
	return result, nil
}

// ensureProjectTeam backfills roles added after a managed project was created.
// Existing member mappings and agents are reused verbatim; only missing roles are created.
func (s *TeamService) ensureProjectTeam(ctx context.Context, orgID, projectID uint) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", 90427, int64(projectID)).Error; err != nil {
				return fmt.Errorf("锁定运营分析项目失败: %w", err)
			}
		}

		var project agentModel.Project
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND org_id = ? AND managed_by = ?", projectID, orgID, "operations_analysis").
			First(&project).Error; err != nil {
			return fmt.Errorf("项目不存在或无权访问: %w", err)
		}
		if project.CreatedBy == 0 {
			return errors.New("项目创建人缺失，无法补齐分析员")
		}

		rows := make([]model.Member, 0, len(roles)+1)
		if err := memberScope(tx, orgID, projectID).Order("id ASC").Find(&rows).Error; err != nil {
			return fmt.Errorf("读取项目成员失败: %w", err)
		}
		byKey := make(map[string]model.Member, len(rows))
		for _, row := range rows {
			byKey[row.MemberKey] = row
		}

		desiredRoles := []role{leaderRole}
		if project.ManagedTeamVersion < operationsAnalysisTeamVersion {
			desiredRoles = append(desiredRoles, roles...)
		} else {
			for _, r := range roles {
				if _, ok := byKey[r.Key]; ok {
					desiredRoles = append(desiredRoles, r)
				}
			}
		}

		missing := false
		for _, r := range desiredRoles {
			if _, ok := byKey[r.Key]; !ok {
				missing = true
				break
			}
		}
		var preferredModelID *uint
		if missing {
			modelID, err := defaultAnalysisModel(ctx)
			if err != nil {
				global.GVA_LOG.Warn("运营分析补齐成员时 Claude Opus 4.7 未就绪，保留模型草稿",
					zap.Uint("orgID", orgID), zap.Uint("projectID", projectID), zap.Error(err))
			} else {
				preferredModelID = modelID
			}
		}

		experts := make([]string, 0, len(rows))
		var leaderModelID *uint
		for _, r := range desiredRoles {
			member, ok := byKey[r.Key]
			var agent agentService.ManagedAgentSnapshot
			var err error
			if ok {
				if member.AgentID == nil {
					return fmt.Errorf("项目成员关联缺失: projectID=%d memberKey=%s", projectID, r.Key)
				}
				agent, err = agentService.Service.ManagedAgent.Get(ctx, tx, orgID, *member.AgentID)
				if err != nil {
					return fmt.Errorf("读取项目成员失败: projectID=%d memberKey=%s: %w", projectID, r.Key, err)
				}
			} else {
				agent, err = agentService.Service.ManagedAgent.Create(ctx, tx, orgID, project.CreatedBy, r.Name, r.Description, r.Vision, preferredModelID)
				if err != nil {
					return fmt.Errorf("补齐项目成员失败: projectID=%d memberKey=%s: %w", projectID, r.Key, err)
				}
				member = model.Member{OrgID: &orgID, ProjectID: &projectID, MemberKey: r.Key, AgentID: &agent.ID}
				if err := tx.Create(&member).Error; err != nil {
					return fmt.Errorf("补齐项目成员映射失败: projectID=%d memberKey=%s: %w", projectID, r.Key, err)
				}
				if err := agentService.Service.ManagedProject.BindAgent(ctx, tx, orgID, projectID, agent.ID, r.Key); err != nil {
					return fmt.Errorf("绑定补齐成员失败: projectID=%d memberKey=%s: %w", projectID, r.Key, err)
				}
			}
			if r.Key == "leader" {
				leaderModelID = agent.ModelID
			} else {
				experts = append(experts, agent.UUID)
			}
		}
		for _, member := range rows {
			if !strings.HasPrefix(member.MemberKey, customMemberPrefix) {
				continue
			}
			if member.AgentID == nil {
				return fmt.Errorf("自定义成员关联缺失: projectID=%d memberKey=%s", projectID, member.MemberKey)
			}
			agent, err := agentService.Service.ManagedAgent.Get(ctx, tx, orgID, *member.AgentID)
			if err != nil {
				return fmt.Errorf("读取自定义成员失败: projectID=%d memberKey=%s: %w", projectID, member.MemberKey, err)
			}
			experts = append(experts, agent.UUID)
		}

		teamVersionCurrent := project.ManagedTeamVersion >= operationsAnalysisTeamVersion
		if !missing && teamVersionCurrent && equalStrings(project.MemberAgentUUIDs, experts) {
			return nil
		}
		if err := agentService.Service.ManagedProject.SetTeam(ctx, tx, orgID, projectID, experts, leaderModelID); err != nil {
			return fmt.Errorf("同步项目专家列表失败: projectID=%d: %w", projectID, err)
		}
		if !teamVersionCurrent {
			if err := agentService.Service.ManagedProject.SetTeamVersion(ctx, tx, orgID, projectID, operationsAnalysisTeamVersion); err != nil {
				return fmt.Errorf("标记项目成员版本失败: projectID=%d: %w", projectID, err)
			}
		}
		return nil
	})
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
func (s *TeamService) describe(ctx context.Context, orgID uint, m model.Member, r role, custom bool) (response.Member, error) {
	if m.AgentID == nil {
		return response.Member{}, errors.New("分析员关联缺失")
	}
	a, err := agentService.Service.ManagedAgent.Get(ctx, global.GVA_DB, orgID, *m.AgentID)
	if err != nil {
		return response.Member{}, err
	}
	if custom {
		r = role{Key: m.MemberKey, Name: a.Name, Description: a.Description, Vision: a.RequiresVision}
	}
	result := response.Member{MemberKey: r.Key, Name: r.Name, Description: r.Description, AgentUUID: a.UUID, Configured: r.Key == "leader" || strings.TrimSpace(a.SystemPrompt) != "", RequiresVision: r.Vision, ModelID: a.ModelID, Custom: custom}
	if a.ModelID == nil {
		result.Reason = "请配置站内模型"
		return result, nil
	}
	llm, err := mmService.Service.ModelService.GetModel(ctx, *a.ModelID)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return result, err
		}
		result.Reason = "所选模型不存在"
		return result, nil
	}
	result.ModelName = llm.DisplayName
	if result.ModelName == "" {
		result.ModelName = llm.Name
	}
	if err := agent_builder.ValidateManagedModel(llm, r.Vision); err != nil {
		result.Reason = err.Error()
	} else {
		result.ModelReady = true
	}
	return result, nil
}
func getMember(ctx context.Context, db *gorm.DB, orgID uint, key string, projectIDs ...uint) (model.Member, error) {
	var m model.Member
	if err := requireOrg(orgID); err != nil {
		return m, err
	}
	projectID := firstProject(projectIDs)
	if _, err := findRole(key); err != nil {
		if projectID == 0 || !strings.HasPrefix(key, customMemberPrefix) {
			return m, err
		}
	}
	if projectID > 0 {
		if _, err := agentService.Service.ManagedProject.Get(ctx, db, orgID, projectID); err != nil {
			return m, err
		}
	}
	err := memberScope(db.WithContext(ctx), orgID, projectID).Where("member_key = ?", key).First(&m).Error
	if err != nil {
		return m, fmt.Errorf("请先初始化本组织的分析小组: %w", err)
	}
	if m.AgentID == nil {
		return m, errors.New("分析员关联缺失")
	}
	return m, nil
}
func (s *TeamService) GetConfig(ctx context.Context, orgID uint, key string, projectIDs ...uint) (response.MemberConfig, error) {
	m, err := getMember(ctx, global.GVA_DB, orgID, key, projectIDs...)
	if err != nil {
		return response.MemberConfig{}, err
	}
	a, err := agentService.Service.ManagedAgent.Get(ctx, global.GVA_DB, orgID, *m.AgentID)
	if err != nil {
		return response.MemberConfig{}, err
	}
	return response.MemberConfig{MemberKey: key, SystemPrompt: a.SystemPrompt, ModelID: a.ModelID}, nil
}
func (s *TeamService) UpdateConfig(ctx context.Context, orgID, userID uint, req request.UpdateMemberConfig) error {
	if err := requireOrg(orgID); err != nil {
		return err
	}
	if userID == 0 {
		return errors.New("请先登录")
	}
	if len([]rune(req.SystemPrompt)) > 100000 {
		return errors.New("指令不能超过 100000 字")
	}
	mapping, err := getMember(ctx, global.GVA_DB, orgID, req.MemberKey, req.ProjectID)
	if err != nil {
		return err
	}
	agent, err := agentService.Service.ManagedAgent.Get(ctx, global.GVA_DB, orgID, *mapping.AgentID)
	if err != nil {
		return err
	}
	if req.ModelID != nil {
		m, err := mmService.Service.ModelService.GetModel(ctx, *req.ModelID)
		if err != nil {
			return fmt.Errorf("所选模型不存在: %w", err)
		}
		if err := agent_builder.ValidateManagedModel(m, agent.RequiresVision); err != nil {
			return err
		}
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, err := getMember(ctx, tx.Clauses(clause.Locking{Strength: "UPDATE"}), orgID, req.MemberKey, req.ProjectID)
		if err != nil {
			return err
		}
		if err := agentService.Service.ManagedAgent.Update(ctx, tx, orgID, userID, *m.AgentID, req.SystemPrompt, req.ModelID); err != nil {
			return err
		}
		if req.MemberKey == "leader" && req.ProjectID > 0 {
			return agentService.Service.ManagedProject.SetLeader(ctx, tx, orgID, req.ProjectID, req.SystemPrompt, req.ModelID)
		}
		return nil
	})
}

func (s *TeamService) CreateMember(ctx context.Context, orgID, userID uint, req request.CreateMember) (response.Member, error) {
	if err := requireOrg(orgID); err != nil {
		return response.Member{}, err
	}
	if userID == 0 {
		return response.Member{}, errors.New("请先登录")
	}
	name := strings.TrimSpace(req.Name)
	description := strings.TrimSpace(req.Description)
	if name == "" || len([]rune(name)) > 100 {
		return response.Member{}, errors.New("成员名称不能为空且最多 100 字")
	}
	if description == "" || len([]rune(description)) > 2000 {
		return response.Member{}, errors.New("职责说明不能为空且最多 2000 字")
	}
	if len([]rune(req.SystemPrompt)) > 100000 {
		return response.Member{}, errors.New("指令不能超过 100000 字")
	}
	if req.ModelID == nil {
		modelID, err := defaultAnalysisModel(ctx)
		if err != nil {
			return response.Member{}, fmt.Errorf("创建组员失败: %w", err)
		}
		req.ModelID = modelID
	}
	if req.ModelID != nil {
		llm, err := mmService.Service.ModelService.GetModel(ctx, *req.ModelID)
		if err != nil {
			return response.Member{}, fmt.Errorf("所选模型不存在: %w", err)
		}
		if err := agent_builder.ValidateManagedModel(llm, true); err != nil {
			return response.Member{}, err
		}
	}

	memberKey := newCustomMemberKey()
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", 90428, int64(req.ProjectID)).Error; err != nil {
				return fmt.Errorf("锁定运营分析项目失败: %w", err)
			}
		}
		var project agentModel.Project
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND org_id = ? AND managed_by = ?", req.ProjectID, orgID, "operations_analysis").
			First(&project).Error; err != nil {
			return fmt.Errorf("项目不存在或无权访问: %w", err)
		}
		if project.Status == nil || *project.Status != 1 {
			return errors.New("项目已归档，请先恢复")
		}
		rows := make([]model.Member, 0)
		if err := memberScope(tx, orgID, req.ProjectID).Order("id ASC").Find(&rows).Error; err != nil {
			return fmt.Errorf("读取项目成员失败: %w", err)
		}
		customCount := 0
		for _, row := range rows {
			if strings.HasPrefix(row.MemberKey, customMemberPrefix) {
				customCount++
			}
			if row.AgentID == nil {
				return fmt.Errorf("项目成员关联缺失: memberKey=%s", row.MemberKey)
			}
			existing, err := agentService.Service.ManagedAgent.Get(ctx, tx, orgID, *row.AgentID)
			if err != nil {
				return err
			}
			if strings.EqualFold(strings.TrimSpace(existing.Name), name) {
				return errors.New("当前项目已存在同名组员")
			}
		}
		if customCount >= customMemberLimit {
			return fmt.Errorf("每个项目最多添加 %d 位自定义组员", customMemberLimit)
		}
		agent, err := agentService.Service.ManagedAgent.Create(ctx, tx, orgID, userID, name, description, true, req.ModelID)
		if err != nil {
			return err
		}
		if req.SystemPrompt != "" {
			if err := agentService.Service.ManagedAgent.Update(ctx, tx, orgID, userID, agent.ID, req.SystemPrompt, req.ModelID); err != nil {
				return err
			}
		}
		if err := tx.Create(&model.Member{OrgID: &orgID, ProjectID: &req.ProjectID, MemberKey: memberKey, AgentID: &agent.ID}).Error; err != nil {
			return fmt.Errorf("创建项目成员映射失败: %w", err)
		}
		if err := agentService.Service.ManagedProject.BindAgent(ctx, tx, orgID, req.ProjectID, agent.ID, memberKey); err != nil {
			return fmt.Errorf("绑定项目成员失败: %w", err)
		}
		experts, err := projectExpertUUIDs(ctx, tx, orgID, req.ProjectID)
		if err != nil {
			return err
		}
		if err := agentService.Service.ManagedProject.SetTeam(ctx, tx, orgID, req.ProjectID, experts, project.LeaderLLMID); err != nil {
			return fmt.Errorf("同步项目专家列表失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return response.Member{}, err
	}
	mapping, err := getMember(ctx, global.GVA_DB, orgID, memberKey, req.ProjectID)
	if err != nil {
		return response.Member{}, err
	}
	return s.describe(ctx, orgID, mapping, role{}, true)
}

func projectExpertUUIDs(ctx context.Context, tx *gorm.DB, orgID, projectID uint) ([]string, error) {
	rows := make([]model.Member, 0)
	if err := memberScope(tx, orgID, projectID).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("读取项目成员失败: %w", err)
	}
	byKey := make(map[string]model.Member, len(rows))
	for _, row := range rows {
		byKey[row.MemberKey] = row
	}
	ordered := make([]model.Member, 0, len(rows))
	for _, r := range roles {
		if member, ok := byKey[r.Key]; ok {
			ordered = append(ordered, member)
		}
	}
	for _, row := range rows {
		if strings.HasPrefix(row.MemberKey, customMemberPrefix) {
			ordered = append(ordered, row)
		}
	}
	experts := make([]string, 0, len(ordered))
	for _, row := range ordered {
		if row.AgentID == nil {
			return nil, fmt.Errorf("项目成员关联缺失: memberKey=%s", row.MemberKey)
		}
		agent, err := agentService.Service.ManagedAgent.Get(ctx, tx, orgID, *row.AgentID)
		if err != nil {
			return nil, fmt.Errorf("读取项目专家失败: memberKey=%s: %w", row.MemberKey, err)
		}
		experts = append(experts, agent.UUID)
	}
	return experts, nil
}

func (s *TeamService) GetModelOptions(ctx context.Context) ([]response.ModelOption, error) {
	result := make([]response.ModelOption, 0)
	models, err := mmService.Service.ModelService.GetAllModels(ctx, mmRequest.AllModelSearch{ModelType: "llm"})
	if err != nil {
		return result, err
	}
	for _, m := range models {
		name := m.DisplayName
		if name == "" {
			name = m.Name
		}
		result = append(result, response.ModelOption{ID: m.ID, Name: name, Vision: m.Vision != nil && *m.Vision})
	}
	return result, nil
}

func firstProject(ids []uint) uint {
	if len(ids) > 0 {
		return ids[0]
	}
	return 0
}
func memberScope(db *gorm.DB, orgID, projectID uint) *gorm.DB {
	db = db.Where("org_id = ?", orgID)
	if projectID == 0 {
		return db.Where("project_id IS NULL")
	}
	return db.Where("project_id = ?", projectID)
}
