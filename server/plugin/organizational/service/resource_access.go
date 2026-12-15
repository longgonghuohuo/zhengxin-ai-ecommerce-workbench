package service

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

const (
	ResourceVisibilityPrivate      = "private"
	ResourceVisibilityOrganization = "organization"
	// ResourceVisibilityPlatform 全平台公用：跨组织所有登录用户可见（仅超管可设）。
	// 注意 normalizeVisibilityScope 不认识它（未知回退 organization），platform 语义由资源方（如 agent）自行前置判断。
	ResourceVisibilityPlatform = "platform"
)

func normalizeVisibilityScope(scope string) string {
	switch scope {
	case ResourceVisibilityPrivate, ResourceVisibilityOrganization:
		return scope
	default:
		return ResourceVisibilityOrganization
	}
}

func (s *org) GetCurrentPermissionLevel(c *gin.Context) (permission.Level, bool) {
	userID := sys_utils.GetUserID(c)
	currentOrgID := sys_utils.GetOrgId(c)
	return PermissionService.GetUserAuthorityLevel(userID, currentOrgID)
}

// GetOrgAncestorAndSelfIDs 当前登录组织自身+全部祖先节点ID。
// 级联分配反查用：资源 grant.org_id 命中本链任一节点即对当前用户可见。
func (s *org) GetOrgAncestorAndSelfIDs(c *gin.Context) []uint {
	return PermissionService.GetNodeAncestorAndSelfIDs(sys_utils.GetOrgId(c))
}

func (s *org) GetAccessibleOrgIDs(c *gin.Context) ([]uint, bool) {
	currentOrgID := sys_utils.GetOrgId(c)
	level, ok := s.GetCurrentPermissionLevel(c)
	if !ok {
		return nil, false
	}
	return PermissionService.GetPermissionNodeIDs(level, currentOrgID)
}

func (s *org) GetAccessibleUserIDs(c *gin.Context) ([]uint, bool) {
	level, ok := s.GetCurrentPermissionLevel(c)
	if !ok {
		return nil, false
	}

	userID := sys_utils.GetUserID(c)
	if level == permission.ALL {
		return nil, true
	}
	if level == permission.SELF {
		return []uint{userID}, true
	}

	orgIDs, ok := s.GetAccessibleOrgIDs(c)
	if !ok {
		return nil, false
	}
	if len(orgIDs) == 0 {
		return nil, false
	}
	return PermissionService.GetNodesUserIDs(orgIDs)
}

func (s *org) CanAuditConversations(c *gin.Context) bool {
	level, ok := s.GetCurrentPermissionLevel(c)
	if !ok {
		return false
	}
	return level != permission.NONE && level != permission.SELF
}

func (s *org) CanManageOwnedResource(c *gin.Context, resourceOrgID *uint, ownerID uint) bool {
	currentUserID := sys_utils.GetUserID(c)
	if !s.resourceBelongsToCurrentTenant(c, resourceOrgID) {
		return false
	}
	if resourceOrgID == nil && ownerID != currentUserID {
		return false
	}
	if ownerID != 0 && currentUserID == ownerID {
		return true
	}
	return s.CheckResourcePermission(c, resourceOrgID, true)
}

func (s *org) resourceBelongsToCurrentTenant(c *gin.Context, resourceOrgID *uint) bool {
	if resourceOrgID == nil || *resourceOrgID == 0 {
		// 兼容租户化前的个人历史数据；新数据必须带 org_id。
		return true
	}
	// 平台超管跨企业运维:组织树已给出全部企业的入口,这里若仍按「自己企业」算范围,
	// 就会出现「点得进去但一操作就被拒」——余额管理、发邀请等在别家企业节点上必失败。
	if s.IsSuperAdmin(c) {
		return true
	}
	for _, id := range s.GetOrgCompanyScopeIDs(c) {
		if id == *resourceOrgID {
			return true
		}
	}
	return false
}

// GetOrgCompanyScopeIDs 当前登录节点所属「本公司」范围的全部节点ID：
// 最近的公司型祖先(GetNodeCompanyID) + 其下所有部门，不含子公司(子公司是独立公司)。
// 这是「组织可见(organization)」资源的可见边界——同公司内打通，公司之间(含母子公司)隔离。
func (s *org) GetOrgCompanyScopeIDs(c *gin.Context) []uint {
	currentOrgID := sys_utils.GetOrgId(c)
	if currentOrgID == 0 {
		return nil
	}
	companyID, ok := PermissionService.GetNodeCompanyID(currentOrgID)
	if !ok {
		return []uint{currentOrgID}
	}
	// 注意：GetOrgTerrIDs 底层的 DFS 缓存只含子孙节点、不含节点自身，必须把公司节点自己补上，
	// 否则挂在公司根节点上的资源会被漏掉（只匹配得到部门层的）。
	ids, ok := PermissionService.GetOrgTerrIDs(companyID, false)
	if !ok {
		return []uint{companyID}
	}
	return append([]uint{companyID}, ids...)
}

func (s *org) CanViewOwnedResource(c *gin.Context, resourceOrgID *uint, ownerID uint, visibilityScope string) bool {
	currentUserID := sys_utils.GetUserID(c)

	if !s.resourceBelongsToCurrentTenant(c, resourceOrgID) {
		return false
	}
	if resourceOrgID == nil && ownerID != currentUserID {
		return false
	}
	if ownerID != 0 && currentUserID == ownerID {
		return true
	}

	level, ok := s.GetCurrentPermissionLevel(c)
	if !ok {
		return false
	}

	// 「组织可见」资源：本公司范围内(含公司下各部门)任何成员可见，与数据权限等级无关。
	// 原实现按登录节点精确匹配——同公司不同部门互相看不到，与产品语义不符。
	if resourceOrgID != nil && normalizeVisibilityScope(visibilityScope) == ResourceVisibilityOrganization {
		for _, id := range s.GetOrgCompanyScopeIDs(c) {
			if *resourceOrgID == id {
				return true
			}
		}
	}

	if level != permission.SELF {
		return s.CheckResourcePermission(c, resourceOrgID, false)
	}

	return false
}

func (s *org) ApplyOwnedResourceFilter(db *gorm.DB, c *gin.Context, orgField string, ownerField string, visibilityField string) *gorm.DB {
	level, ok := s.GetCurrentPermissionLevel(c)
	if !ok {
		return db.Where("1 = 0")
	}
	currentUserID := sys_utils.GetUserID(c)
	organizationVisibility := normalizeVisibilityScope(ResourceVisibilityOrganization)
	companyIDs := s.GetOrgCompanyScopeIDs(c)
	if len(companyIDs) == 0 {
		// 登录态无组织：只看得到自己的资源
		return db.Where(fmt.Sprintf("%s = ? AND %s IS NULL", ownerField, orgField), currentUserID)
	}
	if level == permission.ALL {
		// 平台超管也受当前企业边界约束；跨企业治理必须走专用平台接口。
		query := fmt.Sprintf("(%s IN ?) OR (%s = ? AND %s IS NULL)", orgField, ownerField, orgField)
		return db.Where(query, companyIDs, currentUserID)
	}

	// 「组织可见」按本公司范围放行(原实现按登录节点精确匹配，同公司不同部门互相看不到)；
	// 私有资源的硬隔离由调用方另行叠加(如项目列表的 created_by OR vis<>private)。
	if level == permission.SELF {
		// 仅自己：自己的资源 + 本公司内开放为「组织可见」的资源
		query := fmt.Sprintf(
			"(%s = ? AND (%s IN ? OR %s IS NULL)) OR (%s IN ? AND COALESCE(%s, '') IN ?)",
			ownerField, orgField, orgField, orgField, visibilityField,
		)
		return db.Where(query, currentUserID, companyIDs, companyIDs, []string{"", organizationVisibility})
	}

	// 其余等级：数据权限范围内全可见(原 ApplyOrgFilter 语义) + 本公司内「组织可见」兜底
	// (如部门级用户也应看到公司节点上开放为组织可见的资源)。
	scopeIDs, scopeOK := s.GetAccessibleOrgIDs(c)
	if !scopeOK || len(scopeIDs) == 0 {
		query := fmt.Sprintf(
			"(%s = ? AND (%s IN ? OR %s IS NULL)) OR (%s IN ? AND COALESCE(%s, '') IN ?)",
			ownerField, orgField, orgField, orgField, visibilityField,
		)
		return db.Where(query, currentUserID, companyIDs, companyIDs, []string{"", organizationVisibility})
	}
	query := fmt.Sprintf(
		"(%s = ? AND (%s IN ? OR %s IS NULL)) OR (%s IN ?) OR (%s IN ? AND COALESCE(%s, '') IN ?)",
		ownerField, orgField, orgField, orgField, orgField, visibilityField,
	)
	return db.Where(query, currentUserID, companyIDs, scopeIDs, companyIDs, []string{"", organizationVisibility})
}
