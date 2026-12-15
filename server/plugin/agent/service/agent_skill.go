package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/sandbox"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// sanitizeSkillFiles 规整技能文件：去空、按 sandbox 规则清理路径、丢弃非法路径。返回 []（非 nil）。
func sanitizeSkillFiles(files []model.SkillFile) []model.SkillFile {
	out := make([]model.SkillFile, 0, len(files))
	for _, f := range files {
		rel := sandbox.CleanRelPath(f.Path)
		if rel == "" {
			continue // 非法/空路径直接丢弃
		}
		out = append(out, model.SkillFile{Path: rel, Content: f.Content})
	}
	return out
}

// normalizeSkillCategory 归一化技能分类：nil / 0 都视为「未分类」，写库落 NULL。
func normalizeSkillCategory(categoryID *uint) *uint {
	if categoryID == nil || *categoryID == 0 {
		return nil
	}
	return categoryID
}

var AgentSkill = new(AgentSkillService)

type AgentSkillService struct{}

// CreateAgentSkill 创建技能
func (s *AgentSkillService) CreateAgentSkill(c *gin.Context, req *request.CreateAgentSkill) (skill *model.AgentSkill, err error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("技能名称不能为空")
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, errors.New("技能内容不能为空")
	}

	status := 1
	if req.Status != nil {
		status = normalizeSkillStatus(*req.Status)
	}
	orgID := sys_utils.GetOrgId(c)
	userID := sys_utils.GetUserID(c)

	// 技能名唯一索引是全量的（不含 deleted_at）：软删行仍占用索引，
	// 直接 Create 会撞 duplicate key。同名行存在时——活着报「已存在」，
	// 软删则原地复活并整体覆盖字段（删除后重建同名技能的通用语义）。
	var existing model.AgentSkill
	findErr := global.GVA_DB.Unscoped().Where("LOWER(name) = LOWER(?)", name).First(&existing).Error
	if findErr == nil {
		if !existing.DeletedAt.Valid {
			return nil, fmt.Errorf("技能名称 %q 已存在", name)
		}
		// map 形式 Updates 不应用 serializer:json（GORM 已知限制，同 agent.SkillNames 的处理），手动 Marshal
		filesJSON, mErr := json.Marshal(sanitizeSkillFiles(req.Files))
		if mErr != nil {
			return nil, fmt.Errorf("序列化技能文件失败: %w", mErr)
		}
		if err := global.GVA_DB.Unscoped().Model(&model.AgentSkill{}).Where("id = ?", existing.ID).
			Updates(map[string]interface{}{
				"deleted_at":       nil,
				"name":             name,
				"description":      strings.TrimSpace(req.Description),
				"content":          content,
				"status":           status,
				"visibility_scope": normalizeSkillVisibility(req.VisibilityScope),
				"files":            string(filesJSON),
				"category_id":      normalizeSkillCategory(req.CategoryID),
				"org_id":           orgID,
				"created_by":       userID,
				"updated_by":       userID,
			}).Error; err != nil {
			return nil, fmt.Errorf("恢复同名技能失败: %w", err)
		}
		revived := &model.AgentSkill{}
		if err := global.GVA_DB.Where("id = ?", existing.ID).First(revived).Error; err != nil {
			return nil, fmt.Errorf("读取恢复技能失败: %w", err)
		}
		return revived, nil
	}
	if !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("检查技能名称失败: %w", findErr)
	}

	skill = &model.AgentSkill{
		Name:            name,
		Description:     strings.TrimSpace(req.Description),
		Content:         content,
		Status:          status,
		VisibilityScope: normalizeSkillVisibility(req.VisibilityScope),
		Files:           sanitizeSkillFiles(req.Files),
		CategoryID:      normalizeSkillCategory(req.CategoryID),
		OrgID:           &orgID,
		CreatedBy:       userID,
		UpdatedBy:       userID,
	}

	if err = global.GVA_DB.Create(skill).Error; err != nil {
		return nil, fmt.Errorf("创建技能失败: %w", err)
	}

	return skill, nil
}

// DeleteAgentSkill 删除技能
func (s *AgentSkillService) DeleteAgentSkill(c *gin.Context, id uint) error {
	var skill model.AgentSkill
	if err := global.GVA_DB.Where("id = ?", id).First(&skill).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("技能不存在")
		}
		return fmt.Errorf("查询技能失败: %w", err)
	}

	if !s.canManageSkill(c, &skill) {
		return errors.New("仅创建者或超级管理员可删除该技能")
	}

	usedCount, err := s.countAgentsUsingSkill(global.GVA_DB, skill.Name)
	if err != nil {
		return err
	}
	if usedCount > 0 {
		return fmt.Errorf("技能正在被 %d 个Agent使用，无法删除", usedCount)
	}

	if err := global.GVA_DB.Delete(&skill).Error; err != nil {
		return fmt.Errorf("删除技能失败: %w", err)
	}
	return nil
}

// DeleteAgentSkillByIds 批量删除技能
func (s *AgentSkillService) DeleteAgentSkillByIds(c *gin.Context, ids []uint) error {
	if len(ids) == 0 {
		return errors.New("请选择要删除的技能")
	}

	var skills []model.AgentSkill
	if err := global.GVA_DB.Where("id IN ?", ids).Find(&skills).Error; err != nil {
		return fmt.Errorf("查询技能失败: %w", err)
	}
	if len(skills) == 0 {
		return nil
	}

	for _, skill := range skills {
		if !s.canManageSkill(c, &skill) {
			return fmt.Errorf("技能 %q 仅创建者或超级管理员可删除", skill.Name)
		}
		usedCount, err := s.countAgentsUsingSkill(global.GVA_DB, skill.Name)
		if err != nil {
			return err
		}
		if usedCount > 0 {
			return fmt.Errorf("技能 %q 正在被 %d 个Agent使用，无法删除", skill.Name, usedCount)
		}
	}

	if err := global.GVA_DB.Where("id IN ?", ids).Delete(&model.AgentSkill{}).Error; err != nil {
		return fmt.Errorf("批量删除技能失败: %w", err)
	}
	return nil
}

// AssignAgentSkillCategory 批量把技能移动到同一一级分类；CategoryID=0 = 清空归入「其他」。
// 权限与批量删除同口径：逐个走 canManageSkill，只要有一个不属于自己就整批拒绝，
// 不做「跳过没权限的那几个」——静默少改一部分比直接报错更难排查。
func (s *AgentSkillService) AssignAgentSkillCategory(c *gin.Context, req *request.AssignAgentSkillCategory) (int64, error) {
	if len(req.IDs) == 0 {
		return 0, errors.New("请选择要归类的技能")
	}
	if len(req.IDs) > 200 {
		return 0, errors.New("单次最多归类200个技能")
	}

	ids := make([]uint, 0, len(req.IDs))
	seen := make(map[uint]struct{}, len(req.IDs))
	for _, id := range req.IDs {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	var updated int64
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if req.CategoryID > 0 {
			var categoryCount int64
			if err := tx.Model(&model.AgentCategory{}).
				Where("id = ? AND status = ?", req.CategoryID, 1).
				Count(&categoryCount).Error; err != nil {
				return fmt.Errorf("检查目标分类失败: %w", err)
			}
			if categoryCount == 0 {
				return errors.New("目标分类不存在或已停用")
			}
		}

		var skills []model.AgentSkill
		if err := tx.Where("id IN ?", ids).Find(&skills).Error; err != nil {
			return fmt.Errorf("查询技能失败: %w", err)
		}
		if len(skills) != len(ids) {
			return fmt.Errorf("所选技能中有%d个不存在", len(ids)-len(skills))
		}
		for index := range skills {
			if !s.canManageSkill(c, &skills[index]) {
				return fmt.Errorf("技能 %q 仅创建者或超级管理员可归类", skills[index].Name)
			}
		}

		// category_id 可空：0 要落成 NULL 而不是 0，否则外键指向不存在的分类，
		// 货架的 LEFT JOIN 会把它算成一个不存在的组。
		var categoryValue any
		if req.CategoryID > 0 {
			categoryValue = req.CategoryID
		}
		result := tx.Model(&model.AgentSkill{}).
			Where("id IN ?", ids).
			Updates(map[string]any{
				"category_id": categoryValue,
				"updated_by":  sys_utils.GetUserID(c),
			})
		if result.Error != nil {
			return fmt.Errorf("更新技能分类失败: %w", result.Error)
		}
		updated = result.RowsAffected
		return nil
	})
	if err != nil {
		return 0, err
	}
	return updated, nil
}

// UpdateAgentSkill 更新技能
func (s *AgentSkillService) UpdateAgentSkill(c *gin.Context, req *request.UpdateAgentSkill) error {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("技能名称不能为空")
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		return errors.New("技能内容不能为空")
	}

	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var skill model.AgentSkill
		if err := tx.Where("id = ?", req.ID).First(&skill).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("技能不存在")
			}
			return fmt.Errorf("查询技能失败: %w", err)
		}

		if !s.canManageSkill(c, &skill) {
			return errors.New("仅创建者或超级管理员可编辑该技能")
		}

		exists, err := s.skillNameExistsWithTx(tx, name, req.ID)
		if err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("技能名称 %q 已存在", name)
		}

		oldName := strings.TrimSpace(skill.Name)
		newName := name
		if !strings.EqualFold(oldName, newName) {
			if err := s.replaceSkillNameForAgents(tx, oldName, newName); err != nil {
				return err
			}
		}

		status := skill.Status
		if req.Status != nil {
			status = normalizeSkillStatus(*req.Status)
		}

		// 请求未显式携带可见范围时保持原值——状态开关等局部更新不能悄悄改归属。
		nextScope := skill.VisibilityScope
		if strings.TrimSpace(req.VisibilityScope) != "" {
			nextScope = normalizeSkillVisibility(req.VisibilityScope)
		}

		// Files 走 serializer:json 列；map 更新不触发 serializer，需手动 json.Marshal。
		filesJSON, mErr := json.Marshal(sanitizeSkillFiles(req.Files))
		if mErr != nil {
			return fmt.Errorf("序列化技能文件失败: %w", mErr)
		}
		updates := map[string]interface{}{
			"name":             newName,
			"description":      strings.TrimSpace(req.Description),
			"content":          content,
			"status":           status,
			"visibility_scope": nextScope,
			"files":            string(filesJSON),
			"updated_by":       sys_utils.GetUserID(c),
		}
		// 分类：缺省(nil)=不更新，0=显式清空。列表页的状态开关走的是「重建整包再提交」的局部更新，
		// 不带 categoryID —— 若把 nil 当成清空，勾一下开关就会把技能从货架分类里踢出去。
		if req.CategoryID != nil {
			updates["category_id"] = normalizeSkillCategory(req.CategoryID)
		}

		if err := tx.Model(&skill).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新技能失败: %w", err)
		}

		return nil
	})
}

// GetAgentSkill 获取单个技能
func (s *AgentSkillService) GetAgentSkill(c *gin.Context, id uint) (model.AgentSkill, error) {
	var skill model.AgentSkill
	// 按可见范围查：不可见的技能(他人私有/他组织)等同不存在，防按 ID 越权读取
	if err := scopeVisibleSkills(c, global.GVA_DB).Preload("Category").Where("id = ?", id).First(&skill).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return skill, errors.New("技能不存在")
		}
		return skill, fmt.Errorf("查询技能失败: %w", err)
	}
	if err := s.attachUsageCount(global.GVA_DB, &skill); err != nil {
		return skill, err
	}
	s.applyDetailVisibility(c, &skill)
	return skill, nil
}

// GetAgentSkillList 获取技能列表（分页）
func (s *AgentSkillService) GetAgentSkillList(c *gin.Context, info request.AgentSkillSearch) (list []model.AgentSkill, total int64, err error) {
	list = make([]model.AgentSkill, 0)
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	db := scopeVisibleSkills(c, global.GVA_DB.Model(&model.AgentSkill{}))
	if keyword := strings.TrimSpace(info.Name); keyword != "" {
		db = db.Where("name ILIKE ?", "%"+keyword+"%")
	}
	if info.Status != nil {
		db = db.Where("status = ?", normalizeSkillStatus(*info.Status))
	}
	switch strings.TrimSpace(info.Scope) {
	case "organization": // 团队共享
		db = db.Where("visibility_scope <> 'private'")
	case "private": // 我的私有
		db = db.Where("visibility_scope = 'private' AND created_by = ?", sys_utils.GetUserID(c))
	case "mine": // 我创建的(不限范围)
		db = db.Where("created_by = ?", sys_utils.GetUserID(c))
	}

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询技能总数失败: %w", err)
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Preload("Category").Order("updated_at DESC").Find(&list).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询技能列表失败: %w", err)
	}
	for i := range list {
		if err = s.attachUsageCount(global.GVA_DB, &list[i]); err != nil {
			return nil, 0, err
		}
		s.applyDetailVisibility(c, &list[i])
	}
	return list, total, nil
}

// GetAllAgentSkills 获取可见技能（不分页）：本组织的团队共享技能 + 自己的个人技能；不返回他人的个人技能
func (s *AgentSkillService) GetAllAgentSkills(c *gin.Context) (list []model.AgentSkill, err error) {
	list = make([]model.AgentSkill, 0)
	err = scopeVisibleSkills(c, global.GVA_DB.Model(&model.AgentSkill{})).
		Order("updated_at DESC").Find(&list).Error
	if err != nil {
		return nil, fmt.Errorf("查询技能列表失败: %w", err)
	}
	for i := range list {
		s.applyDetailVisibility(c, &list[i])
	}
	return list, nil
}

// 货架卡片字段：落地页只要「名片」，技能正文与自带文件不下发（省流量，也少一份内容泄露面）。
const shelfSkillColumns = "id, created_at, updated_at, name, description, status, visibility_scope, category_id, org_id, created_by"

// GetShelfSkills 落地页「企业智能体」货架用的团队共享技能：可见范围内 + 非私有 + 已启用。
// 与智能体同口径——共享的进企业货架，私有的进「我的」。
func (s *AgentSkillService) GetShelfSkills(c *gin.Context) ([]model.AgentSkill, error) {
	list := make([]model.AgentSkill, 0)
	err := scopeVisibleSkills(c, global.GVA_DB.Model(&model.AgentSkill{})).
		Select(shelfSkillColumns).
		Where("visibility_scope <> ?", "private").
		Where("status = 1").
		Preload("Category").
		Order("updated_at DESC").
		Find(&list).Error
	if err != nil {
		return nil, fmt.Errorf("查询货架共享技能失败: %w", err)
	}
	return list, nil
}

// GetMyShelfSkills 落地页「我的」区块用的个人技能：本人创建 + private + 已启用。
func (s *AgentSkillService) GetMyShelfSkills(c *gin.Context) ([]model.AgentSkill, error) {
	list := make([]model.AgentSkill, 0)
	userID := sys_utils.GetUserID(c)
	if userID == 0 {
		return list, nil
	}
	err := scopeVisibleSkills(c, global.GVA_DB.Model(&model.AgentSkill{})).
		Select(shelfSkillColumns).
		Where("created_by = ? AND visibility_scope = ? AND status = 1", userID, "private").
		Preload("Category").
		Order("updated_at DESC").
		Find(&list).Error
	if err != nil {
		return nil, fmt.Errorf("查询个人技能失败: %w", err)
	}
	return list, nil
}

// MergePersonalSkillNames 把当前用户的「个人技能」（自定义里创建，private + 启用）合并进技能名单。
// 语义对齐 Claude Customize：个人技能自动在本人所有会话生效，无需在每个智能体上勾选；
// 团队共享技能(organization)仍按 agent 配置显式启用。匿名/未登录(uid=0)为 no-op。
func (s *AgentSkillService) MergePersonalSkillNames(c *gin.Context, base []string) []string {
	userID := sys_utils.GetUserID(c)
	if userID == 0 {
		return base
	}
	companyIDs := orgService.Service.Organizational.GetOrgCompanyScopeIDs(c)
	var names []string
	if err := global.GVA_DB.Model(&model.AgentSkill{}).
		Where("created_by = ? AND visibility_scope = ? AND status = 1", userID, "private").
		Where("org_id IN ? OR org_id IS NULL", companyIDs).
		Pluck("name", &names).Error; err != nil {
		global.GVA_LOG.Warn("加载个人技能失败", zap.Error(err))
		return base
	}
	if len(names) == 0 {
		return base
	}
	seen := make(map[string]struct{}, len(base)+len(names))
	merged := make([]string, 0, len(base)+len(names))
	for _, n := range append(base, names...) {
		if n == "" {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		merged = append(merged, n)
	}
	return merged
}

func (s *AgentSkillService) skillNameExists(name string, excludeID uint) (bool, error) {
	return s.skillNameExistsWithTx(global.GVA_DB, name, excludeID)
}

func (s *AgentSkillService) skillNameExistsWithTx(tx *gorm.DB, name string, excludeID uint) (bool, error) {
	var count int64
	db := tx.Model(&model.AgentSkill{}).Where("LOWER(name) = LOWER(?)", name)
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}
	if err := db.Count(&count).Error; err != nil {
		return false, fmt.Errorf("检查技能名称失败: %w", err)
	}
	return count > 0, nil
}

func (s *AgentSkillService) replaceSkillNameForAgents(tx *gorm.DB, oldName, newName string) error {
	agents, err := s.findAgentsMaybeUsingSkill(tx, oldName)
	if err != nil {
		return err
	}

	normalizedOld := strings.ToLower(strings.TrimSpace(oldName))
	normalizedNew := strings.TrimSpace(newName)
	if normalizedOld == "" || normalizedNew == "" {
		return nil
	}

	for i := range agents {
		agent := &agents[i]
		updated, changed := replaceSkillName(agent.SkillNames, normalizedOld, normalizedNew)
		if !changed {
			continue
		}
		if err := tx.Model(agent).Update("skill_names", updated).Error; err != nil {
			return fmt.Errorf("更新Agent(%s)技能引用失败: %w", agent.UUID, err)
		}
	}
	return nil
}

func (s *AgentSkillService) countAgentsUsingSkill(tx *gorm.DB, skillName string) (int64, error) {
	agents, err := s.findAgentsMaybeUsingSkill(tx, skillName)
	if err != nil {
		return 0, err
	}

	target := strings.ToLower(strings.TrimSpace(skillName))
	if target == "" {
		return 0, nil
	}

	var count int64
	for i := range agents {
		if containsSkillName(agents[i].SkillNames, target) {
			count++
		}
	}
	return count, nil
}

func (s *AgentSkillService) findAgentsMaybeUsingSkill(tx *gorm.DB, skillName string) ([]model.Agent, error) {
	needle := strings.TrimSpace(skillName)
	if needle == "" {
		return nil, nil
	}

	var agents []model.Agent
	if err := tx.Where("LOWER(skill_names) LIKE LOWER(?)", "%"+needle+"%").Find(&agents).Error; err != nil {
		return nil, fmt.Errorf("查询Agent技能引用失败: %w", err)
	}
	return agents, nil
}

func containsSkillName(skillNames []string, targetLower string) bool {
	for _, item := range skillNames {
		if strings.ToLower(strings.TrimSpace(item)) == targetLower {
			return true
		}
	}
	return false
}

func replaceSkillName(skillNames []string, oldLower, newName string) ([]string, bool) {
	if len(skillNames) == 0 {
		return skillNames, false
	}

	changed := false
	replaced := make([]string, 0, len(skillNames))
	seen := make(map[string]struct{}, len(skillNames))
	for _, raw := range skillNames {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if strings.ToLower(name) == oldLower {
			name = newName
			changed = true
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		replaced = append(replaced, name)
	}

	return replaced, changed
}

func normalizeSkillStatus(status int) int {
	if status == 0 {
		return 0
	}
	return 1
}

// normalizeSkillVisibility 归一化技能可见范围：organization=团队共享 private=个人(默认)。
// 默认必须是 private——技能天然先属于创建者自己，共享是显式动作。
func normalizeSkillVisibility(scope string) string {
	if strings.TrimSpace(scope) == "organization" {
		return "organization"
	}
	return "private"
}

// applyDetailVisibility 详情可见性=管理权限：非创建者/超管的团队共享技能只下发「名片」
// (名称/描述/状态/使用次数)，Content 与 Files 裁剪掉——共享出去的是能力，不是源码。
// 会话运行时不走这些用户侧接口(见 service/skills/catalog.go 直查库)，裁剪不影响技能实际执行。
func (s *AgentSkillService) applyDetailVisibility(c *gin.Context, skill *model.AgentSkill) {
	skill.CanManage = s.canManageSkill(c, skill)
	if !skill.CanManage {
		skill.Content = ""
		skill.Files = make([]model.SkillFile, 0)
	}
}

// canManageSkill 技能编辑/删除权限：创建者本人或当前企业管理员，且不得跨企业。
func (s *AgentSkillService) canManageSkill(c *gin.Context, skill *model.AgentSkill) bool {
	return orgService.Service.Organizational.CanManageOwnedResource(c, skill.OrgID, skill.CreatedBy)
}

// scopeVisibleSkills 可见性过滤：本组织的团队共享技能 + 自己创建的技能(含私有)。
// 老数据 org_id 为空的共享技能作为平台模板放行；个人技能仍限定在当前企业。
func scopeVisibleSkills(c *gin.Context, db *gorm.DB) *gorm.DB {
	companyIDs := orgService.Service.Organizational.GetOrgCompanyScopeIDs(c)
	return db.Where(
		"(visibility_scope <> 'private' AND (org_id IN ? OR org_id IS NULL)) OR (created_by = ? AND (org_id IN ? OR org_id IS NULL))",
		companyIDs, sys_utils.GetUserID(c), companyIDs,
	)
}

// PromoteSkillsToOrganization 智能体设为非私有(团队/平台共享)时，把它引用的、当前用户自己的
// 私有技能同步升级为团队共享——共享智能体不能挂着别人看不到的个人技能。只动本人创建的技能。
func (s *AgentSkillService) PromoteSkillsToOrganization(c *gin.Context, tx *gorm.DB, skillNames []string) error {
	userID := sys_utils.GetUserID(c)
	if userID == 0 || len(skillNames) == 0 {
		return nil
	}
	names := make([]string, 0, len(skillNames))
	for _, raw := range skillNames {
		if n := strings.ToLower(strings.TrimSpace(raw)); n != "" {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return nil
	}
	if tx == nil {
		tx = global.GVA_DB
	}
	orgID := sys_utils.GetOrgId(c)
	companyIDs := orgService.Service.Organizational.GetOrgCompanyScopeIDs(c)
	return tx.Model(&model.AgentSkill{}).
		Where("LOWER(name) IN ? AND created_by = ? AND visibility_scope = 'private'", names, userID).
		Where("org_id IN ? OR org_id IS NULL", companyIDs).
		Updates(map[string]interface{}{"visibility_scope": "organization", "org_id": orgID}).Error
}

func (s *AgentSkillService) attachUsageCount(tx *gorm.DB, skill *model.AgentSkill) error {
	if skill == nil {
		return nil
	}

	count, err := s.countAgentsUsingSkill(tx, skill.Name)
	if err != nil {
		return err
	}
	skill.UsageCount = count
	return nil
}
