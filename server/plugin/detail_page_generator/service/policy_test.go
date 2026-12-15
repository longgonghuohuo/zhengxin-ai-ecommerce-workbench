package service

import "testing"

func TestActorTaskDeletePermissions(t *testing.T) {
	tests := []struct {
		name    string
		actor   Actor
		ownerID uint
		want    bool
	}{
		{name: "owner can delete own task", actor: Actor{UserID: 7}, ownerID: 7, want: true},
		{name: "member cannot delete another task", actor: Actor{UserID: 8}, ownerID: 7},
		{name: "company admin can delete company task", actor: Actor{UserID: 8, CompanyAdmin: true}, ownerID: 7, want: true},
		{name: "super admin can delete company task", actor: Actor{UserID: 8, SuperAdmin: true}, ownerID: 7, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.actor.CanDelete(test.ownerID); got != test.want {
				t.Fatalf("CanDelete(%d) = %v, want %v", test.ownerID, got, test.want)
			}
		})
	}
}

func TestValidateActorRequiresCompanyIdentity(t *testing.T) {
	if err := validateActor(Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}); err != nil {
		t.Fatalf("validateActor() returned %v", err)
	}
	if err := validateActor(Actor{UserID: 7, SourceOrgID: 12}); err == nil {
		t.Fatal("validateActor() expected an error without company id")
	}
}
