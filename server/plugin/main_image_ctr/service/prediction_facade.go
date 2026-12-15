package service

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model"
)

// VersionPrediction 是企业视觉资产闭环读取的稳定预测摘要。
type VersionPrediction struct {
	AssetVersionID uint
	TaskID         uint
	TaskImageID    uint
	Score          int
	Grade          string
	PrimaryAdvice  string
	Status         string
}

// GetLatestVersionPredictions 返回公司内各素材版本最近一次成功诊断。
// versionAssets 同时校验版本与实际诊断媒体一致，避免错误关联污染经营闭环。
func GetLatestVersionPredictions(ctx context.Context, productID uint, versionAssets map[uint]uint, orgID uint) (map[uint]VersionPrediction, error) {
	result := make(map[uint]VersionPrediction)
	if len(versionAssets) == 0 {
		return result, nil
	}
	if global.GVA_DB == nil || orgID == 0 || productID == 0 {
		return result, fmt.Errorf("数据库或公司租户身份无效")
	}
	type row struct {
		AssetVersionID uint
		AssetID        uint
		TaskID         uint
		TaskImageID    uint
		Score          int
		Grade          string
		PrimaryAdvice  string
		Status         string
	}
	versionIDs := make([]uint, 0, len(versionAssets))
	for versionID := range versionAssets {
		versionIDs = append(versionIDs, versionID)
	}
	rows := make([]row, 0)
	err := global.GVA_DB.WithContext(ctx).Table(model.TaskImage{}.TableName()+" AS i").
		Select("i.asset_version_id, i.asset_id, i.task_id, i.id AS task_image_id, i.score, i.grade, i.primary_advice, t.status").
		Joins("JOIN "+model.Task{}.TableName()+" AS t ON t.id = i.task_id AND t.deleted_at IS NULL").
		Where("i.asset_version_id IN ? AND i.deleted_at IS NULL AND t.org_id = ? AND t.product_id = ? AND t.status = ?", versionIDs, orgID, productID, model.StatusSucceeded).
		Order("i.asset_version_id ASC, t.created_at DESC, i.id DESC").Scan(&rows).Error
	if err != nil {
		return result, fmt.Errorf("查询素材版本最新CTR预测失败: %w", err)
	}
	for _, item := range rows {
		if versionAssets[item.AssetVersionID] != item.AssetID {
			continue
		}
		if _, exists := result[item.AssetVersionID]; exists {
			continue
		}
		result[item.AssetVersionID] = VersionPrediction{
			AssetVersionID: item.AssetVersionID, TaskID: item.TaskID, TaskImageID: item.TaskImageID,
			Score: item.Score, Grade: item.Grade, PrimaryAdvice: item.PrimaryAdvice, Status: item.Status,
		}
	}
	return result, nil
}
