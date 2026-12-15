package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	qiniuStorage "github.com/qiniu/go-sdk/v7/storage"
)

const (
	StorageProviderLocal = "local"
	StorageProviderQiniu = "qiniu"
)

type assetStore interface {
	Name() string
	Put(ctx context.Context, objectKey string, content []byte) error
	Get(ctx context.Context, objectKey string) ([]byte, error)
	Delete(ctx context.Context, objectKey string) error
}

func currentAssetStore() (assetStore, error) {
	provider := strings.ToLower(strings.TrimSpace(global.GVA_CONFIG.System.OssType))
	if provider == "" {
		provider = StorageProviderLocal
	}
	return assetStoreByName(provider)
}

func assetStoreByName(provider string) (assetStore, error) {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "", StorageProviderLocal:
		return &localAssetStore{}, nil
	case StorageProviderQiniu:
		if strings.TrimSpace(global.GVA_CONFIG.Qiniu.AccessKey) == "" ||
			strings.TrimSpace(global.GVA_CONFIG.Qiniu.SecretKey) == "" ||
			strings.TrimSpace(global.GVA_CONFIG.Qiniu.Bucket) == "" ||
			strings.TrimSpace(global.GVA_CONFIG.Qiniu.ImgPath) == "" {
			return nil, fmt.Errorf("七牛存储配置不完整，请检查 access-key、secret-key、bucket 和 img-path")
		}
		return &qiniuAssetStore{}, nil
	default:
		return nil, fmt.Errorf("企业素材库暂不支持存储类型: %s", provider)
	}
}

func buildAssetObjectKey(companyID uint, contentHash, extension string) string {
	return path.Join("media-library", fmt.Sprintf("company-%d", companyID), contentHash+extension)
}

func validateObjectKey(objectKey string) error {
	cleaned := path.Clean(strings.TrimSpace(objectKey))
	if cleaned == "." || cleaned == "" || strings.HasPrefix(cleaned, "/") || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("素材对象键无效")
	}
	return nil
}

type localAssetStore struct{}

func (*localAssetStore) Name() string { return StorageProviderLocal }

func (*localAssetStore) Put(_ context.Context, objectKey string, content []byte) error {
	if err := validateObjectKey(objectKey); err != nil {
		return err
	}
	fullPath := filepath.Join(storageRoot(), filepath.FromSlash(objectKey))
	if _, err := os.Stat(fullPath); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("检查本地素材对象失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return fmt.Errorf("创建素材目录失败: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(fullPath), ".media-upload-*")
	if err != nil {
		return fmt.Errorf("创建素材临时文件失败: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		if removeErr := os.Remove(tmpName); removeErr != nil && !os.IsNotExist(removeErr) {
			global.GVA_LOG.Warn("清理素材临时文件失败: " + removeErr.Error())
		}
	}
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		cleanup()
		return fmt.Errorf("写入素材临时文件失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		cleanup()
		return fmt.Errorf("同步素材临时文件失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("关闭素材临时文件失败: %w", err)
	}
	if err := os.Rename(tmpName, fullPath); err != nil {
		cleanup()
		return fmt.Errorf("落盘素材文件失败: %w", err)
	}
	return nil
}

func (*localAssetStore) Get(_ context.Context, objectKey string) ([]byte, error) {
	if err := validateObjectKey(objectKey); err != nil {
		return nil, err
	}
	fullPath := filepath.Join(storageRoot(), filepath.FromSlash(objectKey))
	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("打开本地素材失败: %w", err)
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, MaxAssetFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("读取本地素材失败: %w", err)
	}
	if len(content) > MaxAssetFileSize {
		return nil, fmt.Errorf("本地素材超过 %dMB 安全上限", MaxAssetFileSize/1024/1024)
	}
	return content, nil
}

func (*localAssetStore) Delete(_ context.Context, objectKey string) error {
	if err := validateObjectKey(objectKey); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(storageRoot(), filepath.FromSlash(objectKey))); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除本地素材失败: %w", err)
	}
	return nil
}

type qiniuAssetStore struct{}

func (*qiniuAssetStore) Name() string { return StorageProviderQiniu }

func (*qiniuAssetStore) Put(ctx context.Context, objectKey string, content []byte) error {
	if err := validateObjectKey(objectKey); err != nil {
		return err
	}
	config := global.GVA_CONFIG.Qiniu
	mac := qbox.NewMac(config.AccessKey, config.SecretKey)
	policy := qiniuStorage.PutPolicy{Scope: config.Bucket + ":" + objectKey}
	uploader := qiniuStorage.NewFormUploader(qiniuStorageConfig())
	var result qiniuStorage.PutRet
	if err := uploader.Put(ctx, &result, policy.UploadToken(mac), objectKey, bytes.NewReader(content), int64(len(content)), &qiniuStorage.PutExtra{}); err != nil {
		return fmt.Errorf("上传素材到七牛失败: %w", err)
	}
	if result.Key != objectKey {
		return fmt.Errorf("七牛返回对象键不一致: want=%s got=%s", objectKey, result.Key)
	}
	return nil
}

func (*qiniuAssetStore) Get(ctx context.Context, objectKey string) ([]byte, error) {
	if err := validateObjectKey(objectKey); err != nil {
		return nil, err
	}
	config := global.GVA_CONFIG.Qiniu
	domain := strings.TrimRight(strings.TrimSpace(config.ImgPath), "/")
	if !strings.HasPrefix(domain, "https://") && !strings.HasPrefix(domain, "http://") {
		if config.UseHTTPS {
			domain = "https://" + domain
		} else {
			domain = "http://" + domain
		}
	}
	mac := qbox.NewMac(config.AccessKey, config.SecretKey)
	signedURL := qiniuStorage.MakePrivateURL(mac, domain, objectKey, time.Now().Add(10*time.Minute).Unix())
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, signedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建七牛素材读取请求失败: %w", err)
	}
	response, err := (&http.Client{Timeout: 45 * time.Second}).Do(request)
	if err != nil {
		return nil, fmt.Errorf("读取七牛素材失败: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("读取七牛素材失败: HTTP %d", response.StatusCode)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, MaxAssetFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("读取七牛素材响应失败: %w", err)
	}
	if len(content) > MaxAssetFileSize {
		return nil, fmt.Errorf("七牛素材超过 %dMB 安全上限", MaxAssetFileSize/1024/1024)
	}
	return content, nil
}

func (*qiniuAssetStore) Delete(_ context.Context, objectKey string) error {
	if err := validateObjectKey(objectKey); err != nil {
		return err
	}
	config := global.GVA_CONFIG.Qiniu
	manager := qiniuStorage.NewBucketManager(qbox.NewMac(config.AccessKey, config.SecretKey), qiniuStorageConfig())
	if err := manager.Delete(config.Bucket, objectKey); err != nil {
		return fmt.Errorf("删除七牛素材失败: %w", err)
	}
	return nil
}

func qiniuStorageConfig() *qiniuStorage.Config {
	config := &qiniuStorage.Config{
		UseHTTPS: global.GVA_CONFIG.Qiniu.UseHTTPS, UseCdnDomains: global.GVA_CONFIG.Qiniu.UseCdnDomains,
	}
	switch strings.ToLower(strings.TrimSpace(global.GVA_CONFIG.Qiniu.Zone)) {
	case "zonehuadong":
		config.Zone = &qiniuStorage.ZoneHuadong
	case "zonehuabei":
		config.Zone = &qiniuStorage.ZoneHuabei
	case "zonehuanan":
		config.Zone = &qiniuStorage.ZoneHuanan
	case "zonebeimei":
		config.Zone = &qiniuStorage.ZoneBeimei
	case "zonexinjiapo":
		config.Zone = &qiniuStorage.ZoneXinjiapo
	}
	return config
}
