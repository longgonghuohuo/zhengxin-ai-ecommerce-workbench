package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"gorm.io/gorm"
)

func TestPrivateImageTasksAreIsolatedFromGenericGalleryAndDeletion(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AiImage{}); err != nil {
		t.Fatalf("migrate ai images: %v", err)
	}
	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })

	userID, orgID := uint(17), uint(29)
	publicTask := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 101},
		Model:     "public-model", Action: model.ActionGenerate, Prompt: "public prompt",
		AspectRatio: model.AspectRatio1_1, Status: model.StatusCompleted,
		BillingStatus: model.BillingSucceeded, CreatedBy: &userID, OrgID: &orgID,
	}
	privateTask := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 102},
		Model:     "private-model", Action: model.ActionGenerate, Prompt: "",
		SourceImages: `["data:image/png;base64,cHJpdmF0ZQ=="]`,
		ResultImages: `["https://cdn.example.invalid/private.png"]`,
		AspectRatio:  model.AspectRatio1_1, Status: model.StatusCompleted,
		BillingStatus: model.BillingSucceeded, PrivateContent: true,
		CreatedBy: &userID, OrgID: &orgID,
	}
	if err := db.Create(&publicTask).Error; err != nil {
		t.Fatalf("create public task: %v", err)
	}
	if err := db.Create(&privateTask).Error; err != nil {
		t.Fatalf("create private task: %v", err)
	}

	list, total, err := (&AiImageService{}).GetAiImageList(&request.AiImageSearchRequest{
		PageInfo: commonRequest.PageInfo{Page: 1, PageSize: 20},
	}, userID)
	if err != nil {
		t.Fatalf("list generic tasks: %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].ID != publicTask.ID {
		t.Fatalf("generic gallery leaked private task: total=%d list=%+v", total, list)
	}
	if _, err := (&AiImageService{}).GetAiImage(privateTask.ID, userID); err == nil {
		t.Fatal("generic detail exposed a private task")
	}
	if err := (&AiImageService{}).DeleteAiImage(privateTask.ID, userID); err == nil {
		t.Fatal("generic delete removed a private task")
	}
	var remaining int64
	if err := db.Model(&model.AiImage{}).Where("id = ?", privateTask.ID).Count(&remaining).Error; err != nil {
		t.Fatalf("count private task: %v", err)
	}
	if remaining != 1 {
		t.Fatalf("private task was deleted: remaining=%d", remaining)
	}

	trusted, err := (&AiImageService{}).GetPrivateAiImage(privateTask.ID, userID, orgID)
	if err != nil {
		t.Fatalf("trusted private lookup: %v", err)
	}
	if trusted.Prompt != "" || len(trusted.SourceImageList) != 0 || len(trusted.ResultImageList) != 1 {
		t.Fatalf("trusted private response leaked inputs or lost result: %+v", trusted)
	}
	if _, err := (&AiImageService{}).GetPrivateAiImage(privateTask.ID, userID, orgID+1); err == nil {
		t.Fatal("trusted private lookup ignored billing org scope")
	}
}
