package service

import "fmt"

// ResolveCompanyID 把任意组织节点归一到最近的公司节点。
func (s *org) ResolveCompanyID(orgID uint) (uint, error) {
	if orgID == 0 {
		return 0, fmt.Errorf("组织ID无效")
	}
	if companyID, ok := PermissionService.GetNodeCompanyID(orgID); ok && companyID != 0 {
		return companyID, nil
	}
	return orgID, nil
}

// IsNodeAdminUser 提供不依赖 gin.Context 的管理员判定，供业务插件 Service 使用。
func (s *org) IsNodeAdminUser(userID, nodeID uint) bool {
	if userID == 0 || nodeID == 0 {
		return false
	}
	return s.isNodeAdmin(userID, nodeID)
}

// GetCompanyScopeIDs 返回公司根节点及其部门节点，不包含独立子公司。
// 新业务数据统一写公司根节点，读取时保留这个范围以兼容历史部门归属数据。
func (s *org) GetCompanyScopeIDs(companyID uint) []uint {
	if companyID == 0 {
		return nil
	}
	ids, ok := PermissionService.GetOrgTerrIDs(companyID, false)
	if !ok {
		return []uint{companyID}
	}
	return append([]uint{companyID}, ids...)
}
