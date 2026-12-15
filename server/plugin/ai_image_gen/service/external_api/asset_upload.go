package external_api

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"net/http"
	"strings"
	"time"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
)

func DownloadAndUploadAsset(client *http.Client, sourceURL string, key string) (string, error) {
	generatedAssetTransfer <- struct{}{}
	defer func() { <-generatedAssetTransfer }()

	if err := ValidateRemoteAssetURL(sourceURL); err != nil {
		return "", fmt.Errorf("远程资源地址不安全: %w", err)
	}
	timeout := 120 * time.Second
	if client != nil && client.Timeout > 0 {
		timeout = client.Timeout
	}
	client = NewSafeRemoteHTTPClient(timeout)

	httpReq, err := http.NewRequest(http.MethodGet, sourceURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("下载资源失败(%d)", resp.StatusCode)
	}

	data, err := ReadAllLimited(resp.Body, MaxRemoteGeneratedBytes)
	if err != nil {
		return "", err
	}

	return UploadBytes(data, key)
}

func UploadBytes(data []byte, key string) (string, error) {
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

func PrepareMaskedImage(sourceURL string, maskBase64 string) (string, error) {
	if sourceURL == "" || strings.TrimSpace(maskBase64) == "" {
		return sourceURL, nil
	}

	if err := ValidateRemoteAssetURL(sourceURL); err != nil {
		return "", fmt.Errorf("原图地址不安全: %w", err)
	}
	client := NewSafeRemoteHTTPClient(60 * time.Second)
	httpReq, err := http.NewRequest(http.MethodGet, sourceURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("下载原图失败(%d)", resp.StatusCode)
	}

	sourceBytes, err := ReadAllLimited(resp.Body, MaxRemoteImageBytes)
	if err != nil {
		return "", err
	}

	if err := validateImageDimensions(sourceBytes); err != nil {
		return "", fmt.Errorf("原图尺寸不合法: %w", err)
	}
	sourceImage, _, err := image.Decode(bytes.NewReader(sourceBytes))
	if err != nil {
		return "", fmt.Errorf("解析原图失败: %w", err)
	}

	maskBytes, err := decodeBase64Payload(maskBase64)
	if err != nil {
		return "", fmt.Errorf("解析遮罩失败: %w", err)
	}

	if err := validateImageDimensions(maskBytes); err != nil {
		return "", fmt.Errorf("遮罩尺寸不合法: %w", err)
	}
	maskImage, _, err := image.Decode(bytes.NewReader(maskBytes))
	if err != nil {
		return "", fmt.Errorf("解析遮罩图片失败: %w", err)
	}

	masked := image.NewNRGBA(sourceImage.Bounds())
	draw.Draw(masked, masked.Bounds(), sourceImage, sourceImage.Bounds().Min, draw.Src)

	srcBounds := sourceImage.Bounds()
	maskBounds := maskImage.Bounds()
	for y := 0; y < srcBounds.Dy(); y++ {
		for x := 0; x < srcBounds.Dx(); x++ {
			maskX := maskBounds.Min.X + x*maskBounds.Dx()/srcBounds.Dx()
			maskY := maskBounds.Min.Y + y*maskBounds.Dy()/srcBounds.Dy()
			_, _, _, alpha := maskImage.At(maskX, maskY).RGBA()
			if alpha > 0 {
				pixOffset := masked.PixOffset(srcBounds.Min.X+x, srcBounds.Min.Y+y)
				masked.Pix[pixOffset+3] = 0
			}
		}
	}

	var output bytes.Buffer
	if err := png.Encode(&output, masked); err != nil {
		return "", fmt.Errorf("编码局部编辑图片失败: %w", err)
	}

	return UploadBytes(output.Bytes(), fmt.Sprintf("ai-gen/mask-%d.png", time.Now().UnixNano()))
}

func decodeBase64Payload(value string) ([]byte, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return nil, fmt.Errorf("empty base64 payload")
	}

	if strings.Contains(raw, ",") {
		raw = strings.SplitN(raw, ",", 2)[1]
	}

	return DecodeBase64Limited(raw, MaxRemoteImageBytes)
}

func validateImageDimensions(data []byte) error {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	return validateDecodedDimensions(cfg.Width, cfg.Height)
}

func validateDecodedDimensions(width, height int) error {
	const (
		maxDimension = 10000
		maxPixels    = 25_000_000
	)
	if width <= 0 || height <= 0 ||
		width > maxDimension || height > maxDimension ||
		int64(width)*int64(height) > maxPixels {
		return fmt.Errorf("图片尺寸 %dx%d 超过限制", width, height)
	}
	return nil
}
