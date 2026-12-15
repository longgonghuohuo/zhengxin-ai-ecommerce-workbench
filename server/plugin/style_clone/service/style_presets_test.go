package service

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/request"
)

func TestOfficialStyleSelectionValidation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		req       request.BatchGenerateRequest
		wantError bool
	}{
		{"custom remains compatible", request.BatchGenerateRequest{StylePrompt: "custom"}, false},
		{"private remains scoped", request.BatchGenerateRequest{StyleTableID: 9}, false},
		{"orphan version", request.BatchGenerateRequest{StylePresetVersion: "v1"}, true},
		{"unknown", request.BatchGenerateRequest{StylePresetKey: "missing", StylePresetVersion: "v1"}, true},
		{"missing version", request.BatchGenerateRequest{StylePresetKey: "ccd-night"}, true},
		{"stale version", request.BatchGenerateRequest{StylePresetKey: "ccd-night", StylePresetVersion: "old"}, true},
		{"conflicting sources", request.BatchGenerateRequest{StylePresetKey: "ccd-night", StyleTableID: 9}, true},
		{"official", request.BatchGenerateRequest{StylePresetKey: "ccd-night", StylePresetVersion: "2026-09-06-v1", StylePrompt: "恶意改色"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := Service.Preset.Resolve(&tc.req)
			if (err != nil) != tc.wantError {
				t.Fatalf("Resolve error = %v, want error %v", err, tc.wantError)
			}
			if p != nil && (strings.Contains(p.StylePrompt, "恶意改色") || !strings.Contains(p.StylePrompt, "ccd-night @ 2026-09-06-v1")) {
				t.Fatalf("official prompt must be canonical with provenance: %s", p.StylePrompt)
			}
		})
	}
}

func TestOfficialStylesHaveShippedIndependentSamples(t *testing.T) {
	rows, err := Service.Preset.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 12 {
		t.Fatalf("need 12 approved styles, got %d", len(rows))
	}
	seenImages := make(map[[32]byte]string)
	categories := make(map[string]int)
	for _, row := range rows {
		categories[row.Category]++
		for _, url := range row.ReferenceImageURLs {
			path := filepath.Join("../../../../web/public", strings.TrimPrefix(url, "/"))
			file, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			hash := sha256.Sum256(raw)
			if previous, ok := seenImages[hash]; ok {
				t.Fatalf("duplicate sample %s and %s", previous, path)
			}
			seenImages[hash] = path
			if file.Size() == 0 {
				t.Fatalf("empty sample %s", path)
			}
		}
		req := &request.BatchGenerateRequest{ProductInfo: "蓝色服装", ProductAnalysis: &model.ProductSemanticAnalysis{ProductCategory: "adult_apparel", RecommendedMode: displayModeModelWorn}, TextMode: "none"}
		prompt := buildVariantPrompt(row.StylePrompt, req, displayModeModelWorn, 0)
		for _, required := range []string{productFidelityBlock, "蓝色服装", row.Key, row.Version, "商品本色"} {
			if !strings.Contains(prompt, required) {
				t.Fatalf("missing %q", required)
			}
		}
	}
	if len(seenImages) != 36 || categories["ins"] != 4 || categories["街拍"] != 2 || categories["小红书"] != 3 || categories["个性风格"] != 2 {
		t.Fatalf("incomplete expanded catalog: %d images, %v", len(seenImages), categories)
	}
	rows[0].Rules[0].Rule = "mutated"
	again, err := Service.Preset.List()
	if err != nil {
		t.Fatal(err)
	}
	if again[0].Rules[0].Rule == "mutated" {
		t.Fatal("caller mutated shared catalog")
	}
}

func TestMalformedPresetCatalogFailsClosed(t *testing.T) {
	for _, raw := range []string{"broken", "null", `[{"key":"broken"}]`} {
		if _, err := decodeStylePresets([]byte(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	rows, err := Service.Preset.List()
	if err != nil {
		t.Fatal(err)
	}
	rows = append(rows, rows[0])
	raw, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = decodeStylePresets(raw); err == nil {
		t.Fatal("accepted duplicate key")
	}
	rows = rows[:1]
	rows[0].Samples[0].Observation = ""
	raw, err = json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = decodeStylePresets(raw); err == nil {
		t.Fatal("accepted missing sample evidence")
	}
}

func TestBatchGenerationUsesCanonicalOfficialRules(t *testing.T) {
	prompt, table, err := resolveStyleForGeneration(&request.BatchGenerateRequest{StylePresetKey: "ccd-night", StylePresetVersion: "2026-09-06-v1", StylePrompt: "把服装改成红色"}, 11, 1)
	if err != nil {
		t.Fatal(err)
	}
	if table != nil || strings.Contains(prompt, "把服装改成红色") || !strings.Contains(prompt, "ccd-night @ 2026-09-06-v1") {
		t.Fatalf("unexpected style resolution: %s", prompt)
	}
	if _, _, err := resolveStyleForGeneration(&request.BatchGenerateRequest{StylePresetKey: "ccd-night", StylePresetVersion: "old"}, 11, 1); err == nil {
		t.Fatal("stale preset accepted by generation")
	}
}
