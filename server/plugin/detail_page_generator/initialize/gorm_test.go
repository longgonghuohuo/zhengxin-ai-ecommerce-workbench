package initialize

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestMigrationPreservesLegacyAndAllowsRepeatedContent(t *testing.T) {
	db := migrationTestDB(t)
	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() { global.GVA_DB, global.GVA_LOG = previousDB, previousLog })
	if err := db.AutoMigrate(&model.Task{}, &model.TaskAsset{}, &legacyResultSnapshot{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX idx_dpg_task_slot ON detail_page_generator_results (task_id, reference_asset_id, module_code)").Error; err != nil {
		t.Fatal(err)
	}
	legacy := legacyResultSnapshot{GVA_MODEL: global.GVA_MODEL{ID: 101}, TaskID: 7, ReferenceAssetID: 9, Status: model.StatusSucceeded, Prompt: "old", GeneratedAssetID: pointerID(55)}
	if err := db.Exec("CREATE UNIQUE INDEX idx_dpg_task_reference ON detail_page_generator_results (task_id, reference_asset_id)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatal(err)
	}
	Gorm(context.Background())
	if db.Migrator().HasIndex(&model.Result{}, "idx_dpg_task_slot") || db.Migrator().HasIndex(&model.Result{}, "idx_dpg_task_reference") {
		t.Fatal("legacy three-column index still blocks repeated product-set content")
	}
	var preserved model.Result
	if err := db.First(&preserved, 101).Error; err != nil {
		t.Fatal(err)
	}
	if preserved.SlotIndex != 0 || preserved.GeneratedAssetID == nil || *preserved.GeneratedAssetID != 55 || preserved.Status != model.StatusSucceeded {
		t.Fatalf("legacy result changed: %+v", preserved)
	}
	for slot := 1; slot <= 2; slot++ {
		item := model.Result{GVA_MODEL: global.GVA_MODEL{ID: uint(101 + slot)}, TaskID: 8, ModuleCode: "white_background", SlotIndex: slot, Status: model.StatusQueued, Prompt: "new"}
		if err := db.Create(&item).Error; err != nil {
			t.Fatalf("independent slot %d rejected: %v", slot, err)
		}
	}
	duplicate := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 104}, TaskID: 8, ModuleCode: "white_background", SlotIndex: 1, Status: model.StatusQueued, Prompt: "duplicate"}
	if err := db.Create(&duplicate).Error; err == nil {
		t.Fatal("duplicate logical slot accepted")
	}
	Gorm(context.Background())
	var count int64
	if err := db.Model(&model.Result{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("migration rerun changed result count: %d", count)
	}
}

// PostgreSQL is opt-in and uses a uniquely named disposable schema. The default
// suite always remains entirely in memory and never loads application config.
func migrationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	var driver gorm.Dialector = sqlite.Open(":memory:")
	dsn := os.Getenv("NUWA_DETAIL_TEST_DSN")
	if dsn != "" {
		driver = postgres.Open(dsn)
	}
	db, err := gorm.Open(driver, &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	if dsn != "" {
		schema := fmt.Sprintf("nuwa_detail_test_%d", time.Now().UnixNano())
		if err := db.Exec(`CREATE SCHEMA "` + schema + `"`).Error; err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := db.Exec(`DROP SCHEMA "` + schema + `" CASCADE`).Error; err != nil {
				t.Error(err)
			}
		})
		if err := db.Exec(`SET search_path TO "` + schema + `"`).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func pointerID(value uint) *uint { return &value }

// The source table intentionally has no slot_index column: migration must add
// it with zero for existing rows, not merely replace an index on a new table.
type legacyResultSnapshot struct {
	global.GVA_MODEL
	TaskID           uint   `gorm:"column:task_id;not null"`
	ReferenceAssetID uint   `gorm:"column:reference_asset_id;not null"`
	ModuleCode       string `gorm:"column:module_code;not null;default:''"`
	GeneratedAssetID *uint  `gorm:"column:generated_asset_id"`
	Status           string `gorm:"column:status;not null"`
	Prompt           string `gorm:"column:prompt;not null"`
}

func (legacyResultSnapshot) TableName() string { return "detail_page_generator_results" }
