package permission

const (
	SuperAdminAuthorityID        uint = 888
	TeamAdminAuthorityID         uint = 1112
	PaipaoAdminAuthorityID       uint = 8886
	InternalTeamAdminAuthorityID uint = 9999
)

// CanManageAgentCategories checks the active JWT role against the explicitly
// approved global category manager roles. Role descendants do not inherit it.
func CanManageAgentCategories(authorityID uint) bool {
	switch authorityID {
	case SuperAdminAuthorityID,
		TeamAdminAuthorityID,
		PaipaoAdminAuthorityID,
		InternalTeamAdminAuthorityID:
		return true
	default:
		return false
	}
}

// AgentCategoryManagerAuthorityIDs returns a fresh slice so callers cannot
// mutate the package's permission source of truth.
func AgentCategoryManagerAuthorityIDs() []uint {
	return []uint{
		SuperAdminAuthorityID,
		TeamAdminAuthorityID,
		PaipaoAdminAuthorityID,
		InternalTeamAdminAuthorityID,
	}
}
