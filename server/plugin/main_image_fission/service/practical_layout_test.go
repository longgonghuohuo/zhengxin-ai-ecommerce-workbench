package service

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestPracticalLayoutCompletesDespiteOverlapAndAestheticScore(t *testing.T) {
	r := validLayoutReview()
	if err := validateLayoutReview(r); err != nil {
		t.Fatal(err)
	}
	r.Elements[0] = layoutElement{Kind: "product", X: 40, Y: 200, W: 920, H: 730}
	layers := &lockedLayers{portrait: image.NewNRGBA(image.Rect(0, 0, 300, 500)), signature: image.NewNRGBA(image.Rect(0, 0, 100, 200))}
	draw.Draw(layers.portrait.(draw.Image), layers.portrait.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.Draw(layers.signature.(draw.Image), layers.signature.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	layout := decideEndorsementLayout(nil)
	p, err := layers.placeEndorsement(layout, r)
	if err != nil || p.Portrait.Empty() {
		t.Fatalf("dense layout stopped: %v", err)
	}
	base := image.NewNRGBA(image.Rect(0, 0, 800, 800))
	draw.Draw(base, base.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	result, err := composeReviewedLayout(encodeLayer(t, base), "image/png", layout, r, referenceWithGroup(), layers, nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := normalizeMainImageOutput(result.Content, result.MIMEType)
	if err != nil {
		t.Fatal(err)
	}
	img, err := decodeCompositionImage(out, "image/png")
	if err != nil || img.Bounds().Dx() != 1024 {
		t.Fatalf("missing 1024 image: %v", err)
	}
	if result.Metadata["placement"] == nil {
		t.Fatal("missing placement metadata")
	}
}

func TestPracticalReferenceKeepsOriginalWithOverlapAndBackgroundDifference(t *testing.T) {
	template := referenceWithGroup()
	source := image.NewNRGBA(image.Rect(0, 0, 1536, 1536))
	draw.Draw(source, source.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	group, err := prepareReferenceGroup(encodeLayer(t, source), "image/png", template)
	if err != nil {
		t.Fatal(err)
	}
	base := image.NewNRGBA(source.Bounds())
	draw.Draw(base, base.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	r := validLayoutReview()
	r.Elements[0] = layoutElement{Kind: "product", X: 20, Y: 300, W: 950, H: 650}
	result, err := composeReviewedLayout(encodeLayer(t, base), "image/png", decideEndorsementLayout(template), r, template, nil, group)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeCompositionImage(result.Content, result.MIMEType)
	if err != nil {
		t.Fatal(err)
	}
	for y := group.rect.Min.Y; y < group.rect.Max.Y; y++ {
		for x := group.rect.Min.X; x < group.rect.Max.X; x++ {
			if color.NRGBAModel.Convert(got.At(x, y)) != source.NRGBAAt(x, y) {
				t.Fatal("original changed")
			}
		}
	}
}
