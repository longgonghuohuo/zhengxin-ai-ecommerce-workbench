package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mediaRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model/request"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	"gorm.io/gorm"
)

const (
	// 进料图片与生成候选图分别归入固定素材集，方便运营在素材库里回查。
	intakeCollectionName    = "推广图实验-历史素材"
	generatedCollectionName = "推广图实验-候选图"
)

// loadAssetContent 取素材原图字节，供视觉模型与图生图使用。
func loadAssetContent(ctx context.Context, assetID, orgID uint) (mediaResponseDelivery, error) {
	delivery, err := mediaService.Service.Asset.GetAssetDelivery(ctx, assetID, orgID)
	if err != nil {
		return mediaResponseDelivery{}, fmt.Errorf("读取素材 %d 失败: %w", assetID, err)
	}
	return mediaResponseDelivery{Content: delivery.Content, MIMEType: delivery.MIMEType}, nil
}

type mediaResponseDelivery struct {
	Content  []byte
	MIMEType string
}

// registerAsset 把一段图片字节写入素材库并返回素材记录。
//
// 走 media_library 的公开上传接口而不是自己写文件：
// 去重、OSS、缩略图、识别与向量都在那条链路上，绕过去会得到一份不完整的素材。
func registerAsset(content []byte, mimeType, fileNamePrefix string, collectionID *uint, ownerID, orgID uint) (*mediaModel.MediaAsset, bool, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("files", fileNamePrefix+"-"+time.Now().Format("20060102-150405.000")+extensionForMIME(mimeType))
	if err != nil {
		return nil, false, fmt.Errorf("创建素材上传表单失败: %w", err)
	}
	if _, err := part.Write(content); err != nil {
		return nil, false, fmt.Errorf("写入素材上传表单失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, false, fmt.Errorf("关闭素材上传表单失败: %w", err)
	}

	request, err := http.NewRequest(http.MethodPost, "/", &body)
	if err != nil {
		return nil, false, fmt.Errorf("创建素材上传请求失败: %w", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(24 << 20); err != nil {
		return nil, false, fmt.Errorf("解析素材上传表单失败: %w", err)
	}
	if request.MultipartForm != nil {
		defer request.MultipartForm.RemoveAll()
	}
	if request.MultipartForm == nil {
		return nil, false, errors.New("素材上传表单为空")
	}

	files := request.MultipartForm.File["files"]
	if len(files) != 1 {
		return nil, false, fmt.Errorf("素材上传表单文件数量异常: %d", len(files))
	}
	result, err := mediaService.Service.Asset.UploadAssets(files, collectionID, ownerID, orgID)
	if err != nil {
		return nil, false, fmt.Errorf("素材写入素材库失败: %w", err)
	}
	if len(result.Items) != 1 || result.Items[0].Asset == nil {
		message := "素材库未返回记录"
		if len(result.Items) == 1 && result.Items[0].Error != "" {
			message = result.Items[0].Error
		}
		return nil, false, fmt.Errorf("素材写入素材库失败: %s", message)
	}

	item := result.Items[0]
	if item.Error != "" && !item.Duplicate {
		return nil, false, fmt.Errorf("素材写入素材库失败: %s", item.Error)
	}
	if item.Duplicate && collectionID != nil {
		if err := mediaService.Service.Collection.AddAssetsToCollection(mediaRequest.AssetCollectionRequest{
			CollectionID: *collectionID, AssetIDs: []uint{item.Asset.ID},
		}, orgID); err != nil {
			return nil, false, fmt.Errorf("重复素材加入素材集失败: %w", err)
		}
	}
	return item.Asset, item.Duplicate, nil
}

// ensureCollection 取或建一个组织内的固定素材集。
// 素材集名称没有唯一约束，用事务级 advisory lock 串行化创建，避免并发建出两个同名集。
func ensureCollection(ctx context.Context, name, description string, orgID, ownerID uint) (*uint, error) {
	var collection mediaModel.MediaCollection
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", int32(0x504945), int32(orgID)).Error; err != nil {
			return fmt.Errorf("锁定素材集失败: %w", err)
		}
		err := tx.Where("org_id = ? AND name = ?", orgID, name).First(&collection).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("查询素材集失败: %w", err)
		}
		orgIDCopy := orgID
		collection = mediaModel.MediaCollection{
			OrgID: &orgIDCopy, OwnerID: ownerID, Name: name, Description: description, SortOrder: 30,
		}
		if err := tx.Create(&collection).Error; err != nil {
			return fmt.Errorf("创建素材集失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &collection.ID, nil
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
