package service

import "testing"

func TestActorResourcePermissions(t *testing.T) {
	tests := []struct {
		name       string
		actor      Actor
		ownerID    uint
		wantEdit   bool
		wantDelete bool
	}{
		{name: "creator can edit but not delete", actor: Actor{UserID: 9}, ownerID: 9, wantEdit: true},
		{name: "member cannot edit another creator", actor: Actor{UserID: 10}, ownerID: 9},
		{name: "company admin can edit and delete", actor: Actor{UserID: 10, CompanyAdmin: true}, ownerID: 9, wantEdit: true, wantDelete: true},
		{name: "super admin can edit and delete", actor: Actor{UserID: 10, SuperAdmin: true}, ownerID: 9, wantEdit: true, wantDelete: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.actor.CanEdit(test.ownerID); got != test.wantEdit {
				t.Fatalf("CanEdit()=%v want %v", got, test.wantEdit)
			}
			if got := test.actor.CanDelete(); got != test.wantDelete {
				t.Fatalf("CanDelete()=%v want %v", got, test.wantDelete)
			}
		})
	}
}

func TestDefaultDetailSectionsAreStable(t *testing.T) {
	sections := defaultDetailSections(88, 99, 7)
	if len(sections) != 9 {
		t.Fatalf("expected 9 default sections, got %d", len(sections))
	}
	wantKeys := []string{"hero", "pain-point", "selling-point", "scene", "detail", "specification", "comparison", "trust", "after-sales"}
	for index, section := range sections {
		if section.SectionKey != wantKeys[index] || section.SortOrder != (index+1)*10 {
			t.Fatalf("unexpected section at %d: %+v", index, section)
		}
		if section.OrgID == nil || *section.OrgID != 88 || section.ProductID != 99 || section.OwnerID != 7 || section.Kind != "preset" {
			t.Fatalf("section identity mismatch: %+v", section)
		}
	}
}
