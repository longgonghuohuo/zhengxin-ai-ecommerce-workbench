package service

import (
	"image"
	"math"
)

type silhouette struct {
	bounds image.Rectangle
	rows   map[int]image.Rectangle
}

// Measure rendered alpha, not the transparent source canvas or model boxes.
func layerSilhouette(src image.Image, slot image.Rectangle) silhouette {
	raster := image.NewNRGBA(image.Rect(0, 0, 1536, 1536))
	fitLayer(raster, src, slot)
	result := silhouette{rows: make(map[int]image.Rectangle)}
	scan := slot.Intersect(raster.Bounds())
	for y := scan.Min.Y; y < scan.Max.Y; y++ {
		left, right := scan.Max.X, scan.Min.X
		for x := scan.Min.X; x < scan.Max.X; x++ {
			if raster.NRGBAAt(x, y).A > 12 {
				left = min(left, x)
				right = max(right, x+1)
			}
		}
		if right > left {
			row := image.Rect(left, y, right, y+1)
			result.rows[y] = row
			result.bounds = result.bounds.Union(row)
		}
	}
	return result
}

func (layers *lockedLayers) spaceSignature(original endorsementPlacement) endorsementPlacement {
	p := original
	signatureRight := p.Signature.Min.X+p.Signature.Max.X > p.Portrait.Min.X+p.Portrait.Max.X
	p.Portrait = fittedLayerRect(layers.portrait, p.Portrait)
	p.Signature = fittedLayerRect(layers.signature, p.Signature)
	portrait, signature := layerSilhouette(layers.portrait, p.Portrait), layerSilhouette(layers.signature, p.Signature)
	const gap = 32
	if !portrait.bounds.Empty() && !signature.bounds.Empty() {
		delta, found := -3072, false
		for y, a := range portrait.rows {
			if b, ok := signature.rows[y]; ok {
				required := b.Max.X + gap - a.Min.X
				if signatureRight {
					required = a.Max.X + gap - b.Min.X
				}
				delta = max(delta, required)
				found = true
			}
		}
		if !found {
			delta = signature.bounds.Max.X + gap - portrait.bounds.Min.X
			if signatureRight {
				delta = portrait.bounds.Max.X + gap - signature.bounds.Min.X
			}
		}
		dx := delta
		if signatureRight {
			dx = -delta
		}
		p.Portrait = p.Portrait.Add(image.Pt(dx, 0))
	}
	group := p.Portrait.Union(p.Signature)
	// Fit exceptionally wide pairs together instead of failing or clipping.
	if group.Dx() > 1488 {
		scale := 1488.0 / float64(group.Dx())
		transform := func(r image.Rectangle) image.Rectangle {
			x := 24 + int(math.Round(float64(r.Min.X-group.Min.X)*scale))
			y := group.Min.Y + int(math.Round(float64(r.Min.Y-group.Min.Y)*scale))
			return image.Rect(x, y, x+max(1, int(math.Round(float64(r.Dx())*scale))), y+max(1, int(math.Round(float64(r.Dy())*scale))))
		}
		p.Portrait, p.Signature = transform(p.Portrait), transform(p.Signature)
		group = p.Portrait.Union(p.Signature)
	}
	// Keep the full sources inside horizontally. Transparent top/bottom padding may
	// extend beyond the canvas as long as the visible silhouettes stay inside.
	shift := 0
	if group.Min.X < 0 {
		shift = -group.Min.X
	} else if group.Max.X > 1536 {
		shift = 1536 - group.Max.X
	}
	p.Portrait = p.Portrait.Add(image.Pt(shift, 0))
	p.Signature = p.Signature.Add(image.Pt(shift, 0))
	visible := fittedVisibleRect(layers.portrait, p.Portrait).Union(fittedVisibleRect(layers.signature, p.Signature))
	shift = 24 - visible.Min.X
	if p.Corner == "right" {
		shift = 1512 - visible.Max.X
	}
	p.Portrait = p.Portrait.Add(image.Pt(shift, 0))
	p.Signature = p.Signature.Add(image.Pt(shift, 0))
	visible = fittedVisibleRect(layers.portrait, p.Portrait).Union(fittedVisibleRect(layers.signature, p.Signature))
	dy := 0
	if visible.Min.Y < 0 {
		dy = -visible.Min.Y
	} else if visible.Max.Y > 1536 {
		dy = 1536 - visible.Max.Y
	}
	p.Portrait = p.Portrait.Add(image.Pt(0, dy))
	p.Signature = p.Signature.Add(image.Pt(0, dy))
	p.VisiblePortrait = fittedVisibleRect(layers.portrait, p.Portrait)
	return p
}
