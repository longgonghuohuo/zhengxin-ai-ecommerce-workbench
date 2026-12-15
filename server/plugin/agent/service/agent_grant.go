package service

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

// SetAgentOrgGrants 全量设置某助理的组织分配（集合语义：传入即全部获配组织，缺席即撤销）。
// 仅超管可操作；upsert 用 Unscoped 复活软删行，防撞 (agent_uuid, org_id) 唯一索引。
func (s *agt) SetAgentOrgGrants(c *gin.Context, info request.SetAgentOrgGrants) error {
	if !orgService.Service.Organizational.IsSuperAdmin(c) {
		return errors.New("仅超级管理员可分配助理")
	}

	parsed, err := agentuuid.Parse(info.AgentUUID, "agentUuid")
	if err != nil {
		return err
	}

	var agentCnt int64
	if err := global.GVA_DB.Model(&model.Agent{}).Where("uuid::text = ?", parsed.String()).Count(&agentCnt).Error; err != nil {
		return err
	}
	if agentCnt == 0 {
		return errors.New("助理不存在")
	}

	orgIDs := uniqueUintIDs(info.OrgIDs)
	if len(orgIDs) > 0 {
		var orgCnt int64
		if err := global.GVA_DB.Table("org_org").Where("id IN ? AND deleted_at IS NULL", orgIDs).Count(&orgCnt).Error; err != nil {
			return err
		}
		if int(orgCnt) != len(orgIDs) {
			return errors.New("存在无效的组织节点")
		}
	}

	userID := sys_utils.GetUserID(c)
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 撤销不在列表中的分配
		del := tx.Where("agent_uuid = ?", parsed)
		if len(orgIDs) > 0 {
			del = del.Where("org_id NOT IN ?", orgIDs)
		}
		if err := del.Delete(&model.AgentOrgGrant{}).Error; err != nil {
			return fmt.Errorf("撤销分配失败: %v", err)
		}

		// upsert：存在（含软删）则复活，否则新建
		for _, orgID := range orgIDs {
			var existing model.AgentOrgGrant
			e := tx.Unscoped().Where("agent_uuid = ? AND org_id = ?", parsed, orgID).First(&existing).Error
			if e == nil {
				if existing.DeletedAt.Valid {
					if err := tx.Unscoped().Model(&existing).
						Updates(map[string]interface{}{"deleted_at": nil, "created_by": userID}).Error; err != nil {
						return fmt.Errorf("恢复分配失败: %v", err)
					}
				}
				continue
			}
			if !errors.Is(e, gorm.ErrRecordNotFound) {
				return e
			}
			if err := tx.Create(&model.AgentOrgGrant{AgentUUID: parsed, OrgID: orgID, CreatedBy: userID}).Error; err != nil {
				return fmt.Errorf("创建分配失败: %v", err)
			}
		}
		return nil
	})
}

// GetAgentOrgGrants 某助理当前获配的组织节点列表（超管分配面板用，带组织名）。
func (s *agt) GetAgentOrgGrants(c *gin.Context, agentUUID string) ([]agentResponse.AgentOrgGrantItem, error) {
	if !orgService.Service.Organizational.IsSuperAdmin(c) {
		return nil, errors.New("仅超级管理员可查看助理分配")
	}

	parsed, err := agentuuid.Parse(agentUUID, "agentUuid")
	if err != nil {
		return nil, err
	}

	items := make([]agentResponse.AgentOrgGrantItem, 0)
	err = global.GVA_DB.Model(&model.AgentOrgGrant{}).
		Select("agent_org_grant.org_id, org_org.name AS org_name, agent_org_grant.created_at").
		Joins("LEFT JOIN org_org ON org_org.id = agent_org_grant.org_id AND org_org.deleted_at IS NULL").
		Where("agent_org_grant.agent_uuid = ?", parsed).
		Order("agent_org_grant.created_at DESC").
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// GetOrgGrantedAgents 当前登录组织获配的助理列表（级联：命中祖先链即获配）。
// 登录即可查（团队负责人/成员查看「分配给我们的」），只返回精简字段。
func (s *agt) GetOrgGrantedAgents(c *gin.Context) ([]model.Agent, error) {
	ancestorIDs := orgService.Service.Organizational.GetOrgAncestorAndSelfIDs(c)
	if len(ancestorIDs) == 0 {
		return []model.Agent{}, nil
	}

	agents := make([]model.Agent, 0)
	err := global.GVA_DB.Model(&model.Agent{}).
		Where("uuid IN (?)", global.GVA_DB.Model(&model.AgentOrgGrant{}).
			Select("agent_uuid").Where("org_id IN ?", ancestorIDs)).
		Preload("Tags").
		Order("created_at DESC").
		Find(&agents).Error
	if err != nil {
		return nil, err
	}
	return agents, nil
}

// SetAgentMemberGrants 全量设置某助理在某组织节点的成员白名单（空列表=清除，恢复全员可见）。
// 权限：超管或该节点管理员（is_admin）；每个成员须确属该节点。
func (s *agt) SetAgentMemberGrants(c *gin.Context, info request.SetAgentMemberGrants) error {
	if !orgService.Service.Organizational.CanManageMemberPoints(c, info.OrgNodeID) {
		return errors.New("仅超级管理员或该团队负责人可设置成员可见性")
	}

	parsed, err := agentuuid.Parse(info.AgentUUID, "agentUuid")
	if err != nil {
		return err
	}

	var agentCnt int64
	if err := global.GVA_DB.Model(&model.Agent{}).Where("uuid::text = ?", parsed.String()).Count(&agentCnt).Error; err != nil {
		return err
	}
	if agentCnt == 0 {
		return errors.New("助理不存在")
	}

	userIDs := uniqueUintIDs(info.UserIDs)
	for _, uid := range userIDs {
		if !orgService.Service.Organizational.IsNodeMember(info.OrgNodeID, uid) {
			return fmt.Errorf("用户 %d 不是该组织节点成员", uid)
		}
	}

	operatorID := sys_utils.GetUserID(c)
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		del := tx.Where("agent_uuid = ? AND org_node_id = ?", parsed, info.OrgNodeID)
		if len(userIDs) > 0 {
			del = del.Where("user_id NOT IN ?", userIDs)
		}
		if err := del.Delete(&model.AgentMemberGrant{}).Error; err != nil {
			return fmt.Errorf("清理白名单失败: %v", err)
		}

		for _, uid := range userIDs {
			var existing model.AgentMemberGrant
			e := tx.Unscoped().
				Where("agent_uuid = ? AND org_node_id = ? AND user_id = ?", parsed, info.OrgNodeID, uid).
				First(&existing).Error
			if e == nil {
				if existing.DeletedAt.Valid {
					if err := tx.Unscoped().Model(&existing).
						Updates(map[string]interface{}{"deleted_at": nil, "created_by": operatorID}).Error; err != nil {
						return fmt.Errorf("恢复白名单失败: %v", err)
					}
				}
				continue
			}
			if !errors.Is(e, gorm.ErrRecordNotFound) {
				return e
			}
			if err := tx.Create(&model.AgentMemberGrant{
				AgentUUID: parsed, OrgNodeID: info.OrgNodeID, UserID: uid, CreatedBy: operatorID,
			}).Error; err != nil {
				return fmt.Errorf("创建白名单失败: %v", err)
			}
		}
		return nil
	})
}

// GetAgentMemberGrants 某助理在某组织节点的成员白名单（带用户昵称；空=未收窄全员可见）。
func (s *agt) GetAgentMemberGrants(c *gin.Context, agentUUID string, orgNodeID uint) ([]agentResponse.AgentMemberGrantItem, error) {
	if !orgService.Service.Organizational.CanViewMemberPoints(c, orgNodeID) {
		return nil, errors.New("无权查看该组织节点的成员可见性")
	}

	parsed, err := agentuuid.Parse(agentUUID, "agentUuid")
	if err != nil {
		return nil, err
	}

	items := make([]agentResponse.AgentMemberGrantItem, 0)
	err = global.GVA_DB.Model(&model.AgentMemberGrant{}).
		Select("agent_member_grant.user_id, sys_users.nick_name, sys_users.username").
		Joins("LEFT JOIN sys_users ON sys_users.id = agent_member_grant.user_id AND sys_users.deleted_at IS NULL").
		Where("agent_member_grant.agent_uuid = ? AND agent_member_grant.org_node_id = ?", parsed, orgNodeID).
		Order("agent_member_grant.created_at ASC").
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// workbenchPreviewLimit 货架每个分类的预览上限（智能体与技能各自算一份）。
const workbenchPreviewLimit = 12

// GetWorkbench 工作台聚合：我的私有智能体 + 可用共享智能体按一级分类分组。
// 工具入口清单由前端静态注册表按菜单权限过滤，不出后端。
func (s *agt) GetWorkbench(c *gin.Context) (*agentResponse.Workbench, error) {
	userID := sys_utils.GetUserID(c)

	// 我的智能体只承载个人私有资源；共享资源统一进入下方分类目录，避免管理员自建的公用 Agent 被平铺截走。
	myAgents := make([]model.Agent, 0)
	err := global.GVA_DB.Model(&model.Agent{}).
		Where("created_by = ?", userID).
		Where("org_id IN ? OR org_id IS NULL", orgService.Service.Organizational.GetOrgCompanyScopeIDs(c)).
		Where("visibility_scope = ?", orgService.ResourceVisibilityPrivate).
		Where("CAST(uuid AS TEXT) <> ?", DefaultAgentUUID).
		Where("COALESCE(status, 1) <> 0").
		Where("show_in_workbench = ?", true).
		Preload("LLM", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, display_name, reasoning")
		}).
		Preload("Tags").
		Preload("Category").
		Order("COALESCE(usage_count, 0) DESC, created_at DESC").
		Limit(24).
		Find(&myAgents).Error
	if err != nil {
		return nil, fmt.Errorf("获取我的智能体失败: %v", err)
	}
	for i := range myAgents {
		fillAgentModelConfig(&myAgents[i])
	}

	// 企业智能体目录：一切对我可见的共享智能体（组织可见 + 获配 + 平台公用），按一级分类分组。
	// 不再按来源拆成两个区块——来源差异由前端卡片上的「组织定制 / 平台公用」小标承载，
	// 使用者的选择维度是业务分类而不是这个智能体归谁所有。
	// 私有资源仍由 SharedCatalogOnly 排除，可见性过滤照旧走 applyAgentVisibilityFilter。
	// 预览上限 12：两个来源合流后单个分类的在场数量翻倍，8 会静默截断。
	groups, err := s.GetAgentCategoryGroups(c, request.AgentSearch{
		SharedCatalogOnly: true,
		ExcludeDefault:    true,
		WorkbenchOnly:     true,
	}, workbenchPreviewLimit)
	if err != nil {
		return nil, err
	}

	// 技能与智能体共用同一套一级分类，落地页把两者在同一个分类网格里混排（点技能=开新对话并挂上它）。
	// 分类里只有技能、一个智能体都没有时，该分类也要出现在 chips 上，所以按分类顺序重建分组。
	categories, err := Service.AgentCategory.GetAgentCategoryList(false)
	if err != nil {
		return nil, fmt.Errorf("获取分类失败: %v", err)
	}
	shelfSkills, err := Service.AgentSkill.GetShelfSkills(c)
	if err != nil {
		return nil, err
	}
	groups = attachShelfSkills(groups, categories, shelfSkills, workbenchPreviewLimit)

	mySkills, err := Service.AgentSkill.GetMyShelfSkills(c)
	if err != nil {
		return nil, err
	}

	return &agentResponse.Workbench{
		MyAgents:         myAgents,
		MySkills:         mySkills,
		Groups:           groups,
		DefaultAgentUUID: DefaultAgentUUID,
	}, nil
}

// attachShelfSkills 把团队共享技能按一级分类并进货架分组。
// - 分类顺序以 categories 为准（与 GetAgentCategoryGroups 一致），已有分组原样保留并补上技能；
// - 保留所有启用分类，前端合并网站工具后才过滤空类；
// - 分类已停用 / 已删的技能与无分类技能一起落到末尾的「其他」组。
func attachShelfSkills(
	groups []agentResponse.AgentCategoryGroup,
	categories []model.AgentCategory,
	skills []model.AgentSkill,
	previewLimit int,
) []agentResponse.AgentCategoryGroup {
	if previewLimit <= 0 {
		previewLimit = 12
	}

	liveCategory := make(map[uint]bool, len(categories))
	for i := range categories {
		liveCategory[categories[i].ID] = true
	}

	skillsByCategory := make(map[uint][]model.AgentSkill, len(categories))
	uncategorized := make([]model.AgentSkill, 0)
	for i := range skills {
		skill := skills[i]
		if skill.CategoryID != nil && liveCategory[*skill.CategoryID] {
			skillsByCategory[*skill.CategoryID] = append(skillsByCategory[*skill.CategoryID], skill)
			continue
		}
		uncategorized = append(uncategorized, skill)
	}

	groupByCategory := make(map[uint]agentResponse.AgentCategoryGroup, len(groups))
	var otherGroup *agentResponse.AgentCategoryGroup
	for i := range groups {
		if groups[i].Category == nil {
			other := groups[i]
			otherGroup = &other
			continue
		}
		groupByCategory[groups[i].Category.ID] = groups[i]
	}

	preview := func(list []model.AgentSkill) []model.AgentSkill {
		if len(list) > previewLimit {
			return list[:previewLimit]
		}
		return list
	}

	merged := make([]agentResponse.AgentCategoryGroup, 0, len(groups)+len(categories))
	for i := range categories {
		category := categories[i]
		categorySkills := skillsByCategory[category.ID]
		group, hasGroup := groupByCategory[category.ID]
		if !hasGroup {
			// Keep enabled categories until the frontend has merged menu-visible tools.
			categoryCopy := category
			group = agentResponse.AgentCategoryGroup{
				Category: &categoryCopy,
				Agents:   make([]model.Agent, 0),
			}
		}
		group.Skills = preview(categorySkills)
		group.SkillTotal = int64(len(categorySkills))
		merged = append(merged, group)
	}

	if otherGroup != nil || len(uncategorized) > 0 {
		group := agentResponse.AgentCategoryGroup{Agents: make([]model.Agent, 0)}
		if otherGroup != nil {
			group = *otherGroup
		}
		group.Skills = preview(uncategorized)
		group.SkillTotal = int64(len(uncategorized))
		merged = append(merged, group)
	}

	// 每个分组的 Skills 都要是非 nil 切片，否则前端 .map 直接炸。
	for i := range merged {
		if merged[i].Skills == nil {
			merged[i].Skills = make([]model.AgentSkill, 0)
		}
	}
	return merged
}
