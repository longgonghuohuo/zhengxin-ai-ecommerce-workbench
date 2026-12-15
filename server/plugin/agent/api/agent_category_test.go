package api

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	systemRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
)

func TestParseAgentTagIDs(t *testing.T) {
	t.Parallel()

	ids, err := parseAgentTagIDs("7, 9,7")
	if err != nil {
		t.Fatalf("parseAgentTagIDs() error = %v", err)
	}
	if len(ids) != 2 || ids[0] != 7 || ids[1] != 9 {
		t.Fatalf("parseAgentTagIDs() = %v, want [7 9]", ids)
	}
	if _, err := parseAgentTagIDs("7,invalid"); err == nil {
		t.Fatal("parseAgentTagIDs() expected error for invalid input")
	}
}

func TestRequireAgentCategoryAdminUsesExactManagerRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		authorityID uint
		want        bool
	}{
		{name: "superadmin", authorityID: 888, want: true},
		{name: "team admin", authorityID: 1112, want: true},
		{name: "paipao admin", authorityID: 8886, want: true},
		{name: "internal team admin", authorityID: 9999, want: true},
		{name: "enterprise owner", authorityID: 8881, want: false},
		{name: "client", authorityID: 9527, want: false},
		{name: "paipao employee", authorityID: 98881, want: false},
		{name: "internal employee", authorityID: 99990, want: false},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			context.Set("claims", &systemRequest.CustomClaims{
				BaseClaims: systemRequest.BaseClaims{AuthorityId: test.authorityID},
			})

			if got := requireAgentCategoryAdmin(context); got != test.want {
				t.Fatalf("requireAgentCategoryAdmin(authorityID=%d) = %v, want %v", test.authorityID, got, test.want)
			}
		})
	}
}
