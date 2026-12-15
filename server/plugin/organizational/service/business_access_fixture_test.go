package service

import (
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
)

// Identity table projections keep authorization tests independent from legacy
// organizational GORM associations, some of which point backwards. These are
// test-only schemas, not application migrations or relaxed access checks.
type businessFixtureCompany struct {
	global.GVA_MODEL
	Name     *string
	Type     *int
	Status   *int
	ParentID uint
}

func (businessFixtureCompany) TableName() string { return "org_org" }

type businessFixtureTenant struct {
	global.GVA_MODEL
	Code      string
	Name      string
	RootOrgID uint
	Status    string
}

func (businessFixtureTenant) TableName() string { return "org_tenants" }

type businessFixtureMember struct {
	global.GVA_MODEL
	TenantID         uint
	UserID           uint
	PrimaryOrgNodeID uint
	Role             string
	Status           string
}

func (businessFixtureMember) TableName() string { return "org_tenant_members" }

type businessFixtureOrgUser struct {
	OrgID       *uint
	UserID      *uint
	AuthorityID *uint
}

func (businessFixtureOrgUser) TableName() string { return "org_organizational_user" }

type businessFixtureUser struct {
	global.GVA_MODEL
	Username    string
	Enable      int
	AuthorityID uint
}

func (businessFixtureUser) TableName() string { return "sys_users" }

type businessFixtureAuthority struct {
	AuthorityID   uint `gorm:"primaryKey;column:authority_id"`
	AuthorityName string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func (businessFixtureAuthority) TableName() string { return "sys_authorities" }

func migrateBusinessIdentityTables(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.AutoMigrate(&businessFixtureCompany{}, &businessFixtureTenant{}, &businessFixtureMember{}, &businessFixtureOrgUser{}, &businessFixtureUser{}, &businessFixtureAuthority{}); err != nil {
		t.Fatalf("migrate isolated identity tables: %v", err)
	}
}

func createBusinessIdentity(t *testing.T, db *gorm.DB, value any) {
	t.Helper()
	switch v := value.(type) {
	case *orgModel.Organizational:
		value = &businessFixtureCompany{GVA_MODEL: v.GVA_MODEL, Name: v.Name, Type: v.Type, Status: v.Status, ParentID: v.ParentID}
	case *orgModel.Tenant:
		value = &businessFixtureTenant{GVA_MODEL: v.GVA_MODEL, Code: v.Code, Name: v.Name, RootOrgID: v.RootOrgID, Status: v.Status}
	case *orgModel.TenantMember:
		value = &businessFixtureMember{GVA_MODEL: v.GVA_MODEL, TenantID: v.TenantID, UserID: v.UserID, PrimaryOrgNodeID: v.PrimaryOrgNodeID, Role: v.Role, Status: v.Status}
	case *orgModel.OrgOrganizationalUser:
		value = &businessFixtureOrgUser{OrgID: v.OrgID, UserID: v.UserID, AuthorityID: v.AuthorityId}
	case *system.SysUser:
		value = &businessFixtureUser{GVA_MODEL: v.GVA_MODEL, Username: v.Username, Enable: v.Enable, AuthorityID: v.AuthorityId}
	case *system.SysAuthority:
		value = &businessFixtureAuthority{AuthorityID: v.AuthorityId, AuthorityName: v.AuthorityName, DeletedAt: v.DeletedAt}
	}
	if err := db.Create(value).Error; err != nil {
		t.Fatal(err)
	}
}
