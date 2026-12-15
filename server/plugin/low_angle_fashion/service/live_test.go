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
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Opt-in live sample: local model configuration is read-only. All task/media writes
// use a temporary SQLite database and private files; Redis must be an isolated test instance.
func TestLowAngleLiveSample(t *testing.T) {
	if os.Getenv("RUN_LOW_ANGLE_LIVE") != "1" {
		t.Skip("opt in with RUN_LOW_ANGLE_LIVE=1, LOW_ANGLE_LIVE_REFERENCE, LOW_ANGLE_TEST_REDIS and LOW_ANGLE_LIVE_OUTPUT")
	}
	if os.Getenv("LOW_ANGLE_TEST_REDIS") != "127.0.0.1:16489" {
		t.Fatal("live sample requires isolated Redis on 16489")
	}
	reference := os.Getenv("LOW_ANGLE_LIVE_REFERENCE")
	outputPath := os.Getenv("LOW_ANGLE_LIVE_OUTPUT")
	if reference == "" || outputPath == "" {
		t.Fatal("sample input and output paths required")
	}
	v := viper.New()
	v.SetConfigFile(os.Getenv("LOW_ANGLE_MODEL_CONFIG"))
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
	global.GVA_ASYNQ_CLIENT = asynq.NewClient(asynq.RedisClientOpt{Addr: os.Getenv("LOW_ANGLE_TEST_REDIS")})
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
	in, err := normalizeInput(model.Input{AssetIDs: []uint{assetID}, Outfit: "red", Requirements: "保留无品牌琥珀玻璃滴管瓶与象牙白瓶盖，模特全身可见，手持产品靠近镜头。"})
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
