package initialize

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

func TestTrainingCenterRoutesRejectUnauthenticatedRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	originalPrefix := global.GVA_CONFIG.System.RouterPrefix
	originalLogger := global.GVA_LOG
	global.GVA_CONFIG.System.RouterPrefix = "/api"
	global.GVA_LOG = zap.NewNop()
	t.Cleanup(func() {
		global.GVA_CONFIG.System.RouterPrefix = originalPrefix
		global.GVA_LOG = originalLogger
	})

	engine := gin.New()
	Router(engine)

	for _, path := range []string{
		"/api/trainingCenter/getCourseList",
		"/api/trainingCenter/getCourse?id=course-02",
		"/api/trainingCenter/exportAllTranscripts",
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("未登录请求 %s 应返回 401，实际 %d", path, response.Code)
		}
	}
}
