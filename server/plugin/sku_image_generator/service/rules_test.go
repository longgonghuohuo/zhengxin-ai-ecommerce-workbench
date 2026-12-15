package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/model"
)

func TestDefaultCompositionPreservesEveryImage(t *testing.T) {
	got, err := normalizeComponents([]Component{{AssetID: 11}, {AssetID: 22}, {AssetID: 33}})
	if err != nil {
		t.Fatalf("three product images must form three components: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d components, want 3", len(got))
	}
	for i, item := range got {
		if item.Role != "product" || item.Quantity != 1 {
			t.Errorf("component %d: got %+v, want one product", i, item)
		}
	}
}

func TestCompositionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name     string
		in       []Component
		bad      bool
		quantity int
	}{
		{"single", []Component{{AssetID: 1}}, false, 1},
		{"same product two angles", []Component{{AssetID: 1}, {AssetID: 2, Role: "reference", ReferenceTo: 1}}, false, 0},
		{"set preserves set count", []Component{{AssetID: 1, Role: "set", Quantity: 2}}, false, 2},
		{"missing image", nil, true, 0},
		{"reference self", []Component{{AssetID: 1, Role: "reference", ReferenceTo: 1}}, true, 0},
		{"reference chain", []Component{{AssetID: 1}, {AssetID: 2, Role: "reference", ReferenceTo: 3}, {AssetID: 3, Role: "reference", ReferenceTo: 1}}, true, 0},
		{"negative count", []Component{{AssetID: 1, Quantity: -1}}, true, 0},
		{"unknown role", []Component{{AssetID: 1, Role: "mystery"}}, true, 0},
		{"missing target", []Component{{AssetID: 1}, {AssetID: 2, Role: "reference", ReferenceTo: 9}}, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeComponents(tc.in)
			if (err != nil) != tc.bad {
				t.Fatalf("got %v, want error=%v", err, tc.bad)
			}
			if !tc.bad && got[len(got)-1].Quantity != tc.quantity {
				t.Fatalf("quantity=%d want %d", got[len(got)-1].Quantity, tc.quantity)
			}
		})
	}
}

func TestPlanCoverageAndNoText(t *testing.T) {
	no := false
	in, err := normalizeInput(model.Input{Components: []Component{{AssetID: 1}, {AssetID: 2}}, IncludeText: &no})
	if err != nil {
		t.Fatal(err)
	}
	raw := `{"composition":"并列","background":"白色","title":"错误标题","subtitle":"500ml","observations":[{"position":1,"description":"瓶","unknown":["容量"]},{"position":2,"description":"盒","unknown":[]}]}`
	plan, err := parsePlan(raw, in)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Title != "" || plan.Subtitle != "" {
		t.Fatal("no-text mode retained generated text")
	}
	prompt, err := buildPrompt(in, plan)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"恰好一张", "不漏件", "无法确定", "保留产品包装原有文字", "referenceTo"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lost %s", want)
		}
	}
	plan.Observations = plan.Observations[:1]
	missing, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parsePlan(string(missing), in); err == nil {
		t.Fatal("accepted missing product observation")
	}
}
func TestExplicitTextOverridesAutomaticGuess(t *testing.T) {
	in, err := normalizeInput(model.Input{Components: []Component{{AssetID: 1}}, Name: "用户名称", Specification: "300ml"})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := parsePlan(`{"composition":"居中","background":"纯色","title":"猜测名称","subtitle":"500ml","observations":[{"position":1,"description":"瓶子"}]}`, in)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Title != "用户名称" || plan.Subtitle != "300ml" {
		t.Fatalf("explicit input overwritten: %+v", plan)
	}
}
func TestCheckIsConservative(t *testing.T) {
	for _, status := range []string{"passed", "needs_review", "failed"} {
		raw := `{"status":"passed","summary":"test","items":[{"key":"composition","status":"` + status + `","detail":"count evidence"},{"key":"appearance","status":"passed","detail":"visible"},{"key":"text","status":"passed","detail":"visible"},{"key":"specification","status":"passed","detail":"visible"}]}`
		got, err := parseCheck(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != status {
			t.Fatalf("got %s want %s", got.Status, status)
		}
	}
	if _, err := parseCheck(`{"status":"passed","items":[]}`); err == nil {
		t.Fatal("empty check must not pass")
	}
}
