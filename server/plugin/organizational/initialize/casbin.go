package initialize

import (
	"context"
	"fmt"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Casbin(ctx context.Context) {
	entities := []adapter.CasbinRule{
		// 组织架构权限 - 888角色（超级管理员）
		{Ptype: "p", V0: "888", V1: "/org/createOrganizational", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/deleteOrganizational", V2: "DELETE"},
		{Ptype: "p", V0: "888", V1: "/org/updateOrganizational", V2: "PUT"},
		{Ptype: "p", V0: "888", V1: "/org/joinOrganizationalMember", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/removeOrganizationalMember", V2: "DELETE"},
		{Ptype: "p", V0: "888", V1: "/org/setOrganizationalMemberAuthority", V2: "PUT"},
		{Ptype: "p", V0: "888", V1: "/org/setNodeAdmin", V2: "PUT"},
		{Ptype: "p", V0: "888", V1: "/org/changeLoginOrg", V2: "PUT"},
		{Ptype: "p", V0: "888", V1: "/org/syncAuthority", V2: "PUT"},
		{Ptype: "p", V0: "888", V1: "/org/setAuthorityLevel", V2: "PUT"},
		{Ptype: "p", V0: "888", V1: "/org/addPoints", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/deductPoints", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/rechargePoints", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/systemAddPoints", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/systemRechargePoints", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/systemDeductPoints", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/setMemberPointsLimit", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/resetMemberPointsUsed", V2: "POST"},
		// 组织工具开关(工作台工具入口黑名单):设置仅超管,回显 888/8881;getMyToolBans 走 JWT-only 组不需要 casbin
		{Ptype: "p", V0: "888", V1: "/org/setOrgToolBans", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/getOrgToolBans", V2: "GET"},
		// 组织品牌设置仅超管(API 内还有二次校验);getOrgBranding 走 JWT-only 组不需要 casbin
		{Ptype: "p", V0: "888", V1: "/org/setOrgBranding", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/createOrgMember", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/createInvite", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/disableInvite", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/getInviteList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/bindWX", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/unbindWX", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/getOrganizationalTree", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getOrganizationalMember", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getUser", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getUserLoginList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getSysAuthorityList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getNodeAdminAuthorityList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getInviteAuthorityList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getPointTransactionList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getOrgPointsBalance", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getOrganizationPointBalance", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getUserPointBalance", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getMemberPointsList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/getWXUserInfo", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/isWXBound", V2: "GET"},
		// 第三方接口按次计费配置(平台级,仅超管 888)
		{Ptype: "p", V0: "888", V1: "/org/getApiCallPriceList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/upsertApiCallPrice", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/deleteApiCallPrice", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/syncApiCallCatalog", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/test", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/org/wxLogin", V2: "POST"},
		{Ptype: "p", V0: "888", V1: "/org/registerWithWX", V2: "POST"},

		// 组织架构权限 - 8881角色（团队负责人）
		{Ptype: "p", V0: "8881", V1: "/org/createOrganizational", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/updateOrganizational", V2: "PUT"},
		{Ptype: "p", V0: "8881", V1: "/org/joinOrganizationalMember", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/removeOrganizationalMember", V2: "DELETE"},
		{Ptype: "p", V0: "8881", V1: "/org/setOrganizationalMemberAuthority", V2: "PUT"},
		{Ptype: "p", V0: "8881", V1: "/org/changeLoginOrg", V2: "PUT"},
		// 注:直接增减团队池(addPoints/deductPoints/rechargePoints)=凭空铸造/销毁积分(等同真金白银的 AI 成本),
		// 收归平台超管 888,团队负责人(8881)不再授予(修复审查:8881 可向任意节点凭空充值架空预算)。
		// 8881 仍可管理本团队成员的个人配额(下两行,且接口内已加团队归属校验)。
		{Ptype: "p", V0: "8881", V1: "/org/setMemberPointsLimit", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/resetMemberPointsUsed", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/getOrgToolBans", V2: "GET"}, // 团队负责人可查看本组织工具开关(service 内有节点归属校验)
		// 邀请注册:团队负责人可为本团队生成邀请链接(接口内有 CanManageOrgNode 归属校验+角色范围校验)。
		// 团队池充值走支付宝真金白银(/alipay/createPointsOrder,JWT即可),与凭空铸造(addPoints)不同,不在此放开。
		{Ptype: "p", V0: "8881", V1: "/org/createOrgMember", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/createInvite", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/disableInvite", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/getInviteList", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/bindWX", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/unbindWX", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/getOrganizationalTree", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getOrganizationalMember", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getUser", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getUserLoginList", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getNodeAdminAuthorityList", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getInviteAuthorityList", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getPointTransactionList", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getOrgPointsBalance", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getOrganizationPointBalance", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getUserPointBalance", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getMemberPointsList", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/getWXUserInfo", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/isWXBound", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/test", V2: "GET"},
		{Ptype: "p", V0: "8881", V1: "/org/wxLogin", V2: "POST"},
		{Ptype: "p", V0: "8881", V1: "/org/registerWithWX", V2: "POST"},

		// 组织架构权限 - 9528角色（测试角色）
		{Ptype: "p", V0: "9528", V1: "/org/changeLoginOrg", V2: "PUT"},
		{Ptype: "p", V0: "9528", V1: "/org/bindWX", V2: "POST"},
		{Ptype: "p", V0: "9528", V1: "/org/unbindWX", V2: "POST"},
		{Ptype: "p", V0: "9528", V1: "/org/getOrganizationalTree", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/getOrganizationalMember", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/getUser", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/getUserLoginList", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/getPointTransactionList", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/getOrgPointsBalance", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/getOrganizationPointBalance", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/getUserPointBalance", V2: "GET"},
		// 9528(测试角色)不再授予成员配额列表(含真实姓名/角色 PII),修复审查信息泄露。
		{Ptype: "p", V0: "9528", V1: "/org/getWXUserInfo", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/isWXBound", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/test", V2: "GET"},
		{Ptype: "p", V0: "9528", V1: "/org/wxLogin", V2: "POST"},
		{Ptype: "p", V0: "9528", V1: "/org/registerWithWX", V2: "POST"},

		// 组织架构权限 - 9527角色（客户端角色）
		{Ptype: "p", V0: "9527", V1: "/org/changeLoginOrg", V2: "PUT"},
		{Ptype: "p", V0: "9527", V1: "/org/bindWX", V2: "POST"},
		{Ptype: "p", V0: "9527", V1: "/org/unbindWX", V2: "POST"},
		{Ptype: "p", V0: "9527", V1: "/org/getOrganizationalTree", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/org/getUserLoginList", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/org/getOrgPointsBalance", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/org/getOrganizationPointBalance", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/org/getUserPointBalance", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/org/getWXUserInfo", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/org/isWXBound", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/org/test", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/org/wxLogin", V2: "POST"},
		{Ptype: "p", V0: "9527", V1: "/org/registerWithWX", V2: "POST"},
	}

	entities = append(entities, clientSessionCasbinRules()...)
	RegisterCasbinRules(entities...)
	if err := repairSelfOrganizationRead(ctx); err != nil {
		zap.L().Error("补齐角色本人组织读取权限失败", zap.Error(err))
	}
	if err := global.GVA_DB.WithContext(ctx).
		Where("v1 IN ?", retiredEnterpriseAPIPaths).
		Delete(&adapter.CasbinRule{}).Error; err != nil {
		zap.L().Error("清理已下线的企业管理 Casbin 规则失败", zap.Error(err))
	}
	if err := global.GVA_DB.WithContext(ctx).
		Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", "p", "8881", "/org/setOrgBranding", "POST").
		Delete(&adapter.CasbinRule{}).Error; err != nil {
		zap.L().Error("恢复组织品牌原始授权失败", zap.Error(err))
	}
	RegisterMenuAuthorities()
}

// repairSelfOrganizationRead also covers existing custom roles. The API derives
// userID only from JWT and queries that user's memberships; this is not an
// organization-management grant. Run during startup before serving requests.
func repairSelfOrganizationRead(ctx context.Context) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var roleIDs []uint
		if err := tx.Model(&model.SysAuthority{}).Where("deleted_at IS NULL").Pluck("authority_id", &roleIDs).Error; err != nil {
			return fmt.Errorf("read active roles for self organization permission: %w", err)
		}
		for _, roleID := range roleIDs {
			rule := adapter.CasbinRule{Ptype: "p", V0: fmt.Sprint(roleID), V1: "/org/getUserLoginList", V2: "GET"}
			if err := tx.Where(&rule).FirstOrCreate(&rule).Error; err != nil {
				return fmt.Errorf("repair self organization read for role %d: %w", roleID, err)
			}
		}
		return nil
	})
}

// clientSessionCasbinRules repairs existing client roles at startup. These APIs
// derive the menu role, user UUID and logout token from the authenticated session;
// do not replace this list with broader system or management permission defaults.
func clientSessionCasbinRules() []adapter.CasbinRule {
	return []adapter.CasbinRule{
		{Ptype: "p", V0: "9527", V1: "/menu/getMenu", V2: "POST"},
		{Ptype: "p", V0: "9527", V1: "/user/getUserInfo", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/jwt/jsonInBlacklist", V2: "POST"},
	}
}

// RegisterCasbinRules 注册casbin权限规则
func RegisterCasbinRules(rules ...adapter.CasbinRule) {
	var existingRules []adapter.CasbinRule
	var conditions []string
	var values []interface{}

	// 构建查询条件：ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?
	for i := range rules {
		conditions = append(conditions, "(ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?)")
		values = append(values, rules[i].Ptype, rules[i].V0, rules[i].V1, rules[i].V2)
	}

	if len(conditions) > 0 {
		query := "(" + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " OR " + conditions[i]
		}
		query += ")"

		global.GVA_DB.Where(query, values...).Find(&existingRules)
	}

	// 创建已存在规则的map，key为"ptype:v0:v1:v2"
	existingMap := make(map[string]bool)
	for _, rule := range existingRules {
		key := rule.Ptype + ":" + rule.V0 + ":" + rule.V1 + ":" + rule.V2
		existingMap[key] = true
	}

	// 筛选出需要注册的规则
	var needRegister []adapter.CasbinRule
	for _, rule := range rules {
		key := rule.Ptype + ":" + rule.V0 + ":" + rule.V1 + ":" + rule.V2
		if !existingMap[key] {
			needRegister = append(needRegister, rule)
		}
	}

	// 注册需要注册的规则
	if len(needRegister) > 0 {
		err := global.GVA_DB.Create(&needRegister).Error
		if err != nil {
			fmt.Printf("Error registering Casbin rules: %v\n", err)
		} else {
			fmt.Printf("Successfully registered %d Casbin rules\n", len(needRegister))
		}
	}
}

// RegisterMenuAuthorities 为角色注册菜单权限
func RegisterMenuAuthorities() {
	// 获取组织架构的菜单
	var orgMenus []model.SysBaseMenu
	db := global.GVA_DB

	// 查找组织架构相关菜单
	db.Where("name IN (?)", []string{"organizationalMenu", "org", "syncAuthority"}).Find(&orgMenus)

	if len(orgMenus) == 0 {
		fmt.Println("No organizational menus found to assign")
		return
	}

	// 为888超级管理员角色添加组织架构菜单权限
	var auth888 model.SysAuthority
	if err := db.Where("authority_id = ?", 888).First(&auth888).Error; err != nil {
		fmt.Printf("Error finding authority 888: %v\n", err)
		return
	}

	// 获取当前已有的菜单权限
	var currentMenus []model.SysBaseMenu
	if err := db.Model(&auth888).Association("SysBaseMenus").Find(&currentMenus); err != nil {
		fmt.Printf("Error getting current menus for authority 888: %v\n", err)
		return
	}

	// 合并现有菜单和组织架构菜单
	existingMenuMap := make(map[uint]bool)
	for _, menu := range currentMenus {
		existingMenuMap[menu.ID] = true
	}

	var newMenus []model.SysBaseMenu
	for _, menu := range orgMenus {
		if !existingMenuMap[menu.ID] {
			newMenus = append(newMenus, menu)
		}
	}

	if len(newMenus) > 0 {
		// 添加新的组织架构菜单权限
		if err := db.Model(&auth888).Association("SysBaseMenus").Append(newMenus); err != nil {
			fmt.Printf("Error adding organizational menus to authority 888: %v\n", err)
		} else {
			fmt.Printf("Successfully added %d organizational menus to authority 888\n", len(newMenus))
		}
	} else {
		fmt.Println("All organizational menus already assigned to authority 888")
	}
}
