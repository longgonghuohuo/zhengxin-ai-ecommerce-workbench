package service

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
)

func TestTaskDetailDoesNotExposeAnotherCompanySignature(t *testing.T) {
	db := setupTaskTestDB(t)
	if err := db.AutoMigrate(&mediaModel.MediaAsset{}); err != nil {
		t.Fatal(err)
	}
	company, otherCompany := uint(10), uint(20)
	portrait, signature := uint(3), uint(4)
	for id := uint(1); id <= 4; id++ {
		orgID := company
		if id == signature {
			orgID = otherCompany
		}
		asset := mediaModel.MediaAsset{GVA_MODEL: global.GVA_MODEL{ID: id}, OrgID: &orgID, OwnerID: 1, Name: fmt.Sprint(id), ContentHash: fmt.Sprint(id), MIMEType: "image/png", ProcessingStatus: "ready"}
		if err := db.Create(&asset).Error; err != nil {
			t.Fatal(err)
		}
	}
	task := model.Task{OrgID: &company, SourceOrgID: &company, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, SpokespersonAssetID: &portrait, SpokespersonSignatureAssetID: &signature, RulePack: "generic", Status: model.TaskStatusAnalysisReady, PromptVersion: model.PromptVersion}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	actor := Actor{UserID: 1, SourceOrgID: company, CompanyID: company}
	if _, err := Service.Task.GetTaskDetail(context.Background(), task.ID, actor); err == nil || !strings.Contains(err.Error(), "读取代言人签名失败") {
		t.Fatalf("foreign signature not rejected at the signature boundary: %v", err)
	}
	if err := db.Model(&mediaModel.MediaAsset{}).Where("id = ?", signature).Update("org_id", company).Error; err != nil {
		t.Fatal(err)
	}
	detail, err := Service.Task.GetTaskDetail(context.Background(), task.ID, actor)
	if err != nil || detail.SpokespersonSignature == nil || detail.SpokespersonSignature.ID != signature {
		t.Fatalf("same-company signature cannot be restored: detail=%+v err=%v", detail, err)
	}
}
