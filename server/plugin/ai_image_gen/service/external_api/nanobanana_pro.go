package external_api

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

type NanoBananaProGenerator struct {
	config config.Config
	logger *zap.Logger
}

func NewNanoBananaProGenerator(cfg config.Config, logger *zap.Logger) *NanoBananaProGenerator {
	return &NanoBananaProGenerator{config: cfg, logger: logger}
}

func (g *NanoBananaProGenerator) GetModelName() string {
	return "gemini-3-pro-image-preview"
}

func (g *NanoBananaProGenerator) Generate(req *ImageGenerateRequest) (*ImageGenerateResponse, error) {
	base := OpenAICompatV1Base(g.config.ApiURL)
	if base == "" {
		return nil, fmt.Errorf("nanobanana-pro 服务商未配置 API 地址(base_url)，请在「模型管理」为该模型的服务商配置 OpenAI 兼容网关地址")
	}
	cfg := openai.DefaultConfig(g.config.ApiKey)
	// go-openai 的 BaseURL 需要包含 /v1(官方默认 https://api.openai.com/v1)，裸域名会打到网关前端页。
	cfg.BaseURL = base
	cfg.HTTPClient = newDirectPaidProviderHTTPClient(180 * time.Second)
	client := openai.NewClientWithConfig(cfg)

	parts := []openai.ChatMessagePart{
		{Type: openai.ChatMessagePartTypeText, Text: req.Prompt},
	}

	for i, imgURL := range req.ImageUrls {
		b64, mime, err := g.fetchImageAsBase64(imgURL, req.PrivateContent)
		if err != nil {
			g.logger.Error("fetch image failed",
				zap.Int("imageIndex", i),
				zap.String("url", providerLogValue(req.PrivateContent, imgURL)),
				providerErrorField(req.PrivateContent, err))
			return nil, fmt.Errorf("获取第%d张图片失败 (%s): %v", i+1, imgURL, err)
		}
		parts = append(parts, openai.ChatMessagePart{
			Type: openai.ChatMessagePartTypeImageURL,
			ImageURL: &openai.ChatMessageImageURL{
				URL: fmt.Sprintf("data:%s;base64,%s", mime, b64),
			},
		})
		g.logger.Info("image fetched successfully",
			zap.Int("imageIndex", i),
			zap.String("url", providerLogValue(req.PrivateContent, imgURL)))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	boundary := NewImageProviderRequestBoundary(req)
	ctx = boundary.TraceContext(ctx)

	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: "gemini-3-pro-image-preview",
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, MultiContent: parts},
		},
	})
	if err != nil {
		wrapped := fmt.Errorf("nanobanana-pro request failed: %w", err)
		var apiErr *openai.APIError
		var requestErr *openai.RequestError
		if errors.As(err, &apiErr) {
			if boundaryErr := boundary.ConfirmResponse(); boundaryErr != nil {
				return nil, boundaryErr
			}
			if IsAmbiguousProviderHTTPStatus(apiErr.HTTPStatusCode) {
				return nil, ProviderOutcomeUnknown(wrapped)
			}
			return nil, wrapped
		}
		if errors.As(err, &requestErr) && requestErr.HTTPStatusCode > 0 {
			if boundaryErr := boundary.ConfirmResponse(); boundaryErr != nil {
				return nil, boundaryErr
			}
			if IsAmbiguousProviderHTTPStatus(requestErr.HTTPStatusCode) {
				return nil, ProviderOutcomeUnknown(wrapped)
			}
			return nil, wrapped
		}
		return nil, boundary.TransportError(wrapped)
	}
	if boundaryErr := boundary.ConfirmResponse(); boundaryErr != nil {
		return nil, boundaryErr
	}

	if len(resp.Choices) == 0 {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("nanobanana-pro returned no choices"))
	}

	content := resp.Choices[0].Message.Content
	images, err := g.extractAndUploadImages(content)
	if err != nil {
		return nil, ProviderOutcomeUnknown(err)
	}

	if len(images) == 0 {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("nanobanana-pro returned no images"))
	}

	return &ImageGenerateResponse{Images: images}, nil
}

func (g *NanoBananaProGenerator) fetchImageAsBase64(url string, privateContent bool) (string, string, error) {
	if err := ValidateRemoteAssetURL(url); err != nil {
		return "", "", fmt.Errorf("参考图地址不安全: %w", err)
	}
	client := NewSafeRemoteHTTPClient(60 * time.Second)
	resp, err := client.Get(url)
	if err != nil {
		return "", "", fmt.Errorf("HTTP请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("HTTP状态码错误: %d", resp.StatusCode)
	}

	data, err := ReadAllLimited(resp.Body, MaxRemoteImageBytes)
	if err != nil {
		return "", "", fmt.Errorf("读取响应失败: %v", err)
	}

	mime := resp.Header.Get("Content-Type")
	if mime == "" {
		mime = "image/png"
	}

	g.logger.Info("image downloaded",
		zap.String("url", providerLogValue(privateContent, url)),
		zap.Int("size", len(data)),
		zap.String("mime", mime))

	return base64.StdEncoding.EncodeToString(data), mime, nil
}

func (g *NanoBananaProGenerator) extractAndUploadImages(content string) ([]string, error) {
	pattern := regexp.MustCompile(`data:image/([^;]+);base64,([A-Za-z0-9+/=]+)`)
	matches := pattern.FindAllStringSubmatch(content, -1)

	var images []string
	for i, match := range matches {
		if len(match) < 3 {
			continue
		}
		ext := match[1]
		if strings.Contains(ext, "jpeg") {
			ext = "jpg"
		}

		imgData, err := DecodeBase64Limited(match[2], MaxRemoteGeneratedBytes)
		if err != nil {
			g.logger.Warn("decode base64 failed", zap.Error(err))
			continue
		}

		imgURL, err := g.uploadToQiniu(imgData, fmt.Sprintf("ai-gen/nanobanana-%d-%d.%s", time.Now().UnixNano(), i, ext))
		if err != nil {
			g.logger.Warn("upload image failed", zap.Error(err))
			continue
		}
		images = append(images, imgURL)
	}

	if len(images) == 0 && len(content) > 100 {
		if matched, _ := regexp.MatchString(`^[A-Za-z0-9+/=]+$`, strings.TrimSpace(content)); matched {
			imgData, err := DecodeBase64Limited(strings.TrimSpace(content), MaxRemoteGeneratedBytes)
			if err == nil {
				imgURL, err := g.uploadToQiniu(imgData, fmt.Sprintf("ai-gen/nanobanana-%d.png", time.Now().UnixNano()))
				if err == nil {
					images = append(images, imgURL)
				}
			}
		}
	}

	return images, nil
}

func (g *NanoBananaProGenerator) uploadToQiniu(data []byte, key string) (string, error) {
	putPolicy := storage.PutPolicy{Scope: global.GVA_CONFIG.Qiniu.Bucket}
	mac := qbox.NewMac(global.GVA_CONFIG.Qiniu.AccessKey, global.GVA_CONFIG.Qiniu.SecretKey)
	upToken := putPolicy.UploadToken(mac)

	cfg := &storage.Config{
		UseHTTPS:      global.GVA_CONFIG.Qiniu.UseHTTPS,
		UseCdnDomains: global.GVA_CONFIG.Qiniu.UseCdnDomains,
	}

	formUploader := storage.NewFormUploader(cfg)
	ret := storage.PutRet{}

	err := formUploader.Put(context.Background(), &ret, upToken, key, bytes.NewReader(data), int64(len(data)), nil)
	if err != nil {
		return "", err
	}

	return global.GVA_CONFIG.Qiniu.ImgPath + "/" + ret.Key, nil
}
