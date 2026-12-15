package api

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	systemRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
)

func TestCreateOrganizationalAllowsRootCompany(t *testing.T) {
	db := setupOrganizationalAPITest(t)
	result := createOrganizationalForTest(t, 888,
		`{"name":"回归测试公司","type":1,"parent_id":0,"sort":1,"status":1}`)
	if result.Code != commonResponse.SUCCESS {
		t.Fatalf("create root company code = %d, msg = %q, want success", result.Code, result.Msg)
	}

	var root model.Organizational
	if err := db.Where("parent_id = ? AND name = ?", 0, "回归测试公司").First(&root).Error; err != nil {
		t.Fatalf("root company was not created: %v", err)
	}
	var tenant model.Tenant
	if err := db.Where("root_org_id = ?", root.ID).First(&tenant).Error; err != nil {
		t.Fatalf("root company compatibility tenant was not created: %v", err)
	}
	if tenant.Name != "回归测试公司" {
		t.Fatalf("tenant name = %q, want %q", tenant.Name, "回归测试公司")
	}
}

func TestCreateOrganizationalRejectsRootCompanyForNonPlatformAdmin(t *testing.T) {
	db := setupOrganizationalAPITest(t)
	result := createOrganizationalForTest(t, 8881,
		`{"name":"越权公司","type":1,"parent_id":0,"sort":1,"status":1}`)
	if result.Code == commonResponse.SUCCESS {
		t.Fatal("non-platform admin unexpectedly created a root company")
	}
	if result.Msg != "仅平台管理员可添加根公司" {
		t.Fatalf("message = %q, want platform admin denial", result.Msg)
	}

	var count int64
	if err := db.Model(&model.Organizational{}).Where("name = ?", "越权公司").Count(&count).Error; err != nil {
		t.Fatalf("count unauthorized roots: %v", err)
	}
	if count != 0 {
		t.Fatalf("unauthorized root count = %d, want 0", count)
	}
}

func TestCreateOrganizationalAllowsCompanyAsChildNode(t *testing.T) {
	db := setupOrganizationalAPITest(t)
	rootName := "母公司"
	companyType, status := 1, 1
	root := model.Organizational{Name: &rootName, Type: &companyType, Status: &status}
	root.ID = 42
	if err := db.Create(&root).Error; err != nil {
		t.Fatalf("create parent company: %v", err)
	}
	if err := db.Create(&model.Tenant{Code: "parent-company", Name: rootName, RootOrgID: root.ID, Status: model.TenantStatusActive}).Error; err != nil {
		t.Fatalf("create parent tenant: %v", err)
	}

	result := createOrganizationalForTest(t, 888,
		`{"name":"子公司","type":1,"parent_id":42,"sort":1,"status":1}`)
	if result.Code != commonResponse.SUCCESS {
		t.Fatalf("create subsidiary code = %d, msg = %q, want success", result.Code, result.Msg)
	}

	var subsidiary model.Organizational
	if err := db.Where("name = ? AND parent_id = ? AND type = ?", "子公司", root.ID, 1).First(&subsidiary).Error; err != nil {
		t.Fatalf("subsidiary was not created: %v", err)
	}
}

func setupOrganizationalAPITest(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Organizational{},
		&model.OrgAuthorityPermission{},
		&model.OrgOrganizationalUser{},
		&model.Tenant{},
		&model.TenantMember{},
	); err != nil {
		t.Fatalf("migrate organizational models: %v", err)
	}

	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })
	return db
}

func createOrganizationalForTest(t *testing.T, authorityID uint, body string) commonResponse.Response {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(
		"POST",
		"/org/createOrganizational",
		strings.NewReader(body),
	)
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set("claims", &systemRequest.CustomClaims{
		BaseClaims: systemRequest.BaseClaims{ID: 1, AuthorityId: authorityID},
	})

	Organizational.CreateOrganizational(context)

	var result commonResponse.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
	}
	return result
}
