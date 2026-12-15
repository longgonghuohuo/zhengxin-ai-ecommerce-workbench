package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

// Coordinates are normalized to 0..1000 over the whole image. Model output is
// untrusted: malformed geometry is rejected; aesthetic judgments are advisory.
type layoutElement struct {
	Kind string `json:"kind"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	W    int    `json:"w"`
	H    int    `json:"h"`
}
type layoutReview struct {
	Elements []layoutElement `json:"elements"`
}

// The image model only ever receives the product and the (masked) reference;
// any person in its output is an invented model and must never sit under the
// uploaded spokesperson. The locator runs anyway, so flagging costs nothing.
var errExtraPerson = errors.New("底图出现了图片模型自行生成的人物，已拦截，未叠加代言人")

type endorsementPlacement struct {
	Portrait        image.Rectangle
	Signature       image.Rectangle
	Corner          string
	HeightRatio     float64
	VisiblePortrait image.Rectangle
	Overlap         []string
}

func reviewProductLayout(ctx context.Context, vision mm.Model, content []byte, mime string, needsGroup ...bool) (layoutReview, error) {
	hasGroup := len(needsGroup) == 0 || needsGroup[0]
	return reviewProductLayoutWithCopy(ctx, vision, content, mime, hasGroup, nil)
}

func reviewProductLayoutWithCopy(ctx context.Context, vision mm.Model, content []byte, mime string, hasGroup bool, expected []string) (layoutReview, error) {
	var review layoutReview
	_ = expected
	tokens := 2200
	chat, err := agent_builder.BuildChatModel(ctx, vision, agentModel.AgentModelConfig{MaxCompletionTokens: &tokens}, agent_builder.ReasoningModeOff)
	if err != nil {
		return review, fmt.Errorf("创建构图检查模型失败: %w", sanitizeVisionModelError(err, vision))
	}
	reviewCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	_ = hasGroup
	result, err := chat.Generate(reviewCtx, []*schema.Message{
		schema.SystemMessage(`你只做元素定位，不评价美观、协调、质量或是否合格。标出每个完整商品和每行广告文字的可见外接矩形；包装印刷算商品的一部分，不单独标成文字。图中如果出现任何人物、模特、人脸、半身像、手臂或手（包括只露出局部的人体），必须单独标为 kind=person 并给出外接矩形，不得漏报，也不得把人当作背景或商品。坐标相对整图归一化到0–1000，w/h为宽高。只输出严格 JSON：{"elements":[{"kind":"product","x":0,"y":0,"w":1,"h":1},{"kind":"text","x":0,"y":0,"w":1,"h":1}]}。kind 只允许 product/text/logo/person，不输出其它字段。`),
		{Role: schema.User, MultiContent: []schema.ChatMessagePart{{Type: schema.ChatMessagePartTypeText, Text: "定位这张图中的商品和广告文字；如果画面里有人物或人体局部，一并标出 person。"}, {Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(content)}}}},
	})
	if err != nil {
		return review, fmt.Errorf("构图检查失败: %w", sanitizeVisionModelError(err, vision))
	}
	if result == nil || strings.TrimSpace(result.Content) == "" {
		return review, fmt.Errorf("构图检查未返回结果，请重试")
	}
	if err := decodeStrictJSON(result.Content, '{', '}', &review); err != nil {
		return review, fmt.Errorf("构图检查结果不完整，请重试: %w", err)
	}
	return review, validateLayoutReview(review)
}

func validateLayoutReview(r layoutReview) error {
	if len(r.Elements) == 0 || len(r.Elements) > 64 {
		return fmt.Errorf("元素定位缺少商品与文字边界")
	}
	products, texts := 0, 0
	for _, e := range r.Elements {
		if e.X < 0 || e.X > 1000 || e.Y < 0 || e.Y > 1000 || e.W <= 0 || e.W > 1000 || e.H <= 0 || e.H > 1000 || e.X+e.W > 1000 || e.Y+e.H > 1000 {
			return fmt.Errorf("构图检查返回越界区域")
		}
		switch e.Kind {
		case "product":
			products++
		case "text":
			texts++
		case "logo":
		case "person":
			return errExtraPerson
		default:
			return fmt.Errorf("元素定位返回未知元素")
		}
	}
	if products == 0 || texts == 0 {
		return fmt.Errorf("元素定位未能确认商品与文案区域")
	}
	return nil
}

func elementRect(e layoutElement) image.Rectangle {
	return image.Rect(e.X*1536/1000, e.Y*1536/1000, (e.X+e.W)*1536/1000, (e.Y+e.H)*1536/1000)
}

func visibleBounds(src image.Image) image.Rectangle {
	b := src.Bounds()
	visible := image.Rectangle{}
	alphaAt := func(x, y int) uint8 {
		_, _, _, alpha := src.At(x, y).RGBA()
		return uint8(alpha >> 8)
	}
	// Decoded PNG layers are NRGBA/RGBA; read alpha straight from Pix instead of
	// going through the interface for every pixel of a multi-megapixel source.
	switch img := src.(type) {
	case *image.NRGBA:
		alphaAt = func(x, y int) uint8 { return img.Pix[img.PixOffset(x, y)+3] }
	case *image.RGBA:
		alphaAt = func(x, y int) uint8 { return img.Pix[img.PixOffset(x, y)+3] }
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		left, right := -1, -1
		for x := b.Min.X; x < b.Max.X; x++ {
			if alphaAt(x, y) > 12 {
				if left < 0 {
					left = x
				}
				right = x + 1
			}
		}
		if left >= 0 {
			visible = visible.Union(image.Rect(left, y, right, y+1))
		}
	}
	return visible
}

func sourceVisibleBounds(src image.Image) image.Rectangle {
	if visible := visibleBounds(src); !visible.Empty() {
		return visible
	}
	return src.Bounds()
}

func scaledLayerSlot(src image.Image, scale float64, visibleMin image.Point) image.Rectangle {
	b := src.Bounds()
	visible := sourceVisibleBounds(src)
	width := max(1, int(math.Round(float64(b.Dx())*scale)))
	height := max(1, int(math.Round(float64(b.Dy())*scale)))
	x := visibleMin.X - int(math.Round(float64(visible.Min.X-b.Min.X)*scale))
	y := visibleMin.Y - int(math.Round(float64(visible.Min.Y-b.Min.Y)*scale))
	return image.Rect(x, y, x+width, y+height)
}

func fittedVisibleRect(src image.Image, slot image.Rectangle) image.Rectangle {
	b := src.Bounds()
	return fittedVisibleRectFromBounds(b, sourceVisibleBounds(src), fittedLayerRect(src, slot))
}

func fittedVisibleRectFromBounds(source, visible, fitted image.Rectangle) image.Rectangle {
	minX := fitted.Min.X + int(math.Round(float64(visible.Min.X-source.Min.X)*float64(fitted.Dx())/float64(max(1, source.Dx()))))
	minY := fitted.Min.Y + int(math.Round(float64(visible.Min.Y-source.Min.Y)*float64(fitted.Dy())/float64(max(1, source.Dy()))))
	maxX := fitted.Min.X + int(math.Round(float64(visible.Max.X-source.Min.X)*float64(fitted.Dx())/float64(max(1, source.Dx()))))
	maxY := fitted.Min.Y + int(math.Round(float64(visible.Max.Y-source.Min.Y)*float64(fitted.Dy())/float64(max(1, source.Dy()))))
	return image.Rect(minX, minY, maxX, maxY)
}

// placeEndorsement honors the decided side and target visible height. The
// portrait bottom is always the canvas bottom: a half-body crop pinned above
// bottom copy shows its cut edge, and no drawn bar can be relied on to hide it.
// Shrinking only lowers the head. Aesthetic overlap never discards a usable
// generated image; it is recorded so the card can warn.
func (layers *lockedLayers) placeEndorsement(layout endorsementLayout, review layoutReview) (endorsementPlacement, error) {
	var none endorsementPlacement
	if len(review.Elements) > 0 {
		if err := validateLayoutReview(review); err != nil {
			return none, err
		}
	}
	if layout.Side != "left" && layout.Side != "right" {
		return none, fmt.Errorf("代言人版面侧向无效: %s", layout.Side)
	}
	portraitVisible := sourceVisibleBounds(layers.portrait)
	signatureVisible := sourceVisibleBounds(layers.signature)
	if portraitVisible.Empty() || signatureVisible.Empty() {
		return none, fmt.Errorf("代言人或签名缺少可见轮廓")
	}
	const bottom = endorsementCanvasSize
	occupied := make([]image.Rectangle, 0, len(review.Elements))
	for _, e := range review.Elements {
		occupied = append(occupied, elementRect(e).Inset(-24))
	}
	bestScore := math.Inf(1)
	best := none
	start := clampRatio(layout.HeightRatio, 0.50, 0.85)
	for ratio := start; ratio >= 0.50-0.0001; ratio -= 0.02 {
		visibleHeight := int(math.Round(ratio * endorsementCanvasSize))
		portraitTop := bottom - visibleHeight
		portraitScale := float64(visibleHeight) / float64(portraitVisible.Dy())
		portraitVisibleWidth := max(1, int(math.Round(float64(portraitVisible.Dx())*portraitScale)))
		portraitX := 24
		if layout.Side == "right" {
			portraitX = 1512 - portraitVisibleWidth
		}
		portraitSlot := scaledLayerSlot(layers.portrait, portraitScale, image.Pt(portraitX, portraitTop))

		signatureHeight := max(1, int(math.Round(float64(visibleHeight)*0.30)))
		signatureScale := float64(signatureHeight) / float64(signatureVisible.Dy())
		signatureWidth := max(1, int(math.Round(float64(signatureVisible.Dx())*signatureScale)))
		signatureTop := portraitTop + int(math.Round(float64(visibleHeight)*0.15))
		signatureX := portraitX - 32 - signatureWidth
		if layout.Side == "right" {
			signatureX = portraitX + portraitVisibleWidth + 32
		}
		signatureSlot := scaledLayerSlot(layers.signature, signatureScale, image.Pt(signatureX, signatureTop))
		candidate := endorsementPlacement{Portrait: portraitSlot, Signature: signatureSlot, Corner: layout.Side, HeightRatio: ratio}
		portraitArea := fittedVisibleRectFromBounds(layers.portrait.Bounds(), portraitVisible, fittedLayerRect(layers.portrait, candidate.Portrait))
		signatureArea := fittedVisibleRectFromBounds(layers.signature.Bounds(), signatureVisible, fittedLayerRect(layers.signature, candidate.Signature))
		groupArea := portraitArea.Union(signatureArea)
		dx := 24 - groupArea.Min.X
		if layout.Side == "right" {
			dx = 1512 - groupArea.Max.X
		}
		candidate.Portrait = candidate.Portrait.Add(image.Pt(dx, 0))
		candidate.Signature = candidate.Signature.Add(image.Pt(dx, 0))
		portraitArea = portraitArea.Add(image.Pt(dx, 0))
		signatureArea = signatureArea.Add(image.Pt(dx, 0))
		if len(review.Elements) == 0 {
			return layers.finalizeEndorsementPlacement(candidate), nil
		}
		blocked := false
		for _, area := range occupied {
			if portraitArea.Overlaps(area) || signatureArea.Overlaps(area) {
				blocked = true
				break
			}
		}
		if !blocked {
			return layers.finalizeEndorsementPlacement(candidate), nil
		}
		score := placementOverlapScore(review, portraitArea, signatureArea)
		if score < bestScore {
			best, bestScore = candidate, score
		}
	}
	if !best.Portrait.Empty() {
		best = layers.finalizeEndorsementPlacement(best)
		best.Overlap = placementOverlapKinds(review, best.VisiblePortrait, fittedVisibleRect(layers.signature, best.Signature))
		return best, nil
	}
	return none, fmt.Errorf("无法计算代言人版面")
}

func (layers *lockedLayers) finalizeEndorsementPlacement(candidate endorsementPlacement) endorsementPlacement {
	result := layers.spaceSignature(candidate)
	result.VisiblePortrait = fittedVisibleRect(layers.portrait, result.Portrait)
	// Fitting and spacing round the silhouette by a pixel or two; close the gap
	// so the crop's cut edge is never a visible line above the canvas bottom.
	if dy := endorsementCanvasSize - result.VisiblePortrait.Max.Y; dy > 0 && dy <= 4 {
		result.Portrait = result.Portrait.Add(image.Pt(0, dy))
		result.Signature = result.Signature.Add(image.Pt(0, dy))
		result.VisiblePortrait = fittedVisibleRect(layers.portrait, result.Portrait)
	}
	result.HeightRatio = float64(result.VisiblePortrait.Dy()) / endorsementCanvasSize
	if result.Overlap == nil {
		result.Overlap = make([]string, 0)
	}
	return result
}

func placementOverlapKinds(review layoutReview, portrait, signature image.Rectangle) []string {
	overlapped := make(map[string]bool)
	for _, element := range review.Elements {
		area := elementRect(element).Inset(-24)
		if portrait.Overlaps(area) || signature.Overlaps(area) {
			overlapped[element.Kind] = true
		}
	}
	result := make([]string, 0, 3)
	for _, kind := range []string{"text", "product", "logo"} {
		if overlapped[kind] {
			result = append(result, kind)
		}
	}
	return result
}

func placementOverlapScore(review layoutReview, portrait, signature image.Rectangle) float64 {
	score := 0.0
	for _, e := range review.Elements {
		r := elementRect(e).Inset(-24)
		weight := 1.0
		if e.Kind == "text" || e.Kind == "logo" {
			weight = 3
		}
		for _, slot := range []image.Rectangle{portrait, signature} {
			i := slot.Intersect(r)
			score += weight * float64(i.Dx()*i.Dy()) / float64(max(1, r.Dx()*r.Dy()))
		}
	}
	return score
}

func fittedLayerRect(src image.Image, slot image.Rectangle) image.Rectangle {
	w, h := containedLayerSize(src.Bounds(), slot)
	return image.Rect(0, 0, w, h).Add(image.Pt(slot.Min.X+(slot.Dx()-w)/2, slot.Min.Y+(slot.Dy()-h)/2))
}
func layerOpaqueAt(src image.Image, slot image.Rectangle, x, y int) bool {
	r := fittedLayerRect(src, slot)
	if !image.Pt(x, y).In(r) {
		return false
	}
	b := src.Bounds()
	_, _, _, a := src.At(b.Min.X+(x-r.Min.X)*b.Dx()/r.Dx(), b.Min.Y+(y-r.Min.Y)*b.Dy()/r.Dy()).RGBA()
	return a > 3276
}
