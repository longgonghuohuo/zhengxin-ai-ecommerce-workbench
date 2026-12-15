package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	ProcessingStatusReady  = "ready"
	ProcessingStatusFailed = "failed"
)

// MediaAsset 素材库资产。存储路径不暴露给前端,预览一律走 /mediaLibrary/previewAsset。
type MediaAsset struct {
	global.GVA_MODEL
	OrgID            *uint          `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_media_assets_org_hash;comment:所属组织ID"`
	SourceOrgID      *uint          `json:"sourceOrgId" gorm:"column:source_org_id;index;comment:上传时所在组织节点ID"`
	OwnerID          uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:上传用户ID"`
	Name             string         `json:"name" gorm:"column:name;size:255;not null;comment:展示名称"`
	OriginalFilename string         `json:"originalFilename" gorm:"column:original_filename;size:255;not null;comment:原始文件名"`
	MIMEType         string         `json:"mimeType" gorm:"column:mime_type;size:64;not null;comment:MIME类型"`
	FileSize         int64          `json:"fileSize" gorm:"column:file_size;not null;comment:文件字节数"`
	Width            int            `json:"width" gorm:"column:width;default:0;comment:图片宽度"`
	Height           int            `json:"height" gorm:"column:height;default:0;comment:图片高度"`
	ContentHash      string         `json:"-" gorm:"column:content_hash;size:64;not null;uniqueIndex:idx_media_assets_org_hash;comment:内容sha256,组织内去重"`
	StorageProvider  string         `json:"storageProvider" gorm:"column:storage_provider;size:32;not null;default:local;index;comment:local/qiniu"`
	StoragePath      string         `json:"-" gorm:"column:storage_path;size:512;not null;comment:原图相对存储路径"`
	AnalysisImage    string         `json:"-" gorm:"column:analysis_image;size:512;comment:分析副本相对存储路径,空表示不可用于诊断"`
	ProcessingStatus string         `json:"processingStatus" gorm:"column:processing_status;size:16;not null;index;comment:处理状态 ready/failed"`
	Description      string         `json:"description" gorm:"column:description;size:10000;comment:描述"`
	Tags             datatypes.JSON `json:"tags" gorm:"column:tags;type:jsonb;not null;default:'[]';comment:标签数组"`
	AIMetadata       datatypes.JSON `json:"aiMetadata" gorm:"column:ai_metadata;type:jsonb;not null;default:'{}';comment:AI生成来源元数据"`
}

func (MediaAsset) TableName() string { return "media_assets" }
