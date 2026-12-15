package service

import (
	"context"
	"reflect"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"gorm.io/gorm"
)

func TestFindTaskIDsByBizRefPrefixScopesOwnerOrgAndEscapesWildcards(t *testing.T) {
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
	otherUser, otherOrg := uint(18), uint(30)
	prefix := `privatetask:run%_\\:`
	rows := []model.AiImage{
		{GVA_MODEL: global.GVA_MODEL{ID: 6}, BizRef: prefix + "2", PrivateContent: true, CreatedBy: &userID, OrgID: &orgID},
		{GVA_MODEL: global.GVA_MODEL{ID: 5}, BizRef: prefix + "1", PrivateContent: true, CreatedBy: &userID, OrgID: &orgID},
		{GVA_MODEL: global.GVA_MODEL{ID: 7}, BizRef: `privatetask:runXXZ\\:3`, PrivateContent: true, CreatedBy: &userID, OrgID: &orgID},
		{GVA_MODEL: global.GVA_MODEL{ID: 8}, BizRef: prefix + "4", PrivateContent: true, CreatedBy: &otherUser, OrgID: &orgID},
		{GVA_MODEL: global.GVA_MODEL{ID: 9}, BizRef: prefix + "5", PrivateContent: true, CreatedBy: &userID, OrgID: &otherOrg},
		// Client-controlled BizRef must not opt a public task into this trusted facade.
		{GVA_MODEL: global.GVA_MODEL{ID: 10}, BizRef: prefix + "6", PrivateContent: false, CreatedBy: &userID, OrgID: &orgID},
	}
	for i := range rows {
		if err := db.Create(&rows[i]).Error; err != nil {
			t.Fatalf("create row %d: %v", i, err)
		}
	}
	if err := db.Delete(&rows[1]).Error; err != nil {
		t.Fatalf("soft delete row: %v", err)
	}

	ids, err := (&AiImageService{}).FindTaskIDsByBizRefPrefix(context.Background(), prefix, userID, orgID)
	if err != nil {
		t.Fatalf("find task ids: %v", err)
	}
	if want := []uint{6}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids=%v want=%v", ids, want)
	}
}

func TestFindTaskIDsByBizRefPrefixReturnsNonNilEmptyAndRejectsBroadScope(t *testing.T) {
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

	ids, err := (&AiImageService{}).FindTaskIDsByBizRefPrefix(context.Background(), "privatetask:missing:", 1, 2)
	if err != nil {
		t.Fatalf("empty scoped lookup: %v", err)
	}
	if ids == nil || len(ids) != 0 {
		t.Fatalf("empty lookup ids=%v, want non-nil empty slice", ids)
	}
	for _, input := range []struct {
		prefix        string
		userID, orgID uint
	}{{"", 1, 2}, {"privatetask:", 0, 2}, {"privatetask:", 1, 0}} {
		if _, err := (&AiImageService{}).FindTaskIDsByBizRefPrefix(context.Background(), input.prefix, input.userID, input.orgID); err == nil {
			t.Fatalf("broad lookup unexpectedly accepted: %+v", input)
		}
	}
}
