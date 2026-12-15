package response

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
)

type ProductDetail struct {
	Product  vacModel.Product         `json:"product"`
	SKUs     []vacModel.SKU           `json:"skus"`
	Sections []vacModel.DetailSection `json:"sections"`
}

type AssetVersionItem struct {
	vacModel.AssetVersion
	Asset model.MediaAsset `json:"asset"`
}

type MetricRowError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

type MetricImportResult struct {
	BatchID      uint             `json:"batchId"`
	TotalRows    int              `json:"totalRows"`
	ImportedRows int              `json:"importedRows"`
	SkippedRows  int              `json:"skippedRows"`
	ErrorRows    int              `json:"errorRows"`
	Errors       []MetricRowError `json:"errors"`
}

type PredictionSummary struct {
	TaskID           uint   `json:"taskId"`
	TaskImageID      uint   `json:"taskImageId"`
	Score            int    `json:"score"`
	Grade            string `json:"grade"`
	PrimaryAdvice    string `json:"primaryAdvice"`
	PredictionStatus string `json:"predictionStatus"`
}

type VersionPerformance struct {
	AssetVersionItem
	Prediction     *PredictionSummary `json:"prediction"`
	Impressions    int64              `json:"impressions"`
	Clicks         int64              `json:"clicks"`
	Orders         int64              `json:"orders"`
	GMVCents       int64              `json:"gmvCents"`
	ActualCTR      float64            `json:"actualCtr"`
	ConversionRate float64            `json:"conversionRate"`
	PredictionRank *int               `json:"predictionRank"`
	ActualCTRRank  *int               `json:"actualCtrRank"`
	RankDelta      *int               `json:"rankDelta"`
}

type ClosedLoop struct {
	ProductID uint                 `json:"productId"`
	Versions  []VersionPerformance `json:"versions"`
}

type DetailGenerationConfig struct {
	Available         bool   `json:"available"`
	UnavailableReason string `json:"unavailableReason,omitempty"`
	ModelName         string `json:"modelName,omitempty"`
	MaxProductImages  int    `json:"maxProductImages"`
}
