package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/aimedia"
)

const MaxImageGenerationBytes = 20 << 20

type ImageGenerationInput struct {
	Prompt          string   `json:"prompt"`
	Size            string   `json:"size"`
	ReferenceImages []string `json:"reference_images"`
}

type GeneratedImage struct {
	Content  []byte
	MIMEType string
}

// ResolveImageModel honors an explicit agent model, otherwise the configured default.
func ResolveImageModel(ctx context.Context, id *uint) (model.Model, error) {
	if global.GVA_DB == nil {
		return model.Model{}, fmt.Errorf("模型管理数据库不可用")
	}
	var m model.Model
	var err error
	if id == nil || *id == 0 {
		m, err = Service.DefaultService.GetDefault(ctx, model.DefaultKeyImage)
	} else {
		err = global.GVA_DB.WithContext(ctx).Where("id = ? AND status = ? AND model_type = ?", *id, true, "image").First(&m).Error
		if err == nil {
			err = global.GVA_DB.WithContext(ctx).Where("id = ? AND status = ?", m.ProviderId, true).First(&m.Provider).Error
		}
	}
	if err != nil {
		return m, fmt.Errorf("生图模型不可用: %w", err)
	}
	if m.ModelType != "image" || strings.TrimSpace(m.Name) == "" {
		return m, fmt.Errorf("生图模型类型或名称配置不完整")
	}
	if strings.TrimSpace(m.Provider.BaseUrl) == "" {
		return m, fmt.Errorf("生图服务商 API 地址未配置")
	}
	if strings.TrimSpace(m.Provider.ApiKey) == "" {
		return m, fmt.Errorf("生图服务商凭据未配置或未加载")
	}
	switch m.Provider.Type {
	case "openai", model.ProviderTypeMuskLoveAI.String(), "custom":
	default:
		if !aimedia.SupportsGPTImageEditProtocol(m.Name, m.Provider.Type) {
			return m, fmt.Errorf("生图暂不支持服务商协议 %s", m.Provider.Type)
		}
	}
	return m, nil
}

// ImageCostForModel uses the exact selected model, avoiding name collisions across providers.
func ImageCostForModel(m model.Model) int {
	return yuanToPoints(m.ImagePrice * providerMultiplier(m.Provider))
}

func ValidateImageGenerationInput(in *ImageGenerationInput) error {
	in.Prompt = strings.TrimSpace(in.Prompt)
	if in.Prompt == "" || len(in.Prompt) > 32000 {
		return fmt.Errorf("生图提示词不能为空或超过 32000 字节")
	}
	if len(in.ReferenceImages) > 8 {
		return fmt.Errorf("参考图最多 8 张")
	}
	if in.Size == "" {
		in.Size = "auto"
	}
	switch in.Size {
	case "auto", "1024x1024", "1024x1536", "1536x1024":
	default:
		return fmt.Errorf("不支持的图片尺寸: %s", in.Size)
	}
	return nil
}

// GenerateChatImage sends actual reference bytes to the edit endpoint when present.
func GenerateChatImage(ctx context.Context, m model.Model, in ImageGenerationInput) (GeneratedImage, error) {
	if err := ValidateImageGenerationInput(&in); err != nil {
		return GeneratedImage{}, err
	}
	var body bytes.Buffer
	contentType, endpoint := "application/json", "/images/generations"
	if len(in.ReferenceImages) == 0 {
		if err := json.NewEncoder(&body).Encode(map[string]any{"model": m.Name, "prompt": in.Prompt, "size": in.Size, "n": 1}); err != nil {
			return GeneratedImage{}, err
		}
	} else {
		endpoint = "/images/edits"
		writer := multipart.NewWriter(&body)
		for i, ref := range in.ReferenceImages {
			img, err := ReadGenerationImage(ctx, ref)
			if err != nil {
				return GeneratedImage{}, fmt.Errorf("读取第 %d 张参考图失败: %w", i+1, err)
			}
			part, err := writer.CreateFormFile("image[]", fmt.Sprintf("reference-%d%s", i+1, ImageExtension(img.MIMEType)))
			if err != nil {
				return GeneratedImage{}, err
			}
			if _, err = part.Write(img.Content); err != nil {
				return GeneratedImage{}, err
			}
		}
		for k, v := range map[string]string{"model": m.Name, "prompt": in.Prompt, "size": in.Size, "n": "1"} {
			if err := writer.WriteField(k, v); err != nil {
				return GeneratedImage{}, err
			}
		}
		if err := writer.Close(); err != nil {
			return GeneratedImage{}, err
		}
		contentType = writer.FormDataContentType()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(m.Provider.BaseUrl, "/")+endpoint, &body)
	if err != nil {
		return GeneratedImage{}, fmt.Errorf("创建生图请求失败")
	}
	req.Header.Set("Authorization", "Bearer "+m.Provider.ApiKey)
	req.Header.Set("Content-Type", contentType)
	client := &http.Client{Timeout: 6 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return GeneratedImage{}, fmt.Errorf("生图请求失败: %w", imageTransportCause(err))
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxImageGenerationBytes*2+1))
	if err != nil {
		return GeneratedImage{}, fmt.Errorf("读取生图响应失败: %w", err)
	}
	if len(raw) > MaxImageGenerationBytes*2 {
		return GeneratedImage{}, fmt.Errorf("生图响应超过大小限制")
	}
	// Do not echo provider response bodies: they can contain credentials or signed URLs.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return GeneratedImage{}, fmt.Errorf("生图服务返回 HTTP %d", resp.StatusCode)
	}
	var result struct {
		Data []struct {
			Base64 string `json:"b64_json"`
			URL    string `json:"url"`
		} `json:"data"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return GeneratedImage{}, fmt.Errorf("生图服务响应格式无效")
	}
	if len(result.Error) > 0 && string(result.Error) != "null" {
		return GeneratedImage{}, fmt.Errorf("生图服务返回错误，未生成图片")
	}
	if len(result.Data) != 1 {
		return GeneratedImage{}, fmt.Errorf("生图服务未返回一张有效图片")
	}
	if result.Data[0].Base64 != "" {
		content, err := base64.StdEncoding.DecodeString(result.Data[0].Base64)
		if err != nil {
			return GeneratedImage{}, fmt.Errorf("生图内容解码失败")
		}
		return validateGeneratedImage(content)
	}
	if result.Data[0].URL != "" {
		return ReadGenerationImage(ctx, result.Data[0].URL)
	}
	return GeneratedImage{}, fmt.Errorf("生图服务未返回图片内容")
}

func ImageExtension(mime string) string {
	switch mime {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}
func validateGeneratedImage(data []byte) (GeneratedImage, error) {
	if len(data) == 0 || len(data) > MaxImageGenerationBytes {
		return GeneratedImage{}, fmt.Errorf("图片为空或超过 20MB")
	}
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/webp":
	default:
		return GeneratedImage{}, fmt.Errorf("仅支持 PNG、JPEG、WebP 图片")
	}
	return GeneratedImage{Content: data, MIMEType: mime}, nil
}

// Public-only pinned dialing protects all redirects against SSRF and DNS rebinding.
func publicImageDial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("图片域名没有有效地址")
	}
	for _, ip := range ips {
		if !publicImageIP(ip.IP) {
			return nil, fmt.Errorf("禁止读取内网或本机图片地址")
		}
	}
	return (&net.Dialer{Timeout: 20 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}
func publicImageIP(ip net.IP) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsUnspecified() && !sharedImageNetwork.Contains(ip)
}

var sharedImageNetwork = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

func ReadGenerationImage(ctx context.Context, ref string) (GeneratedImage, error) {
	if strings.HasPrefix(ref, "data:") {
		head, body, ok := strings.Cut(ref, ",")
		if !ok || !strings.HasSuffix(head, ";base64") || len(body) > MaxImageGenerationBytes*2 {
			return GeneratedImage{}, fmt.Errorf("图片 data URI 无效或过大")
		}
		data, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return GeneratedImage{}, fmt.Errorf("参考图解码失败")
		}
		return validateGeneratedImage(data)
	}
	u, err := url.Parse(ref)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
		return GeneratedImage{}, fmt.Errorf("图片必须是有效的 HTTP(S) 地址或 data URI")
	}
	transport := &http.Transport{DialContext: publicImageDial, TLSHandshakeTimeout: 15 * time.Second}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 60 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 || (req.URL.Scheme != "https" && req.URL.Scheme != "http") || req.URL.User != nil {
			return fmt.Errorf("图片重定向无效")
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ref, nil)
	if err != nil {
		return GeneratedImage{}, fmt.Errorf("创建图片下载请求失败")
	}
	resp, err := client.Do(req)
	if err != nil {
		return GeneratedImage{}, fmt.Errorf("图片下载失败: %w", imageTransportCause(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return GeneratedImage{}, fmt.Errorf("图片下载返回 HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxImageGenerationBytes+1))
	if err != nil {
		return GeneratedImage{}, fmt.Errorf("读取图片失败: %w", err)
	}
	return validateGeneratedImage(data)
}

// Preserve actionable network causes without leaking signed URLs into logs or chat output.
func imageTransportCause(err error) error {
	var requestError *url.Error
	if errors.As(err, &requestError) {
		return requestError.Err
	}
	return err
}
