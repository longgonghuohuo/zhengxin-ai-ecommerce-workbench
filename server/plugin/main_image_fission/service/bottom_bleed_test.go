package service

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"

	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

// Task 44 (v2.1.3): the composed portrait either stopped above the footer text
// with a straight cut edge, or a colour-grown "bar" patch was painted back over
// the suit. Now the portrait always reaches the canvas bottom and nothing is
// painted over it.
func TestComposePortraitReachesCanvasBottomWithoutBarPatch(t *testing.T) {
	layers := syntheticEndorsementLayers()
	base := image.NewNRGBA(image.Rect(0, 0, 1536, 1536))
	draw.Draw(base, base.Bounds(), image.NewUniform(color.NRGBA{200, 230, 205, 255}), image.Point{}, draw.Src)
	// Footer copy on the product side sits on the plain gradient; no drawn bar.
	draw.Draw(base, image.Rect(900, 1360, 1480, 1420), image.NewUniform(color.NRGBA{30, 90, 50, 255}), image.Point{}, draw.Src)
	review := layoutReview{Elements: []layoutElement{
		{Kind: "product", X: 620, Y: 250, W: 330, H: 560},
		{Kind: "text", X: 586, Y: 885, W: 378, H: 40},
	}}
	placement, err := layers.placeEndorsement(decideEndorsementLayout(nil), review)
	if err != nil {
		t.Fatal(err)
	}
	if placement.VisiblePortrait.Max.Y != endorsementCanvasSize || len(placement.Overlap) != 0 {
		t.Fatalf("placement = %+v, want portrait ending on the canvas bottom without overlap", placement)
	}
	out, err := layers.compose(encodeLayer(t, base), "image/png", placement)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeCompositionImage(out, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	centerX := (placement.VisiblePortrait.Min.X + placement.VisiblePortrait.Max.X) / 2
	for _, y := range []int{1535, 1500, 1400} {
		if c := color.NRGBAModel.Convert(got.At(centerX, y)).(color.NRGBA); c.R > 60 || c.G > 60 {
			t.Fatalf("pixel (%d,%d) = %+v, want portrait ink down to the bottom row", centerX, y, c)
		}
	}
	// Footer copy on the product side is untouched.
	if c := color.NRGBAModel.Convert(got.At(1200, 1390)).(color.NRGBA); c != (color.NRGBA{30, 90, 50, 255}) {
		t.Fatalf("product-side footer pixel = %+v, want original", c)
	}
}

func TestGenerateDirectImageRetriesOnceWhenTextLandsUnderPortrait(t *testing.T) {
	var prompts []string
	generate := func(_ context.Context, _ mm.Model, _ []imageInput, prompt, _ string) ([]byte, string, error) {
		prompts = append(prompts, prompt)
		return squarePNG(t, 32), "image/png", nil
	}
	locateCalls := 0
	locate := func(context.Context, mm.Model, []byte, string, endorsementLayout, *referenceLayout, *lockedLayers, *referenceGroup, []string) (layoutGenerationResult, error) {
		locateCalls++
		overlap := []string{"text"}
		if locateCalls == 2 {
			overlap = []string{}
		}
		return layoutGenerationResult{Content: []byte("ok"), MIMEType: "image/png", Metadata: map[string]any{"pipeline": "direct-v2"}, Overlap: overlap}, nil
	}
	layout := decideEndorsementLayout(nil)
	result, err := generateDirectImage(context.Background(), mm.Model{}, nil, "base prompt", true, mm.Model{}, layout, nil, nil, nil, nil, generate, locate)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 2 || locateCalls != 2 {
		t.Fatalf("image calls=%d locate calls=%d, want 2/2", len(prompts), locateCalls)
	}
	if prompts[0] != "base prompt" || !strings.HasPrefix(prompts[1], textIntrusionRetryBlock(layout)) || !strings.HasSuffix(prompts[1], "base prompt") {
		t.Fatalf("retry prompt = %q", prompts[1])
	}
	for _, text := range []string{"左侧代言人预留区", "右侧商品下方", "不得横贯全幅"} {
		if !strings.Contains(prompts[1], text) {
			t.Fatalf("retry block missing %q: %s", text, prompts[1])
		}
	}
	retry, _ := result.Metadata["retry"].(map[string]any)
	if retry["attempts"] != 2 || retry["cause"] != "textOverlap" || len(result.Overlap) != 0 {
		t.Fatalf("metadata = %v overlap = %v", result.Metadata, result.Overlap)
	}
}

func TestGenerateDirectImageKeepsSecondTextOverlapWithoutThirdCall(t *testing.T) {
	imageCalls := 0
	generate := func(context.Context, mm.Model, []imageInput, string, string) ([]byte, string, error) {
		imageCalls++
		return squarePNG(t, 32), "image/png", nil
	}
	locate := func(context.Context, mm.Model, []byte, string, endorsementLayout, *referenceLayout, *lockedLayers, *referenceGroup, []string) (layoutGenerationResult, error) {
		return layoutGenerationResult{Content: []byte("ok"), MIMEType: "image/png", Metadata: map[string]any{}, Overlap: []string{"text"}}, nil
	}
	result, err := generateDirectImage(context.Background(), mm.Model{}, nil, "base prompt", true, mm.Model{}, decideEndorsementLayout(nil), nil, nil, nil, nil, generate, locate)
	if err != nil {
		t.Fatal(err)
	}
	if imageCalls != maxExtraPersonAttempts || !containsString(result.Overlap, "text") {
		t.Fatalf("image calls=%d overlap=%v, want capped at %d with the overlap kept for the card", imageCalls, result.Overlap, maxExtraPersonAttempts)
	}
}

func TestGenerateDirectImagePersonRetryAndTextRetryShareTheCap(t *testing.T) {
	imageCalls := 0
	generate := func(context.Context, mm.Model, []imageInput, string, string) ([]byte, string, error) {
		imageCalls++
		return squarePNG(t, 32), "image/png", nil
	}
	locateCalls := 0
	locate := func(context.Context, mm.Model, []byte, string, endorsementLayout, *referenceLayout, *lockedLayers, *referenceGroup, []string) (layoutGenerationResult, error) {
		locateCalls++
		if locateCalls == 1 {
			return layoutGenerationResult{}, errExtraPerson
		}
		return layoutGenerationResult{Content: []byte("ok"), MIMEType: "image/png", Metadata: map[string]any{}, Overlap: []string{"text"}}, nil
	}
	result, err := generateDirectImage(context.Background(), mm.Model{}, nil, "base prompt", true, mm.Model{}, decideEndorsementLayout(nil), nil, nil, nil, nil, generate, locate)
	if err != nil {
		t.Fatal(err)
	}
	if imageCalls != 2 || !containsString(result.Overlap, "text") {
		t.Fatalf("image calls=%d overlap=%v, want 2 paid calls at most", imageCalls, result.Overlap)
	}
}

// Plans expanded under v2.1.1 stored "底部"/"底部左" zones. They regenerate
// without re-expansion, so the compiled prompt corrects the zone words only.
func TestCompileImagePromptMovesStoredBottomZonesToProductSide(t *testing.T) {
	plan := PlanPayload{
		SceneDesc: "绿色棚拍背景。", SubjectDesc: "双支商品。", Composition: "左侧保留背景。", Atmosphere: "柔和侧光。",
		TextBlocks: []PlanTextBlock{
			{Role: "title", Content: "清爽洁面", Zone: "顶部"},
			{Role: "benefit", Content: "能控油", Zone: "底部"},
			{Role: "benefit", Content: "能清洁", Zone: "底部左"},
			{Role: "footer", Content: "普通化妆品", Zone: "底部"},
		},
	}
	layout := decideEndorsementLayout(nil)
	got := compileImagePrompt(RulePack{}, plan, &layout)
	for _, want := range []string{"「能控油」（底部右，小字）", "「能清洁」（底部右，小字）", "「普通化妆品」（底部右）"} {
		if !strings.Contains(got, want) {
			t.Fatalf("compiled prompt missing %q: %s", want, got)
		}
	}
	if strings.Contains(got, "（底部，") || strings.Contains(got, "（底部）") || strings.Contains(got, "底部左") {
		t.Fatalf("compiled prompt still places bottom copy under the portrait: %s", got)
	}
	if plan.TextBlocks[1].Zone != "底部" {
		t.Fatalf("stored plan was mutated: %+v", plan.TextBlocks)
	}
	if strings.Contains(compileImagePrompt(RulePack{}, plan, nil), "底部右") {
		t.Fatal("no-spokesperson plans must keep their zones")
	}
}

func TestMaskReferenceIdentityExtendsToBottomEdge(t *testing.T) {
	template := referenceWithGroup()
	original := image.NewNRGBA(image.Rect(0, 0, 1024, 1024))
	draw.Draw(original, original.Bounds(), image.NewUniform(color.NRGBA{180, 215, 185, 255}), image.Point{}, draw.Src)
	// A footer under the reference person must not be learned as full-width.
	draw.Draw(original, image.Rect(0, 960, 1024, 1000), image.NewUniform(color.NRGBA{20, 60, 30, 255}), image.Point{}, draw.Src)
	masked, err := maskReferenceIdentity(encodeLayer(t, original), "image/png", template)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeCompositionImage(masked, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	block := color.NRGBA{215, 232, 219, 255}
	g := template.groupRect()
	x := (g.Min.X + g.Max.X) / 2 * 1024 / 1536
	for _, y := range []int{g.Min.Y*1024/1536 + 2, 980, 1023} {
		if c := color.NRGBAModel.Convert(got.At(x, y)); c != block {
			t.Fatalf("pixel (%d,%d) = %+v, want reserve block down to the bottom edge", x, y, c)
		}
	}
	if c := color.NRGBAModel.Convert(got.At(900, 980)); c != (color.NRGBA{20, 60, 30, 255}) {
		t.Fatalf("product-side footer pixel = %+v, want untouched", c)
	}
}
