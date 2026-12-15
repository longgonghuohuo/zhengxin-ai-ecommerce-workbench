package service

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	xdraw "golang.org/x/image/draw"
)

const assetLockVersion = "original-reviewed-v1"

// Protected sources never enter a generative model. These decoded originals are
// kept separate until final composition; no crop, OCR, recolor or face editing.
type lockedLayers struct{ portrait, signature image.Image }

func decodeCompositionImage(content []byte, mime string) (image.Image, error) {
	if err := validateImageBytes(content, mime); err != nil {
		return nil, err
	}
	value, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("完整解码图片失败: %w", err)
	}
	return value, nil
}

// Decode both protected sources before a paid image request, including payload
// validation beyond DecodeConfig, so a truncated file cannot silently fall back.
func prepareLockedLayers(portrait []byte, portraitMIME string, signature []byte, signatureMIME string) (*lockedLayers, error) {
	p, err := decodeCompositionImage(portrait, portraitMIME)
	if err != nil {
		return nil, fmt.Errorf("代言人原图无法锁定，请更换清晰完整的原图: %w", err)
	}
	s, err := decodeCompositionImage(signature, signatureMIME)
	if err != nil {
		return nil, fmt.Errorf("签名原图无法锁定，请更换清晰完整的原图: %w", err)
	}
	if !hasTransparentSurround(p) || !hasTransparentSurround(s) {
		return nil, fmt.Errorf("新构图请使用透明底 PNG 肖像和签名，以免产生拼贴边框；已有完整主图可选择保留原版、局部微调")
	}
	return &lockedLayers{portrait: p, signature: s}, nil
}

// fitLayer contains the entire source in its own slot. It never stretches or
// crops; if no resizing is needed Draw preserves all source pixels exactly.
func containedLayerSize(b, slot image.Rectangle) (int, int) {
	width, height := slot.Dx(), slot.Dy()
	if int64(width)*int64(b.Dy()) > int64(height)*int64(b.Dx()) {
		width = max(1, int(int64(height)*int64(b.Dx())/int64(b.Dy())))
	} else {
		height = max(1, int(int64(width)*int64(b.Dy())/int64(b.Dx())))
	}
	return width, height
}

func fitLayer(dst draw.Image, src image.Image, slot image.Rectangle) image.Rectangle {
	b := src.Bounds()
	width, height := containedLayerSize(b, slot)
	r := image.Rect(0, 0, width, height).Add(image.Pt(slot.Min.X+(slot.Dx()-width)/2, slot.Min.Y+(slot.Dy()-height)/2))
	if width == b.Dx() && height == b.Dy() {
		draw.Draw(dst, r, src, b.Min, draw.Over)
	} else {
		xdraw.CatmullRom.Scale(dst, r, src, b, draw.Over, nil)
	}
	return r
}

func (layers *lockedLayers) compose(base []byte, mime string, placement endorsementPlacement) ([]byte, error) {
	main, err := decodeCompositionImage(base, mime)
	if err != nil {
		return nil, fmt.Errorf("主图无法合成: %w", err)
	}
	canvasBounds := image.Rect(0, 0, 1536, 1536)
	portraitVisible := fittedVisibleRect(layers.portrait, placement.Portrait)
	signatureVisible := fittedVisibleRect(layers.signature, placement.Signature)
	if !portraitVisible.In(canvasBounds) || !signatureVisible.In(canvasBounds) || portraitVisible.Empty() || signatureVisible.Empty() {
		return nil, fmt.Errorf("原图布局无效，已阻止合成")
	}
	if main.Bounds().Dx()*100/main.Bounds().Dy() < 98 || main.Bounds().Dx()*100/main.Bounds().Dy() > 102 {
		return nil, fmt.Errorf("主图比例偏离方形，无法安全应用构图检查")
	}
	canvas := image.NewRGBA(image.Rect(0, 0, 1536, 1536))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	// The entire square is one design. Original transparent layers sit together
	// in its lower-left foreground; never add a separate panel or flip the text.
	fitLayer(canvas, main, canvas.Bounds())
	fitLayer(canvas, layers.portrait, placement.Portrait)
	fitLayer(canvas, layers.signature, placement.Signature)
	var result bytes.Buffer
	if err := png.Encode(&result, canvas); err != nil {
		return nil, fmt.Errorf("保存原图合成 PNG 失败: %w", err)
	}
	return result.Bytes(), nil
}

// A solid rectangular source would visibly cover the design. Reject before the
// paid call rather than removing its background or changing the user's pixels.
func hasTransparentSurround(src image.Image) bool {
	b := src.Bounds()
	transparent, total := 0, 0
	for i := 0; i < 100; i++ {
		x := b.Min.X + i*(b.Dx()-1)/99
		y := b.Min.Y + i*(b.Dy()-1)/99
		for _, p := range []image.Point{{x, b.Min.Y}, {x, b.Max.Y - 1}, {b.Min.X, y}, {b.Max.X - 1, y}} {
			_, _, _, a := src.At(p.X, p.Y).RGBA()
			total++
			if a < 6554 {
				transparent++
			}
		}
	}
	return transparent*100 >= total*15
}
