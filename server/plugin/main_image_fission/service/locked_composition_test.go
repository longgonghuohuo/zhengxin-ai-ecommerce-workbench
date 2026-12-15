package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func encodeLayer(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestLockedLayerCopiesAllPixelsWithoutCropOrRecolor(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 11, 17))
	for y := 0; y < 17; y++ {
		for x := 0; x < 11; x++ {
			src.SetNRGBA(x, y, color.NRGBA{uint8(x * 21), uint8(y * 13), 73, 255})
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, 50, 50))
	r := fitLayer(dst, src, image.Rect(7, 9, 18, 26))
	if r != image.Rect(7, 9, 18, 26) {
		t.Fatalf("placement %v", r)
	}
	for y := 0; y < 17; y++ {
		for x := 0; x < 11; x++ {
			if dst.NRGBAAt(x+7, y+9) != src.NRGBAAt(x, y) {
				t.Fatalf("pixel changed at %d,%d", x, y)
			}
		}
	}
}

func TestLockedLayersFitWithoutOverlapAndKeepAspect(t *testing.T) {
	for _, dims := range [][2]int{{100, 200}, {200, 100}, {40, 1000}, {1000, 40}} {
		src := image.NewNRGBA(image.Rect(0, 0, dims[0], dims[1]))
		dst := image.NewNRGBA(image.Rect(0, 0, 1536, 1536))
		slot := image.Rect(1060, 1060, 1500, 1496)
		r := fitLayer(dst, src, slot)
		if !r.In(slot) || r.Empty() {
			t.Fatalf("layer outside slot: %v", r)
		}
		if diff := r.Dx()*dims[1] - r.Dy()*dims[0]; diff > dims[0]+dims[1] || diff < -dims[0]-dims[1] {
			t.Fatalf("aspect changed: %v", r)
		}
	}
}

func TestLockedCompositionIsDeterministicAndSquare(t *testing.T) {
	portrait := image.NewNRGBA(image.Rect(0, 0, 44, 99))
	signature := image.NewNRGBA(image.Rect(0, 0, 44, 33))
	portrait.Set(0, 0, color.NRGBA{255, 0, 0, 255})
	for x := 0; x < 44; x++ {
		signature.Set(x, 0, color.NRGBA{0, 0, 0, 255})
	}
	layers, err := prepareLockedLayers(encodeLayer(t, portrait), "image/png", encodeLayer(t, signature), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	white := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			white.Set(x, y, color.White)
		}
	}
	base := encodeLayer(t, white)
	a, err := layers.compose(base, "image/png", testEndorsementPlacement())
	if err != nil {
		t.Fatal(err)
	}
	b, err := layers.compose(base, "image/png", testEndorsementPlacement())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("composition is not deterministic")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(a))
	if err != nil || cfg.Width != 1536 || cfg.Height != 1536 {
		t.Fatalf("config %v error %v", cfg, err)
	}
}

func TestLockedSourcePreflightRejectsBrokenOrOversizedPixels(t *testing.T) {
	for _, raw := range [][]byte{[]byte("invalid"), pngHeaderOnly(100, 100), pngHeaderOnly(10000, 10000)} {
		if _, err := prepareLockedLayers(raw, "image/png", tinyPNG(), "image/png"); err == nil {
			t.Fatal("invalid portrait accepted")
		}
		if _, err := prepareLockedLayers(tinyPNG(), "image/png", raw, "image/png"); err == nil {
			t.Fatal("invalid signature accepted")
		}
	}
}

func TestCornerCompositionKeepsContinuousBackgroundAndGroupsLayers(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 1536, 1536))
	background := color.RGBA{220, 240, 230, 255}
	for y := 0; y < 1536; y++ {
		for x := 0; x < 1536; x++ {
			base.SetRGBA(x, y, background)
		}
	}
	// Transparent assets must not introduce any new background or side rail.
	transparent := image.NewNRGBA(image.Rect(0, 0, 10, 20))
	ink := image.NewNRGBA(image.Rect(0, 0, 10, 20))
	for y := 0; y < 20; y++ {
		ink.Set(0, y, color.Black)
	}
	layers := &lockedLayers{portrait: transparent, signature: ink}
	raw, err := layers.compose(encodeLayer(t, base), "image/png", testEndorsementPlacement())
	if err != nil {
		t.Fatal(err)
	}
	result, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []image.Point{{0, 0}, {1400, 800}, {100, 900}, {900, 1200}, {100, 1450}} {
		if color.RGBAModel.Convert(result.At(p.X, p.Y)) != background {
			t.Fatalf("background split at %v", p)
		}
	}
	// Distinct opaque layers land beside each other below the main headline.
	portrait := image.NewRGBA(image.Rect(0, 0, 544, 816))
	signature := image.NewRGBA(image.Rect(0, 0, 144, 288))
	for y := 0; y < 816; y++ {
		for x := 0; x < 544; x++ {
			portrait.SetRGBA(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	for y := 0; y < 288; y++ {
		for x := 0; x < 144; x++ {
			signature.SetRGBA(x, y, color.RGBA{0, 0, 255, 255})
		}
	}
	raw, err = (&lockedLayers{portrait: portrait, signature: signature}).compose(encodeLayer(t, base), "image/png", testEndorsementPlacement())
	if err != nil {
		t.Fatal(err)
	}
	result, _, err = image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if color.RGBAModel.Convert(result.At(300, 900)) != (color.RGBA{255, 0, 0, 255}) || color.RGBAModel.Convert(result.At(60, 900)) != (color.RGBA{0, 0, 255, 255}) {
		t.Fatal("portrait/signature not grouped in lower left")
	}
	if color.RGBAModel.Convert(result.At(300, 1500)) != background {
		t.Fatal("footer covered")
	}
}

func testEndorsementPlacement() endorsementPlacement {
	return endorsementPlacement{Portrait: image.Rect(220, 584, 764, 1400), Signature: image.Rect(48, 840, 192, 1128), Corner: "left"}
}

func TestLocateAndComposeFallsBackToReferencePlacement(t *testing.T) {
	portrait := image.NewNRGBA(image.Rect(0, 0, 20, 40))
	signature := image.NewNRGBA(image.Rect(0, 0, 30, 10))
	layers := &lockedLayers{portrait: portrait, signature: signature}
	yes := true
	template := &referenceLayout{
		Confidence: 1, HasPortrait: &yes, HasIdentity: &yes,
		Portrait: &layoutElement{Kind: "person", X: 100, Y: 400, W: 250, H: 500},
		Identity: &layoutElement{Kind: "signature", X: 30, Y: 600, W: 100, H: 100},
	}
	previous := reviewProductLayoutForPlacement
	reviewProductLayoutForPlacement = func(context.Context, mm.Model, []byte, string, bool, []string) (layoutReview, error) {
		return layoutReview{}, errors.New("locate unavailable")
	}
	t.Cleanup(func() { reviewProductLayoutForPlacement = previous })
	layout := decideEndorsementLayout(template)
	result, err := locateAndCompose(context.Background(), mm.Model{}, squarePNG(t, 32), "image/png", layout, template, layers, nil, []string{"清爽洁面"})
	if err != nil {
		t.Fatal(err)
	}
	placement, ok := result.Metadata["placement"].(map[string]any)
	if !ok || placement["source"] != "reference" || placement["locatorSource"] != "fallback" {
		t.Fatalf("placement metadata=%#v", result.Metadata["placement"])
	}
}
