package permission

import "testing"

func TestCheckPermissionNodeIDsIncludesAnchorAndKeepsCompanyBoundary(t *testing.T) {
	permissionService.mu.Lock()
	originalNodeCompanyIDCache := permissionService.NodeCompanyIDCache
	originalOrgTerrIDsCache := permissionService.OrgTerrIDsCache
	originalOrgTerrNoSubsIDsCache := permissionService.OrgTerrNoSubsIDsCache
	permissionService.NodeCompanyIDCache = map[uint]uint{
		10: 10,
		11: 10,
		12: 10,
		20: 20,
	}
	permissionService.OrgTerrIDsCache = map[uint][]uint{
		10: {11, 12, 20},
	}
	permissionService.OrgTerrNoSubsIDsCache = map[uint][]uint{
		10: {11, 12},
		11: {12},
		12: {},
		20: {},
	}
	permissionService.mu.Unlock()
	t.Cleanup(func() {
		permissionService.mu.Lock()
		defer permissionService.mu.Unlock()
		permissionService.NodeCompanyIDCache = originalNodeCompanyIDCache
		permissionService.OrgTerrIDsCache = originalOrgTerrIDsCache
		permissionService.OrgTerrNoSubsIDsCache = originalOrgTerrNoSubsIDsCache
	})

	service := Service{}
	tests := []struct {
		name    string
		level   Level
		nodeID  uint
		targets []uint
		want    bool
	}{
		{name: "company includes anchor company", level: COMPANY, nodeID: 10, targets: []uint{10}, want: true},
		{name: "company includes departments", level: COMPANY, nodeID: 10, targets: []uint{12}, want: true},
		{name: "company includes subsidiary", level: COMPANY, nodeID: 10, targets: []uint{20}, want: true},
		{name: "company only includes anchor company", level: COMPANY_ONLY, nodeID: 10, targets: []uint{10}, want: true},
		{name: "company only includes departments", level: COMPANY_ONLY, nodeID: 10, targets: []uint{12}, want: true},
		{name: "company only excludes subsidiary", level: COMPANY_ONLY, nodeID: 10, targets: []uint{20}, want: false},
		{name: "department at company includes anchor company", level: DEPARTMENT, nodeID: 10, targets: []uint{10}, want: true},
		{name: "department at company includes departments", level: DEPARTMENT, nodeID: 10, targets: []uint{12}, want: true},
		{name: "department at company excludes subsidiary", level: DEPARTMENT, nodeID: 10, targets: []uint{20}, want: false},
		{name: "department includes department anchor", level: DEPARTMENT, nodeID: 11, targets: []uint{11}, want: true},
		{name: "department includes child department", level: DEPARTMENT, nodeID: 11, targets: []uint{12}, want: true},
		{name: "department excludes sibling company", level: DEPARTMENT, nodeID: 11, targets: []uint{20}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.CheckPermissionNodeIds(tt.level, tt.nodeID, tt.targets); got != tt.want {
				t.Fatalf("CheckPermissionNodeIds(%v, %d, %v) = %v, want %v", tt.level, tt.nodeID, tt.targets, got, tt.want)
			}
		})
	}
}

func TestCheckPermissionUserIDsIncludesAnchorMembersAndExcludesSubsidiary(t *testing.T) {
	permissionService.mu.Lock()
	originalNodeUserLevelCache := permissionService.NodeUserLevelCache
	originalOrgTerrNoSubsIDsCache := permissionService.OrgTerrNoSubsIDsCache
	permissionService.NodeUserLevelCache = map[uint]map[uint]Level{
		10: {100: DEPARTMENT},
		11: {110: SELF},
		12: {120: SELF},
		20: {200: SELF},
	}
	permissionService.OrgTerrNoSubsIDsCache = map[uint][]uint{
		10: {11, 12},
	}
	permissionService.mu.Unlock()
	t.Cleanup(func() {
		permissionService.mu.Lock()
		defer permissionService.mu.Unlock()
		permissionService.NodeUserLevelCache = originalNodeUserLevelCache
		permissionService.OrgTerrNoSubsIDsCache = originalOrgTerrNoSubsIDsCache
	})

	service := Service{}
	if !service.CheckPermissionUserIds(DEPARTMENT, 10, 100, []uint{100, 110, 120}) {
		t.Fatal("department scope should include members on the anchor company and its departments")
	}
	if service.CheckPermissionUserIds(DEPARTMENT, 10, 100, []uint{200}) {
		t.Fatal("department scope must exclude members of a subsidiary company")
	}
}
