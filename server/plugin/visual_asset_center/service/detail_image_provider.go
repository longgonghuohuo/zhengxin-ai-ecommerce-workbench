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

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/aimedia"
)

const maxGeneratedDetailImageBytes = 20 * 1024 * 1024

type detailImageInput struct {
	Content  []byte
	MIMEType string
	Filename string
}

type detailImageEditResponse struct {
	Data []struct {
		Base64JSON string `json:"b64_json"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func validateDetailImageModel(imageModel mmModel.Model) error {
	if strings.TrimSpace(imageModel.Name) == "" || strings.ToLower(strings.TrimSpace(imageModel.ModelType)) != mmModel.DefaultKeyImage {
		return fmt.Errorf("默认图片模型配置无效")
	}
	if !aimedia.SupportsGPTImageEditProtocol(imageModel.Name, imageModel.Provider.Type) {
		return fmt.Errorf("当前图片模型供应商不支持多参考图编辑协议: %s", imageModel.Provider.Type)
	}
	if strings.TrimSpace(imageModel.Provider.BaseUrl) == "" || strings.TrimSpace(imageModel.Provider.ApiKey) == "" {
		return fmt.Errorf("图片模型 BaseURL 或 API Key 未配置")
	}
	return nil
}

func generateDetailImage(ctx context.Context, imageModel mmModel.Model, inputs []detailImageInput, prompt string) ([]byte, string, error) {
	if err := validateDetailImageModel(imageModel); err != nil {
		return nil, "", err
	}
	if len(inputs) < 2 || len(inputs) > 7 {
		return nil, "", fmt.Errorf("详情图生成输入数量必须为 2-7 张")
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for index, input := range inputs {
		if len(input.Content) == 0 || len(input.Content) > maxGeneratedDetailImageBytes {
			return nil, "", fmt.Errorf("第 %d 张输入图片为空或超过 20MB", index+1)
		}
		if !supportedDetailImageMIME(input.MIMEType) {
			return nil, "", fmt.Errorf("第 %d 张输入图片类型不支持: %s", index+1, input.MIMEType)
		}
		filename := filepath.Base(input.Filename)
		if filename == "." || filename == "" {
			filename = fmt.Sprintf("input-%d%s", index+1, detailImageExtension(input.MIMEType))
		}
		part, err := writer.CreateFormFile("image[]", filename)
		if err != nil {
			return nil, "", fmt.Errorf("创建第 %d 张图片字段失败: %w", index+1, err)
		}
		if _, err := part.Write(input.Content); err != nil {
			return nil, "", fmt.Errorf("写入第 %d 张图片失败: %w", index+1, err)
		}
	}
	for key, value := range map[string]string{"model": imageModel.Name, "prompt": aimedia.WithoutVisibleAIMark(prompt), "n": "1", "size": "1024x1536"} {
		if err := writer.WriteField(key, value); err != nil {
			return nil, "", fmt.Errorf("写入生图参数失败: field=%s: %w", key, err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("关闭生图请求失败: %w", err)
	}
	endpoint := strings.TrimRight(imageModel.Provider.BaseUrl, "/") + "/images/edits"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, "", fmt.Errorf("创建图片模型请求失败: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+imageModel.Provider.ApiKey)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := (&http.Client{Timeout: 5 * time.Minute}).Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("图片模型请求失败: %w", err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, maxGeneratedDetailImageBytes*2+1))
	if err != nil {
		return nil, "", fmt.Errorf("读取图片模型响应失败: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, "", fmt.Errorf("图片模型返回 HTTP %d: %s", response.StatusCode, trimText(string(content), 500))
	}
	var result detailImageEditResponse
	if err := json.Unmarshal(content, &result); err != nil {
		return nil, "", fmt.Errorf("解析图片模型响应失败: %w", err)
	}
	if result.Error != nil {
		return nil, "", fmt.Errorf("图片模型返回错误: %s", trimText(result.Error.Message, 500))
	}
	if len(result.Data) == 0 || result.Data[0].Base64JSON == "" {
		return nil, "", fmt.Errorf("图片模型未返回 b64_json；不接受不受控远程URL")
	}
	generated, err := base64.StdEncoding.DecodeString(result.Data[0].Base64JSON)
	if err != nil {
		return nil, "", fmt.Errorf("解码生成图失败: %w", err)
	}
	if len(generated) == 0 || len(generated) > maxGeneratedDetailImageBytes {
		return nil, "", fmt.Errorf("生成图为空或超过20MB")
	}
	mimeType := http.DetectContentType(generated)
	if !supportedDetailImageMIME(mimeType) {
		return nil, "", fmt.Errorf("图片模型返回了不支持的文件类型: %s", mimeType)
	}
	return generated, mimeType, nil
}

func supportedDetailImageMIME(value string) bool {
	return value == "image/jpeg" || value == "image/png" || value == "image/webp"
}

func detailImageExtension(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}
