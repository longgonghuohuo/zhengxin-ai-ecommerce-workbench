package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/config"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

func TestCasbinHandlerCanReturnRealHTTPForbiddenWithoutChangingLegacyDefault(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousJWT, previousSystem := global.GVA_CONFIG.JWT, global.GVA_CONFIG.System
	global.GVA_CONFIG.JWT = config.JWT{
		SigningKey:  "casbin-http-status-test-signing-key",
		ExpiresTime: "1h",
		BufferTime:  "10m",
		Issuer:      "test",
	}
	global.GVA_CONFIG.System.RouterPrefix = "/api"
	t.Cleanup(func() {
		global.GVA_CONFIG.JWT = previousJWT
		global.GVA_CONFIG.System = previousSystem
	})

	claims := utils.NewJWT().CreateClaims(systemRequest.BaseClaims{ID: 42, AuthorityId: 9528})
	token, err := utils.NewJWT().CreateToken(claims)
	if err != nil {
		t.Fatal(err)
	}
	deny := func(_, _, _ string) (bool, error) { return false, nil }

	for _, test := range []struct {
		name       string
		middleware gin.HandlerFunc
		wantStatus int
	}{
		{name: "legacy", middleware: casbinHandler(http.StatusOK, deny), wantStatus: http.StatusOK},
		{name: "strict", middleware: casbinHandler(http.StatusForbidden, deny), wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := gin.New()
			engine.Use(test.middleware)
			engine.GET("/api/example/getConfig", func(c *gin.Context) { c.Status(http.StatusNoContent) })
			request := httptest.NewRequest(http.MethodGet, "/api/example/getConfig", nil)
			request.Header.Set("x-token", token)
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status=%d want=%d body=%q", response.Code, test.wantStatus, response.Body.String())
			}
		})
	}
}
