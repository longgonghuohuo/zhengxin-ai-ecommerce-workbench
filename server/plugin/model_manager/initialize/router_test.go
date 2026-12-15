package initialize

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/config"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

func TestModelAllRouteRequiresAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	previousConfig := global.GVA_CONFIG
	previousLogger := global.GVA_LOG
	t.Cleanup(func() {
		global.GVA_CONFIG = previousConfig
		global.GVA_LOG = previousLogger
	})

	global.GVA_CONFIG = config.Server{
		System: config.System{
			RouterPrefix: "/api",
		},
	}
	global.GVA_LOG = zap.NewNop()

	engine := gin.New()
	Router(engine)

	request := httptest.NewRequest(http.MethodGet, "/api/MM/model/all", nil)
	recorder := httptest.NewRecorder()

	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}
