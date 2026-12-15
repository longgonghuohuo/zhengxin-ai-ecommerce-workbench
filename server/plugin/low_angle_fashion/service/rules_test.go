package service

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model"
	"strings"
	"testing"
)

func TestInputBoundaries(t *testing.T) {
	for _, in := range []model.Input{{}, {AssetIDs: []uint{0}}, {AssetIDs: []uint{1, 1}}, {AssetIDs: []uint{1, 2, 3, 4, 5}}, {AssetIDs: []uint{1}, ModelStyle: "child"}, {AssetIDs: []uint{1}, Pose: "invalid"}, {AssetIDs: []uint{1}, Outfit: "invalid"}, {AssetIDs: []uint{1}, AspectRatio: "16:9"}, {AssetIDs: []uint{1}, Requirements: strings.Repeat("字", 2001)}} {
		if _, err := normalizeInput(in); err == nil {
			t.Fatalf("accepted invalid input: %+v", in)
		}
	}
	in, err := normalizeInput(model.Input{AssetIDs: []uint{1}})
	if err != nil || in.ModelStyle != "female" || in.AspectRatio != "2:3" {
		t.Fatalf("defaults: %+v %v", in, err)
	}
	p, err := buildPrompt(in, model.Analysis{Product: "琥珀玻璃滴管瓶", MustKeep: []string{"象牙色瓶盖"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"低机位", "全身", "不改变产品形状", "象牙色瓶盖", "不移植示例品牌"} {
		if !strings.Contains(p, v) {
			t.Fatal("missing constraint", v)
		}
	}
}
func TestChecksRejectMissingDuplicateAndUncertainItems(t *testing.T) {
	if _, err := parseCheck(`{"items":[]}`); err == nil {
		t.Fatal("missing checks accepted")
	}
	raw := `{"items":[{"key":"fidelity","status":"passed","detail":"一致"},{"key":"composition","status":"failed","detail":"没有全身"},{"key":"anatomy","status":"needs_review","detail":"手遮挡"},{"key":"text","status":"passed","detail":"无文字"}]}`
	c, err := parseCheck(raw)
	if err != nil || c.Status != "failed" {
		t.Fatalf("bad aggregate %+v %v", c, err)
	}
	if _, err := parseCheck(strings.Replace(raw, "composition", "fidelity", 1)); err == nil {
		t.Fatal("duplicate checks accepted")
	}
}
