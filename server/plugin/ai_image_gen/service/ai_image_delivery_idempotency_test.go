package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestRunImageGenerationDuplicateProcessingDeliveryIsImmediateNoop(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AiImage{}); err != nil {
		t.Fatalf("migrate ai image: %v", err)
	}
	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() { global.GVA_DB, global.GVA_LOG = previousDB, previousLog })

	task := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 91}, Model: "duplicate-test", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatalf("create task: %v", err)
	}

	if err := (&AiImageService{}).runImageGeneration(task.ID, request.CreateAiImageRequest{}); err != nil {
		t.Fatalf("duplicate processing delivery returned error: %v", err)
	}
	var stored model.AiImage
	if err := db.First(&stored, task.ID).Error; err != nil {
		t.Fatalf("reload task: %v", err)
	}
	if stored.Status != model.StatusProcessing {
		t.Fatalf("duplicate delivery changed status to %q", stored.Status)
	}
}
