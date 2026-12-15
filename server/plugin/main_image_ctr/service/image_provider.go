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

const maxGeneratedImageBytes = 20 * 1024 * 1024

type imageEditResponse struct {
	Data []struct {
		Base64JSON string `json:"b64_json"`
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
		return fmt.Errorf("当前图片模型供应商不支持参考图编辑协议: %s", imageModel.Provider.Type)
	}
	if strings.TrimSpace(imageModel.Provider.BaseUrl) == "" || strings.TrimSpace(imageModel.Provider.ApiKey) == "" {
		return fmt.Errorf("图片模型 BaseURL 或 API Key 未配置")
	}
	return nil
}

func generateImageEdit(ctx context.Context, imageModel mmModel.Model, source []byte, sourceMIME, prompt string) ([]byte, string, error) {
	if err := validateImageEditModel(imageModel); err != nil {
		return nil, "", err
	}
	if len(source) == 0 || len(source) > maxGeneratedImageBytes {
		return nil, "", fmt.Errorf("参考图为空或超过 20MB")
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := "source" + extensionForMIME(sourceMIME)
	part, err := writer.CreateFormFile("image", filepath.Base(filename))
	if err != nil {
		return nil, "", fmt.Errorf("创建参考图字段失败: %w", err)
	}
	if _, err := part.Write(source); err != nil {
		return nil, "", fmt.Errorf("写入参考图失败: %w", err)
	}
	fields := map[string]string{
		"model": imageModel.Name, "prompt": aimedia.WithoutVisibleAIMark(prompt), "n": "1", "size": "1024x1024",
	}
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, "", fmt.Errorf("写入生图参数失败: %w", err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("关闭生图请求失败: %w", err)
	}

	endpoint := strings.TrimRight(imageModel.Provider.BaseUrl, "/") + "/images/edits"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, "", fmt.Errorf("创建生图请求失败: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+imageModel.Provider.ApiKey)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	client := &http.Client{Timeout: 4 * time.Minute}
	response, err := client.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("图片模型请求失败: %w", err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, maxGeneratedImageBytes*2+1))
	if err != nil {
		return nil, "", fmt.Errorf("读取图片模型响应失败: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, "", fmt.Errorf("图片模型返回 HTTP %d: %s", response.StatusCode, trimText(string(content), 500))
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
	if mimeType != "image/jpeg" && mimeType != "image/png" && mimeType != "image/webp" {
		return nil, "", fmt.Errorf("图片模型返回了不支持的文件类型: %s", mimeType)
	}
	return generated, mimeType, nil
}
