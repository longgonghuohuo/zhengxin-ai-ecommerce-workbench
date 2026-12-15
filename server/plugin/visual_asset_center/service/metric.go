package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"sort"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	ctrService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/service"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
	vacResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/response"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxMetricFileSize = 5 * 1024 * 1024
	maxMetricRows     = 5000
	maxReturnedErrors = 200
)

type MetricService struct{}

func (s *MetricService) ImportMetrics(ctx context.Context, file *multipart.FileHeader, actor Actor) (*vacResponse.MetricImportResult, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	if file == nil || file.Size <= 0 || file.Size > maxMetricFileSize {
		return nil, fmt.Errorf("指标文件为空或超过 %dMB", maxMetricFileSize/1024/1024)
	}
	content, err := readMetricFile(file)
	if err != nil {
		return nil, err
	}
	rows, rowErrors, err := parseMetricFile(content, file.Filename)
	if err != nil {
		return nil, err
	}
	if len(rows)+len(rowErrors) > maxMetricRows {
		return nil, fmt.Errorf("指标文件最多允许 %d 行数据", maxMetricRows)
	}
	batch := vacModel.MetricImportBatch{
		OrgID: uintPointer(actor.CompanyID), SourceOrgID: uintPointer(actor.SourceOrgID), OwnerID: actor.UserID,
		Filename: trimText(filepath.Base(file.Filename), 255), Status: vacModel.ImportStatusSucceeded,
		TotalRows: len(rows) + len(rowErrors), Errors: jsonValue([]vacResponse.MetricRowError{}, "[]"),
	}
	result := &vacResponse.MetricImportResult{Errors: make([]vacResponse.MetricRowError, 0)}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&batch).Error; err != nil {
			return fmt.Errorf("创建指标导入批次失败: %w", err)
		}
		for _, parsed := range rows {
			var version vacModel.AssetVersion
			if err := tx.Where("id = ? AND org_id = ?", parsed.AssetVersionID, actor.CompanyID).First(&version).Error; err != nil {
				rowErrors = append(rowErrors, vacResponse.MetricRowError{Row: parsed.SourceRow, Message: "素材版本不存在或不属于当前公司"})
				continue
			}
			publicationID, err := matchPublication(tx, parsed, actor.CompanyID)
			if err != nil {
				return err
			}
			snapshot := vacModel.MetricSnapshot{
				OrgID: uintPointer(actor.CompanyID), BatchID: batch.ID, AssetVersionID: parsed.AssetVersionID,
				PublicationID: publicationID, Platform: parsed.Platform, StoreName: parsed.StoreName,
				ListingID: parsed.ListingID, Placement: parsed.Placement, StartDate: parsed.StartDate, EndDate: parsed.EndDate,
				Impressions: parsed.Impressions, Clicks: parsed.Clicks, Orders: parsed.Orders, GMVCents: parsed.GMVCents,
				SourceRow: parsed.SourceRow, SourceHash: parsed.SourceHash,
			}
			insert := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&snapshot)
			if insert.Error != nil {
				return fmt.Errorf("写入第 %d 行指标失败: %w", parsed.SourceRow, insert.Error)
			}
			if insert.RowsAffected == 0 {
				result.SkippedRows++
			} else {
				result.ImportedRows++
			}
		}
		result.BatchID = batch.ID
		result.TotalRows = batch.TotalRows
		result.ErrorRows = len(rowErrors)
		result.Errors = limitedMetricErrors(rowErrors)
		batch.ImportedRows = result.ImportedRows
		batch.SkippedRows = result.SkippedRows
		batch.ErrorRows = result.ErrorRows
		batch.Errors = jsonValue(result.Errors, "[]")
		if result.ImportedRows == 0 && result.SkippedRows == 0 && result.ErrorRows > 0 {
			batch.Status = vacModel.ImportStatusFailed
		}
		if err := tx.Model(&batch).Updates(map[string]any{
			"status": batch.Status, "imported_rows": batch.ImportedRows, "skipped_rows": batch.SkippedRows,
			"error_rows": batch.ErrorRows, "errors": batch.Errors,
		}).Error; err != nil {
			return fmt.Errorf("更新指标导入批次失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *MetricService) GetClosedLoop(ctx context.Context, productID uint, actor Actor) (*vacResponse.ClosedLoop, error) {
	if global.GVA_DB == nil || productID == 0 {
		return nil, fmt.Errorf("数据库或商品ID无效")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var product vacModel.Product
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", productID, actor.CompanyID).First(&product).Error; err != nil {
		return nil, fmt.Errorf("商品不存在或无权查看闭环: %w", err)
	}
	versions := make([]vacModel.AssetVersion, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("product_id = ? AND org_id = ? AND asset_type = ?", productID, actor.CompanyID, vacModel.AssetTypeMain).
		Order("version ASC").Find(&versions).Error; err != nil {
		return nil, fmt.Errorf("查询主图版本失败: %w", err)
	}
	result := &vacResponse.ClosedLoop{ProductID: productID, Versions: make([]vacResponse.VersionPerformance, 0, len(versions))}
	if len(versions) == 0 {
		return result, nil
	}
	versionIDs := make([]uint, 0, len(versions))
	assetIDs := make([]uint, 0, len(versions))
	versionAssets := make(map[uint]uint, len(versions))
	for _, version := range versions {
		versionIDs = append(versionIDs, version.ID)
		assetIDs = append(assetIDs, version.MediaAssetID)
		versionAssets[version.ID] = version.MediaAssetID
	}
	assets := make([]mediaModel.MediaAsset, 0)
	assetScopeIDs := orgService.Service.Organizational.GetCompanyScopeIDs(actor.CompanyID)
	if err := global.GVA_DB.WithContext(ctx).Where("id IN ? AND org_id IN ?", assetIDs, assetScopeIDs).Find(&assets).Error; err != nil {
		return nil, fmt.Errorf("查询主图媒体素材失败: %w", err)
	}
	assetMap := make(map[uint]mediaModel.MediaAsset, len(assets))
	for _, asset := range assets {
		assetMap[asset.ID] = asset
	}
	type aggregate struct {
		AssetVersionID uint
		Impressions    int64
		Clicks         int64
		Orders         int64
		GMVCents       int64
	}
	aggregates := make([]aggregate, 0)
	if err := global.GVA_DB.WithContext(ctx).Model(&vacModel.MetricSnapshot{}).
		Select("asset_version_id, SUM(impressions) AS impressions, SUM(clicks) AS clicks, SUM(orders) AS orders, SUM(gmv_cents) AS gmv_cents").
		Where("org_id = ? AND asset_version_id IN ?", actor.CompanyID, versionIDs).
		Group("asset_version_id").Scan(&aggregates).Error; err != nil {
		return nil, fmt.Errorf("聚合主图经营指标失败: %w", err)
	}
	aggregateMap := make(map[uint]aggregate, len(aggregates))
	for _, item := range aggregates {
		aggregateMap[item.AssetVersionID] = item
	}
	predictions, err := ctrService.GetLatestVersionPredictions(ctx, productID, versionAssets, actor.CompanyID)
	if err != nil {
		return nil, err
	}
	for _, version := range versions {
		agg := aggregateMap[version.ID]
		item := vacResponse.VersionPerformance{
			AssetVersionItem: vacResponse.AssetVersionItem{AssetVersion: version, Asset: assetMap[version.MediaAssetID]},
			Impressions:      agg.Impressions, Clicks: agg.Clicks, Orders: agg.Orders, GMVCents: agg.GMVCents,
		}
		if agg.Impressions > 0 {
			item.ActualCTR = float64(agg.Clicks) / float64(agg.Impressions)
		}
		if agg.Clicks > 0 {
			item.ConversionRate = float64(agg.Orders) / float64(agg.Clicks)
		}
		if prediction, ok := predictions[version.ID]; ok {
			item.Prediction = &vacResponse.PredictionSummary{
				TaskID: prediction.TaskID, TaskImageID: prediction.TaskImageID, Score: prediction.Score,
				Grade: prediction.Grade, PrimaryAdvice: prediction.PrimaryAdvice, PredictionStatus: prediction.Status,
			}
		}
		result.Versions = append(result.Versions, item)
	}
	assignPerformanceRanks(result.Versions)
	return result, nil
}

func readMetricFile(file *multipart.FileHeader) ([]byte, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("打开指标文件失败: %w", err)
	}
	defer reader.Close()
	content, err := io.ReadAll(io.LimitReader(reader, maxMetricFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("读取指标文件失败: %w", err)
	}
	if len(content) == 0 || len(content) > maxMetricFileSize {
		return nil, fmt.Errorf("指标文件为空或超过 %dMB", maxMetricFileSize/1024/1024)
	}
	return content, nil
}

func parseMetricFile(content []byte, filename string) ([]parsedMetricRow, []vacResponse.MetricRowError, error) {
	extension := strings.ToLower(filepath.Ext(filename))
	switch extension {
	case ".csv":
		rows, rowErrors := parseMetricCSV(bytes.NewReader(content), 0)
		return rows, rowErrors, nil
	case ".xlsx":
		workbook, err := excelize.OpenReader(bytes.NewReader(content))
		if err != nil {
			return nil, nil, fmt.Errorf("打开Excel指标文件失败: %w", err)
		}
		defer workbook.Close()
		sheets := workbook.GetSheetList()
		if len(sheets) == 0 {
			return nil, nil, fmt.Errorf("Excel指标文件没有工作表")
		}
		records, err := workbook.GetRows(sheets[0])
		if err != nil {
			return nil, nil, fmt.Errorf("读取Excel首个工作表失败: %w", err)
		}
		var buffer bytes.Buffer
		writer := csv.NewWriter(&buffer)
		if err := writer.WriteAll(records); err != nil {
			return nil, nil, fmt.Errorf("转换Excel指标行失败: %w", err)
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			return nil, nil, fmt.Errorf("转换Excel指标行失败: %w", err)
		}
		rows, rowErrors := parseMetricCSV(&buffer, 0)
		return rows, rowErrors, nil
	default:
		return nil, nil, fmt.Errorf("仅支持 .csv 和 .xlsx 指标文件")
	}
}

func matchPublication(tx *gorm.DB, row parsedMetricRow, orgID uint) (*uint, error) {
	var publication vacModel.AssetPublication
	db := tx.Where("org_id = ? AND asset_version_id = ? AND platform = ? AND placement = ?", orgID, row.AssetVersionID, row.Platform, row.Placement)
	if row.StoreName != "" {
		db = db.Where("store_name = ?", row.StoreName)
	}
	if row.ListingID != "" {
		db = db.Where("listing_id = ?", row.ListingID)
	}
	err := db.Order("started_at DESC").First(&publication).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("匹配第 %d 行投放记录失败: %w", row.SourceRow, err)
	}
	return uintPointer(publication.ID), nil
}

func limitedMetricErrors(errorsIn []vacResponse.MetricRowError) []vacResponse.MetricRowError {
	if len(errorsIn) <= maxReturnedErrors {
		return errorsIn
	}
	return append([]vacResponse.MetricRowError(nil), errorsIn[:maxReturnedErrors]...)
}

func assignPerformanceRanks(items []vacResponse.VersionPerformance) {
	predictionIndexes := make([]int, 0)
	actualIndexes := make([]int, 0)
	for index := range items {
		if items[index].Prediction != nil {
			predictionIndexes = append(predictionIndexes, index)
		}
		if items[index].Impressions > 0 {
			actualIndexes = append(actualIndexes, index)
		}
	}
	sort.SliceStable(predictionIndexes, func(i, j int) bool {
		return items[predictionIndexes[i]].Prediction.Score > items[predictionIndexes[j]].Prediction.Score
	})
	sort.SliceStable(actualIndexes, func(i, j int) bool {
		return items[actualIndexes[i]].ActualCTR > items[actualIndexes[j]].ActualCTR
	})
	for rank, index := range predictionIndexes {
		value := rank + 1
		items[index].PredictionRank = &value
	}
	for rank, index := range actualIndexes {
		value := rank + 1
		items[index].ActualCTRRank = &value
	}
	for index := range items {
		if items[index].PredictionRank != nil && items[index].ActualCTRRank != nil {
			value := *items[index].PredictionRank - *items[index].ActualCTRRank
			items[index].RankDelta = &value
		}
	}
}

func MetricTemplateCSV() []byte {
	return []byte(strings.Join([]string{
		"asset_version_id,platform,store_name,listing_id,placement,start_date,end_date,impressions,clicks,orders,gmv",
		"101,天猫,旗舰店,ITEM-001,搜索主图,2026-07-01,2026-07-07,1000,37,5,1288.60",
	}, "\n") + "\n")
}
