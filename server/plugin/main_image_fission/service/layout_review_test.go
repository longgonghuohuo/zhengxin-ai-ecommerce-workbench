package service

import (
	"image"
	"testing"
)

func boolValue(v bool) *bool { return &v }
func validLayoutReview() layoutReview {
	return layoutReview{Elements: []layoutElement{{Kind: "product", X: 460, Y: 200, W: 450, H: 690}, {Kind: "text", X: 60, Y: 30, W: 870, H: 130}, {Kind: "text", X: 40, Y: 930, W: 900, H: 60}}}
}
func TestLayoutReviewRejectsMissingUncertainAndUnsafeGeometry(t *testing.T) {
	for _, change := range []func(*layoutReview){func(r *layoutReview) { r.Elements = nil }, func(r *layoutReview) { r.Elements[0].W = int(^uint(0) >> 1) }} {
		r := validLayoutReview()
		change(&r)
		if validateLayoutReview(r) == nil {
			t.Fatal("unsafe review accepted")
		}
	}
}
func TestLayoutReturnsBestEffortForTransparentTestLayers(t *testing.T) {
	layers := &lockedLayers{portrait: image.NewNRGBA(image.Rect(0, 0, 1403, 2108)), signature: image.NewNRGBA(image.Rect(0, 0, 428, 853))}
	r := validLayoutReview()
	p, err := layers.placeEndorsement(decideEndorsementLayout(nil), r)
	if err != nil {
		t.Fatal(err)
	}
	if p.Portrait.Overlaps(p.Signature) {
		t.Fatalf("bad group: %+v", p)
	}
	// Dense artwork still gets a best-effort grouped placement.
	r.Elements[0] = layoutElement{Kind: "product", X: 50, Y: 200, W: 900, H: 750}
	if _, err := layers.placeEndorsement(decideEndorsementLayout(nil), r); err != nil {
		t.Fatal("dense image did not get a placement")
	}
}
func TestLayoutCanUseRightCornerAndContainNarrowSignature(t *testing.T) {
	layers := &lockedLayers{portrait: image.NewNRGBA(image.Rect(0, 0, 1403, 2108)), signature: image.NewNRGBA(image.Rect(0, 0, 428, 853))}
	r := validLayoutReview()
	r.Elements[0] = layoutElement{Kind: "product", X: 50, Y: 200, W: 450, H: 690}
	layout := decideEndorsementLayout(nil)
	layout.Side = "right"
	p, err := layers.placeEndorsement(layout, r)
	if err != nil || p.Corner != "right" {
		t.Fatalf("right corner: %+v %v", p, err)
	}
	layers.signature = image.NewNRGBA(image.Rect(0, 0, 10, 1000))
	if _, err := layers.placeEndorsement(layout, r); err != nil {
		t.Fatal("unusual source aspect stopped output")
	}
}

func TestLayoutFitsNarrowLeftSpaceAndAvoidsRaisedFooter(t *testing.T) {
	layers := &lockedLayers{portrait: image.NewNRGBA(image.Rect(0, 0, 1403, 2108)), signature: image.NewNRGBA(image.Rect(0, 0, 428, 853))}
	r := validLayoutReview()
	r.Elements = []layoutElement{{Kind: "product", X: 343, Y: 223, W: 305, H: 638}, {Kind: "product", X: 602, Y: 223, W: 340, H: 638}, {Kind: "text", X: 70, Y: 65, W: 893, H: 113}, {Kind: "text", X: 259, Y: 905, W: 496, H: 46}}
	p, err := layers.placeEndorsement(decideEndorsementLayout(nil), r)
	if err != nil {
		t.Fatal(err)
	}
	if p.VisiblePortrait.Dy() < 765 || p.Signature.Dx() < 80 {
		t.Fatal("material shrunk beyond readable limit")
	}
}
