package permission

import (
	"slices"
	"testing"
)

func TestCanManageAgentCategoriesUsesExactRoles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		authorityID uint
		want        bool
	}{
		{authorityID: 888, want: true},
		{authorityID: 1112, want: true},
		{authorityID: 8886, want: true},
		{authorityID: 9999, want: true},
		{authorityID: 8881, want: false},
		{authorityID: 9527, want: false},
		{authorityID: 98881, want: false},
		{authorityID: 99990, want: false},
		{authorityID: 0, want: false},
	}

	for _, test := range tests {
		if got := CanManageAgentCategories(test.authorityID); got != test.want {
			t.Fatalf("CanManageAgentCategories(%d) = %v, want %v", test.authorityID, got, test.want)
		}
	}
}

func TestAgentCategoryManagerAuthorityIDsReturnsCopy(t *testing.T) {
	t.Parallel()

	want := []uint{888, 1112, 8886, 9999}
	got := AgentCategoryManagerAuthorityIDs()
	if !slices.Equal(got, want) {
		t.Fatalf("AgentCategoryManagerAuthorityIDs() = %v, want %v", got, want)
	}
	got[0] = 0
	if next := AgentCategoryManagerAuthorityIDs(); !slices.Equal(next, want) {
		t.Fatalf("mutating returned slice changed source of truth: %v", next)
	}
}
