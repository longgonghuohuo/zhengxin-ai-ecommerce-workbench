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

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	pluginutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/aimedia"
)

const maxGeneratedImageBytes = 20 * 1024 * 1024

// imageEditTimeout 覆盖一次同步出图的全过程；网关侧出一张图可达数分钟。
const imageEditTimeout = 9 * time.Minute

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
	if imageModel.Status != nil && !*imageModel.Status {
		return fmt.Errorf("默认图片模型已停用")
	}
	if imageModel.Provider.Status != nil && !*imageModel.Provider.Status {
		return fmt.Errorf("默认图片模型供应商已停用")
	}
	if !aimedia.IsGPTImage25Model(imageModel.Name) {
		return fmt.Errorf("亚马逊 Listing 插件要求默认图片模型为 GPT Image 2.5，当前为 %s", imageModel.Name)
	}
	if !aimedia.SupportsGPTImageEditProtocol(imageModel.Name, imageModel.Provider.Type) {
		return fmt.Errorf("当前图片模型供应商不支持参考图编辑协议: %s", imageModel.Provider.Type)
	}
	if strings.TrimSpace(imageModel.Provider.BaseUrl) == "" || strings.TrimSpace(imageModel.Provider.ApiKey) == "" {
		return fmt.Errorf("图片模型 BaseURL 或 API Key 未配置")
	}
	baseURL, err := pluginutils.ParsePublicHTTPURL(imageModel.Provider.BaseUrl)
	if err != nil || baseURL.RawQuery != "" || baseURL.Fragment != "" || baseURL.User != nil {
		return fmt.Errorf("图片模型 BaseURL 无效或包含不安全的用户凭据")
	}
	if baseURL.Scheme != "https" {
		return fmt.Errorf("图片模型 BaseURL 必须使用 HTTPS，避免泄露 API Key")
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
	// 图生图必须走 HTTP/1.1，且响应头预算要等于整体超时（同步出图在图片出完前不发响应头）。
	// 两条理由与 SSRF 防护一起收在 NewSafePublicImageEditClient 里。
	client := pluginutils.NewSafePublicImageEditClient(imageEditTimeout)
	defer client.CloseIdleConnections()
	response, err := client.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("图片模型请求失败: %w", redactModelError(err, imageModel.Provider.ApiKey, imageModel.Provider.ApiSecret))
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, maxGeneratedImageBytes*2+1))
	if err != nil {
		return nil, "", fmt.Errorf("读取图片模型响应失败: %w", err)
	}
	generated, mimeType, err := decodeImageEditResponse(response.StatusCode, content)
	if err != nil {
		return nil, "", redactModelError(err, imageModel.Provider.ApiKey, imageModel.Provider.ApiSecret)
	}
	return generated, mimeType, nil
}

func buildImageEditMultipart(modelName string, inputs []imageInput, prompt string) ([]byte, string, error) {
	if strings.TrimSpace(modelName) == "" || strings.TrimSpace(prompt) == "" {
		return nil, "", fmt.Errorf("图片模型名称或提示词为空")
	}
	if len(inputs) < 1 || len(inputs) > model.MaxProductImages+1 {
		return nil, "", fmt.Errorf("图片编辑输入数量必须为 1-%d 张", model.MaxProductImages+1)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for index, input := range inputs {
		if err := validateImageBytes(input.Content, input.MIMEType, maxSourceImageBytes); err != nil {
			return nil, "", fmt.Errorf("第 %d 张输入图片无效: %w", index+1, err)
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
		"model": modelName, "prompt": aimedia.WithoutVisibleAIMark(prompt), "n": "1",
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
	mimeType := http.DetectContentType(generated)
	if err := validateImageBytes(generated, mimeType, maxGeneratedImageBytes); err != nil {
		return nil, "", fmt.Errorf("图片模型返回的生成图无效: %w", err)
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
