package service

import (
	"errors"
	"fmt"
	"strconv"

	casbinutil "github.com/casbin/casbin/v2/util"
	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
)

type businessCompanyIdentity struct {
	TenantID, CompanyID     uint
	CompanyName, TenantName string
}
type businessActorIdentity struct {
	businessCompanyIdentity
	UserID, AuthorityID uint
	TenantRole          string
}

// businessCompanyForOrg verifies the live organization chain. It never treats a cached
// org ID fallback as a company, and keeps nearest-company and root-tenant distinct.
func businessCompanyForOrg(db *gorm.DB, sourceOrgID uint) (businessCompanyIdentity, error) {
	var identity businessCompanyIdentity
	if sourceOrgID == 0 {
		return identity, businessDenied("缺少来源组织")
	}
	visited := make(map[uint]bool)
	current, rootCompany := sourceOrgID, uint(0)
	for current != 0 {
		if visited[current] || len(visited) >= 64 {
			return identity, businessDenied("组织树无效")
		}
		visited[current] = true
		var node orgModel.Organizational
		if err := db.Select("id", "name", "type", "status", "parent_id").First(&node, current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return identity, businessDenied("来源组织不存在")
			}
			return identity, fmt.Errorf("读取组织节点 %d 失败: %w", current, err)
		}
		if node.Status == nil || *node.Status != 1 {
			return identity, businessDenied("来源组织或上级组织已停用")
		}
		if node.Type != nil && *node.Type == 1 {
			if identity.CompanyID == 0 {
				identity.CompanyID = node.ID
				if node.Name != nil {
					identity.CompanyName = *node.Name
				}
			}
			rootCompany = node.ID
		}
		current = node.ParentID
	}
	if identity.CompanyID == 0 {
		return identity, businessDenied("来源组织不属于有效公司")
	}
	tenantID, err := Service.Tenant.ResolveTenantID(db, sourceOrgID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return identity, businessDenied("公司未绑定企业租户")
		}
		return identity, fmt.Errorf("解析公司企业租户失败: %w", err)
	}
	var tenant orgModel.Tenant
	if err := db.Select("id", "root_org_id", "name", "status").First(&tenant, tenantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return identity, businessDenied("企业租户不存在")
		}
		return identity, fmt.Errorf("读取企业租户失败: %w", err)
	}
	if tenant.RootOrgID != rootCompany || tenant.Status != orgModel.TenantStatusActive {
		return identity, businessDenied("企业租户已停用或公司归属不匹配")
	}
	identity.TenantID, identity.TenantName = tenant.ID, tenant.Name
	return identity, nil
}

func resolveBusinessActor(db *gorm.DB, userID, sourceOrgID uint) (businessActorIdentity, error) {
	var actor businessActorIdentity
	if userID == 0 {
		return actor, businessDenied("缺少用户身份")
	}
	company, err := businessCompanyForOrg(db, sourceOrgID)
	if err != nil {
		return actor, err
	}
	var user system.SysUser
	if err := db.Select("id", "enable", "authority_id").First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return actor, businessDenied("账号不存在")
		}
		return actor, fmt.Errorf("校验账号失败: %w", err)
	}
	if user.Enable != 1 {
		return actor, businessDenied("账号已停用")
	}
	// Even platform administrators need explicit live company membership to generate.
	var member orgModel.TenantMember
	if err := db.Select("status", "role").Where("tenant_id = ? AND user_id = ?", company.TenantID, userID).First(&member).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return actor, businessDenied("当前用户不是企业成员")
		}
		return actor, fmt.Errorf("校验企业成员失败: %w", err)
	}
	if member.Status != orgModel.TenantMemberStatusActive {
		return actor, businessDenied("企业成员已停用或退出")
	}
	var relation orgModel.OrgOrganizationalUser
	if err := db.Select("authority_id").Where("org_id = ? AND user_id = ?", sourceOrgID, userID).First(&relation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return actor, businessDenied("当前用户不是来源组织成员")
		}
		return actor, fmt.Errorf("校验组织成员角色失败: %w", err)
	}
	if relation.AuthorityId == nil || *relation.AuthorityId == 0 {
		return actor, businessDenied("组织角色无效")
	}
	role := *relation.AuthorityId
	if user.AuthorityId == 888 {
		role = 888
	}
	if err := requireBusinessRole(db, role); err != nil {
		return actor, err
	}
	return businessActorIdentity{businessCompanyIdentity: company, UserID: userID, AuthorityID: role, TenantRole: member.Role}, nil
}
func requireBusinessRole(db *gorm.DB, role uint) error {
	var count int64
	if err := db.Model(&system.SysAuthority{}).Where("authority_id = ? AND deleted_at IS NULL", role).Count(&count).Error; err != nil {
		return fmt.Errorf("校验角色失败: %w", err)
	}
	if count != 1 {
		return businessDenied("当前角色不存在或已删除")
	}
	return nil
}

// Read policies from DB on every paid operation, including workers, so revoked
// API permissions do not survive in a token, queue payload or enforcer snapshot.
func requireBusinessAPI(db *gorm.DB, role uint, createPath string) error {
	policies := make([]adapter.CasbinRule, 0)
	if err := db.Where("ptype = ? AND v0 = ? AND v2 = ?", "p", strconv.FormatUint(uint64(role), 10), "POST").Find(&policies).Error; err != nil {
		return fmt.Errorf("读取业务角色权限失败: %w", err)
	}
	for _, p := range policies {
		if casbinutil.KeyMatch2(createPath, p.V1) {
			return nil
		}
	}
	return businessDenied("当前角色没有该业务的生成接口权限")
}
