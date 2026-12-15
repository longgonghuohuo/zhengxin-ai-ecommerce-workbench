package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// MaxAssetFileSize 单文件上限。诊断上传前端限 10MB,CTR 生成图最大 20MB,取 24MB 兜底。
const MaxAssetFileSize = 24 * 1024 * 1024

const maxUploadFilesPerRequest = 10

var allowedMIMETypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type AssetService struct{}

// AssetContent 素材内容交付(诊断喂视觉模型 / 生图读参考图用)。
type AssetContent struct {
	MIMEType string
	Content  []byte
	Filename string
}

// UploadResult 批量上传结果。逐文件成功/失败,不整体回滚。
type UploadResult struct {
	Items []UploadResultItem `json:"items"`
}

type UploadResultItem struct {
	Asset     *model.MediaAsset `json:"asset"`
	Error     string            `json:"error,omitempty"`
	Duplicate bool              `json:"duplicate"`
}

// UploadAssets 上传素材:按 sha256 组织内去重,写本地盘,登记 media_assets。
// collectionID 非空时同时加入素材集。
func (s *AssetService) UploadAssets(files []*multipart.FileHeader, collectionID *uint, ownerID, orgID uint) (UploadResult, error) {
	return s.UploadAssetsWithSource(files, collectionID, ownerID, orgID, orgID)
}

// UploadAssetsWithSource 按公司租户去重存储，同时保留实际上传部门节点。
func (s *AssetService) UploadAssetsWithSource(files []*multipart.FileHeader, collectionID *uint, ownerID, orgID, sourceOrgID uint) (UploadResult, error) {
	result := UploadResult{Items: make([]UploadResultItem, 0, len(files))}
	if global.GVA_DB == nil {
		return result, fmt.Errorf("数据库未初始化")
	}
	if ownerID == 0 || orgID == 0 || sourceOrgID == 0 {
		return result, fmt.Errorf("用户或组织身份无效")
	}
	if len(files) == 0 {
		return result, fmt.Errorf("未收到上传文件")
	}
	if len(files) > maxUploadFilesPerRequest {
		return result, fmt.Errorf("单次最多上传 %d 个文件", maxUploadFilesPerRequest)
	}
	for _, file := range files {
		asset, duplicate, err := s.uploadOne(file, ownerID, orgID, sourceOrgID)
		item := UploadResultItem{Asset: asset, Duplicate: duplicate}
		if err != nil {
			item.Error = err.Error()
			result.Items = append(result.Items, item)
			continue
		}
		if collectionID != nil {
			if err := Service.Collection.AddAssetsToCollection(modelRequest.AssetCollectionRequest{
				CollectionID: *collectionID, AssetIDs: []uint{asset.ID},
			}, orgID); err != nil {
				// 素材本身已入库,入集失败不吞:回填到 item 供调用方决策
				item.Error = fmt.Sprintf("素材已入库但加入素材集失败: %s", err.Error())
			}
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}

func (s *AssetService) uploadOne(file *multipart.FileHeader, ownerID, orgID, sourceOrgID uint) (*model.MediaAsset, bool, error) {
	if file == nil {
		return nil, false, fmt.Errorf("上传文件为空")
	}
	if file.Size <= 0 || file.Size > MaxAssetFileSize {
		return nil, false, fmt.Errorf("文件为空或超过 %dMB: %s", MaxAssetFileSize/1024/1024, file.Filename)
	}
	reader, err := file.Open()
	if err != nil {
		return nil, false, fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer reader.Close()
	content, err := io.ReadAll(io.LimitReader(reader, MaxAssetFileSize+1))
	if err != nil {
		return nil, false, fmt.Errorf("读取上传文件失败: %w", err)
	}
	if len(content) == 0 || len(content) > MaxAssetFileSize {
		return nil, false, fmt.Errorf("文件为空或超过 %dMB: %s", MaxAssetFileSize/1024/1024, file.Filename)
	}
	mimeType := http.DetectContentType(content)
	extension, ok := allowedMIMETypes[mimeType]
	if !ok {
		return nil, false, fmt.Errorf("不支持的文件类型 %s,仅支持 JPG/PNG/WebP: %s", mimeType, file.Filename)
	}

	hash := sha256.Sum256(content)
	contentHash := hex.EncodeToString(hash[:])

	// 组织内内容去重:已存在直接复用
	existing, err := findAssetByHash(orgID, contentHash)
	if err != nil {
		return nil, false, err
	}
	if existing != nil {
		return existing, true, nil
	}

	store, err := currentAssetStore()
	if err != nil {
		return nil, false, err
	}
	objectKey := buildAssetObjectKey(orgID, contentHash, extension)
	if err := store.Put(context.Background(), objectKey, content); err != nil {
		return nil, false, err
	}

	width, height := 0, 0
	if config, _, err := image.DecodeConfig(bytes.NewReader(content)); err == nil {
		width, height = config.Width, config.Height
	}

	orgIDCopy := orgID
	sourceOrgIDCopy := sourceOrgID
	asset := model.MediaAsset{
		OrgID: &orgIDCopy, SourceOrgID: &sourceOrgIDCopy, OwnerID: ownerID,
		Name: displayName(file.Filename), OriginalFilename: file.Filename,
		MIMEType: mimeType, FileSize: int64(len(content)), Width: width, Height: height,
		ContentHash: contentHash, StorageProvider: store.Name(), StoragePath: objectKey, AnalysisImage: objectKey,
		ProcessingStatus: model.ProcessingStatusReady,
	}
	if err := global.GVA_DB.Create(&asset).Error; err != nil {
		// 并发上传同内容会撞 (org_id, content_hash) 唯一索引:回查按去重处理
		if raced, lookupErr := findAssetByHash(orgID, contentHash); lookupErr == nil && raced != nil {
			return raced, true, nil
		}
		if cleanupErr := store.Delete(context.Background(), objectKey); cleanupErr != nil {
			global.GVA_LOG.Warn("素材登记失败后清理对象失败: " + cleanupErr.Error())
		}
		return nil, false, fmt.Errorf("登记素材失败: %w", err)
	}
	return &asset, false, nil
}

// findAssetByHash 组织内按内容哈希查素材。唯一索引不排除软删行,
// 软删记录会挡住同内容重新入库:这里发现软删行时直接恢复它,保证去重语义自洽。
func findAssetByHash(orgID uint, contentHash string) (*model.MediaAsset, error) {
	var asset model.MediaAsset
	scopeIDs := companyScopeIDs(orgID)
	err := global.GVA_DB.Where("org_id IN ? AND content_hash = ?", scopeIDs, contentHash).First(&asset).Error
	if err == nil {
		return &asset, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询素材去重记录失败: %w", err)
	}
	err = global.GVA_DB.Unscoped().Where("org_id IN ? AND content_hash = ?", scopeIDs, contentHash).First(&asset).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询素材软删记录失败: %w", err)
	}
	if err := global.GVA_DB.Unscoped().Model(&asset).Update("deleted_at", nil).Error; err != nil {
		return nil, fmt.Errorf("恢复软删素材失败: %w", err)
	}
	asset.DeletedAt = gorm.DeletedAt{}
	return &asset, nil
}

// FindAsset 按公司读取素材记录，并兼容历史部门节点归属的素材。
func (s *AssetService) FindAsset(id, orgID uint) (*model.MediaAsset, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	if id == 0 || orgID == 0 {
		return nil, fmt.Errorf("素材ID或组织身份无效")
	}
	var asset model.MediaAsset
	if err := global.GVA_DB.Where("id = ? AND org_id IN ?", id, companyScopeIDs(orgID)).First(&asset).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("素材不存在或无权访问: id=%d", id)
		}
		return nil, fmt.Errorf("查询素材失败: %w", err)
	}
	return &asset, nil
}

// GetAssetPreview 读取分析副本内容(诊断喂视觉模型用)。
func (s *AssetService) GetAssetPreview(assetID, orgID uint) (AssetContent, error) {
	asset, err := s.FindAsset(assetID, orgID)
	if err != nil {
		return AssetContent{}, err
	}
	if asset.AnalysisImage == "" {
		return AssetContent{}, fmt.Errorf("素材缺少分析副本: id=%d", assetID)
	}
	return readAssetContent(context.Background(), asset.StorageProvider, asset.AnalysisImage, asset.MIMEType, asset.OriginalFilename)
}

// GetAssetDelivery 读取原始内容(生图参考图用)。
func (s *AssetService) GetAssetDelivery(ctx context.Context, assetID, orgID uint) (AssetContent, error) {
	asset, err := s.FindAsset(assetID, orgID)
	if err != nil {
		return AssetContent{}, err
	}
	return readAssetContent(ctx, asset.StorageProvider, asset.StoragePath, asset.MIMEType, asset.OriginalFilename)
}

// UpdateAssetAIMetadata 组织内更新素材的 AI 来源元数据(生成图回写用),
// 避免其它插件跨边界直写 media_assets 表。
func (s *AssetService) UpdateAssetAIMetadata(assetID, orgID uint, description string, tags, metadata datatypes.JSON) error {
	if global.GVA_DB == nil {
		return fmt.Errorf("数据库未初始化")
	}
	if assetID == 0 || orgID == 0 {
		return fmt.Errorf("素材ID或组织身份无效")
	}
	result := global.GVA_DB.Model(&model.MediaAsset{}).Where("id = ? AND org_id IN ?", assetID, companyScopeIDs(orgID)).
		Updates(map[string]any{"description": description, "tags": tags, "ai_metadata": metadata})
	if result.Error != nil {
		return fmt.Errorf("更新素材元数据失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("素材不存在或无权更新: id=%d", assetID)
	}
	return nil
}

// safeImageMIME 出口再白名单一次:即使库里的 mime 被后续写入方污染,
// 预览响应也不会变成 text/html 之类的可执行类型。
func safeImageMIME(mimeType string) string {
	if _, ok := allowedMIMETypes[mimeType]; ok {
		return mimeType
	}
	return "application/octet-stream"
}

// GetAssetList 组织内分页检索(素材选择器用)。
func (s *AssetService) GetAssetList(req modelRequest.AssetListSearch, orgID uint) ([]model.MediaAsset, int64, error) {
	if global.GVA_DB == nil || orgID == 0 {
		return nil, 0, fmt.Errorf("数据库或组织身份无效")
	}
	db := global.GVA_DB.Model(&model.MediaAsset{}).Where("org_id IN ?", companyScopeIDs(orgID))
	if req.ProcessingStatus != "" {
		db = db.Where("processing_status = ?", req.ProcessingStatus)
	}
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		pattern := "%" + escapeLikePattern(strings.ToLower(keyword)) + "%"
		db = db.Where("LOWER(name) LIKE ? OR LOWER(original_filename) LIKE ?", pattern, pattern)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计素材失败: %w", err)
	}
	list := make([]model.MediaAsset, 0)
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询素材失败: %w", err)
	}
	return list, total, nil
}

// readAssetContent 按相对路径读文件(仅供服务内部喂模型使用,不做 MIME 嗅探兜底)。
func readAssetContent(ctx context.Context, provider, objectKey, mimeType, filename string) (AssetContent, error) {
	if objectKey == "" {
		return AssetContent{}, fmt.Errorf("素材存储路径为空")
	}
	if mimeType == "" {
		return AssetContent{}, fmt.Errorf("素材 MIME 类型缺失")
	}
	store, err := assetStoreByName(provider)
	if err != nil {
		return AssetContent{}, err
	}
	content, err := store.Get(ctx, objectKey)
	if err != nil {
		return AssetContent{}, fmt.Errorf("读取素材文件失败: %w", err)
	}
	return AssetContent{MIMEType: safeImageMIME(mimeType), Content: content, Filename: filename}, nil
}

func storageRoot() string {
	root := global.GVA_CONFIG.Local.StorePath
	if root == "" {
		root = "uploads/file"
	}
	return root
}

// escapeLikePattern 转义 LIKE 通配符,避免关键词里的 % / _ 改变匹配语义。
func escapeLikePattern(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}

func displayName(filename string) string {
	base := filepath.Base(filename)
	if name := strings.TrimSuffix(base, filepath.Ext(base)); name != "" {
		return name
	}
	return base
}

func companyScopeIDs(companyID uint) []uint {
	ids := orgService.Service.Organizational.GetCompanyScopeIDs(companyID)
	if len(ids) == 0 {
		return []uint{companyID}
	}
	return ids
}
