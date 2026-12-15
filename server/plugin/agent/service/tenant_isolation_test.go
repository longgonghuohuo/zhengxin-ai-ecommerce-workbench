package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	systemRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
)

func setupAgentTenantTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AgentSession{}, &model.UserMemory{}, &model.AgentApiKey{}, &orgModel.Tenant{}); err != nil {
		t.Fatalf("migrate agent tenant models: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	return db
}

func tenantGinContext(userID, tenantID, orgID uint) *gin.Context {
	c, _ := gin.CreateTestContext(nil)
	c.Set("claims", &systemRequest.CustomClaims{BaseClaims: systemRequest.BaseClaims{
		ID: userID, TenantId: tenantID, OrgId: orgID, AuthorityId: 9527,
	}})
	return c
}

func TestSessionAndMemoryAreScopedByTenant(t *testing.T) {
	db := setupAgentTenantTestDB(t)
	const userID uint = 9
	tenantA, tenantB := uint(101), uint(202)
	orgA, orgB := uint(11), uint(22)
	titleA, titleB := "企业A会话", "企业B会话"
	sessionA, sessionB := uuid.New(), uuid.New()
	for _, session := range []model.AgentSession{
		{SessionID: &sessionA, CreatedBy: uintAgentTestPointer(userID), TenantID: &tenantA, OrgID: &orgA, Title: &titleA},
		{SessionID: &sessionB, CreatedBy: uintAgentTestPointer(userID), TenantID: &tenantB, OrgID: &orgB, Title: &titleB},
	} {
		if err := db.Create(&session).Error; err != nil {
			t.Fatal(err)
		}
	}
	enabled := true
	for _, memory := range []model.UserMemory{
		{TenantID: tenantA, UserID: userID, OrgID: orgA, Content: "A公司产品", Enabled: &enabled},
		{TenantID: tenantB, UserID: userID, OrgID: orgB, Content: "B公司客户", Enabled: &enabled},
	} {
		if err := db.Create(&memory).Error; err != nil {
			t.Fatal(err)
		}
	}

	ctxA := tenantGinContext(userID, tenantA, orgA)
	list, total, err := AgentSession.GetAgentSessionInfoList(ctxA, structToSessionSearch())
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 || list[0].Title == nil || *list[0].Title != titleA {
		t.Fatalf("tenant A session query leaked or missed data: total=%d list=%+v", total, list)
	}
	memory, err := UserMemory.getByUser(context.Background(), tenantA, userID)
	if err != nil {
		t.Fatal(err)
	}
	if memory == nil || memory.Content != "A公司产品" {
		t.Fatalf("tenant A memory query returned wrong document: %+v", memory)
	}
	if _, err := AgentSession.GetAccessibleSession(ctxA, sessionB.String()); err == nil {
		t.Fatal("tenant A accessed tenant B session with the same global user account")
	}
}

func TestApiKeyRejectsSuspendedAndLegacyTenant(t *testing.T) {
	db := setupAgentTenantTestDB(t)
	activeTenant := orgModel.Tenant{GVA_MODEL: global.GVA_MODEL{ID: 101}, Code: "active-tenant", Name: "Active", RootOrgID: 11, Status: orgModel.TenantStatusActive}
	suspendedTenant := orgModel.Tenant{GVA_MODEL: global.GVA_MODEL{ID: 202}, Code: "suspended-tenant", Name: "Suspended", RootOrgID: 22, Status: orgModel.TenantStatusSuspended}
	if err := db.Create(&activeTenant).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&suspendedTenant).Error; err != nil {
		t.Fatal(err)
	}
	allowedAgent := uuid.New()
	keys := []model.AgentApiKey{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "active", Key: "nuwa-active", TenantID: activeTenant.ID, OrgID: 11, CreatedBy: 1, IsActive: true},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "suspended", Key: "nuwa-suspended", TenantID: suspendedTenant.ID, OrgID: 22, CreatedBy: 2, IsActive: true},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, Name: "legacy", Key: "nuwa-legacy", TenantID: 0, OrgID: 0, CreatedBy: 3, IsActive: true},
	}
	keys[0].SetAllowedAgentUUIDs([]uuid.UUID{allowedAgent})
	if err := db.Create(&keys).Error; err != nil {
		t.Fatal(err)
	}

	allowed, err := ApiKey.ValidateApiKey(context.Background(), "nuwa-active")
	if err != nil || len(allowed) != 1 || allowed[0] != allowedAgent {
		var storedKey model.AgentApiKey
		var storedTenant orgModel.Tenant
		if queryErr := db.Where("key = ?", "nuwa-active").First(&storedKey).Error; queryErr != nil {
			t.Logf("query stored API key: %v", queryErr)
		}
		if queryErr := db.First(&storedTenant, activeTenant.ID).Error; queryErr != nil {
			t.Logf("query stored tenant: %v", queryErr)
		}
		t.Fatalf("active tenant key should work: allowed=%v err=%v key=%+v tenant=%+v", allowed, err, storedKey, storedTenant)
	}
	if _, err := ApiKey.ValidateApiKey(context.Background(), "nuwa-suspended"); err == nil {
		t.Fatal("suspended tenant API key remained active")
	}
	if _, err := ApiKey.ValidateApiKey(context.Background(), "nuwa-legacy"); err == nil {
		t.Fatal("legacy API key without tenant context remained active")
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		var refreshed model.AgentApiKey
		if err := db.First(&refreshed, keys[0].ID).Error; err == nil && refreshed.LastUsedAt != nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("API key usage update did not finish")
}

func structToSessionSearch() agentRequest.AgentSessionSearch {
	return agentRequest.AgentSessionSearch{PageInfo: commonRequest.PageInfo{Page: 1, PageSize: 20}}
}

func uintAgentTestPointer(value uint) *uint { return &value }
