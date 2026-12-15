package knowledge_base

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemReq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	knowledgeModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"gorm.io/gorm"
)

func TestKnowledgeBaseChildAuthorizationKeepsCompanyBoundary(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&orgModel.Organizational{},
		&orgModel.OrgAuthorityPermission{},
		&orgModel.OrgOrganizationalUser{},
	); err != nil {
		t.Fatalf("migrate organization models: %v", err)
	}
	if err := db.Exec(`
		CREATE TABLE knowledge_bases (
			id INTEGER PRIMARY KEY,
			org_id INTEGER NULL,
			created_by INTEGER NOT NULL DEFAULT 0,
			visibility_scope TEXT NOT NULL DEFAULT 'organization',
			deleted_at DATETIME NULL
		)
	`).Error; err != nil {
		t.Fatalf("create knowledge base table: %v", err)
	}

	companyType, departmentType, status := 1, 2, 1
	companyName, departmentName := "正心", "正心部门"
	subsidiaryName, siblingName := "锐意子公司", "其它同级公司"
	organizations := []orgModel.Organizational{
		{Name: &companyName, Type: &companyType, Status: &status},
		{Name: &departmentName, Type: &departmentType, ParentID: 10, Status: &status},
		{Name: &subsidiaryName, Type: &companyType, ParentID: 10, Status: &status},
		{Name: &siblingName, Type: &companyType, Status: &status},
	}
	organizations[0].ID = 10
	organizations[1].ID = 11
	organizations[2].ID = 20
	organizations[3].ID = 30
	if err := db.Create(&organizations).Error; err != nil {
		t.Fatalf("create organizations: %v", err)
	}

	const userID uint = 21
	authorityID := uint(8886)
	level := int(permission.DEPARTMENT)
	if err := db.Create(&orgModel.OrgAuthorityPermission{AuthorityId: &authorityID, Level: &level}).Error; err != nil {
		t.Fatalf("create authority permission: %v", err)
	}
	if err := db.Create(&orgModel.OrgOrganizationalUser{
		OrgID: &organizations[0].ID, UserID: uintPointer(userID), AuthorityId: &authorityID,
	}).Error; err != nil {
		t.Fatalf("create organization member: %v", err)
	}

	for _, row := range []struct {
		id        uint
		orgID     uint
		createdBy uint
	}{
		{id: 1, orgID: 10, createdBy: 99},
		{id: 2, orgID: 11, createdBy: 99},
		{id: 3, orgID: 20, createdBy: userID},
		{id: 4, orgID: 30, createdBy: userID},
	} {
		if err := db.Exec(
			"INSERT INTO knowledge_bases (id, org_id, created_by, visibility_scope) VALUES (?, ?, ?, ?)",
			row.id,
			row.orgID,
			row.createdBy,
			"organization",
		).Error; err != nil {
			t.Fatalf("insert knowledge base %d: %v", row.id, err)
		}
	}

	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })
	if err := orgService.PermissionService.Init(); err != nil {
		t.Fatalf("initialize permission cache: %v", err)
	}

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	c.Set("claims", &systemReq.CustomClaims{BaseClaims: systemReq.BaseClaims{
		ID: userID, AuthorityId: authorityID, OrgId: organizations[0].ID,
	}})

	service := ChunkService{}
	for _, tc := range []struct {
		name            string
		knowledgeBaseID uint
		isEdit          bool
		wantAllowed     bool
	}{
		{name: "read anchor company", knowledgeBaseID: 1, wantAllowed: true},
		{name: "edit anchor company", knowledgeBaseID: 1, isEdit: true, wantAllowed: true},
		{name: "read department", knowledgeBaseID: 2, wantAllowed: true},
		{name: "edit department", knowledgeBaseID: 2, isEdit: true, wantAllowed: true},
		{name: "owner cannot read subsidiary", knowledgeBaseID: 3, wantAllowed: false},
		{name: "owner cannot edit subsidiary", knowledgeBaseID: 3, isEdit: true, wantAllowed: false},
		{name: "owner cannot read sibling company", knowledgeBaseID: 4, wantAllowed: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.CheckKnowledgeBaseAuth(c, tc.knowledgeBaseID, tc.isEdit)
			if gotAllowed := err == nil; gotAllowed != tc.wantAllowed {
				t.Fatalf("allowed = %v, want %v, error=%v", gotAllowed, tc.wantAllowed, err)
			}
		})
	}

	var visibleKnowledgeBaseIDs []uint
	if err := orgService.Service.Organizational.
		ApplyOrgFilter(db.Model(&knowledgeModel.KnowledgeBase{}), c).
		Order("id").
		Pluck("id", &visibleKnowledgeBaseIDs).Error; err != nil {
		t.Fatalf("filter knowledge base list: %v", err)
	}
	if want := []uint{1, 2}; !slices.Equal(visibleKnowledgeBaseIDs, want) {
		t.Fatalf("visible knowledge bases = %v, want %v", visibleKnowledgeBaseIDs, want)
	}
}

func uintPointer(value uint) *uint {
	return &value
}
