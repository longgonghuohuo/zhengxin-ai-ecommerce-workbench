package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model"
	res "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model/response"
	media "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
	"gorm.io/gorm/clause"
)

func checkGrant(ctx context.Context, id, owner, org uint) error {
	if err := identity(owner, org); err != nil {
		return err
	}
	var grant model.AssetGrant
	if err := scoped(ctx, owner, org).Where("asset_id = ?", id).First(&grant).Error; err != nil {
		return fmt.Errorf("素材不存在或无权访问")
	}
	return nil
}
func grantAsset(ctx context.Context, id, owner, org uint) error {
	grant := model.AssetGrant{OrgID: &org, OwnerID: &owner, AssetID: &id}
	return global.GVA_DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&grant).Error
}

type AssetDelivery struct {
	Content  []byte
	MIMEType string
	Filename string
}

func (s *TaskService) GetAsset(ctx context.Context, id, owner, org uint) (AssetDelivery, error) {
	if err := checkGrant(ctx, id, owner, org); err != nil {
		return AssetDelivery{}, err
	}
	d, err := media.Service.Asset.GetAssetDelivery(ctx, id, org)
	return AssetDelivery{Content: d.Content, MIMEType: d.MIMEType, Filename: d.Filename}, err
}
func (s *TaskService) UploadProducts(ctx context.Context, files []*multipart.FileHeader, owner, org uint) ([]res.Asset, error) {
	out := make([]res.Asset, 0)
	if err := identity(owner, org); err != nil {
		return out, err
	}
	if len(files) < 1 || len(files) > maxImages {
		return out, fmt.Errorf("每次上传 1–4 张图片")
	}
	for _, f := range files {
		if f == nil || f.Size <= 0 || f.Size > 20<<20 {
			return out, fmt.Errorf("单张图片必须在 20MB 内")
		}
		file, err := f.Open()
		if err != nil {
			return out, err
		}
		head := make([]byte, 512)
		n, readErr := io.ReadFull(file, head)
		closeErr := file.Close()
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			return out, readErr
		}
		if closeErr != nil {
			return out, closeErr
		}
		switch http.DetectContentType(head[:n]) {
		case "image/png", "image/jpeg", "image/webp":
		default:
			return out, fmt.Errorf("仅支持 PNG、JPEG、WebP 图片")
		}
	}
	uploaded, err := media.Service.Asset.UploadAssets(files, nil, owner, org)
	if err != nil {
		return out, err
	}
	for i, item := range uploaded.Items {
		if item.Asset == nil || (item.Error != "" && !item.Duplicate) {
			return out, fmt.Errorf("图片上传失败，请重试: %s", item.Error)
		}
		if err := grantAsset(ctx, item.Asset.ID, owner, org); err != nil {
			return out, fmt.Errorf("保存图片访问关系失败: %w", err)
		}
		out = append(out, res.Asset{ID: item.Asset.ID, Name: files[i].Filename})
	}
	return out, nil
}
func registerResult(ctx context.Context, img mm.GeneratedImage, task model.Task) (uint, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("files", fmt.Sprintf("low-angle-%d%s", task.ID, mm.ImageExtension(img.MIMEType)))
	if err != nil {
		return 0, err
	}
	if _, err := part.Write(img.Content); err != nil {
		return 0, err
	}
	if err := writer.Close(); err != nil {
		return 0, err
	}
	reader := multipart.NewReader(&body, writer.Boundary())
	form, err := reader.ReadForm(24 << 20)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := form.RemoveAll(); err != nil {
			global.GVA_LOG.Warn("清理低角度广告图临时素材失败", zap.Error(err), zap.Uint("taskId", task.ID))
		}
	}()
	assets, err := Service.Task.UploadProducts(ctx, form.File["files"], *task.OwnerID, *task.OrgID)
	if err != nil {
		return 0, err
	}
	if len(assets) != 1 {
		return 0, fmt.Errorf("素材库未返回单张结果")
	}
	return assets[0].ID, nil
}
