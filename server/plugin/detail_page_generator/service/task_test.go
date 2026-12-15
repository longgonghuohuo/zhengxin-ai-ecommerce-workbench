package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model/request"
)

func referenceReq(products, references []uint) modelRequest.CreateTaskRequest {
	return modelRequest.CreateTaskRequest{ProductAssetIDs: products, ReferenceAssetIDs: references}
}

func moduleReq(products []uint, codes []string) modelRequest.CreateTaskRequest {
	return modelRequest.CreateTaskRequest{
		ProductAssetIDs: products, ModuleCodes: codes, Platform: "amazon", Language: "zh",
	}
}

func TestValidateTaskInputReferenceMode(t *testing.T) {
	tests := []struct {
		name       string
		products   []uint
		references []uint
		wantErr    bool
	}{
		{name: "valid", products: []uint{1, 2}, references: []uint{10, 11}, wantErr: false},
		{name: "missing products", products: nil, references: []uint{10}, wantErr: true},
		{name: "missing references", products: []uint{1}, references: nil, wantErr: true},
		{name: "too many products", products: []uint{1, 2, 3, 4, 5, 6, 7}, references: []uint{10}, wantErr: true},
		{name: "too many references", products: []uint{1}, references: []uint{10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22}, wantErr: true},
		{name: "duplicate product", products: []uint{1, 1}, references: []uint{10}, wantErr: true},
		{name: "asset used in both roles", products: []uint{1}, references: []uint{1}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateTaskInput(model.ModeReference, referenceReq(test.products, test.references))
			if test.wantErr && err == nil {
				t.Fatalf("validateTaskInput(reference, %v, %v) expected an error", test.products, test.references)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("validateTaskInput(reference, %v, %v) returned %v", test.products, test.references, err)
			}
		})
	}
}

func TestValidateTaskInputModuleMode(t *testing.T) {
	tooMany := []string{"hero", "selling_point", "usage_scene", "multi_angle", "ambience", "detail_closeup", "brand_story", "size_spec", "comparison"}
	tests := []struct {
		name    string
		req     modelRequest.CreateTaskRequest
		wantErr bool
	}{
		{name: "valid", req: moduleReq([]uint{1, 2}, []string{"hero", "selling_point"}), wantErr: false},
		{name: "no modules", req: moduleReq([]uint{1}, nil), wantErr: true},
		{name: "over module cap", req: moduleReq([]uint{1}, tooMany), wantErr: true},
		{name: "unknown module", req: moduleReq([]uint{1}, []string{"hero", "not_a_module"}), wantErr: true},
		{name: "duplicate module", req: moduleReq([]uint{1}, []string{"hero", "hero"}), wantErr: true},
		{name: "missing products", req: moduleReq(nil, []string{"hero"}), wantErr: true},
		{
			name: "reference images rejected",
			req: modelRequest.CreateTaskRequest{
				ProductAssetIDs: []uint{1}, ReferenceAssetIDs: []uint{9},
				ModuleCodes: []string{"hero"}, Platform: "amazon", Language: "zh",
			},
			wantErr: true,
		},
		{
			name:    "unknown platform",
			req:     modelRequest.CreateTaskRequest{ProductAssetIDs: []uint{1}, ModuleCodes: []string{"hero"}, Platform: "shopee", Language: "zh"},
			wantErr: true,
		},
		{
			name:    "unknown language",
			req:     modelRequest.CreateTaskRequest{ProductAssetIDs: []uint{1}, ModuleCodes: []string{"hero"}, Platform: "amazon", Language: "fr"},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateTaskInput(model.ModeModule, test.req)
			if test.wantErr && err == nil {
				t.Fatalf("validateTaskInput(module, %+v) expected an error", test.req)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("validateTaskInput(module, %+v) returned %v", test.req, err)
			}
		})
	}
}

func TestValidateTaskInputUnknownMode(t *testing.T) {
	if err := validateTaskInput("magic", referenceReq([]uint{1}, []uint{2})); err == nil {
		t.Fatal("validateTaskInput() with an unknown mode expected an error")
	}
}

func TestNormalizeModeDefaultsToReference(t *testing.T) {
	for _, input := range []string{"", "   "} {
		if got := normalizeMode(input); got != model.ModeReference {
			t.Fatalf("normalizeMode(%q) = %q, want %q", input, got, model.ModeReference)
		}
	}
	if got := normalizeMode(model.ModeModule); got != model.ModeModule {
		t.Fatalf("normalizeMode(module) = %q, want %q", got, model.ModeModule)
	}
}

func TestBuildResultPlaceholders(t *testing.T) {
	t.Run("module mode keeps picked order and leaves no reference", func(t *testing.T) {
		codes := []string{"usage_scene", "hero", "spec_table"}
		results, err := buildResultPlaceholders(7, model.ModeModule, moduleReq([]uint{1}, codes))
		if err != nil {
			t.Fatalf("buildResultPlaceholders() returned %v", err)
		}
		if len(results) != len(codes) {
			t.Fatalf("buildResultPlaceholders() produced %d results, want %d", len(results), len(codes))
		}
		for index, result := range results {
			if result.ModuleCode != codes[index] {
				t.Fatalf("result[%d].ModuleCode = %q, want %q", index, result.ModuleCode, codes[index])
			}
			if result.ReferenceAssetID != 0 {
				t.Fatalf("result[%d].ReferenceAssetID = %d, want 0 in module mode", index, result.ReferenceAssetID)
			}
			if result.TaskID != 7 || result.Status != model.StatusQueued || result.Prompt == "" {
				t.Fatalf("result[%d] = %+v, want queued placeholder for task 7 with a prompt", index, result)
			}
		}
	})

	t.Run("reference mode keeps one result per reference", func(t *testing.T) {
		results, err := buildResultPlaceholders(3, model.ModeReference, referenceReq([]uint{1}, []uint{10, 11}))
		if err != nil {
			t.Fatalf("buildResultPlaceholders() returned %v", err)
		}
		if len(results) != 2 {
			t.Fatalf("buildResultPlaceholders() produced %d results, want 2", len(results))
		}
		for index, result := range results {
			if result.ModuleCode != "" {
				t.Fatalf("result[%d].ModuleCode = %q, want empty in reference mode", index, result.ModuleCode)
			}
		}
		if results[0].ReferenceAssetID != 10 || results[1].ReferenceAssetID != 11 {
			t.Fatalf("reference asset ids = %d,%d, want 10,11", results[0].ReferenceAssetID, results[1].ReferenceAssetID)
		}
	})
}

func TestExpectedResultCount(t *testing.T) {
	module := &model.Task{Mode: model.ModeModule, ModuleCount: 5, ReferenceCount: 0}
	if got := expectedResultCount(module); got != 5 {
		t.Fatalf("expectedResultCount(module) = %d, want 5", got)
	}
	reference := &model.Task{Mode: model.ModeReference, ReferenceCount: 3, ModuleCount: 0}
	if got := expectedResultCount(reference); got != 3 {
		t.Fatalf("expectedResultCount(reference) = %d, want 3", got)
	}
	// A task written before the mode column existed reads back with an empty
	// mode and must still be judged against its reference count.
	legacy := &model.Task{ReferenceCount: 4}
	if got := expectedResultCount(legacy); got != 4 {
		t.Fatalf("expectedResultCount(legacy) = %d, want 4", got)
	}
	if got := expectedResultCount(nil); got != 0 {
		t.Fatalf("expectedResultCount(nil) = %d, want 0", got)
	}
}

func TestBuildGenerationPrompt(t *testing.T) {
	prompt := buildGenerationPrompt(2, "突出防水卖点")
	for _, expected := range []string{"前 2 张图片是产品图", "最后 1 张图片是参考详情页", "突出防水卖点"} {
		if !containsText(prompt, expected) {
			t.Fatalf("buildGenerationPrompt() = %q, expected to contain %q", prompt, expected)
		}
	}
}

func TestBuildModulePrompt(t *testing.T) {
	module, ok := model.FindModule("spec_table")
	if !ok {
		t.Fatal("FindModule(spec_table) not found")
	}
	platform, ok := model.FindPlatform("amazon")
	if !ok {
		t.Fatal("FindPlatform(amazon) not found")
	}
	language, ok := model.FindLanguage("en")
	if !ok {
		t.Fatal("FindLanguage(en) not found")
	}
	prompt := buildModulePrompt(3, module, platform, language, "主打大容量")
	for _, expected := range []string{
		"输入的 3 张图片", module.Name, module.PromptFragment,
		platform.StyleHint, platform.AspectRatio, language.Hint, "主打大容量",
	} {
		if !containsText(prompt, expected) {
			t.Fatalf("buildModulePrompt() = %q, expected to contain %q", prompt, expected)
		}
	}
	// Module mode never sends a reference image, so the reference-mode wording
	// must not leak into the prompt.
	if containsText(prompt, "参考详情页") {
		t.Fatalf("buildModulePrompt() = %q, must not mention 参考详情页", prompt)
	}
}

func TestBuildModulePromptWithoutSellingPoints(t *testing.T) {
	module, _ := model.FindModule("hero")
	platform, _ := model.FindPlatform("taobao")
	language, _ := model.FindLanguage("zh")
	prompt := buildModulePrompt(1, module, platform, language, "   ")
	if containsText(prompt, "商品卖点与要求") {
		t.Fatalf("buildModulePrompt() = %q, must omit the selling-point block when it is blank", prompt)
	}
}

func TestModuleLibraryIntegrity(t *testing.T) {
	modules := model.Modules()
	if len(modules) != 16 {
		t.Fatalf("model.Modules() returned %d modules, want 16", len(modules))
	}
	seen := make(map[string]struct{}, len(modules))
	for _, module := range modules {
		if module.Code == "" || module.Name == "" || module.Subtitle == "" || module.PromptFragment == "" {
			t.Fatalf("module %+v has an empty field", module)
		}
		if _, exists := seen[module.Code]; exists {
			t.Fatalf("module code %q is duplicated", module.Code)
		}
		seen[module.Code] = struct{}{}
	}
	if _, ok := model.FindModule("nope"); ok {
		t.Fatal("FindModule(nope) should not resolve")
	}
}

func TestSlotLabel(t *testing.T) {
	if got := slotLabel(model.Result{ModuleCode: "hero"}); got != "hero" {
		t.Fatalf("slotLabel(module) = %q, want hero", got)
	}
	if got := slotLabel(model.Result{ReferenceAssetID: 12}); got != "参考图#12" {
		t.Fatalf("slotLabel(reference) = %q, want 参考图#12", got)
	}
}

func TestTruncateSlots(t *testing.T) {
	short := []string{"a", "b"}
	if got := truncateSlots(short); len(got) != 2 {
		t.Fatalf("truncateSlots(%v) = %v, want unchanged", short, got)
	}
	long := []string{"a", "b", "c", "d", "e", "f", "g"}
	got := truncateSlots(long)
	if len(got) != 6 || got[5] != "等 7 项" {
		t.Fatalf("truncateSlots(%v) = %v, want 5 items plus a summary", long, got)
	}
}

func containsText(value, expected string) bool {
	for index := 0; index+len(expected) <= len(value); index++ {
		if value[index:index+len(expected)] == expected {
			return true
		}
	}
	return false
}
