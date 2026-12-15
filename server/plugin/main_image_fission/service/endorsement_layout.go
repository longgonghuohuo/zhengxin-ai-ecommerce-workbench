package service

import (
	"fmt"
	"image"
)

const (
	endorsementCanvasSize = 1536
	endorsementTextBand   = 0.22
)

type endorsementLayout struct {
	Side          string
	Source        string
	HeightRatio   float64
	ReserveWidth  float64
	ReserveHeight float64
	TextBand      float64
}

func decideEndorsementLayout(template *referenceLayout) endorsementLayout {
	// The uploaded portrait is a half-body crop with a hard bottom edge. It only
	// looks natural when that edge is the canvas edge, so the reserved column runs
	// from the text band straight to the bottom and bottom copy stays on the
	// product side. HeightRatio leaves a 4% breathing gap below the band.
	reserveHeight := 1 - endorsementTextBand
	layout := endorsementLayout{Side: "left", Source: "default", HeightRatio: reserveHeight - 0.04, ReserveWidth: 0.42, ReserveHeight: reserveHeight, TextBand: endorsementTextBand}
	if template == nil || !template.complete() || template.Portrait == nil || template.Identity == nil {
		return layout
	}
	portrait := elementRect(*template.Portrait)
	group := template.groupRect()
	layout.Source = "reference"
	if portrait.Min.X+portrait.Dx()/2 > endorsementCanvasSize/2 {
		layout.Side = "right"
	}
	layout.ReserveWidth = clampRatio(float64(group.Dx())/endorsementCanvasSize, 0.36, 0.48)
	return layout
}

func clampRatio(value, low, high float64) float64 {
	return max(low, min(high, value))
}

// fitSources adapts the target height and reserve width to the real visible
// aspect ratios so a wide half-body still leaves room for the products. The
// whole group (signature + gap + portrait + margins) stays within 56% width.
func (l endorsementLayout) fitSources(portrait, signature image.Image) endorsementLayout {
	if portrait == nil || signature == nil {
		return l
	}
	pv, sv := sourceVisibleBounds(portrait), sourceVisibleBounds(signature)
	if pv.Empty() || sv.Empty() {
		return l
	}
	factor := float64(pv.Dx())/float64(pv.Dy()) + 0.30*float64(sv.Dx())/float64(sv.Dy())
	const maxGroupWidth, margins = 0.56 * endorsementCanvasSize, 24 + 32
	ratio := min(l.HeightRatio, (maxGroupWidth-margins)/(endorsementCanvasSize*factor))
	l.HeightRatio = clampRatio(ratio, 0.50, 0.85)
	groupWidth := l.HeightRatio*endorsementCanvasSize*factor + margins
	l.ReserveWidth = clampRatio(groupWidth/endorsementCanvasSize+0.02, 0.36, 0.60)
	return l
}

func (l endorsementLayout) promptRequirement() string {
	side, productSide := "左", "右"
	if l.Side == "right" {
		side, productSide = "右", "左"
	}
	reference := ""
	if l.Source == "reference" {
		reference = "第2张参考图的纯色块即预留区。"
	}
	return fmt.Sprintf("【要求】1:1 正方形 1024x1024；顶部约22%%高为文字横带，品牌、标题（两行以内）、副标题只放在这条横带内，可横跨到商品上方；横带以下直到画布底边的%s侧约%.0f%%宽为代言人预留区（高约%.0f%%），只画连续背景，不放产品、文字、人物或手，不画底栏、色块或台面边线；卖点与底栏等底部信息只放在%s侧商品下方，不横贯到预留区；商品在%s侧，总高不超过画面60%%，泡沫道具不压文字；无水印、边框、AI标识；不加未列出的文字。%s", side, l.ReserveWidth*100, l.ReserveHeight*100, productSide, productSide, reference)
}
