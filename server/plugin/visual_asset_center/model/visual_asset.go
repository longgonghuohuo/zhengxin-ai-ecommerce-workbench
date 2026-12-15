package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	ProductStatusActive   = "active"
	ProductStatusArchived = "archived"

	SectionKindPreset = "preset"
	SectionKindCustom = "custom"

	AssetTypeMain   = "main"
	AssetTypeDetail = "detail"
	AssetTypeSource = "source"

	VersionStatusDraft    = "draft"
	VersionStatusActive   = "active"
	VersionStatusArchived = "archived"

	AssetSourceUpload      = "upload"
	AssetSourceAIGenerated = "ai-generated"

	ImportStatusSucceeded = "succeeded"
	ImportStatusFailed    = "failed"

	GenerationStatusQueued     = "queued"
	GenerationStatusProcessing = "processing"
	GenerationStatusSucceeded  = "succeeded"
	GenerationStatusFailed     = "failed"
)

// Product 企业内按商品聚合的视觉资产根节点。
type Product struct {
	global.GVA_MODEL
	OrgID       *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:所属公司ID"`
	SourceOrgID *uint          `json:"sourceOrgId" gorm:"column:source_org_id;index;comment:创建时所在组织节点ID"`
	OwnerID     uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:创建用户ID"`
	Name        string         `json:"name" gorm:"column:name;size:255;not null;index;comment:商品名称"`
	Code        string         `json:"code" gorm:"column:code;size:128;index;comment:企业内部商品编码"`
	Brand       string         `json:"brand" gorm:"column:brand;size:128;comment:品牌"`
	Category    string         `json:"category" gorm:"column:category;size:128;index;comment:商品类目"`
	Platform    string         `json:"platform" gorm:"column:platform;size:64;comment:主要平台"`
	StoreName   string         `json:"storeName" gorm:"column:store_name;size:128;comment:主要店铺"`
	Status      string         `json:"status" gorm:"column:status;size:32;not null;default:active;index;comment:active/archived"`
	Tags        datatypes.JSON `json:"tags" gorm:"column:tags;type:jsonb;not null;default:'[]';comment:标签数组"`
}

func (Product) TableName() string { return "visual_asset_center_products" }

// SKU 商品下的可选规格记录。
type SKU struct {
	global.GVA_MODEL
	OrgID      *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:所属公司ID"`
	ProductID  uint           `json:"productId" gorm:"column:product_id;not null;index;comment:商品ID"`
	OwnerID    uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:创建用户ID"`
	Code       string         `json:"code" gorm:"column:code;size:128;index;comment:SKU编码"`
	Name       string         `json:"name" gorm:"column:name;size:255;not null;comment:SKU名称"`
	Attributes datatypes.JSON `json:"attributes" gorm:"column:attributes;type:jsonb;not null;default:'{}';comment:规格属性"`
	Status     string         `json:"status" gorm:"column:status;size:32;not null;default:active;index;comment:active/archived"`
}

func (SKU) TableName() string { return "visual_asset_center_skus" }

// DetailSection 商品详情页的业务区块。
type DetailSection struct {
	global.GVA_MODEL
	OrgID      *uint  `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_vac_section_scope;comment:所属公司ID"`
	ProductID  uint   `json:"productId" gorm:"column:product_id;not null;index;uniqueIndex:idx_vac_section_scope;comment:商品ID"`
	OwnerID    uint   `json:"ownerId" gorm:"column:owner_id;not null;index;comment:创建用户ID"`
	SectionKey string `json:"sectionKey" gorm:"column:section_key;size:64;not null;uniqueIndex:idx_vac_section_scope;comment:稳定区块标识"`
	Name       string `json:"name" gorm:"column:name;size:128;not null;comment:区块名称"`
	Kind       string `json:"kind" gorm:"column:kind;size:32;not null;index;comment:preset/custom"`
	SortOrder  int    `json:"sortOrder" gorm:"column:sort_order;not null;default:0;index;comment:排序权重"`
}

func (DetailSection) TableName() string { return "visual_asset_center_detail_sections" }

// AssetVersion 把媒体文件变成带业务语义和生命周期的商品素材版本。
type AssetVersion struct {
	global.GVA_MODEL
	OrgID           *uint      `json:"orgId" gorm:"column:org_id;not null;index;comment:所属公司ID"`
	SourceOrgID     *uint      `json:"sourceOrgId" gorm:"column:source_org_id;index;comment:创建时所在组织节点ID"`
	ProductID       uint       `json:"productId" gorm:"column:product_id;not null;index;comment:商品ID"`
	SKUID           *uint      `json:"skuId" gorm:"column:sku_id;index;comment:SKU ID"`
	SectionID       *uint      `json:"sectionId" gorm:"column:section_id;index;comment:详情页区块ID"`
	MediaAssetID    uint       `json:"mediaAssetId" gorm:"column:media_asset_id;not null;index;comment:媒体素材ID"`
	OwnerID         uint       `json:"ownerId" gorm:"column:owner_id;not null;index;comment:创建用户ID"`
	AssetType       string     `json:"assetType" gorm:"column:asset_type;size:32;not null;index;comment:main/detail/source"`
	Version         int        `json:"version" gorm:"column:version;not null;default:1;index;comment:范围内递增版本号"`
	Status          string     `json:"status" gorm:"column:status;size:32;not null;default:draft;index;comment:draft/active/archived"`
	ParentVersionID *uint      `json:"parentVersionId" gorm:"column:parent_version_id;index;comment:来源版本ID"`
	Source          string     `json:"source" gorm:"column:source;size:32;not null;default:upload;comment:upload/ai-generated"`
	Title           string     `json:"title" gorm:"column:title;size:255;comment:版本标题"`
	Note            string     `json:"note" gorm:"column:note;size:2000;comment:版本备注"`
	ActivatedAt     *time.Time `json:"activatedAt" gorm:"column:activated_at;comment:启用时间"`
}

func (AssetVersion) TableName() string { return "visual_asset_center_asset_versions" }

// AssetPublication 记录某素材版本在哪个业务位置上线。
type AssetPublication struct {
	global.GVA_MODEL
	OrgID          *uint      `json:"orgId" gorm:"column:org_id;not null;index;comment:所属公司ID"`
	AssetVersionID uint       `json:"assetVersionId" gorm:"column:asset_version_id;not null;index;comment:素材版本ID"`
	OwnerID        uint       `json:"ownerId" gorm:"column:owner_id;not null;index;comment:记录用户ID"`
	Platform       string     `json:"platform" gorm:"column:platform;size:64;not null;index;comment:平台"`
	StoreName      string     `json:"storeName" gorm:"column:store_name;size:128;comment:店铺"`
	ListingID      string     `json:"listingId" gorm:"column:listing_id;size:128;index;comment:平台商品标识"`
	Placement      string     `json:"placement" gorm:"column:placement;size:128;not null;index;comment:投放位置"`
	StartedAt      time.Time  `json:"startedAt" gorm:"column:started_at;not null;index;comment:上线时间"`
	EndedAt        *time.Time `json:"endedAt" gorm:"column:ended_at;comment:下线时间"`
	Note           string     `json:"note" gorm:"column:note;size:1000;comment:备注"`
}

func (AssetPublication) TableName() string { return "visual_asset_center_publications" }

// MetricImportBatch 一次指标文件导入的审计记录。
type MetricImportBatch struct {
	global.GVA_MODEL
	OrgID        *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:所属公司ID"`
	SourceOrgID  *uint          `json:"sourceOrgId" gorm:"column:source_org_id;index;comment:导入时所在组织节点ID"`
	OwnerID      uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:导入用户ID"`
	Filename     string         `json:"filename" gorm:"column:filename;size:255;not null;comment:原文件名"`
	Status       string         `json:"status" gorm:"column:status;size:32;not null;index;comment:succeeded/failed"`
	TotalRows    int            `json:"totalRows" gorm:"column:total_rows;not null;default:0;comment:数据总行数"`
	ImportedRows int            `json:"importedRows" gorm:"column:imported_rows;not null;default:0;comment:成功写入行数"`
	SkippedRows  int            `json:"skippedRows" gorm:"column:skipped_rows;not null;default:0;comment:幂等跳过行数"`
	ErrorRows    int            `json:"errorRows" gorm:"column:error_rows;not null;default:0;comment:错误行数"`
	Errors       datatypes.JSON `json:"errors" gorm:"column:errors;type:jsonb;not null;default:'[]';comment:逐行错误摘要"`
}

func (MetricImportBatch) TableName() string { return "visual_asset_center_metric_import_batches" }

// MetricSnapshot 某素材版本在一个时间段和投放位置的经营结果。
type MetricSnapshot struct {
	global.GVA_MODEL
	OrgID          *uint     `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_vac_metric_org_hash;comment:所属公司ID"`
	BatchID        uint      `json:"batchId" gorm:"column:batch_id;not null;index;comment:导入批次ID"`
	AssetVersionID uint      `json:"assetVersionId" gorm:"column:asset_version_id;not null;index;comment:素材版本ID"`
	PublicationID  *uint     `json:"publicationId" gorm:"column:publication_id;index;comment:投放记录ID"`
	Platform       string    `json:"platform" gorm:"column:platform;size:64;not null;index;comment:平台"`
	StoreName      string    `json:"storeName" gorm:"column:store_name;size:128;comment:店铺"`
	ListingID      string    `json:"listingId" gorm:"column:listing_id;size:128;index;comment:平台商品标识"`
	Placement      string    `json:"placement" gorm:"column:placement;size:128;not null;index;comment:投放位置"`
	StartDate      time.Time `json:"startDate" gorm:"column:start_date;type:date;not null;index;comment:指标开始日期"`
	EndDate        time.Time `json:"endDate" gorm:"column:end_date;type:date;not null;index;comment:指标结束日期"`
	Impressions    int64     `json:"impressions" gorm:"column:impressions;not null;default:0;comment:曝光量"`
	Clicks         int64     `json:"clicks" gorm:"column:clicks;not null;default:0;comment:点击量"`
	Orders         int64     `json:"orders" gorm:"column:orders;not null;default:0;comment:订单量"`
	GMVCents       int64     `json:"gmvCents" gorm:"column:gmv_cents;not null;default:0;comment:GMV分"`
	SourceRow      int       `json:"sourceRow" gorm:"column:source_row;not null;comment:原文件行号"`
	SourceHash     string    `json:"-" gorm:"column:source_hash;size:64;not null;uniqueIndex:idx_vac_metric_org_hash;comment:公司内幂等哈希"`
}

func (MetricSnapshot) TableName() string { return "visual_asset_center_metric_snapshots" }

// DetailGeneration 详情页区块的一次异步 AI 生成任务。
type DetailGeneration struct {
	global.GVA_MODEL
	OrgID              *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:所属公司ID"`
	SourceOrgID        *uint          `json:"sourceOrgId" gorm:"column:source_org_id;index;comment:发起时所在组织节点ID"`
	ProductID          uint           `json:"productId" gorm:"column:product_id;not null;index;comment:商品ID"`
	SKUID              *uint          `json:"skuId" gorm:"column:sku_id;index;comment:SKU ID"`
	SectionID          uint           `json:"sectionId" gorm:"column:section_id;not null;index;comment:目标详情页区块ID"`
	OwnerID            uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:发起用户ID"`
	ProductAssetIDs    datatypes.JSON `json:"productAssetIds" gorm:"column:product_asset_ids;type:jsonb;not null;default:'[]';comment:产品素材ID数组"`
	ReferenceAssetID   uint           `json:"referenceAssetId" gorm:"column:reference_asset_id;not null;index;comment:参考详情图素材ID"`
	GeneratedAssetID   *uint          `json:"generatedAssetId" gorm:"column:generated_asset_id;index;comment:生成媒体素材ID"`
	GeneratedVersionID *uint          `json:"generatedVersionId" gorm:"column:generated_version_id;index;comment:生成详情图版本ID"`
	Status             string         `json:"status" gorm:"column:status;size:32;not null;index;comment:queued/processing/succeeded/failed"`
	Prompt             string         `json:"prompt" gorm:"column:prompt;type:text;not null;comment:实际生成提示词"`
	ModelID            *uint          `json:"modelId" gorm:"column:model_id;comment:图片模型ID"`
	ModelName          string         `json:"modelName" gorm:"column:model_name;size:255;comment:图片模型名称"`
	ErrorMessage       string         `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	QueueVersion       int            `json:"-" gorm:"column:queue_version;not null;default:1;comment:队列幂等版本"`
	StartedAt          *time.Time     `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt         *time.Time     `json:"finishedAt" gorm:"column:finished_at;comment:结束时间"`
}

func (DetailGeneration) TableName() string { return "visual_asset_center_detail_generations" }
