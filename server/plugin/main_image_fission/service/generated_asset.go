package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	"go.uber.org/zap"
	"gorm.io/datatypes"
)

func registerGeneratedAsset(content []byte, mimeType string, ownerID, orgID, sourceOrgID, taskID, planID uint) (uint, error) {
	// All generation paths (plain, uploaded originals, preserved reference group)
	// share the same final file and therefore the same preview/download dimensions.
	content, err := normalizeMainImageOutput(content, mimeType)
	if err != nil {
		return 0, err
	}
	mimeType = "image/png"
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := fmt.Sprintf("main-image-fission-%d-%d-%s%s", taskID, planID, time.Now().Format("20060102-150405"), extensionForMIME(mimeType))
	part, err := writer.CreateFormFile("files", filename)
	if err != nil {
		return 0, fmt.Errorf("创建生成图上传字段失败: %w", err)
	}
	if _, err := part.Write(content); err != nil {
		return 0, fmt.Errorf("写入生成图上传字段失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return 0, fmt.Errorf("关闭生成图上传表单失败: %w", err)
	}
	request, err := http.NewRequest(http.MethodPost, "/", &body)
	if err != nil {
		return 0, fmt.Errorf("创建生成图上传请求失败: %w", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(24 << 20); err != nil {
		return 0, fmt.Errorf("解析生成图上传表单失败: %w", err)
	}
	if request.MultipartForm == nil {
		return 0, errors.New("解析生成图上传表单失败: multipart form 为空")
	}
	defer func() {
		if err := request.MultipartForm.RemoveAll(); err != nil {
			global.GVA_LOG.Warn("清理主图裂变临时文件失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("planId", planID))
		}
	}()
	uploaded, err := mediaService.Service.Asset.UploadAssetsWithSource(request.MultipartForm.File["files"], nil, ownerID, orgID, sourceOrgID)
	if err != nil {
		return 0, fmt.Errorf("生成图写入素材库失败: %w", err)
	}
	if len(uploaded.Items) != 1 || uploaded.Items[0].Asset == nil {
		message := "素材库未返回生成图记录"
		if len(uploaded.Items) == 1 && uploaded.Items[0].Error != "" {
			message = uploaded.Items[0].Error
		}
		return 0, fmt.Errorf("生成图写入素材库失败: %s", message)
	}
	item := uploaded.Items[0]
	if item.Error != "" && !item.Duplicate {
		return 0, fmt.Errorf("生成图写入素材库失败: %s", item.Error)
	}
	// 企业素材库会按内容哈希去重。重复内容可能是产品原图或同企业
	// 他人的既有素材，绝不能用本次生成任务覆盖其描述、标签和来源元数据。
	if item.Duplicate {
		return item.Asset.ID, nil
	}
	metadata, err := json.Marshal(map[string]any{"source": "main_image_fission", "taskId": taskID, "planId": planID})
	if err != nil {
		return 0, fmt.Errorf("编码生成图元数据失败: %w", err)
	}
	description := fmt.Sprintf("爆款主图裂变任务 #%d 的方案 #%d", taskID, planID)
	if err := mediaService.Service.Asset.UpdateAssetAIMetadata(item.Asset.ID, orgID, description,
		datatypes.JSON([]byte(`["AI生成","主图裂变"]`)), datatypes.JSON(metadata)); err != nil {
		global.GVA_LOG.Warn("生成图已入素材库但元数据更新失败", zap.Error(err), zap.Uint("assetId", item.Asset.ID), zap.Uint("taskId", taskID), zap.Uint("planId", planID))
	}
	return item.Asset.ID, nil
}
