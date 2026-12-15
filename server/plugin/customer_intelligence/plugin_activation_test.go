package customer_intelligence

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

func TestCustomerIntelligenceRegisterKeepsRoutesOffline(t *testing.T) {
	previousDB, previousLogger := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = nil, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = previousDB, previousLogger
	})

	engine := gin.New()
	Plugin.Register(engine)
	for _, route := range engine.Routes() {
		if route.Path == "/customerIntelligence" || len(route.Path) > len("/customerIntelligence") && route.Path[:len("/customerIntelligence")] == "/customerIntelligence" {
			t.Fatalf("customer-intelligence route remains online: %s %s", route.Method, route.Path)
		}
	}
}
