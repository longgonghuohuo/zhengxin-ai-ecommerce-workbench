package service

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	xdraw "golang.org/x/image/draw"
)

const mainImageOutputSize = 1024

func validateSquareMainImage(content []byte, mimeType string) error {
	if err := validateImageBytes(content, mimeType); err != nil {
		return err
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("读取模型图片尺寸失败: %w", err)
	}
	if config.Width != config.Height {
		return fmt.Errorf("图片服务未按1024×1024返回正方形结果（实际%d×%d），本次未继续分析或合成，请重新生成", config.Width, config.Height)
	}
	return nil
}

// normalizeMainImageOutput runs after all original layers have been composed.
// Scale the complete square, preserving every layer's relative geometry.
func normalizeMainImageOutput(content []byte, mimeType string) ([]byte, error) {
	src, err := decodeCompositionImage(content, mimeType)
	if err != nil {
		return nil, fmt.Errorf("读取最终主图失败: %w", err)
	}
	bounds := src.Bounds()
	if bounds.Dx() != bounds.Dy() {
		return nil, fmt.Errorf("模型返回 %d×%d 非正方形主图，无法在保持完整格式的同时输出 1024×1024；本次结果未保存，也不会自动重试", bounds.Dx(), bounds.Dy())
	}
	dst := image.NewNRGBA(image.Rect(0, 0, mainImageOutputSize, mainImageOutputSize))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, xdraw.Src, nil)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, fmt.Errorf("编码 1024×1024 主图失败: %w", err)
	}
	return out.Bytes(), nil
}
