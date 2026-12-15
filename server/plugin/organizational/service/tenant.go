package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	orgRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/response"
	sysUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

const (
	tenantOwnerAuthorityID  uint = 8881
	tenantMemberAuthorityID uint = 9527
)

var tenantCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,63}$`)

type tenantService struct{}

func normalizeTenantCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

func validTenantStatus(status string) bool {
	switch status {
	case model.TenantStatusActive, model.TenantStatusSuspended, model.TenantStatusTerminated:
		return true
	default:
		return false
	}
}

func validTenantMemberStatus(status string) bool {
	switch status {
	case model.TenantMemberStatusActive, model.TenantMemberStatusSuspended, model.TenantMemberStatusLeft:
		return true
	default:
		return false
	}
}

func validTenantRole(role string) bool {
	switch role {
	case model.TenantRoleOwner, model.TenantRoleAdmin, model.TenantRoleDepartmentAdmin, model.TenantRoleAuditor, model.TenantRoleMember:
		return true
	default:
		return false
	}
}

func authorityForTenantRole(role string) uint {
	if role == model.TenantRoleOwner || role == model.TenantRoleAdmin || role == model.TenantRoleDepartmentAdmin {
		return tenantOwnerAuthorityID
	}
	return tenantMemberAuthorityID
}

// resolveTenantRootCompanyIDWithDB 返回组织节点所属的顶层公司。
// 子公司是公司级权限边界，但企业租户边界始终是 parent_id=0 的根公司。
func resolveTenantRootCompanyIDWithDB(db *gorm.DB, orgNodeID uint) (uint, error) {
	if orgNodeID == 0 {
		return 0, errors.New("组织节点无效")
	}
	visited := make(map[uint]struct{})
	currentID := orgNodeID
	var rootCompanyID uint
	for currentID != 0 {
		if _, exists := visited[currentID]; exists {
			return 0, fmt.Errorf("组织树存在循环: orgNodeID=%d", orgNodeID)
		}
		visited[currentID] = struct{}{}
		var node model.Organizational
		if err := db.Select("id", "type", "parent_id").First(&node, currentID).Error; err != nil {
			return 0, fmt.Errorf("读取组织节点 %d 失败: %w", currentID, err)
		}
		if node.Type != nil && *node.Type == int(permissionCompanyType) {
			rootCompanyID = node.ID
		}
		currentID = node.ParentID
	}
	if rootCompanyID == 0 {
		return 0, fmt.Errorf("组织节点 %d 没有公司祖先", orgNodeID)
	}
	return rootCompanyID, nil
}

const permissionCompanyType = 1

func (s *tenantService) ResolveTenantID(db *gorm.DB, orgNodeID uint) (uint, error) {
	companyID, err := resolveTenantRootCompanyIDWithDB(db, orgNodeID)
	if err != nil {
		return 0, err
	}
	var tenant model.Tenant
	if err := db.Select("id").Where("root_org_id = ?", companyID).First(&tenant).Error; err != nil {
		return 0, fmt.Errorf("组织节点 %d 未绑定企业租户: %w", orgNodeID, err)
	}
	return tenant.ID, nil
}

func (s *tenantService) CreateTenant(ctx context.Context, req orgRequest.CreateTenantRequest, operatorID uint) (*model.Tenant, error) {
	code := normalizeTenantCode(req.Code)
	name := strings.TrimSpace(req.Name)
	if !tenantCodePattern.MatchString(code) {
		return nil, errors.New("企业编码需为 3-64 位小写字母、数字或连字符")
	}
	if name == "" {
		return nil, errors.New("企业名称不能为空")
	}
	if req.OwnerUserID == nil {
		if strings.TrimSpace(req.OwnerUsername) == "" || len(req.OwnerPassword) < 8 {
			return nil, errors.New("新建管理员账号时需要用户名和至少 8 位密码")
		}
	}
	if req.MemberLimit <= 0 {
		req.MemberLimit = 50
	}
	if req.StorageLimitBytes <= 0 {
		req.StorageLimitBytes = 10 * 1024 * 1024 * 1024
	}
	if req.MonthlyPointLimit <= 0 {
		req.MonthlyPointLimit = 100000
	}
	if strings.TrimSpace(req.PlanCode) == "" {
		req.PlanCode = "pilot"
	}

	var created model.Tenant
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var duplicate int64
		if err := tx.Model(&model.Tenant{}).Where("code = ?", code).Count(&duplicate).Error; err != nil {
			return fmt.Errorf("检查企业编码失败: %w", err)
		}
		if duplicate > 0 {
			return errors.New("企业编码已存在")
		}

		orgType, sortOrder, status := 1, 1, 1
		rootOrg := model.Organizational{Name: &name, Type: &orgType, ParentID: 0, Sort: &sortOrder, Status: &status}
		if err := tx.Create(&rootOrg).Error; err != nil {
			return fmt.Errorf("创建企业组织根节点失败: %w", err)
		}

		var owner system.SysUser
		newOwner := req.OwnerUserID == nil
		if req.OwnerUserID != nil {
			if err := tx.First(&owner, *req.OwnerUserID).Error; err != nil {
				return fmt.Errorf("企业管理员账号不存在: %w", err)
			}
		} else {
			username := strings.TrimSpace(req.OwnerUsername)
			if err := tx.Where("username = ?", username).First(&system.SysUser{}).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
				if err == nil {
					return errors.New("企业管理员用户名已存在")
				}
				return fmt.Errorf("检查企业管理员用户名失败: %w", err)
			}
			nickname := strings.TrimSpace(req.OwnerNickname)
			if nickname == "" {
				nickname = name + "管理员"
			}
			owner = system.SysUser{
				UUID: uuid.New(), Username: username, Password: sysUtils.BcryptHash(req.OwnerPassword),
				NickName: nickname, AuthorityId: tenantOwnerAuthorityID, OrgId: rootOrg.ID, Enable: 1,
			}
			if err := tx.Create(&owner).Error; err != nil {
				return fmt.Errorf("创建企业管理员账号失败: %w", err)
			}
		}

		created = model.Tenant{
			Code: code, Name: name, RootOrgID: rootOrg.ID, OwnerUserID: &owner.ID,
			Status: model.TenantStatusActive, PlanCode: strings.TrimSpace(req.PlanCode),
			MemberLimit: req.MemberLimit, StorageLimitBytes: req.StorageLimitBytes, MonthlyPointLimit: req.MonthlyPointLimit,
		}
		if err := tx.Create(&created).Error; err != nil {
			return fmt.Errorf("创建企业租户失败: %w", err)
		}

		now := time.Now()
		member := model.TenantMember{
			TenantID: created.ID, UserID: owner.ID, PrimaryOrgNodeID: rootOrg.ID,
			Role: model.TenantRoleOwner, Status: model.TenantMemberStatusActive, InvitedBy: &operatorID, JoinedAt: &now,
		}
		if err := tx.Create(&member).Error; err != nil {
			return fmt.Errorf("创建企业所有者成员关系失败: %w", err)
		}
		isAdmin := true
		authorityID := tenantOwnerAuthorityID
		orgUser := model.OrgOrganizationalUser{OrgID: &rootOrg.ID, UserID: &owner.ID, AuthorityId: &authorityID, IsAdmin: &isAdmin}
		if err := tx.Create(&orgUser).Error; err != nil {
			return fmt.Errorf("创建企业管理员组织关系失败: %w", err)
		}
		if newOwner || owner.OrgId == 0 {
			if err := tx.Model(&system.SysUser{}).Where("id = ?", owner.ID).Updates(map[string]any{
				"org_id": rootOrg.ID, "tenant_id": created.ID, "authority_id": authorityID,
			}).Error; err != nil {
				return fmt.Errorf("初始化企业管理员登录上下文失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := PermissionService.Init(); err != nil {
		return nil, fmt.Errorf("刷新组织权限缓存失败: %w", err)
	}
	return &created, nil
}

func (s *tenantService) ListTenants(ctx context.Context, req orgRequest.TenantSearch) ([]orgResponse.TenantItem, int64, error) {
	items := make([]orgResponse.TenantItem, 0)
	var tenants []model.Tenant
	db := global.GVA_DB.WithContext(ctx).Model(&model.Tenant{})
	if req.Keyword != "" {
		like := "%" + strings.TrimSpace(req.Keyword) + "%"
		db = db.Where("name ILIKE ? OR code ILIKE ?", like, like)
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计企业列表失败: %w", err)
	}
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Preload("Owner").Find(&tenants).Error; err != nil {
		return nil, 0, fmt.Errorf("读取企业列表失败: %w", err)
	}
	for i := range tenants {
		item, err := s.toTenantItem(ctx, &tenants[i])
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (s *tenantService) toTenantItem(ctx context.Context, tenant *model.Tenant) (orgResponse.TenantItem, error) {
	var activeCount int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.TenantMember{}).
		Where("tenant_id = ? AND status = ?", tenant.ID, model.TenantMemberStatusActive).Count(&activeCount).Error; err != nil {
		return orgResponse.TenantItem{}, fmt.Errorf("统计企业 %d 成员失败: %w", tenant.ID, err)
	}
	ownerName := ""
	if tenant.Owner != nil {
		ownerName = tenant.Owner.NickName
	}
	return orgResponse.TenantItem{
		ID: tenant.ID, Code: tenant.Code, Name: tenant.Name, RootOrgID: tenant.RootOrgID,
		OwnerUserID: tenant.OwnerUserID, OwnerName: ownerName, Status: tenant.Status, PlanCode: tenant.PlanCode,
		MemberLimit: tenant.MemberLimit, ActiveMemberCount: activeCount, StorageLimitBytes: tenant.StorageLimitBytes,
		MonthlyPointLimit: tenant.MonthlyPointLimit, CreatedAt: tenant.CreatedAt,
	}, nil
}

func (s *tenantService) GetCurrentTenant(ctx context.Context, tenantID, userID, orgNodeID uint) (orgResponse.CurrentTenant, error) {
	var tenant model.Tenant
	if err := global.GVA_DB.WithContext(ctx).Preload("Owner").First(&tenant, tenantID).Error; err != nil {
		return orgResponse.CurrentTenant{}, fmt.Errorf("读取当前企业失败: %w", err)
	}
	var member model.TenantMember
	if err := global.GVA_DB.WithContext(ctx).Where("tenant_id = ? AND user_id = ?", tenantID, userID).First(&member).Error; err != nil {
		return orgResponse.CurrentTenant{}, fmt.Errorf("读取当前企业成员身份失败: %w", err)
	}
	item, err := s.toTenantItem(ctx, &tenant)
	if err != nil {
		return orgResponse.CurrentTenant{}, err
	}
	return orgResponse.CurrentTenant{
		TenantItem: item, CurrentRole: member.Role, CurrentOrgNodeID: orgNodeID,
		CanManage: member.Status == model.TenantMemberStatusActive && (member.Role == model.TenantRoleOwner || member.Role == model.TenantRoleAdmin),
	}, nil
}

func (s *tenantService) UpdateTenantStatus(ctx context.Context, tenantID uint, status string) error {
	if !validTenantStatus(status) {
		return errors.New("企业状态无效")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.Tenant{}).Where("id = ?", tenantID).Update("status", status)
		if result.Error != nil {
			return fmt.Errorf("更新企业状态失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return errors.New("企业不存在")
		}
		if status == model.TenantStatusActive {
			return nil
		}
		var currentUserIDs []uint
		if err := tx.Model(&system.SysUser{}).Where("tenant_id = ?", tenantID).Pluck("id", &currentUserIDs).Error; err != nil {
			return fmt.Errorf("读取当前登录企业账号失败: %w", err)
		}
		for _, userID := range currentUserIDs {
			if err := s.syncCurrentUserContext(tx, userID, tenantID, 0, 0, model.TenantMemberStatusSuspended); err != nil {
				return fmt.Errorf("切换账号 %d 的备用企业失败: %w", userID, err)
			}
		}
		return nil
	})
}

func (s *tenantService) CanManageTenant(ctx context.Context, tenantID, userID uint) (bool, error) {
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.TenantMember{}).
		Where("tenant_id = ? AND user_id = ? AND status = ? AND role IN ?", tenantID, userID,
			model.TenantMemberStatusActive, []string{model.TenantRoleOwner, model.TenantRoleAdmin}).Count(&count).Error; err != nil {
		return false, fmt.Errorf("校验企业管理权限失败: %w", err)
	}
	return count > 0, nil
}

func (s *tenantService) ListMembers(ctx context.Context, req orgRequest.TenantMemberSearch) ([]orgResponse.TenantMemberItem, int64, error) {
	items := make([]orgResponse.TenantMemberItem, 0)
	var members []model.TenantMember
	db := global.GVA_DB.WithContext(ctx).Model(&model.TenantMember{}).Where("tenant_id = ?", req.TenantID)
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	if req.Role != "" {
		db = db.Where("role = ?", req.Role)
	}
	if req.Keyword != "" {
		like := "%" + strings.TrimSpace(req.Keyword) + "%"
		db = db.Joins("JOIN sys_users ON sys_users.id = org_tenant_members.user_id").
			Where("sys_users.username ILIKE ? OR sys_users.nick_name ILIKE ?", like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计企业成员失败: %w", err)
	}
	if err := db.Scopes(req.Paginate()).Order("org_tenant_members.created_at ASC").Preload("User").Preload("PrimaryOrgNode").Find(&members).Error; err != nil {
		return nil, 0, fmt.Errorf("读取企业成员失败: %w", err)
	}
	for i := range members {
		item := orgResponse.TenantMemberItem{
			ID: members[i].ID, TenantID: members[i].TenantID, UserID: members[i].UserID,
			PrimaryOrgNodeID: members[i].PrimaryOrgNodeID, Role: members[i].Role, Status: members[i].Status, JoinedAt: members[i].JoinedAt,
		}
		if members[i].User != nil {
			item.Username, item.Nickname = members[i].User.Username, members[i].User.NickName
		}
		if members[i].PrimaryOrgNode != nil && members[i].PrimaryOrgNode.Name != nil {
			item.PrimaryOrgNodeName = *members[i].PrimaryOrgNode.Name
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (s *tenantService) UpdateMember(ctx context.Context, req orgRequest.UpdateTenantMemberRequest, operatorUserID uint, platformAdmin bool) error {
	if !validTenantRole(req.Role) || !validTenantMemberStatus(req.Status) {
		return errors.New("成员角色或状态无效")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tenant model.Tenant
		if err := tx.First(&tenant, req.TenantID).Error; err != nil {
			return fmt.Errorf("企业不存在: %w", err)
		}
		operatorRole := model.TenantRoleOwner
		if !platformAdmin {
			var operator model.TenantMember
			if err := tx.Where("tenant_id = ? AND user_id = ? AND status = ?", req.TenantID, operatorUserID, model.TenantMemberStatusActive).First(&operator).Error; err != nil {
				return errors.New("当前账号没有企业管理权限")
			}
			if operator.Role != model.TenantRoleOwner && operator.Role != model.TenantRoleAdmin {
				return errors.New("当前账号没有企业管理权限")
			}
			operatorRole = operator.Role
		}
		var target model.TenantMember
		if err := tx.Where("tenant_id = ? AND user_id = ?", req.TenantID, req.UserID).First(&target).Error; err != nil {
			return fmt.Errorf("目标成员不存在: %w", err)
		}
		if target.Role == model.TenantRoleOwner && operatorRole != model.TenantRoleOwner {
			return errors.New("只有企业所有者可以修改所有者账号")
		}
		if target.Role == model.TenantRoleOwner && (req.Role != model.TenantRoleOwner || req.Status != model.TenantMemberStatusActive) {
			return errors.New("企业所有者不能直接改角色或停用，请先完成所有权转移")
		}
		if req.Role == model.TenantRoleOwner && target.Role != model.TenantRoleOwner {
			return errors.New("所有权转移需要使用专门流程")
		}
		previousPrimaryOrgID := target.PrimaryOrgNodeID
		companyID, err := resolveTenantRootCompanyIDWithDB(tx, req.PrimaryOrgNodeID)
		if err != nil || companyID != tenant.RootOrgID {
			return errors.New("目标部门不属于当前企业")
		}
		updates := map[string]any{"primary_org_node_id": req.PrimaryOrgNodeID, "role": req.Role, "status": req.Status, "left_at": nil}
		if req.Status == model.TenantMemberStatusLeft {
			now := time.Now()
			updates["left_at"] = &now
		}
		if err := tx.Model(&target).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新企业成员失败: %w", err)
		}
		authorityID := authorityForTenantRole(req.Role)
		isAdmin := req.Role == model.TenantRoleOwner || req.Role == model.TenantRoleAdmin || req.Role == model.TenantRoleDepartmentAdmin
		var relations []model.OrgOrganizationalUser
		if err := tx.Where("user_id = ?", req.UserID).Find(&relations).Error; err != nil {
			return fmt.Errorf("读取成员组织关系失败: %w", err)
		}
		for i := range relations {
			if relations[i].OrgID == nil {
				continue
			}
			companyID, relationErr := resolveTenantRootCompanyIDWithDB(tx, *relations[i].OrgID)
			if relationErr != nil {
				return fmt.Errorf("校验成员组织关系失败: %w", relationErr)
			}
			if companyID != tenant.RootOrgID {
				continue
			}
			if req.Status == model.TenantMemberStatusLeft {
				if err := tx.Where("user_id = ? AND org_id = ?", req.UserID, *relations[i].OrgID).
					Delete(&model.OrgOrganizationalUser{}).Error; err != nil {
					return fmt.Errorf("移除离职成员组织关系失败: %w", err)
				}
				continue
			}
			if err := tx.Model(&model.OrgOrganizationalUser{}).
				Where("user_id = ? AND org_id = ?", req.UserID, *relations[i].OrgID).
				Updates(map[string]any{"authority_id": authorityID, "is_admin": isAdmin}).Error; err != nil {
				return fmt.Errorf("同步成员组织角色失败: %w", err)
			}
		}
		if req.Status == model.TenantMemberStatusLeft {
			return s.syncCurrentUserContext(tx, req.UserID, req.TenantID, req.PrimaryOrgNodeID, authorityID, req.Status)
		}
		var orgUser model.OrgOrganizationalUser
		err = tx.Where("user_id = ? AND org_id = ?", req.UserID, req.PrimaryOrgNodeID).First(&orgUser).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			orgUser = model.OrgOrganizationalUser{UserID: &req.UserID, OrgID: &req.PrimaryOrgNodeID, AuthorityId: &authorityID, IsAdmin: &isAdmin}
			if err := tx.Create(&orgUser).Error; err != nil {
				return fmt.Errorf("创建成员组织关系失败: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("读取成员组织关系失败: %w", err)
		} else if err := tx.Model(&model.OrgOrganizationalUser{}).
			Where("user_id = ? AND org_id = ?", req.UserID, req.PrimaryOrgNodeID).
			Updates(map[string]any{"authority_id": authorityID, "is_admin": isAdmin}).Error; err != nil {
			return fmt.Errorf("更新成员组织权限失败: %w", err)
		}
		if previousPrimaryOrgID != req.PrimaryOrgNodeID {
			if err := tx.Where("user_id = ? AND org_id = ?", req.UserID, previousPrimaryOrgID).
				Delete(&model.OrgOrganizationalUser{}).Error; err != nil {
				return fmt.Errorf("移除成员原主要部门失败: %w", err)
			}
		}
		return s.syncCurrentUserContext(tx, req.UserID, req.TenantID, req.PrimaryOrgNodeID, authorityID, req.Status)
	})
}

func (s *tenantService) syncCurrentUserContext(
	tx *gorm.DB,
	userID, tenantID, primaryOrgNodeID, authorityID uint,
	status string,
) error {
	var user system.SysUser
	if err := tx.First(&user, userID).Error; err != nil {
		return fmt.Errorf("读取成员账号失败: %w", err)
	}
	if user.TenantId != tenantID {
		return nil
	}
	if status == model.TenantMemberStatusActive {
		return tx.Model(&system.SysUser{}).Where("id = ?", userID).Updates(map[string]any{
			"tenant_id": tenantID, "org_id": primaryOrgNodeID, "authority_id": authorityID,
		}).Error
	}

	var fallback model.TenantMember
	err := tx.Table("org_tenant_members AS member").
		Select("member.*").
		Joins("JOIN org_tenants AS tenant ON tenant.id = member.tenant_id").
		Where("member.user_id = ? AND member.tenant_id <> ?", userID, tenantID).
		Where("member.status = ? AND tenant.status = ?", model.TenantMemberStatusActive, model.TenantStatusActive).
		Order("member.created_at ASC").First(&fallback).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("查找账号可切换企业失败: %w", err)
	}
	var relation model.OrgOrganizationalUser
	if err := tx.Where("user_id = ? AND org_id = ?", userID, fallback.PrimaryOrgNodeID).First(&relation).Error; err != nil {
		return fmt.Errorf("读取备用企业组织角色失败: %w", err)
	}
	if relation.AuthorityId == nil {
		return errors.New("备用企业组织角色未配置")
	}
	return tx.Model(&system.SysUser{}).Where("id = ?", userID).Updates(map[string]any{
		"tenant_id": fallback.TenantID, "org_id": fallback.PrimaryOrgNodeID, "authority_id": *relation.AuthorityId,
	}).Error
}

func (s *tenantService) ValidateAccess(userID, authorityID, tenantID, orgNodeID uint) error {
	if tenantID == 0 || orgNodeID == 0 || userID == 0 {
		return errors.New("企业租户上下文不完整")
	}
	var tenant model.Tenant
	if err := global.GVA_DB.Select("id", "root_org_id", "status").First(&tenant, tenantID).Error; err != nil {
		return fmt.Errorf("企业租户不存在: %w", err)
	}
	if tenant.Status != model.TenantStatusActive {
		return fmt.Errorf("企业租户状态为 %s", tenant.Status)
	}
	companyID, err := resolveTenantRootCompanyIDWithDB(global.GVA_DB, orgNodeID)
	if err != nil || companyID != tenant.RootOrgID {
		return errors.New("组织节点与企业租户不匹配")
	}
	if authorityID == 888 {
		return nil
	}
	var member model.TenantMember
	if err := global.GVA_DB.Select("status").Where("tenant_id = ? AND user_id = ?", tenantID, userID).First(&member).Error; err != nil {
		return fmt.Errorf("企业成员身份不存在: %w", err)
	}
	if member.Status != model.TenantMemberStatusActive {
		return fmt.Errorf("企业成员状态为 %s", member.Status)
	}
	var relation model.OrgOrganizationalUser
	if err := global.GVA_DB.Select("authority_id").
		Where("org_id = ? AND user_id = ?", orgNodeID, userID).First(&relation).Error; err != nil {
		return fmt.Errorf("校验组织成员关系失败: %w", err)
	}
	if relation.AuthorityId == nil || *relation.AuthorityId != authorityID {
		return errors.New("账号角色已更新，请重新登录")
	}
	return nil
}

func (s *tenantService) Backfill(ctx context.Context) error {
	db := global.GVA_DB.WithContext(ctx)
	var companies []model.Organizational
	if err := db.Where("type = ?", permissionCompanyType).Order("id").Find(&companies).Error; err != nil {
		return fmt.Errorf("读取历史公司节点失败: %w", err)
	}
	companyIDs := make([]uint, 0, len(companies))
	for i := range companies {
		companyIDs = append(companyIDs, companies[i].ID)
		name := fmt.Sprintf("企业-%d", companies[i].ID)
		if companies[i].Name != nil && strings.TrimSpace(*companies[i].Name) != "" {
			name = strings.TrimSpace(*companies[i].Name)
		}
		var tenant model.Tenant
		err := db.Where("root_org_id = ?", companies[i].ID).First(&tenant).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tenant = model.Tenant{
				Code: fmt.Sprintf("legacy-%d", companies[i].ID), Name: name, RootOrgID: companies[i].ID,
				Status: model.TenantStatusActive, PlanCode: "pilot", MemberLimit: 50,
				StorageLimitBytes: 10 * 1024 * 1024 * 1024, MonthlyPointLimit: 100000,
			}
			if err := db.Create(&tenant).Error; err != nil {
				return fmt.Errorf("回填企业租户 %d 失败: %w", companies[i].ID, err)
			}
		} else if err != nil {
			return fmt.Errorf("检查企业租户 %d 失败: %w", companies[i].ID, err)
		}
	}
	if len(companyIDs) == 0 {
		return nil
	}

	var relations []model.OrgOrganizationalUser
	if err := db.Find(&relations).Error; err != nil {
		return fmt.Errorf("读取历史组织成员失败: %w", err)
	}
	sort.Slice(relations, func(i, j int) bool {
		if relations[i].OrgID == nil || relations[j].OrgID == nil {
			return i < j
		}
		return *relations[i].OrgID < *relations[j].OrgID
	})
	for i := range relations {
		if relations[i].OrgID == nil || relations[i].UserID == nil {
			continue
		}
		tenantID, err := s.ResolveTenantID(db, *relations[i].OrgID)
		if err != nil {
			return err
		}
		role := model.TenantRoleMember
		if relations[i].IsAdmin != nil && *relations[i].IsAdmin {
			role = model.TenantRoleAdmin
		}
		if *relations[i].UserID == 1 {
			role = model.TenantRoleOwner
		}
		now := time.Now()
		member := model.TenantMember{
			TenantID: tenantID, UserID: *relations[i].UserID, PrimaryOrgNodeID: *relations[i].OrgID,
			Role: role, Status: model.TenantMemberStatusActive, JoinedAt: &now,
		}
		var existing model.TenantMember
		err = db.Where("tenant_id = ? AND user_id = ?", tenantID, member.UserID).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&member).Error; err != nil {
				return fmt.Errorf("回填企业成员 tenant=%d user=%d 失败: %w", tenantID, member.UserID, err)
			}
		} else if err != nil {
			return fmt.Errorf("检查企业成员 tenant=%d user=%d 失败: %w", tenantID, member.UserID, err)
		}
		if role == model.TenantRoleOwner {
			if err := db.Model(&model.Tenant{}).Where("id = ? AND owner_user_id IS NULL", tenantID).Update("owner_user_id", member.UserID).Error; err != nil {
				return fmt.Errorf("回填企业所有者 tenant=%d 失败: %w", tenantID, err)
			}
		}
	}

	var users []system.SysUser
	if err := db.Where("org_id > 0").Find(&users).Error; err != nil {
		return fmt.Errorf("读取历史用户登录组织失败: %w", err)
	}
	for i := range users {
		tenantID, err := s.ResolveTenantID(db, users[i].OrgId)
		if err != nil {
			return err
		}
		if err := db.Model(&system.SysUser{}).Where("id = ?", users[i].ID).Update("tenant_id", tenantID).Error; err != nil {
			return fmt.Errorf("回填用户 %d 当前企业失败: %w", users[i].ID, err)
		}
	}
	return nil
}
