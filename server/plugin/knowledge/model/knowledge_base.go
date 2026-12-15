package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/pgvector/pgvector-go"
)

/*
模型定义
*/

// KnowledgeBase 知识库
type KnowledgeBase struct {
	global.GVA_MODEL
	Name            string `gorm:"type:varchar(50);not null" json:"name"` // 知识库名称
	OrgID           *uint  `gorm:"index" json:"orgId"`                    // 组织ID
	Description     string `gorm:"type:varchar(255)" json:"description"`  // 知识库描述
	Tags            string `gorm:"type:varchar(255)" json:"tags"`         // 标签，逗号分隔
	Status          int    `gorm:"column:status;default:1;comment:状态 0禁用 1启用" json:"status"`
	ContentType     string `gorm:"column:content_type;type:varchar(16);default:'document';comment:知识库内容类型" json:"contentType"`
	VisibilityScope string `gorm:"column:visibility_scope;type:varchar(32);default:'organization';comment:可见范围" json:"visibilityScope"`
	CreatedBy       uint   `gorm:"column:created_by;comment:创建者"`
	UpdatedBy       uint   `gorm:"column:updated_by;comment:更新者"`
	DeletedBy       uint   `gorm:"column:deleted_by;comment:删除者"`
	// 资源关联
	DocumentCount int64      `gorm:"-" json:"documentCount"`              // 文档数量
	ChunkCount    int64      `gorm:"-" json:"chunkCount"`                 // 文档块数量
	Documents     []Document `gorm:"foreignKey:KnowledgeBaseID" json:"-"` // 关联文档
}

// TableName 设置表名
func (KnowledgeBase) TableName() string {
	return "knowledge_bases"
}

// 知识库状态常量
const (
	StatusDisabled = 0 // 禁用
	StatusEnabled  = 1 // 启用
)

const (
	KnowledgeBaseContentTypeDocument = "document"
	KnowledgeBaseContentTypeQA       = "qa"
)

/*
资源相关方法
*/
func (k KnowledgeBase) GetOwnerID() uint {
	return k.CreatedBy
}

func (k KnowledgeBase) GetOrgID() *uint {
	return k.OrgID
}

func (k KnowledgeBase) ResourceType() string {
	return "knowledge_base"
}

// Document 文档
type Document struct {
	global.GVA_MODEL
	KnowledgeBaseID uint           `gorm:"index;not null" json:"knowledgeBaseID"`              // 所属知识库ID
	Title           string         `gorm:"type:varchar(255)" json:"title"`                     // 文档标题
	Total           int            `gorm:"type:int" json:"totalPages"`                         // 总转换页数
	FileType        string         `gorm:"type:varchar(20)" json:"fileType"`                   // 文件类型
	FilePath        string         `gorm:"type:varchar(255)" json:"filePath"`                  // 文件路径
	Metadata        map[string]any `gorm:"type:json" json:"metadata"`                          // 元数据
	ProcessStatus   int            `gorm:"type:smallint;default:0" json:"processStatus"`       // 处理状态：0未处理/1处理中/2已处理/3失败
	ErrorMessage    string         `gorm:"column:error_message;type:text" json:"errorMessage"` // 最近一次处理失败原因
	// 切割配置字段
	SplitterType     string `gorm:"type:varchar(20);default:'recursive'" json:"splitterType"` // 切割器类型
	ChunkSize        int    `gorm:"type:int;default:1000" json:"chunkSize"`                   // 块大小
	OverlapSize      int    `gorm:"type:int;default:200" json:"overlapSize"`                  // 重叠大小
	CustomSeparators string `gorm:"type:text" json:"customSeparators"`                        // 自定义分隔符 (JSON格式)
	// 处理租约：多副本部署时用于互斥，避免同一文档被多个实例重复解析
	ClaimedBy string     `gorm:"column:claimed_by;type:varchar(128);index;comment:租约持有实例" json:"-"`
	ClaimedAt *time.Time `gorm:"column:claimed_at;index;comment:租约续期时间" json:"-"`

	CreatedBy     uint          `gorm:"column:created_by;comment:创建者"`
	UpdatedBy     uint          `gorm:"column:updated_by;comment:更新者"`
	DeletedBy     uint          `gorm:"column:deleted_by;comment:删除者"`
	ChunkCount    int64         `gorm:"-" json:"chunkCount"`            // 文档块数量h
	Chunks        []Chunk       `gorm:"foreignKey:DocumentID" json:"-"` // 关联文档块
	KnowledgeBase KnowledgeBase `gorm:"foreignKey:KnowledgeBaseID"`     // 关联知识库
}

// 导入处理状态常量
const (
	ImportProcessStatusUnprocessed = 0 // 未处理
	ImportProcessStatusImporting   = 1 // 开始导入
	ImportProcessStatusCompleted   = 2 // 已完成
	ImportProcessStatusFailed      = 3 // 失败
)

// 切割器类型常量
const (
	SplitterTypeRecursive = "recursive" // 递归切割
	SplitterTypeMarkdown  = "markdown"  // Markdown切割
	SplitterTypeSemantic  = "semantic"  // 语义切割
)

// TableName 设置表名
func (Document) TableName() string {
	return "kb_documents"
}

// Chunk 文档块
type Chunk struct {
	global.GVA_MODEL
	DocumentID      uint            `gorm:"index;not null" json:"documentID"`      // 所属文档ID
	Content         string          `gorm:"type:text" json:"content"`              // 块内容
	Embedding       pgvector.Vector `gorm:"type:vector(1024)" json:"-"`            // 向量嵌入
	KnowledgeBaseID uint            `gorm:"index;not null" json:"knowledgeBaseID"` // 所属知识库ID
}

func (Chunk) TableName() string {
	return "kb_chunks"
}

// SplitterPreset 切割器预设配置
type SplitterPreset struct {
	global.GVA_MODEL
	Type        string `gorm:"type:varchar(20);not null" json:"type"`      // 切割器类型
	Name        string `gorm:"type:varchar(50);not null" json:"name"`      // 预设名称
	Description string `gorm:"type:varchar(255)" json:"description"`       // 描述
	ChunkSize   int    `gorm:"type:int;not null" json:"chunkSize"`         // 块大小
	OverlapSize int    `gorm:"type:int;not null" json:"overlapSize"`       // 重叠大小
	Separators  string `gorm:"type:text" json:"separators"`                // 分隔符 (JSON格式)
	Recommended string `gorm:"type:text" json:"recommended"`               // 推荐文档类型 (JSON格式)
	IsSystem    bool   `gorm:"type:boolean;default:false" json:"isSystem"` // 是否为系统预设
	IsActive    bool   `gorm:"type:boolean;default:true" json:"isActive"`  // 是否启用
}

func (SplitterPreset) TableName() string {
	return "kb_splitter_presets"
}
