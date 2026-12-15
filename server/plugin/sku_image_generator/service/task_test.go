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
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model"
	req "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model/request"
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
	if err := db.AutoMigrate(&model.Task{}, &model.AssetGrant{}); err != nil {
		t.Fatal(err)
	}
	// Production uses PostgreSQL bigserial. SQLite does not auto-increment bigint keys.
	var nextID atomic.Uint64
	if err := db.Callback().Create().Before("gorm:create").Register("sku-test:assign-id", func(tx *gorm.DB) {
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
	in, err := normalizeInput(model.Input{Components: []Component{{AssetID: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	task := model.Task{OwnerID: &owner, OrgID: &org, RequestKey: key, Status: "succeeded", Input: datatypes.JSON(raw), Plan: datatypes.JSON(`{}`), Check: datatypes.JSON(`{}`)}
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
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 || list[0].ID != a.ID {
		t.Fatalf("scope leak: %v %d", list, total)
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
	in.Name = "changed"
	if _, err := Service.Task.CreateTask(context.Background(), req.CreateTaskRequest{Input: in, RequestKey: task.RequestKey}, 1, 10); err == nil {
		t.Fatal("key accepted different payload")
	}
	if err := transition(context.Background(), task.ID, "queued", "planning", map[string]any{}); err == nil {
		t.Fatal("terminal task claimed again")
	}
	var count int64
	if err := db.Model(&model.Task{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("got %d tasks", count)
	}
}
