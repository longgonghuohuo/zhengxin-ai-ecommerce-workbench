package service

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	media "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
	"gorm.io/datatypes"
)

// Real worker + database + local asset storage; only the paid provider is replaced.
// A stale analysis must never be used to create a new plan, and a failed refresh
// must leave the previous analysis and plans available.
func TestLegacyPlanCannotEnterPaidGeneration(t *testing.T) {
	db := setupTaskTestDB(t)
	org := uint(10)
	task := model.Task{OrgID: &org, SourceOrgID: &org, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "buv-xiaolvni", Status: model.TaskStatusPlansReady, PromptVersion: "old-fixed-template", QueueVersion: 1, Analysis: datatypes.JSON(`{}`), CopyOptions: datatypes.JSON(`{}`)}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.Plan{OrgID: &org, TaskID: task.ID, Position: 1, Status: model.PlanStatusDraft, QueueVersion: 1, Validation: datatypes.JSON(`[]`)}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	_, err := queuePlansForGeneration(context.Background(), []uint{plan.ID}, Actor{UserID: 1, CompanyID: org, SourceOrgID: org})
	if err == nil || !strings.Contains(err.Error(), "重新扩展") {
		t.Fatalf("legacy generation was not stopped before paid admission: %v", err)
	}
	if err := db.First(&plan, plan.ID).Error; err != nil {
		t.Fatal(err)
	}
	if plan.Status != model.PlanStatusDraft || plan.QueueVersion != 1 {
		t.Fatal("legacy plan entered generation queue")
	}
	if err := Service.Worker.generatePlan(context.Background(), &task, &plan); err == nil || !strings.Contains(err.Error(), "重新扩展") {
		t.Fatalf("worker accepted legacy plan: %v", err)
	}
}

func TestBuildExpandSystemRequestsBriefInsteadOfImagePrompt(t *testing.T) {
	pack, err := getRulePack("generic")
	if err != nil {
		t.Fatal(err)
	}
	prompt, err := buildExpandSystem(*pack, "swap_wording", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{`"text_blocks"`, `"scene_desc"`, `"subject_desc"`, `"composition"`, `"atmosphere"`, "文案不得含以下词"} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("brief prompt missing %q", required)
		}
	}
	for _, forbidden := range []string{`"image_prompt"`, `"text_overlay"`, "【文字避让与完整排版】", "【已核算版式】", "每个 image_prompt 必须依次包含"} {
		if forbidden != "" && strings.Contains(prompt, forbidden) {
			t.Fatalf("brief prompt retained removed instruction %q", forbidden)
		}
	}
}

func TestValidatePlanBriefWarnsOnLongCopyAndBlocksNewFooter(t *testing.T) {
	pack, err := getRulePack("generic")
	if err != nil {
		t.Fatal(err)
	}
	plan := PlanPayload{
		SceneDesc: "棚拍场景。", SubjectDesc: "单支商品居中。", Composition: "视线落在商品。", Atmosphere: "柔和侧光。",
		TextBlocks: []PlanTextBlock{{Role: "title", Content: "这是一段明显超过规则包单块长度的标题", Zone: "顶部"}, {Role: "footer", Content: "新增底栏", Zone: "底部"}},
	}
	prompt := compileImagePrompt(*pack, plan, nil)
	violations := validatePlanBrief(*pack, plan, prompt, false)
	if !hasViolation(violations, "warn", "单块文字偏长") {
		t.Fatalf("long block should warn: %#v", violations)
	}
	if !hasViolation(violations, "warn", "底栏越界") {
		t.Fatalf("new footer should warn without blocking: %#v", violations)
	}
	if hasBlockingViolation(violations) {
		t.Fatalf("footer warning must not block generation: %#v", violations)
	}
}

func TestPlanningRefreshesLegacyAnalysisAndSeesReferenceImage(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		stale, fail, foreign bool
		calls                int
	}{
		{"legacy", true, false, false, 2}, {"current", false, false, false, 1},
		{"refresh failure", true, true, false, 1}, {"foreign reference", true, false, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTaskTestDB(t)
			if err := db.AutoMigrate(&mm.Model{}, &mm.ModelProvider{}, &media.MediaAsset{}); err != nil {
				t.Fatal(err)
			}
			previousConfig, previousLog := global.GVA_CONFIG, global.GVA_LOG
			t.Cleanup(func() { global.GVA_CONFIG = previousConfig; global.GVA_LOG = previousLog })
			global.GVA_LOG = zap.NewNop()
			global.GVA_CONFIG.Local.StorePath = t.TempDir()
			if err := os.WriteFile(filepath.Join(global.GVA_CONFIG.Local.StorePath, "reference.png"), tinyPNG(), 0600); err != nil {
				t.Fatal(err)
			}
			fresh := strings.TrimSuffix(validAnalysisJSON(), "}") + `,"template":{"confidence":0.99,"has_portrait":false,"has_identity":false,"portrait":null,"identity":null}}`
			fresh = strings.Replace(fresh, "杯子居中", "双支产品错落、苔藓木材、左上两行标题", 1)
			old := strings.Replace(fresh, "双支产品错落、苔藓木材、左上两行标题", "旧规则：只放一支产品，背景只能绿色渐变", 1)
			requests := make([]string, 0)
			listener, listenErr := net.Listen("tcp", "127.0.0.1:0")
			if listenErr != nil {
				t.Skipf("当前沙箱禁止本地端口监听: %v", listenErr)
			}
			endpoint := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
					w.WriteHeader(500)
					return
				}
				requests = append(requests, string(body))
				content := fresh
				if tc.fail {
					content = "not JSON"
				} else if !tc.stale || len(requests) > 1 {
					plans := make([]PlanPayload, 0, 3)
					for i := 1; i <= 3; i++ {
						plans = append(plans, PlanPayload{Index: i, Title: "控油净毛孔", NewFormula: "S1×P0×N1", SceneDesc: "苔藓与木材。", SubjectDesc: "双支产品错落。", Composition: "1:1方图，视线落在产品。", Atmosphere: "柔和侧光。", TextBlocks: []PlanTextBlock{{Role: "title", Content: "控油净毛孔", Zone: "顶部"}}})
					}
					raw, e := json.Marshal(plans)
					if e != nil {
						t.Error(e)
						w.WriteHeader(500)
						return
					}
					content = string(raw)
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"index": 0, "message": map[string]any{"role": "assistant", "content": content}, "finish_reason": "stop"}}}); err != nil {
					t.Error(err)
				}
			}))
			endpoint.Listener = listener
			endpoint.Start()
			defer endpoint.Close()
			yes := true
			org, other, mid := uint(10), uint(20), uint(2)
			provider := mm.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "fixture", Type: "muskloveai", BaseUrl: endpoint.URL + "/v1", ApiKey: "fixture", Status: &yes}
			if err := db.Create(&provider).Error; err != nil {
				t.Fatal(err)
			}
			vision := mm.Model{GVA_MODEL: global.GVA_MODEL{ID: mid}, Name: "gpt-5.5", ProviderId: 1, ModelType: "llm", Status: &yes, Vision: &yes}
			if err := db.Create(&vision).Error; err != nil {
				t.Fatal(err)
			}
			assetOrg := &org
			if tc.foreign {
				assetOrg = &other
			}
			asset := media.MediaAsset{GVA_MODEL: global.GVA_MODEL{ID: 2}, OrgID: assetOrg, SourceOrgID: assetOrg, OwnerID: 1, Name: "reference", ContentHash: "reference", MIMEType: "image/png", StoragePath: "reference.png", AnalysisImage: "reference.png", StorageProvider: "local", ProcessingStatus: "ready"}
			if err := db.Create(&asset).Error; err != nil {
				t.Fatal(err)
			}
			version := model.PromptVersion
			analysis := fresh
			if tc.stale {
				version = "buv-zhutu-fission@b191946-v1.2.7"
				analysis = old
			}
			task := model.Task{OrgID: &org, SourceOrgID: &org, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "buv-xiaolvni", Status: model.TaskStatusPlanning, Direction: "buv_product_hero", PlanCount: 3, VisionModelID: &mid, VisionModelName: vision.Name, Analysis: datatypes.JSON(analysis), CopyOptions: datatypes.JSON(`{}`), PromptVersion: version, QueueVersion: 1}
			if err := db.Create(&task).Error; err != nil {
				t.Fatal(err)
			}
			previous := model.Plan{OrgID: &org, TaskID: task.ID, Position: 1, Title: "previous", NewFormula: "old", ImagePrompt: "saved original", Status: model.PlanStatusSucceeded, Validation: datatypes.JSON(`[]`)}
			if err := db.Create(&previous).Error; err != nil {
				t.Fatal(err)
			}
			err := Service.Worker.createPlans(context.Background(), &task)
			if (err != nil) != (tc.fail || tc.foreign) {
				t.Fatalf("unexpected result: %v", err)
			}
			if len(requests) != tc.calls {
				t.Fatalf("provider calls=%d want=%d", len(requests), tc.calls)
			}
			for _, req := range requests {
				if !strings.Contains(req, `"image_url"`) || !strings.Contains(req, "data:image/png;base64,") {
					t.Error("reference image missing from provider request")
				}
				if strings.Contains(req, "旧规则：") {
					t.Error("stale analysis leaked into provider request")
				}
			}
			var stored model.Task
			if err := db.First(&stored, task.ID).Error; err != nil {
				t.Fatal(err)
			}
			var plans []model.Plan
			if err := db.Where("task_id = ?", task.ID).Find(&plans).Error; err != nil {
				t.Fatal(err)
			}
			if tc.fail || tc.foreign {
				if string(stored.Analysis) != analysis || stored.PromptVersion != version || len(plans) != 1 || plans[0].ImagePrompt != "saved original" {
					t.Fatal("failed refresh replaced historical records")
				}
			} else {
				if stored.PromptVersion != model.PromptVersion || !strings.Contains(string(stored.Analysis), "双支产品错落") || len(plans) != 3 {
					t.Fatal("new reference analysis/version/plans not persisted together")
				}
			}
		})
	}
}
