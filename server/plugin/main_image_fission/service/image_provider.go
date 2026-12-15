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
	pluginutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/aimedia"
)

type imageInput struct {
	Content  []byte
	MIMEType string
	Filename string
	Role     string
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

func validateImageEditModel(value mmModel.Model) error {
	if strings.TrimSpace(value.Name) == "" || strings.ToLower(strings.TrimSpace(value.ModelType)) != mmModel.DefaultKeyImage {
		return fmt.Errorf("默认图片模型名称为空或类型不是 image")
	}
	if !aimedia.IsGPTImage25Model(value.Name) {
		return fmt.Errorf("默认图片模型必须为 GPT Image 2.5，当前为 %s", value.Name)
	}
	if !aimedia.SupportsGPTImageEditProtocol(value.Name, value.Provider.Type) {
		return fmt.Errorf("当前图片模型供应商不支持参考图编辑协议: %s", value.Provider.Type)
	}
	if strings.TrimSpace(value.Provider.BaseUrl) == "" || strings.TrimSpace(value.Provider.ApiKey) == "" {
		return fmt.Errorf("图片模型 BaseURL 或 API Key 未配置")
	}
	baseURL, err := pluginutils.ParsePublicHTTPURL(value.Provider.BaseUrl)
	if err != nil || baseURL.RawQuery != "" || baseURL.Fragment != "" {
		return fmt.Errorf("图片模型 BaseURL 无效或包含不安全的用户凭据")
	}
	return nil
}

func generateImageEdit(ctx context.Context, imageModel mmModel.Model, inputs []imageInput, prompt string, size string) ([]byte, string, error) {
	if err := validateImageEditModel(imageModel); err != nil {
		return nil, "", err
	}
	body, contentType, err := buildImageEditMultipart(imageModel.Name, inputs, prompt, size)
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
	client := newImageEditClient(9 * time.Minute)
	defer client.CloseIdleConnections()
	response, err := client.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("图片模型请求失败: %s", redactKnownSecret(err.Error(), imageModel.Provider.ApiKey))
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, maxSourceImageBytes*2+1))
	if err != nil {
		return nil, "", fmt.Errorf("读取图片模型响应失败: %w", err)
	}
	generated, mimeType, err := decodeImageEditResponse(response.StatusCode, content)
	if err != nil {
		return nil, "", fmt.Errorf("%s", redactKnownSecret(err.Error(), imageModel.Provider.ApiKey))
	}
	return generated, mimeType, nil
}

func buildImageEditMultipart(modelName string, inputs []imageInput, prompt string, size string) ([]byte, string, error) {
	if strings.TrimSpace(modelName) == "" || strings.TrimSpace(prompt) == "" {
		return nil, "", fmt.Errorf("图片模型名称或提示词为空")
	}
	if len(inputs) != 2 {
		return nil, "", fmt.Errorf("图片模型只接收产品和参考图两张素材；代言人及签名必须由服务端原图合成")
	}
	wantRoles := []string{"product", "reference"}
	for index := range inputs {
		if inputs[index].Role != wantRoles[index] {
			return nil, "", fmt.Errorf("第 %d 张参考图角色为 %s，期望 %s", index+1, inputs[index].Role, wantRoles[index])
		}
		if err := validateImageBytes(inputs[index].Content, inputs[index].MIMEType); err != nil {
			return nil, "", fmt.Errorf("%s 素材无效: %w", inputs[index].Role, err)
		}
	}
	if size != "1024x1024" {
		return nil, "", fmt.Errorf("不支持的图片尺寸: %s", size)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for index := range inputs {
		filename := filepath.Base(inputs[index].Filename)
		if filename == "." || filename == "" {
			filename = inputs[index].Role + extensionForMIME(inputs[index].MIMEType)
		}
		part, err := writer.CreateFormFile("image[]", filename)
		if err != nil {
			return nil, "", fmt.Errorf("创建第 %d 张参考图字段失败: %w", index+1, err)
		}
		if _, err := part.Write(inputs[index].Content); err != nil {
			return nil, "", fmt.Errorf("写入第 %d 张参考图失败: %w", index+1, err)
		}
	}
	for key, value := range map[string]string{"model": modelName, "prompt": aimedia.WithoutVisibleAIMark(squareCanvasPrompt(prompt)), "n": "1", "size": size} {
		if err := writer.WriteField(key, value); err != nil {
			return nil, "", fmt.Errorf("写入图片参数失败: field=%s: %w", key, err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("关闭图片请求失败: %w", err)
	}
	return body.Bytes(), writer.FormDataContentType(), nil
}

func decodeImageEditResponse(statusCode int, content []byte) ([]byte, string, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, "", fmt.Errorf("图片模型返回 HTTP %d: %s", statusCode, truncateRunes(string(content), 500))
	}
	var result imageEditResponse
	if err := json.Unmarshal(content, &result); err != nil {
		return nil, "", fmt.Errorf("解析图片模型响应失败: %w", err)
	}
	if result.Error != nil {
		return nil, "", fmt.Errorf("图片模型返回错误: %s", truncateRunes(result.Error.Message, 500))
	}
	if len(result.Data) == 0 || result.Data[0].Base64JSON == "" {
		return nil, "", fmt.Errorf("图片模型未返回 b64_json；插件不接收不受控远程 URL")
	}
	generated, err := base64.StdEncoding.DecodeString(result.Data[0].Base64JSON)
	if err != nil {
		return nil, "", fmt.Errorf("解码生成图失败: %w", err)
	}
	mimeType := http.DetectContentType(generated)
	if err := validateImageBytes(generated, mimeType); err != nil {
		return nil, "", fmt.Errorf("图片模型返回的生成图无效: %w", err)
	}
	return generated, mimeType, nil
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

// 图生图必须走 HTTP/1.1：并发请求被复用到同一条 h2 连接上多路复用后，
// OpenAI 兼容网关在大体积 multipart 上传时会 RST_STREAM，整批任务一起挂
// （stream error: stream ID 35; INTERNAL_ERROR; received from peer）。
//
// 同步图生图在图片出完之前也不发响应头，所以响应头预算必须是整体超时而不是默认的 15 秒。
// 这两条连同 SSRF 防护都由 NewSafePublicImageEditClient 一并保证；
// 本函数保留成一层薄委托，让既有回归用例继续从这里取客户端。
func newImageEditClient(timeout time.Duration) *http.Client {
	return pluginutils.NewSafePublicImageEditClient(timeout)
}
