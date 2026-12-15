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
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestSystemDeductPointsCanDeductFullBalance(t *testing.T) {
	db := setupPointTransactionAPITest(t)
	name := "扣除回归团队"
	orgType, status := 1, 1
	org := model.Organizational{
		Name:          &name,
		Type:          &orgType,
		Status:        &status,
		PointsBalance: 19996,
	}
	org.ID = 19
	if err := db.Create(&org).Error; err != nil {
		t.Fatalf("create organization: %v", err)
	}

	result := systemDeductPointsForTest(t, `{"orgNodeId":19,"points":19996,"remarks":"全额扣除","operatorId":1}`)
	if result.Code != commonResponse.SUCCESS {
		t.Fatalf("system deduct code = %d, msg = %q, want success", result.Code, result.Msg)
	}

	var updated model.Organizational
	if err := db.First(&updated, org.ID).Error; err != nil {
		t.Fatalf("reload organization: %v", err)
	}
	if updated.PointsBalance != 0 {
		t.Fatalf("balance after full deduction = %d, want 0", updated.PointsBalance)
	}

	var transaction model.PointTransaction
	if err := db.Where("org_node_id = ?", org.ID).First(&transaction).Error; err != nil {
		t.Fatalf("load deduction transaction: %v", err)
	}
	if transaction.PointsChanged == nil || *transaction.PointsChanged != -19996 {
		t.Fatalf("points changed = %v, want -19996", transaction.PointsChanged)
	}
	if transaction.BalanceAfterTransaction == nil || *transaction.BalanceAfterTransaction != 0 {
		t.Fatalf("transaction balance after = %v, want 0", transaction.BalanceAfterTransaction)
	}
}

func setupPointTransactionAPITest(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.Organizational{}, &model.PointTransaction{}); err != nil {
		t.Fatalf("migrate point transaction models: %v", err)
	}

	previousDB := global.GVA_DB
	previousLogger := global.GVA_LOG
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB = previousDB
		global.GVA_LOG = previousLogger
	})
	return db
}

func systemDeductPointsForTest(t *testing.T, body string) commonResponse.Response {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest("POST", "/org/systemDeductPoints", strings.NewReader(body))
	context.Request.Header.Set("Content-Type", "application/json")

	PointTransaction.SystemDeductPoints(context)

	var result commonResponse.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
	}
	return result
}
