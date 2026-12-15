package service

import (
	"context"
	"encoding/json"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model/request"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	showcaseModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/model"
	showcaseReq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/model/request"
	showcase "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/service"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	oldDB, oldLog := global.GVA_DB, global.GVA_LOG
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sql, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sql.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&model.Task{}, &model.AssetGrant{}, &showcaseModel.Showcase{}, &mediaModel.MediaAsset{}); err != nil {
		t.Fatal(err)
	}
	// Production uses PostgreSQL bigserial. SQLite does not auto-increment bigint keys.
	var nextID atomic.Uint64
	if err := db.Callback().Create().Before("gorm:create").Register("low-angle-test:assign-id", func(tx *gorm.DB) {
		if tx.Statement.Schema == nil {
			return
		}
		field := tx.Statement.Schema.LookUpField("ID")
		if field == nil {
			return
		}
		assign := func(v reflect.Value) {
			if _, zero := field.ValueOf(tx.Statement.Context, v); zero {
				if err := field.Set(tx.Statement.Context, v, uint(nextID.Add(1))); err != nil {
					tx.AddError(err)
				}
			}
		}
		v := tx.Statement.ReflectValue
		if v.Kind() == reflect.Struct {
			assign(v)
		} else if v.Kind() == reflect.Slice {
			for i := 0; i < v.Len(); i++ {
				assign(v.Index(i))
			}
		}
	}); err != nil {
		t.Fatal(err)
	}
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB = oldDB
		global.GVA_LOG = oldLog
		if err := sql.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}
func seedTask(t *testing.T, owner, org uint, key string) model.Task {
	t.Helper()
	in, err := normalizeInput(model.Input{AssetIDs: []uint{1}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	task := model.Task{OwnerID: &owner, OrgID: &org, RequestKey: key, Status: "succeeded", Input: datatypes.JSON(raw), Analysis: datatypes.JSON(`{}`), Check: datatypes.JSON(`{}`)}
	if err := global.GVA_DB.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	return task
}

func TestTaskAndAssetIsolation(t *testing.T) {
	testDB(t)
	a := seedTask(t, 1, 10, "request-one")
	seedTask(t, 2, 10, "request-two")
	seedTask(t, 1, 20, "request-three")
	ctx := context.Background()
	if err := grantAsset(ctx, 7, 1, 10); err != nil {
		t.Fatal(err)
	}
	for _, ids := range [][2]uint{{2, 10}, {1, 20}, {0, 10}, {1, 0}} {
		if _, err := Service.Task.GetTaskDetail(ctx, a.ID, ids[0], ids[1]); err == nil {
			t.Fatal("cross-scope task visible")
		}
		if err := checkGrant(ctx, 7, ids[0], ids[1]); err == nil {
			t.Fatal("cross-scope asset visible")
		}
	}
	list, total, err := Service.Task.GetTaskList(ctx, req.TaskSearch{}, 1, 10)
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != a.ID {
		t.Fatalf("scope leak: %v %d %v", list, total, err)
	}
	empty, total, err := Service.Task.GetTaskList(ctx, req.TaskSearch{}, 99, 10)
	if err != nil || total != 0 || empty == nil {
		t.Fatalf("empty must be []: %v %d %v", empty, total, err)
	}
}

func TestIdempotencyAndStateGuard(t *testing.T) {
	db := testDB(t)
	task := seedTask(t, 1, 10, "request-idempotent")
	var in model.Input
	if err := json.Unmarshal(task.Input, &in); err != nil {
		t.Fatal(err)
	}
	oldClient := global.GVA_ASYNQ_CLIENT
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: "127.0.0.1:1"})
	global.GVA_ASYNQ_CLIENT = client
	t.Cleanup(func() {
		global.GVA_ASYNQ_CLIENT = oldClient
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	})
	got, err := Service.Task.CreateTask(context.Background(), req.CreateTaskRequest{Input: in, RequestKey: task.RequestKey}, 1, 10)
	if err != nil || got.ID != task.ID {
		t.Fatalf("duplicate created or failed: %v %v", got, err)
	}
	in.Requirements = "changed"
	if _, err := Service.Task.CreateTask(context.Background(), req.CreateTaskRequest{Input: in, RequestKey: task.RequestKey}, 1, 10); err == nil {
		t.Fatal("same key with different input accepted")
	}
	if err := transition(context.Background(), task.ID, "queued", "analyzing", map[string]any{}); err == nil {
		t.Fatal("transition from wrong state succeeded")
	}
	var count int64
	if err := db.Model(&model.Task{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("task count %d %v", count, err)
	}
}

func TestPublishShowcaseGuardsAndIsIdempotent(t *testing.T) {
	testDB(t)
	oldConfig := global.GVA_CONFIG
	global.GVA_CONFIG.System.OssType = "local"
	global.GVA_CONFIG.Local.StorePath = t.TempDir()
	global.GVA_CONFIG.Local.Path = "low-angle-media"
	t.Cleanup(func() { global.GVA_CONFIG = oldConfig })
	ctx := context.Background()
	org := uint(10)
	before, after := mediaModel.MediaAsset{OrgID: &org, OwnerID: 1, Name: "b", OriginalFilename: "b.png", MIMEType: "image/png", StoragePath: "b.png", StorageProvider: "local", ContentHash: "b", ProcessingStatus: mediaModel.ProcessingStatusReady}, mediaModel.MediaAsset{OrgID: &org, OwnerID: 1, Name: "a", OriginalFilename: "a.png", MIMEType: "image/png", StoragePath: "a.png", StorageProvider: "local", ContentHash: "a", ProcessingStatus: mediaModel.ProcessingStatusReady}
	for _, a := range []*mediaModel.MediaAsset{&before, &after} {
		if err := global.GVA_DB.Create(a).Error; err != nil {
			t.Fatal(err)
		}
	}
	task := seedTask(t, 1, 10, "publish-me")
	in, _ := normalizeInput(model.Input{AssetIDs: []uint{before.ID}, Category: "beauty"})
	raw, _ := json.Marshal(in)
	task.Input = datatypes.JSON(raw)
	task.Analysis = datatypes.JSON(`{"category":"beauty","product":"洁面乳"}`)
	task.Check = datatypes.JSON(`{"status":"failed","summary":"背景不纯"}`)
	task.ResultAssetID = &after.ID
	if err := global.GVA_DB.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Task.PublishShowcase(ctx, req.PublishShowcaseRequest{ID: task.ID}, 1, 10, SuperAdminAuthorityID); err == nil {
		t.Fatal("failed check published as showcase")
	}
	task.Check = datatypes.JSON(`{"status":"needs_review","summary":"待核对"}`)
	if err := global.GVA_DB.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Task.PublishShowcase(ctx, req.PublishShowcaseRequest{ID: task.ID}, 2, 10, SuperAdminAuthorityID); err == nil {
		t.Fatal("another user published my task")
	}
	if _, err := Service.Task.PublishShowcase(ctx, req.PublishShowcaseRequest{ID: task.ID}, 1, 10, 100); err == nil {
		t.Fatal("non-super-admin published a global showcase")
	}
	got, err := Service.Task.PublishShowcase(ctx, req.PublishShowcaseRequest{ID: task.ID}, 1, 10, SuperAdminAuthorityID)
	if err != nil || got.ShowcaseID == nil {
		t.Fatalf("publish failed: %v %+v", err, got)
	}
	again, err := Service.Task.PublishShowcase(ctx, req.PublishShowcaseRequest{ID: task.ID, Title: "第二次"}, 1, 10, SuperAdminAuthorityID)
	if err != nil || again.ShowcaseID == nil || *again.ShowcaseID != *got.ShowcaseID {
		t.Fatalf("publish not idempotent: %v %+v", err, again)
	}
	list, err := showcase.Service.Showcase.List(ctx, showcaseReq.ListRequest{PluginKey: model.PluginKey})
	if err != nil || len(list) != 1 || list[0].Category != "beauty" || *list[0].BeforeAssetID != before.ID || *list[0].AfterAssetID != after.ID || *list[0].AssetOrgID != org {
		t.Fatalf("showcase record wrong: %v %+v", err, list)
	}
	if list[0].Title != "美妆个护 · "+task.CreatedAt.Format("2006-01-02") {
		t.Fatalf("default title wrong: %s", list[0].Title)
	}
	// 管理员删掉案例后，任务不能永远卡在「已设为案例」，要允许重新发布。
	if err := showcase.Service.Showcase.Delete(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	republished, err := Service.Task.PublishShowcase(ctx, req.PublishShowcaseRequest{ID: task.ID, Title: "重发"}, 1, 10, SuperAdminAuthorityID)
	if err != nil || republished.ShowcaseID == nil || *republished.ShowcaseID == list[0].ID {
		t.Fatalf("deleted showcase blocked republish: %v %+v", err, republished)
	}
	task.Check = datatypes.JSON(`not json`)
	task.ShowcaseID = nil
	if err := global.GVA_DB.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Task.PublishShowcase(ctx, req.PublishShowcaseRequest{ID: task.ID}, 1, 10, SuperAdminAuthorityID); err == nil {
		t.Fatal("unparsable check published")
	}
}
