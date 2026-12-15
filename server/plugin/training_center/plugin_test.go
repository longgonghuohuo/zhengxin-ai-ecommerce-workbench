package training_center

import (
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

func TestRegisterFailsClosedWhenPrivateContentIsUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("NUWA_TRAINING_CENTER_STORAGE_PATH", filepath.Join(t.TempDir(), "missing"))
	originalStorePath := global.GVA_CONFIG.Local.StorePath
	originalDB := global.GVA_DB
	global.GVA_CONFIG.Local.StorePath = filepath.Join(t.TempDir(), "uploads", "file")
	global.GVA_DB = nil
	t.Cleanup(func() {
		global.GVA_CONFIG.Local.StorePath = originalStorePath
		global.GVA_DB = originalDB
	})

	engine := gin.New()
	Plugin.Register(engine)
	if len(engine.Routes()) != 0 {
		t.Fatalf("资料校验失败时不应注册培训中心路由: %#v", engine.Routes())
	}
}
