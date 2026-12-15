package service

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
)

const (
	maxOutputEdge      = 3840
	minOutputPixels    = 655360
	maxOutputPixels    = 8294400
	outputSizeMultiple = 16
	minOutputRatio     = 1.0 / 3.0
	maxOutputRatio     = 3.0
)

// BuildImageEditMultipart 构造 /images/edits 的 multipart 请求体。
// 输入数量下限为 1：服装提取这类操作只有一张源图，
// 而复刻类操作会给到多张，故上限交给 MaxImageInputs。
func BuildImageEditMultipart(modelName string, inputs []ImageInput, prompt string, outputWidth, outputHeight int) ([]byte, string, error) {
	if strings.TrimSpace(modelName) == "" {
		return nil, "", fmt.Errorf("图片模型名称为空")
	}
	if strings.TrimSpace(prompt) == "" {
		return nil, "", fmt.Errorf("生图提示词为空")
	}
	if err := ValidateOutputSize(outputWidth, outputHeight); err != nil {
		return nil, "", err
	}
	if len(inputs) < 1 || len(inputs) > MaxImageInputs {
		return nil, "", fmt.Errorf("图片编辑输入数量必须为 1-%d 张，当前 %d 张", MaxImageInputs, len(inputs))
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for index, input := range inputs {
		if len(input.Content) == 0 || len(input.Content) > MaxImageBytes {
			return nil, "", fmt.Errorf("第 %d 张输入图片为空或超过 20MB", index+1)
		}
		if !IsSupportedImageMIME(input.MIMEType) {
			return nil, "", fmt.Errorf("第 %d 张输入图片类型不支持: %s", index+1, input.MIMEType)
		}
		filename := filepath.Base(input.Filename)
		if filename == "." || filename == "" || filename == string(filepath.Separator) {
			filename = fmt.Sprintf("input-%d%s", index+1, ExtensionForMIME(input.MIMEType))
		}
		part, err := writer.CreateFormFile("image[]", filename)
		if err != nil {
			return nil, "", fmt.Errorf("创建第 %d 张图片字段失败: %w", index+1, err)
		}
		if _, err := part.Write(input.Content); err != nil {
			return nil, "", fmt.Errorf("写入第 %d 张图片失败: %w", index+1, err)
		}
	}
	fields := map[string]string{
		"model":  modelName,
		"prompt": prompt,
		"n":      "1",
		"size":   fmt.Sprintf("%dx%d", outputWidth, outputHeight),
	}
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, "", fmt.Errorf("写入生图参数失败: field=%s: %w", key, err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("关闭生图请求失败: %w", err)
	}
	return body.Bytes(), writer.FormDataContentType(), nil
}

// ValidateOutputSize 校验请求的输出尺寸是否落在图片模型支持的范围内。
func ValidateOutputSize(width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("图片输出尺寸必须为正数: %dx%d", width, height)
	}
	if width%outputSizeMultiple != 0 || height%outputSizeMultiple != 0 {
		return fmt.Errorf("图片输出尺寸必须为 %d 像素倍数: %dx%d", outputSizeMultiple, width, height)
	}
	if width > maxOutputEdge || height > maxOutputEdge {
		return fmt.Errorf("图片输出单边不得超过 %d 像素: %dx%d", maxOutputEdge, width, height)
	}
	pixels := width * height
	if pixels < minOutputPixels || pixels > maxOutputPixels {
		return fmt.Errorf("图片输出总像素超出支持范围: %dx%d", width, height)
	}
	ratio := float64(width) / float64(height)
	if ratio < minOutputRatio || ratio > maxOutputRatio {
		return fmt.Errorf("图片输出比例超出支持范围 1:3-3:1: %dx%d", width, height)
	}
	return nil
}
