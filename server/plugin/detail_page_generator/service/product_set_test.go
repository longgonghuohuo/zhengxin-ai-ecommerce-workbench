package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model/request"
)

func TestValidateProductSetRequest(t *testing.T) {
	var request modelRequest.CreateTaskRequest
	if err := json.Unmarshal([]byte(`{"mode":"product_set","productAssetIds":[1],"platform":"taobao","language":"zh","productSetItems":[{"code":"white_background","count":2},{"code":"usage_scene","count":1}]}`), &request); err != nil {
		t.Fatal(err)
	}
	if err := validateTaskInput("product_set", request); err != nil {
		t.Fatalf("valid 3-image apparel product set rejected: %v", err)
	}
}

func TestProductSetInputBoundsAndIsolation(t *testing.T) {
	valid := func() modelRequest.CreateTaskRequest {
		return modelRequest.CreateTaskRequest{Mode: "product_set", ProductAssetIDs: []uint{1}, Platform: "taobao", Language: "zh", ProductSetItems: []modelRequest.ProductSetItem{{Code: "white_background", Count: 1}}}
	}
	cases := []struct {
		name   string
		mutate func(*modelRequest.CreateTaskRequest)
	}{
		{"empty", func(r *modelRequest.CreateTaskRequest) { r.ProductSetItems = nil }},
		{"zero count", func(r *modelRequest.CreateTaskRequest) { r.ProductSetItems[0].Count = 0 }},
		{"negative count", func(r *modelRequest.CreateTaskRequest) { r.ProductSetItems[0].Count = -1 }},
		{"per role cap", func(r *modelRequest.CreateTaskRequest) { r.ProductSetItems[0].Count = 4 }},
		{"unknown role", func(r *modelRequest.CreateTaskRequest) { r.ProductSetItems[0].Code = "unlimited" }},
		{"duplicate role", func(r *modelRequest.CreateTaskRequest) {
			r.ProductSetItems = append(r.ProductSetItems, r.ProductSetItems[0])
		}},
		{"total cap", func(r *modelRequest.CreateTaskRequest) {
			r.ProductSetItems = []modelRequest.ProductSetItem{{Code: "white_background", Count: 3}, {Code: "usage_scene", Count: 3}, {Code: "detail_closeup", Count: 3}}
		}},
		{"reference input", func(r *modelRequest.CreateTaskRequest) { r.ReferenceAssetIDs = []uint{2} }},
		{"module input", func(r *modelRequest.CreateTaskRequest) { r.ModuleCodes = []string{"hero"} }},
		{"unknown platform", func(r *modelRequest.CreateTaskRequest) { r.Platform = "unknown" }},
		{"unknown language", func(r *modelRequest.CreateTaskRequest) { r.Language = "unknown" }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			r := valid()
			test.mutate(&r)
			if err := validateTaskInput(model.ModeProductSet, r); err == nil {
				t.Fatal("invalid product set accepted")
			}
		})
	}
	r := valid()
	r.ReferenceAssetIDs = []uint{2}
	if err := validateTaskInput(normalizeMode(""), r); err == nil {
		t.Fatal("omitted mode accepted product-set configuration as legacy reference")
	}
	if err := validateTaskInput(model.ModeModule, r); err == nil {
		t.Fatal("module accepted product-set configuration")
	}
}

func TestProductSetSlotsKeepIndependentIdentityAndPrompts(t *testing.T) {
	r := modelRequest.CreateTaskRequest{ProductAssetIDs: []uint{1}, Platform: "taobao", Language: "zh", Prompt: "自然光", SellingPoints: "用户提供的真实参数", ProductSetItems: []modelRequest.ProductSetItem{{Code: "white_background", Count: 2}, {Code: "selling_point", Count: 1}}}
	results, err := buildResultPlaceholders(7, model.ModeProductSet, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("got %d slots, want 3", len(results))
	}
	if results[0].SlotIndex != 1 || results[1].SlotIndex != 2 || results[2].SlotIndex != 1 {
		t.Fatalf("unexpected per-role slot indexes: %+v", results)
	}
	if results[0].Prompt == results[1].Prompt {
		t.Fatal("two same-role outputs have identical prompts")
	}
	for _, result := range results {
		if result.TaskID != 7 || result.ReferenceAssetID != 0 || result.Status != model.StatusQueued {
			t.Fatalf("bad slot: %+v", result)
		}
		for _, text := range []string{"服饰约束", "不得自行补全", "自然光", "用户提供的真实参数"} {
			if !strings.Contains(result.Prompt, text) {
				t.Errorf("slot prompt missing %q", text)
			}
		}
	}
	if got := expectedResultCount(&model.Task{Mode: model.ModeProductSet, ModuleCount: 3}); got != 3 {
		t.Fatalf("expectedResultCount(product_set)=%d", got)
	}
}
