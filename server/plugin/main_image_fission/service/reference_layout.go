package service

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
)

// Detection describes visible layout only; never identifies a person or reads a
// replacement name. Uploaded original assets always take precedence.
type referenceLayout struct {
	Confidence  float64        `json:"confidence"`
	HasPortrait *bool          `json:"has_portrait"`
	HasIdentity *bool          `json:"has_identity"`
	Portrait    *layoutElement `json:"portrait"`
	Identity    *layoutElement `json:"identity"`
}

func validNormalizedBox(e layoutElement) bool {
	return e.X >= 0 && e.X <= 1000 && e.Y >= 0 && e.Y <= 1000 && e.W > 0 && e.W <= 1000 && e.H > 0 && e.H <= 1000 && e.X+e.W <= 1000 && e.Y+e.H <= 1000
}
func validateReferenceLayout(r *referenceLayout) error {
	if r == nil || math.IsNaN(r.Confidence) || r.Confidence < .85 || r.Confidence > 1 || r.HasPortrait == nil || r.HasIdentity == nil {
		return fmt.Errorf("参考图的代言组合位置未能可靠识别，请使用清晰完整的商品卡")
	}
	for _, p := range []struct {
		has  bool
		e    *layoutElement
		kind string
	}{{*r.HasPortrait, r.Portrait, "person"}, {*r.HasIdentity, r.Identity, "signature"}} {
		if p.has {
			if p.e == nil || !validNormalizedBox(*p.e) || p.e.Kind != p.kind {
				return fmt.Errorf("参考图的代言组合边界不完整")
			}
		} else if p.e != nil {
			return fmt.Errorf("参考图代言素材检测结果不一致")
		}
	}
	return nil
}

func normalizeReferenceTemplate(r *referenceLayout, require bool) (*referenceLayout, error) {
	if err := validateReferenceLayout(r); err != nil {
		if require {
			return nil, err
		}
		return nil, nil
	}
	if !require && !r.complete() && (r.Portrait != nil || r.Identity != nil) {
		return nil, nil
	}
	return r, nil
}
func (r *referenceLayout) complete() bool {
	return r != nil && r.HasPortrait != nil && *r.HasPortrait && r.HasIdentity != nil && *r.HasIdentity
}
func (r *referenceLayout) groupRect() image.Rectangle {
	rect := image.Rectangle{}
	for _, e := range []*layoutElement{r.Portrait, r.Identity} {
		if e != nil {
			rect = rect.Union(elementRect(*e))
		}
	}
	return rect.Inset(-12).Intersect(image.Rect(0, 0, 1536, 1536))
}

const referenceLayoutInstructions = `
【参考图人物区域定位】仅定位实际存在的人物姓名签名组合，不预设双产品区、侧边信息区或底部条。完整构图、场景和文案由前述客观分析记录。不要辨认人物身份或猜写姓名。
填充上述唯一 JSON 对象中的 template 字段，根据可见画面定位人物以及姓名/签名的完整组合区域。姓名和签名必须作为一个完整图片区域，不拆分文字或重写。坐标为全图0–1000，框包括全部可见内容和少量边距。不能确定时confidence低于0.85，不要猜。没有人物或身份信息则对应has=false、框为null。
有对应内容时将 has_portrait/has_identity 设为 true，并在 portrait/identity 中填写 kind、x、y、w、h；kind 分别使用 person/signature。示例中的 false/null 仅表示缺席，必须按可见画面更新。只返回一个包含全部分析字段与 template 的完整 JSON 对象，不得在对象外追加 template、第二个对象、说明或标点。
`

func templatePrompt(r *referenceLayout, hasGroup bool) string {
	if !hasGroup {
		return "用户未上传代言素材且参考图没有完整代言组合：沿用无人物商品卡格式，不添加人物、姓名或签名，也不为代言人预留空白区域。"
	}
	if r == nil {
		return ""
	}
	if r.Portrait == nil && r.Identity == nil {
		return "参考图尚未包含代言人：按完整 BUV 商品卡模式补入左下角或右下角的原始人物与姓名签名组，保持其它信息区层级。"
	}
	b := r.groupRect()
	return fmt.Sprintf("沿用参考图已成立的完整商品卡格式与代言组合位置。人物和姓名签名由程序原图保留，图片模型不要生成。组合区域位于全图1536坐标 (%d,%d)–(%d,%d)，此处只画与周围及参考图连续的原背景，不放产品、文案或额外人物；主体与签名位置、比例、边距、底部条和信息区均保持参考格式。", b.Min.X, b.Min.Y, b.Max.X, b.Max.Y)
}
func (layers *lockedLayers) referencePlacement(r *referenceLayout) (endorsementPlacement, error) {
	if err := validateReferenceLayout(r); err != nil {
		return endorsementPlacement{}, err
	}
	if !r.complete() {
		return endorsementPlacement{}, fmt.Errorf("参考图未包含完整的代言组合")
	}
	p, s := elementRect(*r.Portrait), elementRect(*r.Identity)
	corner := "left"
	if p.Min.X+p.Dx()/2 > 768 {
		corner = "right"
	}
	return endorsementPlacement{Portrait: p, Signature: s, Corner: corner}, nil
}

// Remove detected identity pixels from the image-model reference. We retain the
// original bytes server-side for composition, so the provider cannot redraw them.
// The block is extended to the bottom edge because the composed portrait bleeds
// off the canvas; a footer under the reference person must not be learned.
func maskReferenceIdentity(raw []byte, mime string, r *referenceLayout) ([]byte, error) {
	src, err := decodeCompositionImage(raw, mime)
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	draw.Draw(dst, b, src, b.Min, draw.Src)
	g := r.groupRect()
	slot := image.Rect(g.Min.X*b.Dx()/1536, g.Min.Y*b.Dy()/1536, (g.Max.X*b.Dx()+1535)/1536, b.Max.Y).Intersect(b)
	draw.Draw(dst, slot, image.NewUniform(color.NRGBA{215, 232, 219, 255}), image.Point{}, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, fmt.Errorf("保存参考图保护区域失败: %w", err)
	}
	return out.Bytes(), nil
}

type referenceGroup struct {
	source image.Image
	rect   image.Rectangle
}

func prepareReferenceGroup(raw []byte, mime string, r *referenceLayout) (*referenceGroup, error) {
	if err := validateReferenceLayout(r); err != nil {
		return nil, err
	}
	if !r.complete() {
		return nil, fmt.Errorf("参考图缺少完整代言组合，请同时上传人物画像与姓名签名")
	}
	src, err := decodeCompositionImage(raw, mime)
	if err != nil {
		return nil, err
	}
	if src.Bounds().Dx() != src.Bounds().Dy() {
		return nil, fmt.Errorf("请使用方形完整商品卡，避免改变原格式")
	}
	dst := image.NewNRGBA(image.Rect(0, 0, 1536, 1536))
	fitLayer(dst, src, dst.Bounds())
	return &referenceGroup{source: dst, rect: r.groupRect()}, nil
}
func (g *referenceGroup) compose(raw []byte, mime string, review layoutReview) ([]byte, error) {
	src, err := decodeCompositionImage(raw, mime)
	if err != nil {
		return nil, err
	}
	if src.Bounds().Dx() != src.Bounds().Dy() {
		return nil, fmt.Errorf("成图比例不符合原商品卡格式")
	}
	dst := image.NewNRGBA(image.Rect(0, 0, 1536, 1536))
	fitLayer(dst, src, dst.Bounds())
	// Keep the original group even when background color or nearby elements differ.
	draw.Draw(dst, g.rect, g.source, g.rect.Min, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, fmt.Errorf("保存原代言组合失败: %w", err)
	}
	return out.Bytes(), nil
}
