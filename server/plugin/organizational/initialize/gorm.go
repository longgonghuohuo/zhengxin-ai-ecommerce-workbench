package initialize

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"

	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		&model.Organizational{},
		&model.OrgAuthorityPermission{},
		&model.OrgOrganizationalUser{},
		&model.PointTransaction{},
		&model.AIPointsReservation{},
		&model.MemberPoints{},
		&model.WXUserInfo{},
		&model.OrgInvite{},
		&model.OrgToolBan{},
		&model.Tenant{},
		&model.TenantMember{},
	)
	if err != nil {
		err = errors.Wrap(err, "注册表失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
		return
	}

	// 积分流水表(org_point_transactions)是全站计费共用台账,增长无上界。
	// 列表主查询 WHERE org_node_id=? ORDER BY created_at DESC,成员明细再叠加 operator_id 过滤;
	// GVA_MODEL 的 created_at 无法用 gorm tag 加复合索引,这里手工补两条索引避免全表扫描+排序。
	for _, idx := range []string{
		`CREATE INDEX IF NOT EXISTS idx_pt_org_created ON org_point_transactions (org_node_id, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_pt_org_operator ON org_point_transactions (org_node_id, operator_id)`,
	} {
		if e := global.GVA_DB.WithContext(ctx).Exec(idx).Error; e != nil {
			zap.L().Warn("创建积分流水索引失败(不影响启动)", zap.String("sql", idx), zap.Error(e))
		}
	}

	// 初始化基础数据
	initializeData(ctx)
}

// initializeData 初始化基础数据
func initializeData(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)

	// 检查是否已存在根公司
	var existingOrg model.Organizational
	err := db.Where("parent_id = ? AND type = ?", 0, 1).First(&existingOrg).Error
	if err == nil {
		zap.L().Info("根公司已存在，检查数据完整性", zap.Uint("org_id", existingOrg.ID))
		// 根公司已存在，检查并修复相关数据
		ensureDataIntegrity(ctx, existingOrg.ID)
		return
	}

	// 创建根公司
	name := "根公司"
	orgType := 1
	parentID := uint(0)
	sort := 1
	status := 1

	rootOrg := &model.Organizational{
		Name:     &name,
		Type:     &orgType, // 1:公司 2:部门 3:其它
		ParentID: parentID, // 根节点
		Sort:     &sort,
		Status:   &status, // 1:正常 2:禁用
	}

	if err := db.Create(rootOrg).Error; err != nil {
		zap.L().Error("创建根公司失败", zap.Error(err))
		return
	}

	zap.L().Info("根公司创建成功", zap.Uint("org_id", rootOrg.ID))

	// 确保数据完整性
	ensureDataIntegrity(ctx, rootOrg.ID)

	zap.L().Info("组织架构插件初始化完成")
}

// ensureDataIntegrity 确保数据完整性
func ensureDataIntegrity(ctx context.Context, rootOrgID uint) {
	db := global.GVA_DB.WithContext(ctx)

	// 1. 检查并更新管理员用户的组织ID
	var adminUser system.SysUser
	err := db.Where("id = ?", 1).First(&adminUser).Error
	if err != nil {
		zap.L().Warn("未找到管理员用户(ID=1)", zap.Error(err))
	} else {
		// 如果管理员用户的org_id为0，则更新为根公司ID
		if adminUser.OrgId == 0 {
			if err := db.Model(&adminUser).Update("org_id", rootOrgID).Error; err != nil {
				zap.L().Error("更新管理员用户组织ID失败", zap.Error(err))
			} else {
				zap.L().Info("管理员用户组织ID更新成功", zap.Uint("org_id", rootOrgID))
			}
		} else {
			zap.L().Info("管理员用户已有组织ID", zap.Uint("current_org_id", adminUser.OrgId))
		}
	}

	// 2. 检查并创建用户组织关系
	var existingOrgUser model.OrgOrganizationalUser
	err = db.Where("org_id = ? AND user_id = ?", rootOrgID, 1).First(&existingOrgUser).Error
	if err != nil {
		// 不存在，创建用户组织关系
		authorityID := uint(888)
		isAdmin := true
		userID := uint(1)

		orgUser := &model.OrgOrganizationalUser{
			OrgID:       &rootOrgID,
			UserID:      &userID,      // 管理员用户ID
			AuthorityId: &authorityID, // 管理员角色ID
			IsAdmin:     &isAdmin,
		}

		if err := db.Create(orgUser).Error; err != nil {
			zap.L().Error("创建用户组织关系失败", zap.Error(err))
		} else {
			zap.L().Info("用户组织关系创建成功",
				zap.Uint("org_id", rootOrgID),
				zap.Uint("user_id", 1),
				zap.Uint("authority_id", 888))
		}
	} else {
		zap.L().Info("用户组织关系已存在",
			zap.Uint("org_id", rootOrgID),
			zap.Uint("user_id", 1))
	}

	// 3. 检查管理员用户是否有正确的权限
	var adminAuthority system.SysAuthority
	err = db.Where("authority_id = ?", 888).First(&adminAuthority).Error
	if err != nil {
		zap.L().Warn("未找到管理员权限角色(ID=888)", zap.Error(err))
	} else {
		zap.L().Info("管理员权限角色验证通过", zap.String("authority_name", adminAuthority.AuthorityName))
	}
}
