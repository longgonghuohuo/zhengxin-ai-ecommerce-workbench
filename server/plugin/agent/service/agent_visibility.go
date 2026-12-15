package service

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

// applyAgentVisibilityFilter 助理可见性统一过滤（列表 / Tag分组 / UUID清单共用），
// 必须与 canViewAgent 语义一致，防止「列表可见、点进 403」。
// 可见 = 层级可达（沿用 ApplyOwnedResourceFilter 语义）
//
//	∪ platform 平台公用（跨组织所有登录用户）
//	∪ 组织获配（级联：grant.org_id 命中登录组织祖先链 = 分配给某节点则整棵子树可见）
func (s *agt) applyAgentVisibilityFilter(db *gorm.DB, c *gin.Context) *gorm.DB {
	currentUserID := sys_utils.GetUserID(c)
	db = db.Where("COALESCE(managed_by, '') <> ? OR org_id = ?", "operations_analysis", sys_utils.GetOrgId(c))
	companyIDs := orgService.Service.Organizational.GetOrgCompanyScopeIDs(c)
	// 私有(private)硬隔离：「仅创建者可见」字面成立——任何权限等级（含 ALL/超管）都看不到他人的私有助理。
	// 放在所有分支之前统一兜底（防 ALL 直通、防组织分支、防 grant 子查询带出他人私有）。
	db = db.Where(
		"(created_by = ? AND (org_id IN ? OR org_id IS NULL)) OR COALESCE(visibility_scope, '') <> ?",
		currentUserID,
		companyIDs,
		orgService.ResourceVisibilityPrivate,
	)

	level, ok := orgService.Service.Organizational.GetCurrentPermissionLevel(c)
	if !ok {
		// 无组织权限记录：仅平台公用可见（与 ApplyOwnedResourceFilter 的 1=0 相比放宽 platform，工作台不至于全空）
		return db.Where("visibility_scope = ?", orgService.ResourceVisibilityPlatform)
	}
	if level == permission.ALL {
		return db.Where("org_id IN ? OR visibility_scope = ?", companyIDs, orgService.ResourceVisibilityPlatform)
	}

	grantSub := global.GVA_DB.Model(&model.AgentOrgGrant{}).Select("agent_uuid").
		Where("org_id IN ?", orgService.Service.Organizational.GetOrgAncestorAndSelfIDs(c))

	if level == permission.SELF {
		currentOrgID := sys_utils.GetOrgId(c)

		// 成员白名单收窄（Phase2）：本节点存在白名单记录的助理，仅白名单成员可见。
		// 只作用于「组织可见/platform/获配」三类，自建（created_by=me）恒可见，故放在 OR 的右侧分支内。
		narrowedSub := global.GVA_DB.Model(&model.AgentMemberGrant{}).Select("agent_uuid").
			Where("org_node_id = ?", currentOrgID)
		myWhitelistSub := global.GVA_DB.Model(&model.AgentMemberGrant{}).Select("agent_uuid").
			Where("org_node_id = ? AND user_id = ?", currentOrgID, currentUserID)

		// 组织可见档按【本公司范围】放行（org_id IN companyIDs），与单条鉴权 canViewAgent →
		// CanViewOwnedResource 的公司级语义对齐——原先按登录节点精确匹配(org_id = currentOrgID)
		// 会让同公司异部门的组织可见助理「直链可开、列表隐身」，工作台企业/公共两区都不出现。
		return db.Where(
			"(created_by = ? AND (org_id IN ? OR org_id IS NULL)) OR ("+
				"((org_id IN ? AND COALESCE(visibility_scope,'') IN ?) OR visibility_scope = ? OR uuid IN (?))"+
				" AND NOT (uuid IN (?) AND uuid NOT IN (?))"+
				")",
			currentUserID,
			companyIDs,
			companyIDs,
			[]string{"", orgService.ResourceVisibilityOrganization},
			orgService.ResourceVisibilityPlatform,
			grantSub,
			narrowedSub,
			myWhitelistSub,
		)
	}

	orgIDs, ok := orgService.Service.Organizational.GetAccessibleOrgIDs(c)
	if !ok || len(orgIDs) == 0 {
		return db.Where("visibility_scope = ? OR uuid IN (?)", orgService.ResourceVisibilityPlatform, grantSub)
	}
	// 组织可见档同样对齐公司范围：DEPARTMENT 级的可达组织(orgIDs)是部门子树、窄于
	// canViewAgent 的公司级语义；补一条公司范围的 organization 档条件，其余语义(orgIDs/platform/grant)不变。
	return db.Where(
		"(org_id IN ? AND COALESCE(visibility_scope,'') IN ?) OR org_id IN ? OR visibility_scope = ? OR uuid IN (?)",
		companyIDs,
		[]string{"", orgService.ResourceVisibilityOrganization},
		orgIDs,
		orgService.ResourceVisibilityPlatform,
		grantSub,
	)
}

// canViewAgent 单条鉴权，与 applyAgentVisibilityFilter 语义一致（三处收口的另一半）。
// 只需要 agent 的 UUID/OrgID/CreatedBy/VisibilityScope 四个字段有值。
func (s *agt) canViewAgent(c *gin.Context, a *model.Agent) bool {
	if a.ManagedBy == "operations_analysis" && (a.OrgID == nil || *a.OrgID != sys_utils.GetOrgId(c)) {
		return false
	}
	currentUserID := sys_utils.GetUserID(c)
	// 自建资源仍必须属于当前企业，防同一账号切换企业后看见另一企业的智能体。
	if a.CreatedBy != 0 && a.CreatedBy == currentUserID {
		return orgService.Service.Organizational.CanViewOwnedResource(c, a.OrgID, a.CreatedBy, a.VisibilityScope)
	}

	// 私有硬隔离：非创建者一律不可见（含 ALL/超管），与 applyAgentVisibilityFilter 的兜底一致
	if a.VisibilityScope == orgService.ResourceVisibilityPrivate {
		return false
	}

	visible := false
	if a.VisibilityScope == orgService.ResourceVisibilityPlatform {
		visible = true
	} else if orgService.Service.Organizational.CanViewOwnedResource(c, a.OrgID, a.CreatedBy, a.VisibilityScope) {
		visible = true
	} else {
		// 组织获配（级联）
		ancestorIDs := orgService.Service.Organizational.GetOrgAncestorAndSelfIDs(c)
		if len(ancestorIDs) > 0 {
			var cnt int64
			if err := global.GVA_DB.Model(&model.AgentOrgGrant{}).
				Where("agent_uuid = ? AND org_id IN ?", a.UUID, ancestorIDs).
				Count(&cnt).Error; err == nil && cnt > 0 {
				visible = true
			}
		}
	}
	if !visible {
		return false
	}

	// 成员白名单收窄：仅 SELF 层级受限（非 SELF 管理者/超管不收窄，与列表过滤一致）
	level, ok := orgService.Service.Organizational.GetCurrentPermissionLevel(c)
	if !ok || level != permission.SELF {
		return visible
	}
	currentOrgID := sys_utils.GetOrgId(c)
	var narrowed int64
	if err := global.GVA_DB.Model(&model.AgentMemberGrant{}).
		Where("agent_uuid = ? AND org_node_id = ?", a.UUID, currentOrgID).
		Count(&narrowed).Error; err != nil || narrowed == 0 {
		return true // 无白名单 = 不收窄
	}
	var mine int64
	if err := global.GVA_DB.Model(&model.AgentMemberGrant{}).
		Where("agent_uuid = ? AND org_node_id = ? AND user_id = ?", a.UUID, currentOrgID, currentUserID).
		Count(&mine).Error; err != nil {
		return false
	}
	return mine > 0
}
