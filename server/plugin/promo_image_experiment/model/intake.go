package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

// IntakeIssue 是解析时发现的一条数据质量问题。
// 数字必须过人眼：解析结果连同问题清单一起展示，用户确认后才入库。
type IntakeIssue struct {
	Kind   string `json:"kind"`   // uctr_mismatch / duplicate_snapshot / small_sample / missing_field / unmapped_image
	Row    int    `json:"row"`    // 源表行号，便于用户回查
	Detail string `json:"detail"` // 中文说明
}

// 数据质量问题类型。
const (
	IssueUCTRMismatch      = "uctr_mismatch"      // 表内 UCTR 与点击UV除以曝光UV 对不上
	IssueDuplicateSnapshot = "duplicate_snapshot" // 同实验同版本重复出现（旧快照）
	IssueSmallSample       = "small_sample"       // 曝光量过小，判不出结果
	IssueMissingField      = "missing_field"      // 缺关键字段
	IssueUnmappedImage     = "unmapped_image"     // 图片未能与实验行对应
)

// ParsedVariant 解析出的一个版本行，确认后写入 Variant。
type ParsedVariant struct {
	Row          int     `json:"row"`
	Label        string  `json:"label"`
	Role         string  `json:"role"`
	ImageRef     string  `json:"imageRef"` // 源表中的图片引用，WPS 为 DISPIMG ID
	AssetID      uint    `json:"assetId"`  // 落库后的媒体库素材ID
	TrafficSplit float64 `json:"trafficSplit"`
	ImpressionPV float64 `json:"impressionPv"`
	ImpressionUV float64 `json:"impressionUv"`
	ClickPV      float64 `json:"clickPv"`
	ClickUV      float64 `json:"clickUv"`
	SheetUctr    float64 `json:"sheetUctr"` // 源表里写的 UCTR，用于与复算值对账
	Feedback     string  `json:"feedback"`
}

// ParsedExperiment 解析出的一轮实验。
type ParsedExperiment struct {
	Name        string          `json:"name"`
	SKU         string          `json:"sku"`
	WindowRaw   string          `json:"windowRaw"`
	WindowStart *time.Time      `json:"windowStart"`
	WindowEnd   *time.Time      `json:"windowEnd"`
	Analysis    string          `json:"analysis"`
	NextStep    string          `json:"nextStep"`
	Variants    []ParsedVariant `json:"variants"`
}

// IntakeParsedResult 是确认页展示的全部内容。
type IntakeParsedResult struct {
	SourceRows      int                `json:"sourceRows"`      // 源表版本行数
	DuplicateRows   int                `json:"duplicateRows"`   // 去掉的重复快照行数
	AnalysisRows    int                `json:"analysisRows"`    // 去重后的分析记录数
	ExperimentCount int                `json:"experimentCount"` // 实验组数
	UniqueImages    int                `json:"uniqueImages"`    // 唯一图片数
	Experiments     []ParsedExperiment `json:"experiments"`
}

// Intake 一次进料会话。对话框负责收，系统整理成表，人确认后才算数。
type Intake struct {
	global.GVA_MODEL
	OrgID        *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	OwnerID      uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:提交人用户ID"`
	ProductID    *uint          `json:"productId" gorm:"column:product_id;index;comment:产品事实ID，进料时可为空"`
	Kind         string         `json:"kind" gorm:"column:kind;size:16;not null;index;comment:excel images text metrics"`
	RawFileName  string         `json:"rawFileName" gorm:"column:raw_file_name;size:512;comment:上传文件名"`
	RawFile      []byte         `json:"-" gorm:"column:raw_file;type:bytea;comment:原始文件字节，供异步解析读取"`
	RawText      string         `json:"rawText" gorm:"column:raw_text;type:text;comment:粘贴的文本"`
	ParsedResult datatypes.JSON `json:"parsedResult" swaggertype:"object" gorm:"column:parsed_result;type:jsonb;not null;default:'{}';comment:解析出的结构化表"`
	Issues       datatypes.JSON `json:"issues" swaggertype:"array,object" gorm:"column:issues;type:jsonb;not null;default:'[]';comment:数据质量问题清单"`
	Status       string         `json:"status" gorm:"column:status;size:32;not null;index;comment:parsing awaiting_confirm confirmed rejected failed"`
	ErrorMessage string         `json:"errorMessage" gorm:"column:error_message;size:1000;comment:解析失败原因"`
	QueueVersion int            `json:"-" gorm:"column:queue_version;not null;default:1;comment:解析队列幂等版本"`
	ConfirmedBy  uint           `json:"confirmedBy" gorm:"column:confirmed_by;comment:确认人用户ID"`
	ConfirmedAt  *time.Time     `json:"confirmedAt" gorm:"column:confirmed_at;comment:确认时间"`
}

func (Intake) TableName() string { return "promo_image_intakes" }
