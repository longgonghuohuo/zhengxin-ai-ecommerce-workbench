package service

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model/request"
	"gorm.io/gorm"
)

// GVA_MODEL 的 ID 声明为 type:bigint,sqlite 下不是 rowid 别名,插入后不回填自增 ID。
// 测试库注册一个 create 前回调,给零值主键手动派号,模拟 PostgreSQL 的自增行为。
func registerTestIDAssigner(t *testing.T, db *gorm.DB) {
	t.Helper()
	var nextID uint64 = 1000
	err := db.Callback().Create().Before("gorm:create").Register("media_library_test_ids", func(tx *gorm.DB) {
		if tx.Statement == nil || tx.Statement.Schema == nil {
			return
		}
		field := tx.Statement.Schema.PrioritizedPrimaryField
		if field == nil {
			return
		}
		assign := func(value reflect.Value) {
			if _, isZero := field.ValueOf(tx.Statement.Context, value); isZero {
				_ = field.Set(tx.Statement.Context, value, atomic.AddUint64(&nextID, 1))
			}
		}
		switch value := tx.Statement.ReflectValue; value.Kind() {
		case reflect.Slice, reflect.Array:
			for i := 0; i < value.Len(); i++ {
				assign(value.Index(i))
			}
		case reflect.Struct:
			assign(value)
		}
	})
	if err != nil {
		t.Fatalf("register test id assigner failed: %v", err)
	}
}

func setupMediaLibraryTest(t *testing.T) {
	t.Helper()

	dsn := filepath.Join(t.TempDir(), "media-library-test.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db failed: %v", err)
	}
	if err := db.AutoMigrate(&model.MediaAsset{}, &model.MediaCollection{}, &model.MediaCollectionAsset{}); err != nil {
		t.Fatalf("migrate test db failed: %v", err)
	}
	registerTestIDAssigner(t, db)

	previousDB := global.GVA_DB
	previousStorePath := global.GVA_CONFIG.Local.StorePath
	previousOSSType := global.GVA_CONFIG.System.OssType
	global.GVA_DB = db
	global.GVA_CONFIG.Local.StorePath = t.TempDir()
	global.GVA_CONFIG.System.OssType = StorageProviderLocal
	t.Cleanup(func() {
		global.GVA_DB = previousDB
		global.GVA_CONFIG.Local.StorePath = previousStorePath
		global.GVA_CONFIG.System.OssType = previousOSSType
	})
}

func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatalf("encode png failed: %v", err)
	}
	return buffer.Bytes()
}

func fileHeaders(t *testing.T, filename string, content []byte) []*multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("files", filename)
	if err != nil {
		t.Fatalf("create form file failed: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write form file failed: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close form failed: %v", err)
	}
	request, err := http.NewRequest(http.MethodPost, "/", &body)
	if err != nil {
		t.Fatalf("build request failed: %v", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(32 << 20); err != nil {
		t.Fatalf("parse multipart failed: %v", err)
	}
	return request.MultipartForm.File["files"]
}

func TestUploadAssetsCreatesReadyAssetAndDedupes(t *testing.T) {
	setupMediaLibraryTest(t)
	content := pngBytes(t, 30, 20)

	result, err := Service.Asset.UploadAssets(fileHeaders(t, "主图A.png", content), nil, 1, 10)
	if err != nil {
		t.Fatalf("UploadAssets failed: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Asset == nil || result.Items[0].Error != "" {
		t.Fatalf("unexpected upload result: %+v", result)
	}
	asset := result.Items[0].Asset
	if asset.ProcessingStatus != model.ProcessingStatusReady {
		t.Fatalf("expected ready status, got %s", asset.ProcessingStatus)
	}
	if asset.MIMEType != "image/png" || asset.Width != 30 || asset.Height != 20 {
		t.Fatalf("unexpected asset metadata: %+v", asset)
	}
	if asset.AnalysisImage == "" {
		t.Fatalf("analysis image path should be set")
	}

	again, err := Service.Asset.UploadAssets(fileHeaders(t, "主图A-复制.png", content), nil, 1, 10)
	if err != nil {
		t.Fatalf("second UploadAssets failed: %v", err)
	}
	if !again.Items[0].Duplicate || again.Items[0].Asset.ID != asset.ID {
		t.Fatalf("expected dedupe to reuse asset %d, got %+v", asset.ID, again.Items[0])
	}

	otherOrg, err := Service.Asset.UploadAssets(fileHeaders(t, "主图A.png", content), nil, 1, 11)
	if err != nil {
		t.Fatalf("other-org UploadAssets failed: %v", err)
	}
	if otherOrg.Items[0].Duplicate || otherOrg.Items[0].Asset.ID == asset.ID {
		t.Fatalf("dedupe must be org-scoped, got %+v", otherOrg.Items[0])
	}
}

func TestUploadAssetsRecordsCompanyStorageAndSourceOrg(t *testing.T) {
	setupMediaLibraryTest(t)
	result, err := Service.Asset.UploadAssetsWithSource(fileHeaders(t, "主图.png", pngBytes(t, 16, 9)), nil, 3, 10, 12)
	if err != nil {
		t.Fatalf("UploadAssetsWithSource failed: %v", err)
	}
	asset := result.Items[0].Asset
	if asset == nil {
		t.Fatalf("expected asset, got %+v", result)
	}
	if asset.OrgID == nil || *asset.OrgID != 10 || asset.SourceOrgID == nil || *asset.SourceOrgID != 12 {
		t.Fatalf("company/source org mismatch: %+v", asset)
	}
	if asset.StorageProvider != StorageProviderLocal {
		t.Fatalf("expected local provider, got %q", asset.StorageProvider)
	}
	wantPrefix := "media-library/company-10/"
	if !strings.HasPrefix(asset.StoragePath, wantPrefix) {
		t.Fatalf("expected company-isolated object key prefix %q, got %q", wantPrefix, asset.StoragePath)
	}
}

func TestAssetObjectKeyUsesPortableForwardSlashes(t *testing.T) {
	key := buildAssetObjectKey(42, strings.Repeat("a", 64), ".png")
	if key != "media-library/company-42/"+strings.Repeat("a", 64)+".png" {
		t.Fatalf("unexpected key: %s", key)
	}
	if strings.Contains(key, "\\") {
		t.Fatalf("object key must not contain platform path separators: %s", key)
	}
}

func TestQiniuStoreRequiresCompleteConfiguration(t *testing.T) {
	previousType := global.GVA_CONFIG.System.OssType
	previousQiniu := global.GVA_CONFIG.Qiniu
	global.GVA_CONFIG.System.OssType = StorageProviderQiniu
	global.GVA_CONFIG.Qiniu.AccessKey = ""
	global.GVA_CONFIG.Qiniu.SecretKey = ""
	global.GVA_CONFIG.Qiniu.Bucket = ""
	global.GVA_CONFIG.Qiniu.ImgPath = ""
	t.Cleanup(func() {
		global.GVA_CONFIG.System.OssType = previousType
		global.GVA_CONFIG.Qiniu = previousQiniu
	})
	if _, err := currentAssetStore(); err == nil || !strings.Contains(err.Error(), "七牛") {
		t.Fatalf("expected incomplete qiniu config error, got %v", err)
	}
}

func TestUploadAssetsRejectsUnsupportedType(t *testing.T) {
	setupMediaLibraryTest(t)

	result, err := Service.Asset.UploadAssets(fileHeaders(t, "note.txt", []byte("not an image")), nil, 1, 10)
	if err != nil {
		t.Fatalf("UploadAssets failed: %v", err)
	}
	if result.Items[0].Asset != nil || result.Items[0].Error == "" {
		t.Fatalf("expected type rejection, got %+v", result.Items[0])
	}
	if !strings.Contains(result.Items[0].Error, "不支持的文件类型") {
		t.Fatalf("unexpected error message: %s", result.Items[0].Error)
	}
}

func TestFindAssetEnforcesOrgIsolation(t *testing.T) {
	setupMediaLibraryTest(t)
	result, err := Service.Asset.UploadAssets(fileHeaders(t, "a.png", pngBytes(t, 8, 8)), nil, 1, 10)
	if err != nil {
		t.Fatalf("UploadAssets failed: %v", err)
	}
	assetID := result.Items[0].Asset.ID

	if _, err := Service.Asset.FindAsset(assetID, 10); err != nil {
		t.Fatalf("same-org FindAsset failed: %v", err)
	}
	if _, err := Service.Asset.FindAsset(assetID, 99); err == nil {
		t.Fatalf("cross-org FindAsset must fail")
	}
}

func TestGetAssetPreviewReturnsContent(t *testing.T) {
	setupMediaLibraryTest(t)
	content := pngBytes(t, 12, 12)
	result, err := Service.Asset.UploadAssets(fileHeaders(t, "p.png", content), nil, 1, 10)
	if err != nil {
		t.Fatalf("UploadAssets failed: %v", err)
	}
	preview, err := Service.Asset.GetAssetPreview(result.Items[0].Asset.ID, 10)
	if err != nil {
		t.Fatalf("GetAssetPreview failed: %v", err)
	}
	if preview.MIMEType != "image/png" || !bytes.Equal(preview.Content, content) {
		t.Fatalf("preview content mismatch: mime=%s len=%d", preview.MIMEType, len(preview.Content))
	}
}

func TestGetAssetListFiltersByStatusAndKeyword(t *testing.T) {
	setupMediaLibraryTest(t)
	if _, err := Service.Asset.UploadAssets(fileHeaders(t, "收纳架主图.png", pngBytes(t, 5, 5)), nil, 1, 10); err != nil {
		t.Fatalf("UploadAssets failed: %v", err)
	}
	if _, err := Service.Asset.UploadAssets(fileHeaders(t, "别的东西.png", pngBytes(t, 6, 6)), nil, 1, 10); err != nil {
		t.Fatalf("UploadAssets failed: %v", err)
	}

	search := modelRequest.AssetListSearch{
		PageInfo:         commonRequest.PageInfo{Page: 1, PageSize: 10, Keyword: "收纳架"},
		ProcessingStatus: model.ProcessingStatusReady,
	}
	list, total, err := Service.Asset.GetAssetList(search, 10)
	if err != nil {
		t.Fatalf("GetAssetList failed: %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].Name != "收纳架主图" {
		t.Fatalf("unexpected list result: total=%d list=%+v", total, list)
	}

	if _, total, err := Service.Asset.GetAssetList(modelRequest.AssetListSearch{
		PageInfo: commonRequest.PageInfo{Page: 1, PageSize: 10},
	}, 99); err != nil || total != 0 {
		t.Fatalf("cross-org list must be empty, total=%d err=%v", total, err)
	}
}

func TestAddAssetsToCollectionEnforcesOrgAndIdempotency(t *testing.T) {
	setupMediaLibraryTest(t)
	result, err := Service.Asset.UploadAssets(fileHeaders(t, "c.png", pngBytes(t, 9, 9)), nil, 1, 10)
	if err != nil {
		t.Fatalf("UploadAssets failed: %v", err)
	}
	assetID := result.Items[0].Asset.ID
	orgID := uint(10)
	collection := model.MediaCollection{OrgID: &orgID, OwnerID: 1, Name: "CTR 优化生成图"}
	if err := global.GVA_DB.Create(&collection).Error; err != nil {
		t.Fatalf("create collection failed: %v", err)
	}

	req := modelRequest.AssetCollectionRequest{CollectionID: collection.ID, AssetIDs: []uint{assetID}}
	if err := Service.Collection.AddAssetsToCollection(req, 10); err != nil {
		t.Fatalf("AddAssetsToCollection failed: %v", err)
	}
	if err := Service.Collection.AddAssetsToCollection(req, 10); err != nil {
		t.Fatalf("re-adding must be idempotent: %v", err)
	}
	var rows int64
	if err := global.GVA_DB.Model(&model.MediaCollectionAsset{}).
		Where("collection_id = ?", collection.ID).Count(&rows).Error; err != nil {
		t.Fatalf("count rows failed: %v", err)
	}
	if rows != 1 {
		t.Fatalf("expected 1 relation row, got %d", rows)
	}

	if err := Service.Collection.AddAssetsToCollection(req, 99); err == nil {
		t.Fatalf("cross-org collection access must fail")
	}
}
