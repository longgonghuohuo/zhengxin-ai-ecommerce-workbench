package initialize

import model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"

const (
	superAdminAuthorityID           uint = 888
	internalCustomerIntelRootRoleID uint = 9999
)

func customerIntelligenceAuthorityIDs(authorities []model.SysAuthority) map[uint]struct{} {
	parentByID := make(map[uint]uint, len(authorities))
	for _, authority := range authorities {
		if authority.ParentId != nil {
			parentByID[authority.AuthorityId] = *authority.ParentId
		}
	}

	allowed := make(map[uint]struct{})
	for _, authority := range authorities {
		if authority.AuthorityId == superAdminAuthorityID || hasAuthorityAncestor(authority.AuthorityId, internalCustomerIntelRootRoleID, parentByID) {
			allowed[authority.AuthorityId] = struct{}{}
		}
	}
	return allowed
}

func hasAuthorityAncestor(authorityID, ancestorID uint, parentByID map[uint]uint) bool {
	seen := make(map[uint]struct{})
	for authorityID != 0 {
		if authorityID == ancestorID {
			return true
		}
		if _, exists := seen[authorityID]; exists {
			return false
		}
		seen[authorityID] = struct{}{}
		authorityID = parentByID[authorityID]
	}
	return false
}
