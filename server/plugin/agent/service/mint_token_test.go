package service

import (
	"fmt"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	sysreq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

// TestMintAdminToken 用项目自身 JWT 工具签发一个管理员 x-token(E2E 用)。
// 运行：MINT=1 SK=<signing-key> ADMIN_UUID=<uuid> go test -run TestMintAdminToken -v ./plugin/agent/service/
func TestMintAdminToken(t *testing.T) {
	if os.Getenv("MINT") == "" {
		t.Skip("设 MINT=1 才签发 token")
	}
	global.GVA_CONFIG.JWT.SigningKey = os.Getenv("SK")
	global.GVA_CONFIG.JWT.ExpiresTime = "168h"
	global.GVA_CONFIG.JWT.BufferTime = "24h"
	global.GVA_CONFIG.JWT.Issuer = "qmPlus"
	u, err := uuid.Parse(os.Getenv("ADMIN_UUID"))
	if err != nil {
		t.Fatalf("bad uuid: %v", err)
	}
	claims := utils.NewJWT().CreateClaims(sysreq.BaseClaims{
		UUID: u, ID: 1, Username: "admin", NickName: "admin", AuthorityId: 888, OrgId: 1,
	})
	tok, err := utils.NewJWT().CreateToken(claims)
	if err != nil {
		t.Fatalf("mint failed: %v", err)
	}
	fmt.Println("MINTED_TOKEN=" + tok)
}
