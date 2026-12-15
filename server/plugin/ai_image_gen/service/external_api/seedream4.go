package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"go.uber.org/zap"
)

type Seedream4Generator struct {
	config    config.Config
	modelName string
	logger    *zap.Logger
}

func NewSeedream4Generator(cfg config.Config, modelName string, logger *zap.Logger) *Seedream4Generator {
	return &Seedream4Generator{config: cfg, modelName: modelName, logger: logger}
}

func (g *Seedream4Generator) GetModelName() string {
	return g.modelName
}

func (g *Seedream4Generator) Generate(req *ImageGenerateRequest) (*ImageGenerateResponse, error) {
	// doubao-seedream-4 要求像素 ≥ 3686400(≈1920x1920)，以下预设均满足该下限
	size := "2048x2048"
	switch req.AspectRatio {
	case "16:9":
		size = "2560x1440"
	case "9:16":
		size = "1440x2560"
	case "4:3":
		size = "2304x1728"
	case "3:4":
		size = "1728x2304"
	case "3:2":
		size = "2352x1568"
	case "2:3":
		size = "1568x2352"
	case "5:4":
		size = "2400x1920"
	case "4:5":
		size = "1920x2400"
		// 1:1 / 21:9 等未列举的：用默认 2048x2048(满足 doubao 像素下限)兜底，不报错
	}

	body := map[string]interface{}{
		"model":           g.modelName,
		"prompt":          req.Prompt,
		"size":            size,
		"response_format": "url",
		"watermark":       false,
	}

	if len(req.ImageUrls) > 0 {
		body["image"] = req.ImageUrls
	}

	bodyBytes, _ := json.Marshal(body)

	httpReq, requestErr := http.NewRequest("POST", g.config.ApiURL+"/images/generations", bytes.NewBuffer(bodyBytes))
	if requestErr != nil {
		return nil, fmt.Errorf("构造 seedream4 请求失败: %w", requestErr)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+g.config.ApiKey)

	client := newDirectPaidProviderHTTPClient(180 * time.Second)
	boundary := NewImageProviderRequestBoundary(req)
	httpReq = httpReq.WithContext(boundary.TraceContext(httpReq.Context()))
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, boundary.TransportError(fmt.Errorf("seedream4 request failed: %w", err))
	}
	if boundaryErr := boundary.ConfirmResponse(); boundaryErr != nil {
		_ = resp.Body.Close()
		return nil, boundaryErr
	}
	defer resp.Body.Close()

	respBody, readErr := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
	if readErr != nil {
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("读取 seedream4 拒绝响应失败(HTTP %d): %w", resp.StatusCode, readErr)
		}
		return nil, ProviderOutcomeUnknown(fmt.Errorf("读取 seedream4 响应失败: %w", readErr))
	}
	if resp.StatusCode != http.StatusOK {
		providerErr := fmt.Errorf("seedream4 error %d: %s", resp.StatusCode, ProviderResponseSnippet(respBody))
		if IsAmbiguousProviderHTTPStatus(resp.StatusCode) {
			return nil, ProviderOutcomeUnknown(providerErr)
		}
		return nil, providerErr
	}

	var result struct {
		Data []struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("decode response failed: %w", err))
	}

	if len(result.Data) == 0 {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("seedream4 returned no images"))
	}

	var images []string
	for i, img := range result.Data {
		if img.URL == "" {
			continue
		}
		qiniuURL, err := g.downloadAndUpload(img.URL, fmt.Sprintf("ai-gen/seedream4-%d-%d.png", time.Now().UnixNano(), i))
		if err != nil {
			g.logger.Warn("upload to qiniu failed", zap.String("url", providerLogValue(req.PrivateContent, img.URL)), providerErrorField(req.PrivateContent, err))
			continue
		}
		images = append(images, qiniuURL)
	}

	if len(images) == 0 {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("seedream4 failed to upload images to qiniu"))
	}

	return &ImageGenerateResponse{Images: images}, nil
}

func (g *Seedream4Generator) downloadAndUpload(url string, key string) (string, error) {
	if err := ValidateRemoteAssetURL(url); err != nil {
		return "", fmt.Errorf("生成结果地址不安全: %w", err)
	}
	client := NewSafeRemoteHTTPClient(60 * time.Second)
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, err := ReadAllLimited(resp.Body, MaxRemoteImageBytes)
	if err != nil {
		return "", err
	}

	putPolicy := storage.PutPolicy{Scope: global.GVA_CONFIG.Qiniu.Bucket}
	mac := qbox.NewMac(global.GVA_CONFIG.Qiniu.AccessKey, global.GVA_CONFIG.Qiniu.SecretKey)
	upToken := putPolicy.UploadToken(mac)

	cfg := &storage.Config{
		UseHTTPS:      global.GVA_CONFIG.Qiniu.UseHTTPS,
		UseCdnDomains: global.GVA_CONFIG.Qiniu.UseCdnDomains,
	}

	formUploader := storage.NewFormUploader(cfg)
	ret := storage.PutRet{}

	err = formUploader.Put(context.Background(), &ret, upToken, key, bytes.NewReader(data), int64(len(data)), nil)
	if err != nil {
		return "", err
	}

	return global.GVA_CONFIG.Qiniu.ImgPath + "/" + ret.Key, nil
}
