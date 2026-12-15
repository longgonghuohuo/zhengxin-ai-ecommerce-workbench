package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/aimedia"
)

const maxGeneratedImageBytes = 20 * 1024 * 1024

type imageInput struct {
	Content  []byte
	MIMEType string
	Filename string
}

type imageEditResponse struct {
	Data []struct {
		Base64JSON string `json:"b64_json"`
		URL        string `json:"url"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func validateImageEditModel(imageModel mmModel.Model) error {
	if strings.TrimSpace(imageModel.Name) == "" {
		return fmt.Errorf("默认图片模型名称为空")
	}
	if strings.ToLower(strings.TrimSpace(imageModel.ModelType)) != mmModel.DefaultKeyImage {
		return fmt.Errorf("默认图片模型类型必须为 image")
	}
	if !aimedia.SupportsGPTImageEditProtocol(imageModel.Name, imageModel.Provider.Type) {
		return fmt.Errorf("当前图片模型供应商不支持图片编辑协议: %s", imageModel.Provider.Type)
	}
	if strings.TrimSpace(imageModel.Provider.BaseUrl) == "" || strings.TrimSpace(imageModel.Provider.ApiKey) == "" {
		return fmt.Errorf("图片模型 BaseURL 或 API Key 未配置")
	}
	return nil
}

func generateImageEdit(ctx context.Context, imageModel mmModel.Model, inputs []imageInput, prompt string) ([]byte, string, error) {
	if err := validateImageEditModel(imageModel); err != nil {
		return nil, "", err
	}
	body, contentType, err := buildImageEditMultipart(imageModel.Name, inputs, prompt)
	if err != nil {
		return nil, "", err
	}
	endpoint := strings.TrimRight(imageModel.Provider.BaseUrl, "/") + "/images/edits"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, "", fmt.Errorf("创建图片模型请求失败: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+imageModel.Provider.ApiKey)
	request.Header.Set("Content-Type", contentType)
	response, err := (&http.Client{Timeout: 6 * time.Minute}).Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("图片模型请求失败: %w", err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, maxGeneratedImageBytes*2+1))
	if err != nil {
		return nil, "", fmt.Errorf("读取图片模型响应失败: %w", err)
	}
	return decodeImageEditResponse(response.StatusCode, content)
}

func buildImageEditMultipart(modelName string, inputs []imageInput, prompt string) ([]byte, string, error) {
	if strings.TrimSpace(modelName) == "" || strings.TrimSpace(prompt) == "" {
		return nil, "", fmt.Errorf("图片模型名称或提示词为空")
	}
	// 买家秀只吃商品图，1 张即可成立；上限就是商品图上限。
	if len(inputs) < 1 || len(inputs) > model.MaxProductImages {
		return nil, "", fmt.Errorf("图片编辑输入数量必须为 1-%d 张", model.MaxProductImages)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for index, input := range inputs {
		if len(input.Content) == 0 || len(input.Content) > maxGeneratedImageBytes {
			return nil, "", fmt.Errorf("第 %d 张输入图片为空或超过 20MB", index+1)
		}
		if !isSupportedImageMIME(input.MIMEType) {
			return nil, "", fmt.Errorf("第 %d 张输入图片类型不支持: %s", index+1, input.MIMEType)
		}
		filename := filepath.Base(input.Filename)
		if filename == "." || filename == "" {
			filename = fmt.Sprintf("input-%d%s", index+1, extensionForMIME(input.MIMEType))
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
		"model": modelName, "prompt": prompt, "n": "1",
		"size": fmt.Sprintf("%dx%d", model.OutputWidth, model.OutputHeight),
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

func decodeImageEditResponse(statusCode int, content []byte) ([]byte, string, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, "", fmt.Errorf("图片模型返回 HTTP %d: %s", statusCode, trimText(string(content), 500))
	}
	var result imageEditResponse
	if err := json.Unmarshal(content, &result); err != nil {
		return nil, "", fmt.Errorf("解析图片模型响应失败: %w", err)
	}
	if result.Error != nil {
		return nil, "", fmt.Errorf("图片模型返回错误: %s", trimText(result.Error.Message, 500))
	}
	if len(result.Data) == 0 || result.Data[0].Base64JSON == "" {
		return nil, "", fmt.Errorf("图片模型未返回 b64_json；当前插件不接受不受控远程 URL")
	}
	generated, err := base64.StdEncoding.DecodeString(result.Data[0].Base64JSON)
	if err != nil {
		return nil, "", fmt.Errorf("解码生成图失败: %w", err)
	}
	if len(generated) == 0 || len(generated) > maxGeneratedImageBytes {
		return nil, "", fmt.Errorf("生成图为空或超过 20MB")
	}
	mimeType := http.DetectContentType(generated)
	if !isSupportedImageMIME(mimeType) {
		return nil, "", fmt.Errorf("图片模型返回了不支持的文件类型: %s", mimeType)
	}
	return generated, mimeType, nil
}

func isSupportedImageMIME(value string) bool {
	return value == "image/jpeg" || value == "image/png" || value == "image/webp"
}

func extensionForMIME(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}
