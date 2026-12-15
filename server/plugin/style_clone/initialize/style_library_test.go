package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOfficialStyleCatalogRequiresAuthentication(t *testing.T) {
	oldPrefix := global.GVA_CONFIG.System.RouterPrefix
	oldLog := global.GVA_LOG
	global.GVA_LOG = zap.NewNop()
	global.GVA_CONFIG.System.RouterPrefix = "/api"
	t.Cleanup(func() {
		global.GVA_CONFIG.System.RouterPrefix = oldPrefix
		global.GVA_LOG = oldLog
	})
	engine := gin.New()
	Router(engine)
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/styleClone/getStylePresetList", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated official catalog returned %d: %s", response.Code, response.Body.String())
	}
}

func TestOfficialStyleCatalogHasRegisteredReadPermission(t *testing.T) {
	for _, api := range styleCloneAPIs {
		if api.Path == "/styleClone/getStylePresetList" && api.Method == "GET" {
			return
		}
	}
	t.Fatal("风格库必须登记官方预设只读接口，供现有 Casbin 初始化统一授权")
}
