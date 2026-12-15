package service

import (
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"
)

func TestPrivateImagePanicIsRedactedAndClosedByProviderBoundary(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AiImage{}); err != nil {
		t.Fatalf("migrate ai images: %v", err)
	}
	core, logs := observer.New(zap.DebugLevel)
	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	previousBillingGateway := ServiceGroupApp.AiImageService.billingGateway
	billing := &fakeImageBillingGateway{points: 11}
	ServiceGroupApp.AiImageService.billingGateway = billing
	global.GVA_DB, global.GVA_LOG = db, zap.New(core)
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = previousDB, previousLog
		ServiceGroupApp.AiImageService.billingGateway = previousBillingGateway
	})

	orgID, userID := uint(41), uint(42)
	attemptedAt := time.Now().Add(-time.Second)
	pending := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 801}, Model: "private", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: model.StatusPending, BillingStatus: model.BillingPending,
		PrivateContent: true, OrgID: &orgID, CreatedBy: &userID,
	}
	preBoundary := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 802}, Model: "private", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending,
		PrivateContent: true, OrgID: &orgID, CreatedBy: &userID, ProviderBoundaryTracked: true,
	}
	postBoundary := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 803}, Model: "private", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending,
		PrivateContent: true, OrgID: &orgID, CreatedBy: &userID, ProviderBoundaryTracked: true,
		ProviderAttemptedAt: &attemptedAt, BillingQuantity: 1, BillingIntendedPoints: 11,
	}
	legacy := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 804}, Model: "private", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending,
		PrivateContent: true, OrgID: &orgID, CreatedBy: &userID,
	}
	if err := db.Create(&[]model.AiImage{pending, preBoundary, postBoundary, legacy}).Error; err != nil {
		t.Fatalf("create tasks: %v", err)
	}

	secret := "confidential customer launch and api_key=never-log-this"
	privateReq := request.CreateAiImageRequest{PrivateContent: true}
	for _, id := range []uint{pending.ID, preBoundary.ID, postBoundary.ID, legacy.ID} {
		err := executeAiImageGenerate(id, privateReq, func() error { panic(secret) })
		if err == nil || strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "never-log-this") {
			t.Fatalf("private panic error leaked secret: %v", err)
		}
	}

	if err := db.First(&pending, pending.ID).Error; err != nil {
		t.Fatalf("reload pending: %v", err)
	}
	if err := db.First(&preBoundary, preBoundary.ID).Error; err != nil {
		t.Fatalf("reload pre-boundary task: %v", err)
	}
	if err := db.First(&postBoundary, postBoundary.ID).Error; err != nil {
		t.Fatalf("reload post-boundary task: %v", err)
	}
	if err := db.First(&legacy, legacy.ID).Error; err != nil {
		t.Fatalf("reload legacy task: %v", err)
	}
	if pending.Status != model.StatusFailed {
		t.Fatalf("pre-provider panic status=%q want failed", pending.Status)
	}
	if preBoundary.Status != model.StatusFailed || preBoundary.BillingStatus != model.BillingPending {
		t.Fatalf("pre-boundary panic crossed billing boundary: %+v", preBoundary)
	}
	if postBoundary.Status != model.StatusUnknown || postBoundary.BillingStatus != model.BillingSucceeded || postBoundary.ChargedPoints != 11 {
		t.Fatalf("post-boundary panic was not charged exactly once: task=%+v", postBoundary)
	}
	if legacy.Status != model.StatusUnknown || legacy.BillingStatus != model.BillingPending {
		t.Fatalf("legacy panic was retroactively charged or replayable: %+v", legacy)
	}
	if billing.deductCalls != 1 {
		t.Fatalf("panic paths deducted unexpected number of times: %d", billing.deductCalls)
	}
	for _, entry := range logs.All() {
		encoded, _ := entry.ContextMap()["error"].(string)
		combined := entry.Message + " " + encoded
		for _, field := range entry.Context {
			combined += " " + field.String
		}
		if strings.Contains(combined, secret) || strings.Contains(combined, "never-log-this") {
			t.Fatalf("captured log leaked private panic: %s", combined)
		}
	}
}

func TestPublicImagePanicStillPropagatesToExistingRecoveryMiddleware(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != "public panic" {
			t.Fatalf("public panic=%v want propagation", recovered)
		}
	}()
	_ = executeAiImageGenerate(1, request.CreateAiImageRequest{}, func() error {
		panic("public panic")
	})
}
