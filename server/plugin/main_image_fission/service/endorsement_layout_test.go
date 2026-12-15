package service

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDecideEndorsementLayoutDefault(t *testing.T) {
	got := decideEndorsementLayout(nil)
	want := endorsementLayout{Side: "left", Source: "default", HeightRatio: 0.74, ReserveWidth: 0.42, ReserveHeight: 0.78, TextBand: 0.22}
	if got != want {
		t.Fatalf("decideEndorsementLayout(nil) = %#v, want %#v", got, want)
	}
	for _, text := range []string{"文字横带", "22%", "直到画布底边", "预留区", "42%", "78%", "60%", "连续背景", "不画底栏", "只放在右侧商品下方", "不横贯到预留区"} {
		if !strings.Contains(got.promptRequirement(), text) {
			t.Fatalf("promptRequirement() missing %q: %s", text, got.promptRequirement())
		}
	}
	for _, text := range []string{"底栏以上", "横贯全幅", "齐平"} {
		if strings.Contains(got.promptRequirement(), text) {
			t.Fatalf("promptRequirement() still promises a full-width footer (%q): %s", text, got.promptRequirement())
		}
	}
	if n := utf8.RuneCountInString(got.promptRequirement()); n > 260 {
		t.Fatalf("promptRequirement() length = %d, want <= 260", n)
	}
}

func TestDecideEndorsementLayoutReferenceAndClamp(t *testing.T) {
	yes := true
	template := &referenceLayout{Confidence: 1, HasPortrait: &yes, HasIdentity: &yes,
		Portrait: &layoutElement{Kind: "person", X: 800, Y: 20, W: 180, H: 950},
		Identity: &layoutElement{Kind: "signature", X: 650, Y: 200, W: 120, H: 300},
	}
	got := decideEndorsementLayout(template)
	if got.Side != "right" || got.Source != "reference" || got.HeightRatio != 0.74 || got.ReserveWidth != 0.36 || got.ReserveHeight != 0.78 {
		t.Fatalf("reference layout = %#v", got)
	}
	if !strings.Contains(got.promptRequirement(), "第2张参考图的纯色块即预留区") {
		t.Fatalf("reference prompt missing source hint: %s", got.promptRequirement())
	}
	if !strings.Contains(got.promptRequirement(), "只放在左侧商品下方") {
		t.Fatalf("right-side reference prompt keeps bottom copy on the wrong side: %s", got.promptRequirement())
	}
	if n := utf8.RuneCountInString(got.promptRequirement()); n > 260 {
		t.Fatalf("reference promptRequirement() length = %d, want <= 260", n)
	}

	template.Portrait = &layoutElement{Kind: "person", X: 100, Y: 100, W: 200, H: 100}
	template.Identity = &layoutElement{Kind: "signature", X: 320, Y: 200, W: 600, H: 200}
	got = decideEndorsementLayout(template)
	if got.HeightRatio != 0.74 || got.ReserveWidth != 0.48 || math.Abs(got.ReserveHeight-0.78) > 0.0001 {
		t.Fatalf("clamped layout = %#v", got)
	}
}

func TestBuildExpandSystemUsesEndorsementSide(t *testing.T) {
	pack, err := getRulePack("generic")
	if err != nil {
		t.Fatal(err)
	}
	layout := endorsementLayout{Side: "right"}
	got, err := buildExpandSystem(*pack, "swap_wording", &layout)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"服务器原图合成", "文字横带", "直到画布底边", "从底边出画", "benefit 用 底部左 或 左上", "footer 用 底部左", "禁止 底部、底部右、中部", "顶部 或 左上", "人物在右并延伸到底边", "产品在左侧", "同景别", "左侧底部"} {
		if !strings.Contains(got, text) {
			t.Fatalf("buildExpandSystem() missing %q: %s", text, got)
		}
	}
}

func TestFitSourcesWidensReserveForWideHalfBody(t *testing.T) {
	layers := syntheticEndorsementLayers()
	got := decideEndorsementLayout(nil).fitSources(layers.portrait, layers.signature)
	if got.HeightRatio < 0.50 || got.HeightRatio > 0.74 {
		t.Fatalf("height ratio = %.3f, want within [0.50, 0.74]", got.HeightRatio)
	}
	pv, sv := sourceVisibleBounds(layers.portrait), sourceVisibleBounds(layers.signature)
	factor := float64(pv.Dx())/float64(pv.Dy()) + 0.30*float64(sv.Dx())/float64(sv.Dy())
	groupWidth := got.HeightRatio*endorsementCanvasSize*factor + 56
	if groupWidth > 0.56*endorsementCanvasSize+1 {
		t.Fatalf("group width %.0f exceeds 56%% of canvas", groupWidth)
	}
	if got.ReserveWidth < groupWidth/endorsementCanvasSize || got.ReserveWidth > 0.60 {
		t.Fatalf("reserve width %.3f does not cover group %.3f", got.ReserveWidth, groupWidth/endorsementCanvasSize)
	}
	if got.ReserveHeight != 0.78 {
		t.Fatalf("reserve height = %.3f, want fixed 0.78 (band to canvas bottom)", got.ReserveHeight)
	}
	if nilSafe := decideEndorsementLayout(nil).fitSources(nil, nil); nilSafe != decideEndorsementLayout(nil) {
		t.Fatalf("fitSources(nil, nil) changed layout: %#v", nilSafe)
	}
	// A wide portrait must lower the height so the products keep their column.
	wide := image.NewNRGBA(image.Rect(0, 0, 2000, 1000))
	draw.Draw(wide, wide.Bounds(), image.NewUniform(color.NRGBA{A: 255}), image.Point{}, draw.Src)
	if got := decideEndorsementLayout(nil).fitSources(wide, layers.signature); got.HeightRatio != 0.50 || got.ReserveWidth != 0.60 || got.ReserveHeight != 0.78 {
		t.Fatalf("wide portrait layout = %#v", got)
	}
}
