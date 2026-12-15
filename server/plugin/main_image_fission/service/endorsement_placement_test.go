package service

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
)

func syntheticEndorsementLayers() *lockedLayers {
	portrait := image.NewNRGBA(image.Rect(0, 0, 1400, 2100))
	ink := image.NewUniform(color.NRGBA{R: 20, G: 20, B: 20, A: 255})
	draw.Draw(portrait, image.Rect(360, 520, 1040, 2100), ink, image.Point{}, draw.Src)
	draw.Draw(portrait, image.Rect(480, 168, 920, 700), ink, image.Point{}, draw.Src)
	signature := image.NewNRGBA(image.Rect(0, 0, 430, 850))
	draw.Draw(signature, image.Rect(80, 20, 350, 830), ink, image.Point{}, draw.Src)
	return &lockedLayers{portrait: portrait, signature: signature}
}

func TestPlaceEndorsementBleedsOffCanvasBottomAboveProductSideFooter(t *testing.T) {
	layers := syntheticEndorsementLayers()
	layout := decideEndorsementLayout(nil)
	review := layoutReview{Elements: []layoutElement{
		{Kind: "product", X: 520, Y: 220, W: 430, H: 560},
		{Kind: "text", X: 800, Y: 40, W: 150, H: 100},
		{Kind: "text", X: 560, Y: 880, W: 400, H: 60},
	}}
	got, err := layers.placeEndorsement(layout, review)
	if err != nil {
		t.Fatal(err)
	}
	portrait := fittedVisibleRect(layers.portrait, got.Portrait)
	signature := fittedVisibleRect(layers.signature, got.Signature)
	// The half-body crop ends exactly on the canvas edge: no cut edge floating
	// above bottom copy, no recovered "bar" patch painted over the suit.
	if portrait.Max.Y != endorsementCanvasSize {
		t.Fatalf("visible portrait bottom = %d, want canvas bottom %d", portrait.Max.Y, endorsementCanvasSize)
	}
	if portrait.Dy() < 1120 || portrait.Dy() > 1140 {
		t.Fatalf("visible portrait height = %d, want about 74%% of canvas", portrait.Dy())
	}
	if len(got.Overlap) != 0 {
		t.Fatalf("product-side footer must not count as overlap: %+v", got)
	}
	wantSignatureTop := portrait.Min.Y + int(math.Round(float64(portrait.Dy())*0.15))
	if absInt(signature.Min.Y-wantSignatureTop) > 2 {
		t.Fatalf("signature top = %d, want near %d", signature.Min.Y, wantSignatureTop)
	}
	if signature.Max.X+30 > portrait.Min.X {
		t.Fatalf("signature not outside portrait with gap: signature=%v portrait=%v", signature, portrait)
	}
	canvas := image.Rect(0, 0, endorsementCanvasSize, endorsementCanvasSize)
	if !portrait.In(canvas) || !signature.In(canvas) {
		t.Fatalf("visible content outside canvas: portrait=%v signature=%v", portrait, signature)
	}
	product := elementRect(review.Elements[0]).Inset(-24)
	if portrait.Overlaps(product) || signature.Overlaps(product) {
		t.Fatalf("left endorsement overlaps right product: placement=%+v product=%v", got, product)
	}
}

func TestPlaceEndorsementReturnsMinimumRatioForFullCanvasOverlap(t *testing.T) {
	layers := syntheticEndorsementLayers()
	review := layoutReview{Elements: []layoutElement{
		{Kind: "product", X: 0, Y: 0, W: 1000, H: 1000},
		{Kind: "text", X: 100, Y: 40, W: 800, H: 100},
	}}
	got, err := layers.placeEndorsement(decideEndorsementLayout(nil), review)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got.HeightRatio-0.50) > 0.001 {
		t.Fatalf("height ratio = %.2f, want 0.50 least-overlap candidate", got.HeightRatio)
	}
	if got.VisiblePortrait.Dy() < 765 {
		t.Fatalf("visible portrait height = %d, want >= 50%% canvas", got.VisiblePortrait.Dy())
	}
	if len(got.Overlap) == 0 {
		t.Fatalf("full-canvas overlap was not marked: %+v", got)
	}
}

func TestPlaceEndorsementFallbackKeepsTargetRatio(t *testing.T) {
	layers := syntheticEndorsementLayers()
	got, err := layers.placeEndorsement(decideEndorsementLayout(nil), layoutReview{})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got.HeightRatio-0.74) > 0.001 || got.VisiblePortrait.Max.Y != endorsementCanvasSize || len(got.Overlap) != 0 {
		t.Fatalf("fallback placement = %+v", got)
	}
}

func TestPlaceEndorsementTask43EitherClearsSubtitleOrMarksTextOverlap(t *testing.T) {
	layers := syntheticEndorsementLayers()
	review := layoutReview{Elements: []layoutElement{
		{Kind: "logo", X: 34, Y: 26, W: 93, H: 84},
		{Kind: "product", X: 427, Y: 165, W: 284, H: 646},
		{Kind: "product", X: 683, Y: 154, W: 269, H: 654},
		{Kind: "text", X: 37, Y: 120, W: 236, H: 112},
		{Kind: "text", X: 37, Y: 251, W: 356, H: 111},
		{Kind: "text", X: 37, Y: 395, W: 307, H: 47},
		{Kind: "text", X: 36, Y: 880, W: 559, H: 67},
		{Kind: "text", X: 651, Y: 895, W: 132, H: 45},
		{Kind: "text", X: 810, Y: 895, W: 161, H: 45},
	}}
	got, err := layers.placeEndorsement(decideEndorsementLayout(nil), review)
	if err != nil {
		t.Fatal(err)
	}
	// The visible silhouette is measured in whole pixels, so the 50% floor may land a pixel short.
	if got.HeightRatio < 0.49 {
		t.Fatalf("height ratio = %.3f, want about >= 0.50", got.HeightRatio)
	}
	subtitleBottom := int(math.Round(0.442*endorsementCanvasSize)) + 24
	if got.VisiblePortrait.Min.Y < subtitleBottom && !containsString(got.Overlap, "text") {
		t.Fatalf("portrait top %d crosses subtitle bottom %d without text overlap marker: %+v", got.VisiblePortrait.Min.Y, subtitleBottom, got)
	}
}

func TestPlaceEndorsementShrinksForPlan121LowSubtitle(t *testing.T) {
	layers := syntheticEndorsementLayers()
	review := layoutReview{Elements: []layoutElement{
		{Kind: "product", X: 650, Y: 300, W: 250, H: 500},
		{Kind: "text", X: 37, Y: 246, W: 356, H: 53},
		{Kind: "text", X: 560, Y: 883, W: 400, H: 67},
	}}
	got, err := layers.placeEndorsement(decideEndorsementLayout(nil), review)
	if err != nil {
		t.Fatal(err)
	}
	if got.HeightRatio < 0.50 || got.HeightRatio > 0.68 || len(got.Overlap) != 0 || got.VisiblePortrait.Max.Y != endorsementCanvasSize {
		t.Fatalf("plan 121 placement = %+v, want clean ratio in [0.50, 0.68] ending on the canvas bottom", got)
	}
}

// Task 44: the image model wrote the footer across the full width, under the
// reserved column. Nothing can hide the portrait's cut edge there, so the
// placement keeps the portrait on the canvas edge and reports the text overlap
// for the hardened retry instead of pinning the body above the footer.
func TestPlaceEndorsementMarksFullWidthFooterAsTextOverlap(t *testing.T) {
	layers := syntheticEndorsementLayers()
	review := layoutReview{Elements: []layoutElement{
		{Kind: "product", X: 650, Y: 300, W: 250, H: 500},
		{Kind: "text", X: 37, Y: 120, W: 356, H: 80},
		{Kind: "text", X: 36, Y: 883, W: 559, H: 67},
	}}
	got, err := layers.placeEndorsement(decideEndorsementLayout(nil), review)
	if err != nil {
		t.Fatal(err)
	}
	if got.VisiblePortrait.Max.Y != endorsementCanvasSize || !containsString(got.Overlap, "text") {
		t.Fatalf("full-width footer placement = %+v, want portrait on canvas bottom with text overlap marked", got)
	}
}

func TestLayoutMetadataAlwaysIncludesOverlap(t *testing.T) {
	layers := syntheticEndorsementLayers()
	raw := encodeLayer(t, image.NewNRGBA(image.Rect(0, 0, endorsementCanvasSize, endorsementCanvasSize)))
	result, err := composeReviewedLayout(raw, "image/png", decideEndorsementLayout(nil), layoutReview{}, nil, layers, nil)
	if err != nil {
		t.Fatal(err)
	}
	placement, ok := result.Metadata["placement"].(map[string]any)
	if !ok {
		t.Fatalf("placement metadata = %#v", result.Metadata["placement"])
	}
	overlap, ok := placement["overlap"].([]string)
	if !ok || overlap == nil || len(overlap) != 0 {
		t.Fatalf("overlap metadata = %#v, want []", placement["overlap"])
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
