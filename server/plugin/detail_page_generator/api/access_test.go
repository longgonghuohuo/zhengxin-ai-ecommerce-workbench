package api

import (
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	response "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	orgAccess "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModuleDenialUsesHTTP403(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	err := orgAccess.RequireCompanyAPI(context.Background(), 7, 12, 0, "/detailPageGenerator/createTask")
	if !orgAccess.IsBusinessAccessDenied(err) {
		t.Fatalf("expected classified denial, got %v", err)
	}
	failWithBusinessError(ctx, err)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status=%d want403", recorder.Code)
	}
	var body response.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != response.ERROR || body.Msg == "" {
		t.Fatalf("invalid denial envelope: %+v", body)
	}
}
