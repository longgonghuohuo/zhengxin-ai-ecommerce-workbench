package external_api

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
)

// uploadBytesToQiniu 将原始图片字节上传到七牛云，返回最终可访问 URL。
func uploadBytesToQiniu(data []byte, key string) (string, error) {
	putPolicy := storage.PutPolicy{Scope: global.GVA_CONFIG.Qiniu.Bucket}
	mac := qbox.NewMac(global.GVA_CONFIG.Qiniu.AccessKey, global.GVA_CONFIG.Qiniu.SecretKey)
	upToken := putPolicy.UploadToken(mac)

	cfg := &storage.Config{
		UseHTTPS:      global.GVA_CONFIG.Qiniu.UseHTTPS,
		UseCdnDomains: global.GVA_CONFIG.Qiniu.UseCdnDomains,
	}

	formUploader := storage.NewFormUploader(cfg)
	ret := storage.PutRet{}

	if err := formUploader.Put(context.Background(), &ret, upToken, key, bytes.NewReader(data), int64(len(data)), nil); err != nil {
		return "", err
	}
	return global.GVA_CONFIG.Qiniu.ImgPath + "/" + ret.Key, nil
}

// downloadAndUploadToQiniu 下载外链图片并上传到七牛云，返回最终 URL。
func downloadAndUploadToQiniu(url, key string) (string, error) {
	if err := ValidateRemoteAssetURL(url); err != nil {
		return "", fmt.Errorf("远程图片地址不安全: %w", err)
	}
	client := NewSafeRemoteHTTPClient(120 * time.Second)
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, err := ReadAllLimited(resp.Body, MaxRemoteImageBytes)
	if err != nil {
		return "", err
	}
	return uploadBytesToQiniu(data, key)
}

// processMarkdownImageSource 处理 markdown 图片源：
//   - `data:image/<mime>;base64,<...>` → base64 解码 → 上传七牛
//   - `http(s)://...`                   → 下载 → 上传七牛
//
// 不同的逆向网关返回格式不一，这个函数统一收拢。
func processMarkdownImageSource(src, key string) (string, error) {
	if strings.HasPrefix(src, "data:") {
		commaIdx := strings.Index(src, ",")
		if commaIdx < 0 {
			return "", fmt.Errorf("invalid data url: missing comma")
		}
		b64 := src[commaIdx+1:]
		data, err := DecodeBase64Limited(b64, MaxRemoteImageBytes)
		if err != nil {
			return "", fmt.Errorf("decode base64 failed: %v", err)
		}
		return uploadBytesToQiniu(data, key)
	}
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return downloadAndUploadToQiniu(src, key)
	}
	return "", fmt.Errorf("unsupported image source prefix: %.40s", src)
}
