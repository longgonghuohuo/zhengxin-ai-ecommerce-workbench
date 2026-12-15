package router

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTrainingCenterRouterRegistersOnlyReadRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	public := engine.Group("/api")
	private := engine.Group("/api")
	Router.TrainingCenter.Init(public, private)

	routes := engine.Routes()
	if len(routes) != 3 {
		t.Fatalf("培训中心应只有 3 个只读路由，实际 %d 个", len(routes))
	}
	expected := map[string]bool{
		"GET /api/trainingCenter/getCourseList":        false,
		"GET /api/trainingCenter/getCourse":            false,
		"GET /api/trainingCenter/exportAllTranscripts": false,
	}
	for _, route := range routes {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; !ok {
			t.Fatalf("发现未授权的培训中心路由: %s", key)
		}
		expected[key] = true
	}
	for route, found := range expected {
		if !found {
			t.Fatalf("缺少培训中心路由: %s", route)
		}
	}
}
