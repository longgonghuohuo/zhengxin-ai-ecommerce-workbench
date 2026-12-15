package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/config"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Opt-in live sample: local model configuration is read-only. All task/media writes
// use a temporary SQLite database and private files; Redis must be an isolated test instance.
func TestSKULiveSample(t *testing.T) {
	if os.Getenv("RUN_SKU_LIVE") != "1" {
		t.Skip("opt in with RUN_SKU_LIVE=1, SKU_LIVE_REFERENCE, SKU_TEST_REDIS and SKU_LIVE_OUTPUT")
	}
	if os.Getenv("SKU_TEST_REDIS") != "127.0.0.1:16479" {
		t.Fatal("live sample requires isolated Redis on 16479")
	}
	reference := os.Getenv("SKU_LIVE_REFERENCE")
	outputPath := os.Getenv("SKU_LIVE_OUTPUT")
	if reference == "" || outputPath == "" {
		t.Fatal("sample input and output paths required")
	}
	v := viper.New()
	v.SetConfigFile("../../../config.yaml")
	if err := v.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	var cfg config.Server
	if err := v.Unmarshal(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Pgsql.Path != "127.0.0.1" && cfg.Pgsql.Path != "localhost" {
		t.Fatal("only localhost model config allowed")
	}
	source, err := gorm.Open(postgres.Open(cfg.Pgsql.Dsn()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("local model database unavailable")
	}
	conn, err := source.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	}()
	oldDB, oldLog := global.GVA_DB, global.GVA_LOG
	tx := source.Begin(&sql.TxOptions{ReadOnly: true})
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	global.GVA_DB = tx
	global.GVA_LOG = zap.NewNop()
	vision, vErr := mm.Service.DefaultService.GetDefaultVision(context.Background())
	img, iErr := mm.ResolveImageModel(context.Background(), nil)
	global.GVA_DB = oldDB
	global.GVA_LOG = oldLog
	if err := tx.Rollback().Error; err != nil {
		t.Fatal(err)
	}
	if vErr != nil {
		t.Fatal(vErr)
	}
	if iErr != nil {
		t.Fatal(iErr)
	}
	t.Logf("live model config ready: vision=%s image=%s", vision.Name, img.Name)
	pipelineDB(t)
	if err := global.GVA_ASYNQ_CLIENT.Close(); err != nil {
		t.Fatal(err)
	}
	global.GVA_ASYNQ_CLIENT = asynq.NewClient(asynq.RedisClientOpt{Addr: os.Getenv("SKU_TEST_REDIS")})
	for _, m := range []*mmModel.Model{&vision, &img} {
		provider := m.Provider
		provider.Models = nil
		var count int64
		if err := global.GVA_DB.Model(&mmModel.ModelProvider{}).Where("id = ?", provider.ID).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			if err := global.GVA_DB.Omit("Models").Create(&provider).Error; err != nil {
				t.Fatal(err)
			}
		}
		m.Provider = mmModel.ModelProvider{}
		if err := global.GVA_DB.Omit("Provider").Create(m).Error; err != nil {
			t.Fatal(err)
		}
	}
	inputBytes, err := os.ReadFile(reference)
	if err != nil {
		t.Fatal(err)
	}
	assetID := seedImage(t, inputBytes, "live-reference.png")
	task := seedTask(t, 1, 10, "live-sample")
	no := false
	in, err := normalizeInput(model.Input{Components: []Component{{AssetID: assetID}}, IncludeText: &no, Requirements: "只展示参考图中的真实牙膏产品，去掉原图外部标题和副标题，保留牙膏包装原文。简洁浅色背景。"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	task.Input = datatypes.JSON(raw)
	task.Status = "queued"
	task.VisionModelID = &vision.ID
	task.ImageModelID = &img.ID
	task.VisionModelName = displayName(vision)
	task.ImageModelName = displayName(img)
	task.PromptVersion = model.PromptVersion
	if err := global.GVA_DB.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]uint{"id": task.ID})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if err := Service.Task.HandleTask(ctx, asynq.NewTask(TaskType, payload)); err != nil {
		t.Fatal(err)
	}
	got, err := Service.Task.GetTaskDetail(ctx, task.ID, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "succeeded" || got.ResultAssetID == nil {
		t.Fatalf("live task status=%s", got.Status)
	}
	delivery, err := Service.Task.GetAsset(ctx, *got.ResultAssetID, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outputPath, delivery.Content, 0600); err != nil {
		t.Fatal(err)
	}
	evidence, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outputPath+".json", evidence, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("real pipeline complete: bytes=%d check=%s", len(delivery.Content), string(got.Check))
}

// Read-only destination metadata; no API keys are selected and no model requests occur.
func TestSKUModelDestinations(t *testing.T) {
	if os.Getenv("RUN_SKU_DESTINATIONS") != "1" {
		t.Skip("opt-in local configuration metadata only")
	}
	v := viper.New()
	v.SetConfigFile("../../../config.yaml")
	if err := v.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	var cfg config.Server
	if err := v.Unmarshal(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Pgsql.Path != "127.0.0.1" && cfg.Pgsql.Path != "localhost" {
		t.Fatal("localhost only")
	}
	db, err := gorm.Open(postgres.Open(cfg.Pgsql.Dsn()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("local DB unavailable")
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	}()
	var rows []struct {
		Key      string
		Name     string
		Provider string
		BaseURL  string
	}
	err = db.Table("mm_default d").Select("d.key, m.name, p.type AS provider, p.base_url").Joins("JOIN mm_model m ON m.id=d.model_id").Joins("JOIN mm_provider p ON p.id=m.provider_id").Where("d.key IN ?", []string{"vision", "image"}).Scan(&rows).Error
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Logf("destination key=%s model=%s provider=%s baseURL=%s", r.Key, r.Name, r.Provider, r.BaseURL)
	}
}
