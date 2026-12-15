package service

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func spacingLayers() *lockedLayers {
	p := image.NewNRGBA(image.Rect(0, 0, 240, 400))
	s := image.NewNRGBA(image.Rect(0, 0, 160, 200))
	draw.Draw(p, image.Rect(70, 20, 170, 180), image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.Draw(p, image.Rect(25, 180, 215, 400), image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.Draw(s, image.Rect(30, 20, 130, 180), image.NewUniform(color.Black), image.Point{}, draw.Src)
	return &lockedLayers{portrait: p, signature: s}
}

func TestSignatureSpacingSeparatesBothTemplateSides(t *testing.T) {
	for _, right := range []bool{true, false} {
		layers := spacingLayers()
		p := endorsementPlacement{Portrait: image.Rect(100, 600, 340, 1000), Signature: image.Rect(230, 700, 390, 900), Corner: "left"}
		if !right {
			p.Signature = image.Rect(20, 700, 180, 900)
		}
		got := layers.spaceSignature(p)
		if !fittedVisibleRect(layers.portrait, got.Portrait).In(image.Rect(0, 0, 1536, 1536)) || !fittedVisibleRect(layers.signature, got.Signature).In(image.Rect(0, 0, 1536, 1536)) {
			t.Fatal("outside canvas")
		}
		if (got.Signature.Min.X+got.Signature.Max.X > got.Portrait.Min.X+got.Portrait.Max.X) != right {
			t.Fatal("template side changed")
		}
		if got.Portrait.Dx() != p.Portrait.Dx() || got.Signature.Dx() != p.Signature.Dx() {
			t.Fatal("unnecessary scaling")
		}
		closest := 10000
		for y := 700; y < 900; y++ {
			for x := 0; x < 1536; x++ {
				if layerOpaqueAt(layers.portrait, got.Portrait, x, y) && layerOpaqueAt(layers.signature, got.Signature, x, y) {
					t.Fatal("signature covers portrait")
				}
			}
		}
		a, b := layerSilhouette(layers.portrait, got.Portrait), layerSilhouette(layers.signature, got.Signature)
		for y, row := range a.rows {
			if other, ok := b.rows[y]; ok {
				gap := other.Min.X - row.Max.X
				if !right {
					gap = row.Min.X - other.Max.X
				}
				closest = min(closest, gap)
			}
		}
		if closest < 30 || closest > 34 {
			t.Fatalf("gap too close/far: %d", closest)
		}
	}
}

func TestSignatureSpacingClosesExcessiveGap(t *testing.T) {
	layers := spacingLayers()
	p := endorsementPlacement{Portrait: image.Rect(100, 1080, 340, 1480), Signature: image.Rect(850, 1180, 1010, 1380), Corner: "left"}
	got := layers.spaceSignature(p)
	if got.Signature.Min.X >= 600 {
		t.Fatal("signature still too far away")
	}
	if got.Portrait.Overlaps(got.Signature) { // canvas rectangles may overlap, visible pixels may not.
		for y := got.Signature.Min.Y; y < got.Signature.Max.Y; y++ {
			for x := got.Signature.Min.X; x < got.Signature.Max.X; x++ {
				if layerOpaqueAt(layers.portrait, got.Portrait, x, y) && layerOpaqueAt(layers.signature, got.Signature, x, y) {
					t.Fatal("footer scaling reintroduced overlap")
				}
			}
		}
	}
}

func TestSignatureSpacingFitsWidePairAndAnchorsRight(t *testing.T) {
	layers := spacingLayers()
	p := endorsementPlacement{Portrait: image.Rect(0, 100, 1100, 1500), Signature: image.Rect(1000, 200, 1536, 1100), Corner: "right"}
	got := layers.spaceSignature(p)
	a, b := layerSilhouette(layers.portrait, got.Portrait), layerSilhouette(layers.signature, got.Signature)
	if !fittedVisibleRect(layers.portrait, got.Portrait).In(image.Rect(0, 0, 1536, 1536)) || !fittedVisibleRect(layers.signature, got.Signature).In(image.Rect(0, 0, 1536, 1536)) {
		t.Fatal("wide pair clipped")
	}
	for y, row := range a.rows {
		if other, ok := b.rows[y]; ok && row.Max.X > other.Min.X {
			t.Fatal("wide pair overlaps")
		}
	}
	if a.bounds.Union(b.bounds).Max.X > 1513 {
		t.Fatal("right edge has no breathing room")
	}
}
