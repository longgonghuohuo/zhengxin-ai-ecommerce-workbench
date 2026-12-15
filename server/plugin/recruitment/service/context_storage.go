package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

const privateContextStorageEnv = "NUWA_RECRUITMENT_PRIVATE_STORAGE_PATH"
const recruitmentPublicBaseURLEnv = "NUWA_RECRUITMENT_PUBLIC_BASE_URL"
const recruitmentRuntimeDataDir = "data"

type privateContextStore struct {
	root string
}

func newPrivateContextStore() *privateContextStore {
	return &privateContextStore{}
}

func newPrivateContextStoreAt(root string) *privateContextStore {
	return &privateContextStore{root: root}
}

func (s *privateContextStore) storageRoot() (string, error) {
	root := strings.TrimSpace(s.root)
	if root == "" {
		root = strings.TrimSpace(os.Getenv(privateContextStorageEnv))
	}
	if root == "" {
		root = filepath.Join(recruitmentRuntimeDataDir, "recruitment-private")
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("解析招聘材料目录失败: %w", err)
	}
	publicRoot := strings.TrimSpace(global.GVA_CONFIG.Local.StorePath)
	if publicRoot != "" {
		publicAbs, err := filepath.Abs(publicRoot)
		if err != nil {
			return "", fmt.Errorf("解析公开素材目录失败: %w", err)
		}
		if withinPath(publicAbs, rootAbs) {
			return "", fmt.Errorf("招聘私有材料目录不能位于公开素材目录内")
		}
	}
	return rootAbs, nil
}

func (s *privateContextStore) ValidateWritable() error {
	root, err := s.storageRoot()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return fmt.Errorf("创建招聘私有材料目录失败: %w", err)
	}
	probe, err := os.CreateTemp(root, ".write-probe-*")
	if err != nil {
		return fmt.Errorf("招聘私有材料目录不可写: %w", err)
	}
	probePath := probe.Name()
	if chmodErr := probe.Chmod(0o600); chmodErr != nil {
		_ = probe.Close()
		_ = os.Remove(probePath)
		return fmt.Errorf("设置招聘私有材料探针权限失败: %w", chmodErr)
	}
	closeErr := probe.Close()
	removeErr := os.Remove(probePath)
	if closeErr != nil || removeErr != nil {
		return errors.Join(closeErr, removeErr)
	}
	return nil
}

func (s *RecruitmentService) ValidatePrivateStorage() error {
	if s == nil {
		return fmt.Errorf("招聘服务未初始化")
	}
	store, ok := s.store.(*privateContextStore)
	if !ok {
		return nil
	}
	return store.ValidateWritable()
}

func (s *privateContextStore) UploadFile(file *multipart.FileHeader, pathPrefix ...string) (string, string, error) {
	if file == nil {
		return "", "", errors.New("文件不能为空")
	}
	root, err := s.storageRoot()
	if err != nil {
		return "", "", err
	}
	prefix := ""
	if len(pathPrefix) > 0 {
		prefix = filepath.Clean(filepath.FromSlash(strings.TrimSpace(pathPrefix[0])))
		if prefix == "." {
			prefix = ""
		}
	}
	if prefix != "" && (filepath.IsAbs(prefix) || prefix == ".." || strings.HasPrefix(prefix, ".."+string(filepath.Separator))) {
		return "", "", errors.New("招聘材料路径无效")
	}
	directory := filepath.Join(root, prefix)
	if !withinPath(root, directory) {
		return "", "", errors.New("招聘材料路径越界")
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", "", fmt.Errorf("创建招聘材料目录失败: %w", err)
	}
	ext := strings.ToLower(filepath.Ext(filepath.Base(file.Filename)))
	key := filepath.Join(prefix, uuid.NewString()+ext)
	targetPath := filepath.Join(root, key)
	source, err := file.Open()
	if err != nil {
		return "", "", fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer source.Close()
	target, err := os.OpenFile(targetPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", "", fmt.Errorf("创建招聘材料失败: %w", err)
	}
	_, copyErr := io.Copy(target, source)
	closeErr := target.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(targetPath)
		if copyErr != nil {
			return "", "", fmt.Errorf("保存招聘材料失败: %w", copyErr)
		}
		return "", "", fmt.Errorf("关闭招聘材料失败: %w", closeErr)
	}
	return "", filepath.ToSlash(key), nil
}

func (s *privateContextStore) DeleteFile(key string) error {
	path, err := s.resolveKey(key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("删除招聘材料失败: %w", err)
	}
	return nil
}

func (s *privateContextStore) OpenFile(key string) (*os.File, error) {
	path, err := s.resolveKey(key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("打开招聘材料失败: %w", err)
	}
	return file, nil
}

func (s *privateContextStore) resolveKey(key string) (string, error) {
	root, err := s.storageRoot()
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(filepath.FromSlash(strings.TrimSpace(key)))
	if clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("招聘材料存储键无效")
	}
	path := filepath.Join(root, clean)
	if !withinPath(root, path) {
		return "", errors.New("招聘材料存储键越界")
	}
	return path, nil
}

func withinPath(root, target string) bool {
	relative, err := filepath.Rel(root, target)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
