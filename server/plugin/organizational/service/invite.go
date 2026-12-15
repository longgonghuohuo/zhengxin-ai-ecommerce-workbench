package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/response"
	sysUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var InviteService = new(inviteService)

type inviteService struct{}

func generateInviteCode() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("生成邀请码失败: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// CreateInvite 创建邀请链接。角色合法性(仅可分配范围内角色)由 API 层结合登录态校验。
func (s *inviteService) CreateInvite(ctx context.Context, req request.CreateInviteRequest, inviterID uint) (*model.OrgInvite, error) {
	var org model.Organizational
	if err := global.GVA_DB.First(&org, req.OrgNodeId).Error; err != nil {
		return nil, errors.New("团队不存在")
	}
	if org.Status != nil && *org.Status == 2 {
		return nil, errors.New("团队已禁用")
	}
	var auth system.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", req.AuthorityId).First(&auth).Error; err != nil {
		return nil, errors.New("角色不存在")
	}
	if req.MaxUses < 0 || req.ExpireDays < 0 {
		return nil, errors.New("使用次数与有效天数不能为负数")
	}

	code, err := generateInviteCode()
	if err != nil {
		return nil, err
	}

	invite := model.OrgInvite{
		Code:          code,
		OrgNodeId:     &req.OrgNodeId,
		InviterUserId: &inviterID,
		AuthorityId:   &req.AuthorityId,
		MaxUses:       req.MaxUses,
		Status:        1,
		Remark:        req.Remark,
	}
	if req.ExpireDays > 0 {
		expiresAt := time.Now().AddDate(0, 0, req.ExpireDays)
		invite.ExpiresAt = &expiresAt
	}
	if err := global.GVA_DB.Create(&invite).Error; err != nil {
		return nil, fmt.Errorf("创建邀请失败: %w", err)
	}
	return &invite, nil
}

// GetInviteList 团队的邀请记录列表
func (s *inviteService) GetInviteList(ctx context.Context, orgNodeId uint) ([]orgResponse.InviteItem, error) {
	var invites []model.OrgInvite
	err := global.GVA_DB.Where("org_node_id = ?", orgNodeId).
		Preload("Inviter").Preload("Authority").
		Order("created_at DESC").Find(&invites).Error
	if err != nil {
		return nil, err
	}
	items := make([]orgResponse.InviteItem, 0, len(invites))
	for _, iv := range invites {
		item := orgResponse.InviteItem{OrgInvite: iv}
		if iv.Inviter != nil {
			item.InviterName = iv.Inviter.NickName
		}
		if iv.Authority != nil {
			item.AuthorityName = iv.Authority.AuthorityName
		}
		// 不把完整用户/角色对象回给前端(含敏感字段)
		item.Inviter = nil
		item.Authority = nil
		items = append(items, item)
	}
	return items, nil
}

// GetInviteByID 按ID取邀请记录(供 API 层做归属校验)
func (s *inviteService) GetInviteByID(ctx context.Context, id uint) (*model.OrgInvite, error) {
	var invite model.OrgInvite
	if err := global.GVA_DB.First(&invite, id).Error; err != nil {
		return nil, errors.New("邀请记录不存在")
	}
	return &invite, nil
}

// DisableInvite 停用邀请链接
func (s *inviteService) DisableInvite(ctx context.Context, id uint) error {
	return global.GVA_DB.Model(&model.OrgInvite{}).Where("id = ?", id).Update("status", 2).Error
}

// validateInvite 校验邀请码可用性,返回不可用原因(空串=可用)
func validateInvite(invite *model.OrgInvite) string {
	if invite.Status != 1 {
		return "邀请已停用"
	}
	if invite.ExpiresAt != nil && time.Now().After(*invite.ExpiresAt) {
		return "邀请已过期"
	}
	if invite.MaxUses > 0 && invite.UsedCount >= invite.MaxUses {
		return "邀请使用次数已达上限"
	}
	return ""
}

// GetInviteInfo 公开接口:凭邀请码查看团队名/邀请人/可用性
func (s *inviteService) GetInviteInfo(ctx context.Context, code string) (*orgResponse.InviteInfo, error) {
	var invite model.OrgInvite
	if err := global.GVA_DB.Where("code = ?", code).Preload("Inviter").First(&invite).Error; err != nil {
		return nil, errors.New("邀请链接无效")
	}
	info := &orgResponse.InviteInfo{Valid: true}
	if reason := validateInvite(&invite); reason != "" {
		info.Valid = false
		info.Reason = reason
	}
	if invite.OrgNodeId != nil {
		var org model.Organizational
		if err := global.GVA_DB.First(&org, *invite.OrgNodeId).Error; err == nil && org.Name != nil {
			info.OrgName = *org.Name
		}
	}
	if invite.Inviter != nil {
		info.InviterName = invite.Inviter.NickName
	}
	return info, nil
}

// RegisterByInvite 公开接口:凭邀请码注册新用户并加入团队。
// 事务内 FOR UPDATE 锁邀请行,防止并发注册突破使用次数上限。
func (s *inviteService) RegisterByInvite(ctx context.Context, req request.RegisterByInviteRequest) error {
	var orgID, userID, authorityID uint
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var invite model.OrgInvite
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("code = ?", req.Code).First(&invite).Error; err != nil {
			return errors.New("邀请链接无效")
		}
		if reason := validateInvite(&invite); reason != "" {
			return errors.New(reason)
		}
		if invite.OrgNodeId == nil || invite.AuthorityId == nil {
			return errors.New("邀请数据不完整")
		}

		var org model.Organizational
		if err := tx.First(&org, *invite.OrgNodeId).Error; err != nil {
			return errors.New("团队不存在")
		}
		if org.Status != nil && *org.Status == 2 {
			return errors.New("团队已禁用")
		}

		tenantID, err := Service.Tenant.ResolveTenantID(tx, *invite.OrgNodeId)
		if err != nil {
			return fmt.Errorf("邀请目标未绑定企业空间: %w", err)
		}
		var tenant model.Tenant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&tenant, tenantID).Error; err != nil {
			return fmt.Errorf("企业空间不存在: %w", err)
		}
		if tenant.Status != model.TenantStatusActive {
			return errors.New("企业空间当前不可加入")
		}
		var activeMembers int64
		if err := tx.Model(&model.TenantMember{}).
			Where("tenant_id = ? AND status = ?", tenantID, model.TenantMemberStatusActive).Count(&activeMembers).Error; err != nil {
			return fmt.Errorf("检查企业成员额度失败: %w", err)
		}
		if tenant.MemberLimit > 0 && activeMembers >= int64(tenant.MemberLimit) {
			return errors.New("企业成员数量已达到上限")
		}

		var account system.SysUser
		newAccount := false
		err = tx.Where("username = ?", req.Username).First(&account).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			newAccount = true
			account = system.SysUser{
				UUID:        uuid.New(),
				Username:    req.Username,
				Password:    sysUtils.BcryptHash(req.Password),
				NickName:    req.NickName,
				AuthorityId: *invite.AuthorityId,
				Authorities: []system.SysAuthority{{AuthorityId: *invite.AuthorityId}},
				OrgId:       *invite.OrgNodeId,
				TenantId:    tenantID,
				Enable:      1,
			}
			if err := tx.Create(&account).Error; err != nil {
				return fmt.Errorf("创建用户失败: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("读取已有账号失败: %w", err)
		} else if !sysUtils.BcryptCheck(req.Password, account.Password) {
			return errors.New("账号已存在，请输入该账号的正确密码后加入企业")
		}

		var existingMembership int64
		if err := tx.Model(&model.TenantMember{}).Where("tenant_id = ? AND user_id = ?", tenantID, account.ID).Count(&existingMembership).Error; err != nil {
			return fmt.Errorf("检查企业成员身份失败: %w", err)
		}
		if existingMembership > 0 {
			return errors.New("该账号已经加入当前企业")
		}

		isAdmin := *invite.AuthorityId == tenantOwnerAuthorityID
		orgUser := model.OrgOrganizationalUser{
			OrgID:       invite.OrgNodeId,
			UserID:      &account.ID,
			AuthorityId: invite.AuthorityId,
			IsAdmin:     &isAdmin,
		}
		if err := tx.Create(&orgUser).Error; err != nil {
			return fmt.Errorf("加入团队失败: %w", err)
		}
		now := time.Now()
		role := model.TenantRoleMember
		if *invite.AuthorityId == tenantOwnerAuthorityID {
			role = model.TenantRoleAdmin
		}
		tenantMember := model.TenantMember{
			TenantID: tenantID, UserID: account.ID, PrimaryOrgNodeID: *invite.OrgNodeId,
			Role: role, Status: model.TenantMemberStatusActive, InvitedBy: invite.InviterUserId, JoinedAt: &now,
		}
		if err := tx.Create(&tenantMember).Error; err != nil {
			return fmt.Errorf("创建企业成员身份失败: %w", err)
		}
		if newAccount {
			if err := tx.Model(&system.SysUser{}).Where("id = ?", account.ID).Updates(map[string]any{
				"org_id": *invite.OrgNodeId, "tenant_id": tenantID, "authority_id": *invite.AuthorityId,
			}).Error; err != nil {
				return fmt.Errorf("初始化新账号登录企业失败: %w", err)
			}
		}

		if err := tx.Model(&model.OrgInvite{}).Where("id = ?", invite.ID).
			Update("used_count", gorm.Expr("used_count + 1")).Error; err != nil {
			return err
		}

		orgID, userID, authorityID = *invite.OrgNodeId, account.ID, *invite.AuthorityId
		return nil
	})
	if err != nil {
		return err
	}
	PermissionService.CacheAddNodeUser(orgID, userID, authorityID)
	return nil
}

// CreateMember 直接创建员工账号，并在同一事务中完成企业及组织节点入职。
func (s *inviteService) CreateMember(ctx context.Context, req request.CreateOrgMemberRequest, operatorID uint) error {
	var orgID, userID, authorityID uint
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var org model.Organizational
		if err := tx.First(&org, req.OrgNodeId).Error; err != nil {
			return errors.New("组织节点不存在")
		}
		if org.Status != nil && *org.Status == 2 {
			return errors.New("该组织节点已禁用")
		}
		var auth system.SysAuthority
		if err := tx.Where("authority_id = ?", req.AuthorityId).First(&auth).Error; err != nil {
			return errors.New("角色不存在")
		}

		tenantID, err := Service.Tenant.ResolveTenantID(tx, req.OrgNodeId)
		if err != nil {
			return fmt.Errorf("目标节点未绑定企业空间: %w", err)
		}
		var tenant model.Tenant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&tenant, tenantID).Error; err != nil {
			return fmt.Errorf("企业空间不存在: %w", err)
		}
		if tenant.Status != model.TenantStatusActive {
			return errors.New("企业空间当前不可加入")
		}
		var activeMembers int64
		if err := tx.Model(&model.TenantMember{}).
			Where("tenant_id = ? AND status = ?", tenantID, model.TenantMemberStatusActive).
			Count(&activeMembers).Error; err != nil {
			return fmt.Errorf("检查企业成员额度失败: %w", err)
		}
		if tenant.MemberLimit > 0 && activeMembers >= int64(tenant.MemberLimit) {
			return errors.New("企业成员数量已达到上限")
		}

		username := strings.TrimSpace(req.Username)
		if err := tx.Where("username = ?", username).First(&system.SysUser{}).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
			if err == nil {
				return errors.New("用户名已存在，请换一个")
			}
			return fmt.Errorf("检查用户名失败: %w", err)
		}

		account := system.SysUser{
			UUID: uuid.New(), Username: username, Password: sysUtils.BcryptHash(req.Password),
			NickName: strings.TrimSpace(req.NickName), Phone: strings.TrimSpace(req.Phone),
			Email: strings.TrimSpace(req.Email), AuthorityId: req.AuthorityId,
			Authorities: []system.SysAuthority{{AuthorityId: req.AuthorityId}},
			OrgId:       req.OrgNodeId, TenantId: tenantID, Enable: 1,
		}
		if err := tx.Create(&account).Error; err != nil {
			return fmt.Errorf("创建员工账号失败: %w", err)
		}

		isAdmin := req.AuthorityId == tenantOwnerAuthorityID
		orgUser := model.OrgOrganizationalUser{
			OrgID: &req.OrgNodeId, UserID: &account.ID, AuthorityId: &req.AuthorityId, IsAdmin: &isAdmin,
		}
		if err := tx.Create(&orgUser).Error; err != nil {
			return fmt.Errorf("加入组织节点失败: %w", err)
		}
		now := time.Now()
		role := model.TenantRoleMember
		if isAdmin {
			role = model.TenantRoleAdmin
		}
		member := model.TenantMember{
			TenantID: tenantID, UserID: account.ID, PrimaryOrgNodeID: req.OrgNodeId,
			Role: role, Status: model.TenantMemberStatusActive, InvitedBy: &operatorID, JoinedAt: &now,
		}
		if err := tx.Create(&member).Error; err != nil {
			return fmt.Errorf("创建企业成员身份失败: %w", err)
		}
		orgID, userID, authorityID = req.OrgNodeId, account.ID, req.AuthorityId
		return nil
	})
	if err != nil {
		return err
	}
	PermissionService.CacheAddNodeUser(orgID, userID, authorityID)
	return nil
}
