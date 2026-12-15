package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/model"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/model/request"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func testDB(t *testing.T) {
	t.Helper()
	oldDB, oldLog, oldConfig := global.GVA_DB, global.GVA_LOG, global.GVA_CONFIG
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sql, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sql.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&model.Showcase{}, &mediaModel.MediaAsset{}); err != nil {
		t.Fatal(err)
	}
	// 生产是 PostgreSQL bigserial；SQLite 对 bigint 主键不自增，测试里显式发号。
	var nextID atomic.Uint64
	if err := db.Callback().Create().Before("gorm:create").Register("showcase-test:assign-id", func(tx *gorm.DB) {
		if tx.Statement.Schema == nil {
			return
		}
		field := tx.Statement.Schema.LookUpField("ID")
		if field == nil {
			return
		}
		v := tx.Statement.ReflectValue
		if v.Kind() != reflect.Struct {
			return
		}
		if _, zero := field.ValueOf(tx.Statement.Context, v); zero {
			if err := field.Set(tx.Statement.Context, v, uint(nextID.Add(1))); err != nil {
				tx.AddError(err)
			}
		}
	}); err != nil {
		t.Fatal(err)
	}
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	global.GVA_CONFIG.System.OssType = "local"
	global.GVA_CONFIG.Local.StorePath = filepath.Join(t.TempDir(), "showcase-media")
	global.GVA_CONFIG.Local.Path = "showcase-media"
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG, global.GVA_CONFIG = oldDB, oldLog, oldConfig
		if err := sql.Close(); err != nil {
			t.Error(err)
		}
	})
}

func seedAsset(t *testing.T, org uint, name string, shade uint8) uint {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			im.Set(x, y, color.RGBA{shade, shade, shade, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	dir := global.GVA_CONFIG.Local.StorePath
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	sha := sha256.Sum256(b.Bytes())
	asset := mediaModel.MediaAsset{OrgID: &org, OwnerID: 1, Name: name, OriginalFilename: name, MIMEType: "image/png", FileSize: int64(b.Len()), Width: 8, Height: 8, StoragePath: name, StorageProvider: "local", ContentHash: hex.EncodeToString(sha[:]), AnalysisImage: name, ProcessingStatus: mediaModel.ProcessingStatusReady}
	if err := global.GVA_DB.Create(&asset).Error; err != nil {
		t.Fatal(err)
	}
	return asset.ID
}

func TestCreateRejectsAssetsFromAnotherOrg(t *testing.T) {
	testDB(t)
	before := seedAsset(t, 10, "before.png", 40)
	after := seedAsset(t, 20, "after.png", 250)
	_, err := Service.Showcase.Create(context.Background(), CreateInput{PluginKey: "white_bg_retouch", Title: "错组织", BeforeAssetID: before, AfterAssetID: after, AssetOrgID: 10, CreatedBy: 1})
	if err == nil {
		t.Fatal("asset from another org accepted; delivery would later break the card")
	}
	if _, err := Service.Showcase.Create(context.Background(), CreateInput{PluginKey: "white_bg_retouch", Title: "  ", BeforeAssetID: before, AfterAssetID: before, AssetOrgID: 10, CreatedBy: 1}); err == nil {
		t.Fatal("blank title accepted")
	}
}

func TestHiddenShowcaseIsNeitherListedNorDelivered(t *testing.T) {
	testDB(t)
	before := seedAsset(t, 10, "before.png", 40)
	after := seedAsset(t, 10, "after.png", 250)
	ctx := context.Background()
	item, err := Service.Showcase.Create(ctx, CreateInput{PluginKey: "white_bg_retouch", Title: "耳机白底", Category: "electronics", BeforeAssetID: before, AfterAssetID: after, AssetOrgID: 10, SourceTaskID: 7, CreatedBy: 1})
	if err != nil {
		t.Fatal(err)
	}
	// 跨组织读取是设计意图：案例给所有人看，不需要素材库权限。
	got, err := Service.Showcase.GetAsset(ctx, item.ID, "after")
	if err != nil || got.MIMEType != "image/png" || len(got.Content) == 0 {
		t.Fatalf("after image not delivered: %v", err)
	}
	if _, err := Service.Showcase.GetAsset(ctx, item.ID, "sideways"); err == nil {
		t.Fatal("invalid side accepted")
	}
	list, err := Service.Showcase.List(ctx, req.ListRequest{PluginKey: "white_bg_retouch"})
	if err != nil || len(list) != 1 {
		t.Fatalf("visible item missing: %v %d", err, len(list))
	}
	hidden := false
	if _, err := Service.Showcase.Update(ctx, req.UpdateShowcaseRequest{ID: item.ID, Visible: &hidden}); err != nil {
		t.Fatal(err)
	}
	list, err = Service.Showcase.List(ctx, req.ListRequest{PluginKey: "white_bg_retouch"})
	if err != nil || len(list) != 0 {
		t.Fatalf("hidden item still listed: %v %d", err, len(list))
	}
	all, err := Service.Showcase.List(ctx, req.ListRequest{PluginKey: "white_bg_retouch", IncludeHidden: true})
	if err != nil || len(all) != 1 {
		t.Fatalf("admin listing lost hidden item: %v %d", err, len(all))
	}
	if _, err := Service.Showcase.GetAsset(ctx, item.ID, "before"); err == nil {
		t.Fatal("hidden showcase still delivered its image")
	}
	other, err := Service.Showcase.List(ctx, req.ListRequest{PluginKey: "poster"})
	if err != nil || other == nil || len(other) != 0 {
		t.Fatalf("other plugin list must be empty slice: %v %v", err, other)
	}
	if err := Service.Showcase.Delete(ctx, item.ID); err != nil {
		t.Fatal(err)
	}
	if err := Service.Showcase.Delete(ctx, item.ID); err == nil {
		t.Fatal("second delete reported success")
	}
}
