package request

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCapabilityAssetSearchBindsRepeatedPrescriptionQueryKeys(t *testing.T) {
	gin.SetMode(gin.TestMode)
	request := httptest.NewRequest("GET", "/?customerProfiles=shelf-ecommerce&customerProfiles=xiaohongshu&businessModules=%E4%BA%A7%E5%93%81%E5%BC%80%E5%8F%91&businessModules=IP%E4%B8%8E%E5%86%85%E5%AE%B9&products=%E6%97%A0%E7%97%95%E5%86%85%E8%A1%A3&products=%E5%AE%B6%E5%B1%85%E6%9C%8D", nil)
	context, _ := gin.CreateTestContext(httptest.NewRecorder())
	context.Request = request

	var search CapabilityAssetSearch
	if err := context.ShouldBindQuery(&search); err != nil {
		t.Fatalf("bind prescription query: %v", err)
	}
	if len(search.CustomerProfiles) != 2 || search.CustomerProfiles[1] != "xiaohongshu" {
		t.Fatalf("customerProfiles = %#v", search.CustomerProfiles)
	}
	if len(search.BusinessModules) != 2 || search.BusinessModules[0] != "产品开发" {
		t.Fatalf("businessModules = %#v", search.BusinessModules)
	}
	if len(search.Products) != 2 || search.Products[0] != "无痕内衣" {
		t.Fatalf("products = %#v", search.Products)
	}
}
