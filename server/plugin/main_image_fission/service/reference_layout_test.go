package service

import (
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
)

func referenceWithGroup() *referenceLayout {
	return &referenceLayout{Confidence: .96, HasPortrait: boolValue(true), HasIdentity: boolValue(true), Portrait: &layoutElement{Kind: "person", X: 140, Y: 510, W: 280, H: 380}, Identity: &layoutElement{Kind: "signature", X: 30, Y: 580, W: 90, H: 190}}
}
func TestReferenceDetectionKeepsNoSpokespersonOptional(t *testing.T) {
	r := &referenceLayout{Confidence: .96, HasPortrait: boolValue(false), HasIdentity: boolValue(false)}
	if err := validateReferenceLayout(r); err != nil {
		t.Fatal(err)
	}
	if r.complete() || (*referenceLayout)(nil).complete() {
		t.Fatal("no-upload path invented spokesperson")
	}
	r.HasPortrait = boolValue(true)
	if validateReferenceLayout(r) == nil {
		t.Fatal("missing portrait boundary allowed")
	}
}

func TestNormalizeReferenceTemplateOnlyBlocksUploadedSpokesperson(t *testing.T) {
	lowConfidence := &referenceLayout{Confidence: .2}
	got, err := normalizeReferenceTemplate(lowConfidence, false)
	if err != nil || got != nil {
		t.Fatalf("no-upload invalid template = %#v, %v; want nil, nil", got, err)
	}
	if _, err := normalizeReferenceTemplate(lowConfidence, true); err == nil {
		t.Fatal("uploaded spokesperson must keep reference layout as a hard gate")
	}
	incomplete := &referenceLayout{Confidence: .96, HasPortrait: boolValue(true), HasIdentity: boolValue(false), Portrait: &layoutElement{Kind: "person", X: 100, Y: 200, W: 200, H: 400}}
	got, err = normalizeReferenceTemplate(incomplete, false)
	if err != nil || got != nil {
		t.Fatalf("no-upload incomplete group = %#v, %v; want nil, nil", got, err)
	}
}

func TestTemplatePromptRespectsOptionalUploadedGroup(t *testing.T) {
	empty := &referenceLayout{Confidence: .96, HasPortrait: boolValue(false), HasIdentity: boolValue(false)}
	for _, ref := range []*referenceLayout{nil, empty} {
		prompt := templatePrompt(ref, false)
		if !strings.Contains(prompt, "不添加人物、姓名或签名") || strings.Contains(prompt, "补入") {
			t.Fatalf("no-upload plan must stay person-free: %s", prompt)
		}
	}
	if prompt := templatePrompt(empty, true); !strings.Contains(prompt, "补入") {
		t.Fatalf("uploaded originals missing from reference must still be included: %s", prompt)
	}
	if prompt := templatePrompt(referenceWithGroup(), true); !strings.Contains(prompt, "沿用参考图") || strings.Contains(prompt, "补入") {
		t.Fatalf("existing endorsed format must be retained: %s", prompt)
	}
}
func TestReferenceMaskAndOriginalGroupPreservation(t *testing.T) {
	template := referenceWithGroup()
	original := image.NewNRGBA(image.Rect(0, 0, 1536, 1536))
	background := color.NRGBA{180, 215, 185, 255}
	draw.Draw(original, original.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	// Arbitrary unique identity pixels stand in for a portrait/name/signature.
	for y := 850; y < 1250; y++ {
		for x := 250; x < 530; x++ {
			original.SetNRGBA(x, y, color.NRGBA{uint8(x), uint8(y), 13, 255})
		}
	}
	raw := encodeLayer(t, original)
	mask, err := maskReferenceIdentity(raw, "image/png", template)
	if err != nil {
		t.Fatal(err)
	}
	masked, err := decodeCompositionImage(mask, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if color.NRGBAModel.Convert(masked.At(300, 950)) != (color.NRGBA{215, 232, 219, 255}) {
		t.Fatal("original identity leaked to image model")
	}
	group, err := prepareReferenceGroup(raw, "image/png", template)
	if err != nil {
		t.Fatal(err)
	}
	base := image.NewNRGBA(original.Bounds())
	draw.Draw(base, base.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	draw.Draw(base, image.Rect(1100, 400, 1250, 1000), image.NewUniform(color.NRGBA{80, 120, 80, 255}), image.Point{}, draw.Src)
	review := validLayoutReview()
	result, err := group.compose(encodeLayer(t, base), "image/png", review)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeCompositionImage(result, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	for y := group.rect.Min.Y; y < group.rect.Max.Y; y++ {
		for x := group.rect.Min.X; x < group.rect.Max.X; x++ {
			if color.NRGBAModel.Convert(got.At(x, y)) != original.NRGBAAt(x, y) {
				t.Fatalf("original identity changed at %d,%d", x, y)
			}
		}
	}
	if color.NRGBAModel.Convert(got.At(1150, 600)) != base.NRGBAAt(1150, 600) {
		t.Fatal("fission background/product not used")
	}
	review.Elements[0] = layoutElement{Kind: "product", X: 100, Y: 400, W: 500, H: 500}
	if _, err := group.compose(encodeLayer(t, base), "image/png", review); err != nil {
		t.Fatal("overlap stopped original composition")
	}
}
func TestBUVOnlyConfigAndUploadedGroupLayout(t *testing.T) {
	packs := listRulePacks()
	if len(packs) != 1 || packs[0].ID != "buv-xiaolvni" {
		t.Fatalf("wrong scope: %+v", packs)
	}
	if len(packs[0].Directions) != 6 || len(packs[0].OptionMenus.Layouts) != 0 {
		t.Fatal("unrequested layout modes still exposed")
	}
	layers := &lockedLayers{portrait: image.NewNRGBA(image.Rect(0, 0, 300, 500)), signature: image.NewNRGBA(image.Rect(0, 0, 100, 200))}
	ref := referenceWithGroup()
	p, err := layers.referencePlacement(ref)
	if err != nil {
		t.Fatal(err)
	}
	if p.Portrait != elementRect(*ref.Portrait) || p.Signature != elementRect(*ref.Identity) {
		t.Fatal("existing format moved")
	}
}
