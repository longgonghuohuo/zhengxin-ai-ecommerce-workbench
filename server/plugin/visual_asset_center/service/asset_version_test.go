package service

import (
	"context"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
	vacRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/request"
	"gorm.io/gorm"
)

func setupVisualAssetTest(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "visual-assets.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db failed: %v", err)
	}
	models := []any{
		&vacModel.Product{}, &vacModel.SKU{}, &vacModel.DetailSection{}, &vacModel.AssetVersion{},
		&vacModel.AssetPublication{}, &vacModel.MetricImportBatch{}, &vacModel.MetricSnapshot{}, &mediaModel.MediaAsset{},
	}
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatalf("migrate test db failed: %v", err)
	}
	var nextID uint64 = 100
	if err := db.Callback().Create().Before("gorm:create").Register("visual_asset_test_ids", func(tx *gorm.DB) {
		if tx.Statement == nil || tx.Statement.Schema == nil || tx.Statement.Schema.PrioritizedPrimaryField == nil {
			return
		}
		field := tx.Statement.Schema.PrioritizedPrimaryField
		assign := func(value reflect.Value) {
			if _, zero := field.ValueOf(tx.Statement.Context, value); zero {
				if err := field.Set(tx.Statement.Context, value, atomic.AddUint64(&nextID, 1)); err != nil {
					tx.AddError(err)
				}
			}
		}
		value := tx.Statement.ReflectValue
		if value.Kind() == reflect.Slice || value.Kind() == reflect.Array {
			for index := 0; index < value.Len(); index++ {
				assign(value.Index(index))
			}
		} else if value.Kind() == reflect.Struct {
			assign(value)
		}
	}); err != nil {
		t.Fatalf("register test ID callback failed: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	return db
}

func testActor() Actor {
	return Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}
}

func TestCreateProductDoesNotCreateDetailSections(t *testing.T) {
	setupVisualAssetTest(t)
	product, err := Service.Product.CreateProduct(context.Background(), vacRequest.CreateProductRequest{
		Name: "折叠收纳架", Category: "家居", Tags: []string{"收纳", "小户型"},
	}, testActor())
	if err != nil {
		t.Fatalf("CreateProduct failed: %v", err)
	}
	detail, err := Service.Product.GetProductDetail(context.Background(), product.ID, testActor())
	if err != nil {
		t.Fatalf("GetProductDetail failed: %v", err)
	}
	if detail.Product.Name != "折叠收纳架" || len(detail.Sections) != 0 || len(detail.SKUs) != 0 {
		t.Fatalf("unexpected product detail: %+v", detail)
	}
	if detail.Product.OrgID == nil || *detail.Product.OrgID != 10 || detail.Product.SourceOrgID == nil || *detail.Product.SourceOrgID != 12 {
		t.Fatalf("tenant identity mismatch: %+v", detail.Product)
	}
}

func TestActivateAssetVersionArchivesPreviousActiveInSameScope(t *testing.T) {
	db := setupVisualAssetTest(t)
	actor := testActor()
	product, err := Service.Product.CreateProduct(context.Background(), vacRequest.CreateProductRequest{Name: "商品"}, actor)
	if err != nil {
		t.Fatalf("CreateProduct failed: %v", err)
	}
	companyID := actor.CompanyID
	for _, id := range []uint{201, 202} {
		asset := mediaModel.MediaAsset{
			GVA_MODEL: global.GVA_MODEL{ID: id}, OrgID: &companyID, OwnerID: actor.UserID,
			Name: "主图", OriginalFilename: "main.png", MIMEType: "image/png", FileSize: 10,
			ContentHash: "hash-" + string(rune(id)), StoragePath: "x.png", AnalysisImage: "x.png",
			ProcessingStatus: mediaModel.ProcessingStatusReady,
		}
		if err := db.Create(&asset).Error; err != nil {
			t.Fatalf("create media asset failed: %v", err)
		}
	}
	first, err := Service.AssetVersion.CreateAssetVersion(context.Background(), vacRequest.CreateAssetVersionRequest{
		ProductID: product.ID, MediaAssetID: 201, AssetType: vacModel.AssetTypeMain,
	}, actor)
	if err != nil {
		t.Fatalf("create first version failed: %v", err)
	}
	second, err := Service.AssetVersion.CreateAssetVersion(context.Background(), vacRequest.CreateAssetVersionRequest{
		ProductID: product.ID, MediaAssetID: 202, AssetType: vacModel.AssetTypeMain,
	}, actor)
	if err != nil {
		t.Fatalf("create second version failed: %v", err)
	}
	if first.Version != 1 || second.Version != 2 {
		t.Fatalf("expected versions 1 and 2, got %d and %d", first.Version, second.Version)
	}
	if _, err := Service.AssetVersion.SetAssetVersionStatus(context.Background(), first.ID, vacModel.VersionStatusActive, actor); err != nil {
		t.Fatalf("activate first failed: %v", err)
	}
	if _, err := Service.AssetVersion.SetAssetVersionStatus(context.Background(), second.ID, vacModel.VersionStatusActive, actor); err != nil {
		t.Fatalf("activate second failed: %v", err)
	}
	var versions []vacModel.AssetVersion
	if err := db.Where("id IN ?", []uint{first.ID, second.ID}).Order("version ASC").Find(&versions).Error; err != nil {
		t.Fatalf("query versions failed: %v", err)
	}
	if versions[0].Status != vacModel.VersionStatusArchived || versions[1].Status != vacModel.VersionStatusActive {
		t.Fatalf("unexpected version statuses: %+v", versions)
	}
}

func TestProductListEnforcesCompanyIsolation(t *testing.T) {
	setupVisualAssetTest(t)
	if _, err := Service.Product.CreateProduct(context.Background(), vacRequest.CreateProductRequest{Name: "公司A商品"}, testActor()); err != nil {
		t.Fatalf("create product failed: %v", err)
	}
	other := Actor{UserID: 8, SourceOrgID: 22, CompanyID: 20}
	if _, err := Service.Product.CreateProduct(context.Background(), vacRequest.CreateProductRequest{Name: "公司B商品"}, other); err != nil {
		t.Fatalf("create other product failed: %v", err)
	}
	list, total, err := Service.Product.GetProductList(context.Background(), vacRequest.ProductSearch{}, testActor())
	if err != nil {
		t.Fatalf("GetProductList failed: %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].Name != "公司A商品" {
		t.Fatalf("cross-company data leaked: total=%d list=%+v", total, list)
	}
}
